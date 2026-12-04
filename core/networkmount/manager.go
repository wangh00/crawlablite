package networkmount

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (m *Manager) Start(ctx context.Context) error {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	bad := func(e error) error {
		m.mu.Lock()
		m.cap.Ready = false
		m.cap.Reason = e.Error()
		m.mu.Unlock()
		return e
	}
	if !m.opts.Enabled {
		return bad(fail("disabled", "本机尚未启用网络挂载；首次启用需要一次 Docker 配置调整"))
	}
	if m.opts.Consumer {
		return m.startConsumer(ctx, bad)
	}
	if m.host != nil {
		return fail("busy", "本机挂载已初始化，请勿重复启动控制进程")
	}
	for _, p := range []string{m.opts.Root, m.opts.StateDir, m.opts.WorkDir} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			return bad(fail("invalid", "挂载配置必须使用规范的绝对路径"))
		}
	}
	for _, p := range []string{m.opts.StateDir, m.opts.WorkDir} {
		rel, e := filepath.Rel(m.opts.Root, p)
		if e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return bad(fail("invalid", "本机配置和工作目录不能放在 NAS 挂载目录内"))
		}
	}
	if e := m.driver.Capability(); e != nil {
		return bad(e)
	}
	if _, real := m.driver.(SystemDriver); real && m.opts.RuntimeDir == "" {
		return bad(fail("unavailable", "未配置主机共享协调目录"))
	}
	for _, p := range []string{m.opts.Root, m.opts.StateDir, m.opts.WorkDir} {
		if s, e := os.Lstat(p); e == nil && s.Mode()&os.ModeSymlink != 0 {
			return bad(fail("invalid", "挂载根目录不能是符号链接"))
		}
	}
	var host *hostCoordinator
	started := false
	defer func() {
		if host != nil && !started {
			host.close()
			m.mu.Lock()
			m.host = nil
			m.mu.Unlock()
		}
	}()
	if m.opts.RuntimeDir != "" {
		var e error
		host, e = newHostCoordinator(m.opts.Root, m.opts.RuntimeDir, true)
		if e != nil {
			return bad(e)
		}
		m.mu.Lock()
		m.host = host
		m.mu.Unlock()
	}
	if e := m.load(); e != nil {
		return bad(e)
	}
	if e := os.MkdirAll(m.opts.WorkDir, 0700); e != nil {
		return bad(fail("state_failed", "无法创建挂载工作目录"))
	}
	if e := m.driver.Prepare(ctx, m.opts.Root, m.opts.WorkDir); e != nil {
		return bad(e)
	}
	canRecover := true
	if host != nil {
		release, e := host.change()
		if e != nil {
			canRecover = false
		} else {
			defer release()
		}
	}
	m.mu.Lock()
	m.cap.Ready = true
	m.cap.Reason = ""
	m.mu.Unlock()
	// Existing live mounts are reused. Recovery is read-only verification, never
	// an automatic write test or a blind repeat of a prior edit/delete.
	for id, r := range m.copyRecords() {
		if ctx.Err() != nil {
			m.remember(id, fail("timeout", "启动恢复超时，请在挂载页面手动重试"), false, false)
			continue
		}
		if _, ok, e := m.actual(id); e != nil {
			m.remember(id, e, false, false)
			continue
		} else if ok && (r.NetworkNamespace == "" || r.NetworkNamespace == m.opts.Namespace) {
			continue
		}
		if !canRecover {
			m.remember(id, fail("busy", "本机仍有任务运行，暂不恢复此挂载；任务结束后可编辑重试"), false, false)
			continue
		}
		if r.PasswordCipher == "" {
			m.remember(id, fail("needs_auth", "挂载尚未恢复，请编辑并验证 NAS 账号"), false, false)
			continue
		}
		in := Input{Name: r.Name, Key: r.Key, Source: r.Source, Alias: r.Alias, Username: r.Username, Domain: r.Domain, ReadOnly: r.ReadOnly}
		m.phase("restore", id, "mounting")
		_, e := m.apply(ctx, id, in, true)
		if e != nil {
			m.remember(id, e, false, false)
		}
	}
	m.phase("", "", "")
	if host != nil {
		host.serverID = m.cap.ServerID
		if e := m.publishCatalog(false); e != nil {
			return bad(e)
		}
		if m.systemPending() {
			host.pauseUntilSettled(m.systemPending)
		} else if e := host.publish(true); e != nil {
			return bad(e)
		}
	}
	started = true
	return nil
}

func (m *Manager) startConsumer(ctx context.Context, bad func(error) error) error {
	if !filepath.IsAbs(m.opts.Root) || filepath.Clean(m.opts.Root) != m.opts.Root || m.opts.RuntimeDir == "" {
		return bad(fail("invalid", "Worker 未配置本机共享挂载路径和协调目录"))
	}
	prepare, ok := m.driver.(interface {
		PrepareConsumer(context.Context, string) error
	})
	if !ok {
		return bad(fail("unsupported", "执行节点不支持共享挂载"))
	}
	if e := prepare.PrepareConsumer(ctx, m.opts.Root); e != nil {
		return bad(e)
	}
	host, e := newHostCoordinator(m.opts.Root, m.opts.RuntimeDir, false)
	if e != nil {
		return bad(e)
	}
	m.mu.Lock()
	m.host = host
	m.cap.Ready = true
	m.cap.Reason = ""
	m.mu.Unlock()
	return nil
}
func (m *Manager) copyRecords() map[string]record {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rows := map[string]record{}
	for id, r := range m.records {
		rows[id] = r
	}
	return rows
}
func (m *Manager) begin(kind, id string) error {
	if m.opts.Consumer {
		return fail("unavailable", "Worker 只使用本机共享挂载，不能单独管理共享或凭据")
	}
	if !m.opMu.TryLock() {
		return fail("busy", "另一个挂载操作正在进行，请稍后重试")
	}
	if m.systemPending() {
		m.opMu.Unlock()
		return fail("busy", "系统仍在等待 NAS 操作返回，请稍后刷新检查，不要重复提交")
	}
	m.mu.RLock()
	ready := m.cap.Ready
	reason := m.cap.Reason
	m.mu.RUnlock()
	if !ready {
		m.opMu.Unlock()
		if reason == "" {
			reason = "本机挂载功能尚未就绪"
		}
		return fail("unavailable", reason)
	}
	m.phase(kind, id, "checking")
	return nil
}
func (m *Manager) end() {
	if m.host != nil && m.systemPending() {
		m.host.pauseUntilSettled(m.systemPending)
	}
	m.phase("", "", "")
	m.opMu.Unlock()
}
func (m *Manager) actual(alias string) (MountInfo, bool, error) {
	return m.mountAt(filepath.Join(m.opts.Root, alias))
}
func (m *Manager) mountAt(target string) (MountInfo, bool, error) {
	rows, e := m.driver.Mounts()
	if e != nil {
		return MountInfo{}, false, e
	}
	var found *MountInfo
	for _, r := range rows {
		if filepath.Clean(r.Target) == target {
			if found != nil {
				return MountInfo{}, false, fail("conflict", "同一路径存在叠加挂载，请先手动检查")
			}
			copy := r
			found = &copy
		}
	}
	if found == nil {
		return MountInfo{}, false, nil
	}
	if found.FSType != "cifs" {
		return MountInfo{}, false, fail("conflict", "目标路径存在非 SMB 挂载，不会覆盖或卸载")
	}
	return *found, true, nil
}
func (m *Manager) record(id string) (record, error) {
	if !ValidAlias(id) {
		return record{}, fail("invalid", "无效的挂载标识")
	}
	m.mu.RLock()
	r, ok := m.records[id]
	m.mu.RUnlock()
	if ok {
		return r, nil
	}
	live, ok, e := m.actual(id)
	if e != nil {
		return r, e
	}
	if !ok {
		return r, fail("not_found", "挂载记录不存在")
	}
	source, e := NormalizeSource(mountSource(live))
	if e != nil {
		return r, fail("invalid", "已有挂载的共享路径暂不支持管理")
	}
	return record{Name: id, Key: id, Alias: id, Source: source, ReadOnly: live.ReadOnly}, nil
}
func (m *Manager) row(r record, discovered bool) Row {
	row := Row{ID: r.Alias, Key: r.Key, Source: publicSource(r.Source), Alias: r.Alias, MountPath: filepath.Join(m.opts.Root, r.Alias), Username: r.Username, Domain: r.Domain, ReadOnly: r.ReadOnly, HasCredentials: r.PasswordCipher != "", Discovered: discovered, Status: "unmounted"}
	m.mu.RLock()
	check := m.checks[r.Alias]
	m.mu.RUnlock()
	row.Error = check.Error
	row.CheckedAt = check.CheckedAt
	row.Readable = check.Readable
	row.Writable = check.Writable
	live, ok, e := m.actual(r.Alias)
	if e != nil {
		row.Status = "error"
		row.Error = e.Error()
		return row
	}
	if ok {
		if !sameSource(mountSource(live), r.Source) || live.ReadOnly != r.ReadOnly {
			row.Status = "conflict"
			row.Error = "实际挂载与记录不同，请检查；不会自动覆盖"
			return row
		}
		row.Status = "mounted"
		if row.Error != "" {
			row.Status = "error"
		}
	} else if r.PasswordCipher == "" {
		row.Status = "needs_auth"
	}
	return row
}
func (m *Manager) List() (Report, error) {
	m.mu.RLock()
	cap := m.cap
	var op *Operation
	if m.operation != nil {
		copy := *m.operation
		op = &copy
	}
	m.mu.RUnlock()
	if op == nil && m.systemPending() {
		op = &Operation{Kind: "waiting", Phase: "waiting_system"}
	}
	cap.InUse = m.users.Load() > 0
	m.mu.RLock()
	host := m.host
	m.mu.RUnlock()
	if host != nil && !m.changing.Load() {
		cap.InUse = cap.InUse || host.inUse()
	}
	report := Report{Capabilities: cap, Mounts: []Row{}, Operation: op}
	if !cap.Enabled {
		return report, nil
	}
	rows := m.copyRecords()
	infos, e := m.driver.Mounts()
	if e != nil {
		if !cap.Ready {
			return report, nil
		}
		return report, e
	}
	discovered := map[string]bool{}
	for _, i := range infos {
		if i.FSType != "cifs" {
			continue
		}
		id, ok := directAlias(m.opts.Root, i.Target)
		if !ok {
			continue
		}
		if _, ok = rows[id]; ok {
			continue
		}
		source, e := NormalizeSource(mountSource(i))
		if e != nil {
			continue
		}
		rows[id] = record{Name: id, Key: id, Alias: id, Source: source, ReadOnly: i.ReadOnly}
		discovered[id] = true
	}
	ids := []string{}
	for id := range rows {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		report.Mounts = append(report.Mounts, m.row(rows[id], discovered[id]))
	}
	return report, nil
}
func (m *Manager) remember(id string, e error, read, write bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := Row{CheckedAt: time.Now().UTC().Format(time.RFC3339)}
	if e != nil {
		r.Error = e.Error()
	} else {
		r.Readable = &read
		if write {
			r.Writable = &write
		}
	}
	m.checks[id] = r
}
func (m *Manager) ensureTarget(alias string) error {
	// The private, non-recursive view accesses ONLY the underlying local
	// directories. Never inspect/remove the contents of the NAS filesystem.
	p := filepath.Join(m.opts.WorkDir, "view", alias)
	info, e := os.Lstat(p)
	if os.IsNotExist(e) {
		e = os.Mkdir(p, 0750)
	} else if e == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return fail("conflict", "挂载路径不是普通目录，不会覆盖")
	}
	if e != nil {
		return fail("state_failed", "无法准备本机挂载目录")
	}
	entries, e := os.ReadDir(p)
	if e != nil || len(entries) > 0 {
		return fail("conflict", "挂载路径底层存在本地文件，不会覆盖；请换一个目录名")
	}
	return nil
}
func (m *Manager) cleanTarget(alias string) {
	// Remove only an empty LOCAL directory; no recursive deletion, no NAS path.
	p := filepath.Join(m.opts.WorkDir, "view", alias)
	if s, e := os.Lstat(p); e == nil && s.IsDir() && s.Mode()&os.ModeSymlink == 0 {
		_ = os.Remove(p)
	}
}
func (m *Manager) tempDir(prefix string) (string, error) {
	p, e := os.MkdirTemp(m.opts.WorkDir, prefix)
	if e != nil {
		return "", fail("state_failed", "无法创建挂载暂存目录")
	}
	return p, nil
}
func (m *Manager) cleanupTemp(target string) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	infos, e := m.driver.Mounts()
	if e != nil {
		return
	}
	for _, i := range infos {
		if i.Target == target {
			if m.driver.Unmount(ctx, target) != nil {
				return
			}
			break
		}
	}
	_ = os.Remove(target)
}
func (m *Manager) credentialsFor(in Input, old record) (record, string, error) {
	r := record{Name: in.Name, Key: in.Key, Source: in.Source, Alias: in.Alias, Username: in.Username, Domain: in.Domain, ReadOnly: in.ReadOnly}
	r.NetworkNamespace = old.NetworkNamespace
	if in.Password != nil {
		if in.Username == "" || *in.Password == "" {
			return r, "", fail("needs_auth", "请填写 NAS 用户名和密码")
		}
		var e error
		r.PasswordCipher, e = m.seal(*in.Password)
		return r, *in.Password, e
	}
	if old.Username == in.Username && old.Domain == in.Domain {
		r.PasswordCipher = old.PasswordCipher
	}
	if r.PasswordCipher != "" {
		password, e := m.unseal(r.PasswordCipher)
		return r, password, e
	}
	return r, "", nil
}
func (m *Manager) Create(ctx context.Context, in Input) (Row, error) {
	var e error
	in, e = validateInput(in)
	if e != nil {
		return Row{}, e
	}
	if e = m.begin("create", in.Alias); e != nil {
		return Row{}, e
	}
	defer m.end()
	rows := m.copyRecords()
	if _, exists := rows[in.Alias]; exists {
		return Row{}, fail("conflict", "挂载目录名已存在，请编辑已有记录或换一个名字")
	}
	if len(rows) >= MaxMounts {
		return Row{}, fail("invalid", "本机最多管理32个挂载")
	}
	return m.apply(ctx, "", in, false)
}
func (m *Manager) Update(ctx context.Context, id string, in Input) (Row, error) {
	var e error
	if e = m.begin("update", id); e != nil {
		return Row{}, e
	}
	defer m.end()
	if strings.TrimSpace(in.Key) == "" {
		old, x := m.record(id)
		if x != nil {
			return Row{}, x
		}
		in.Key = old.Key // Old clients renaming a directory must preserve its SDK key.
	}
	in, e = validateInput(in)
	if e != nil {
		return Row{}, e
	}
	if _, e = m.record(id); e != nil {
		return Row{}, e
	}
	return m.apply(ctx, id, in, false)
}
func (m *Manager) apply(ctx context.Context, id string, in Input, recovering bool) (Row, error) {
	old := record{}
	var e error
	if id != "" {
		old, e = m.record(id)
		if e != nil {
			return Row{}, e
		}
	}
	rows := m.copyRecords()
	// Include discovered mounts so a new key cannot shadow an existing alias.
	listed, e := m.List()
	if e != nil {
		return Row{}, e
	}
	for _, other := range listed.Mounts {
		if other.ID != id && !(id == "" && other.Discovered && other.ID == in.Alias) && other.Key == in.Key {
			return Row{}, fail("conflict", "挂载标识已存在，请使用本机唯一的标识")
		}
	}
	if in.Alias != id {
		if _, exists := rows[in.Alias]; exists {
			return Row{}, fail("conflict", "新的挂载目录名已存在")
		}
	}
	live, exists, e := m.actual(in.Alias)
	if e != nil {
		return Row{}, e
	}
	if id == "" && exists {
		if !sameSource(mountSource(live), in.Source) {
			return Row{}, fail("conflict", "目标路径已有其他挂载，不会覆盖")
		}
		id = in.Alias
		old, e = m.record(id)
		if e != nil {
			return Row{}, e
		}
	}
	if exists && (in.Alias != id || !sameSource(mountSource(live), old.Source)) {
		return Row{}, fail("conflict", "目标路径已有其他挂载，不会覆盖")
	}
	r, password, e := m.credentialsFor(in, old)
	if e != nil {
		return Row{}, e
	}
	unchanged := !recovering && id != "" && in.Alias == id && sameSource(old.Source, in.Source) && old.ReadOnly == in.ReadOnly && old.Username == in.Username && old.Domain == in.Domain && in.Password == nil && exists
	if !recovering && id != "" && (!unchanged || old.Key != in.Key) {
		release, e := m.acquireChange()
		if e != nil {
			return Row{}, e
		}
		defer release()
	}
	if unchanged {
		if _, stored := rows[id]; !stored || in.TestWrite {
			m.phase("create", in.Alias, "verifying")
			e = m.driver.Probe(ctx, filepath.Join(m.opts.Root, in.Alias), in.TestWrite)
			m.remember(in.Alias, e, e == nil, in.TestWrite && e == nil)
			if e != nil {
				return Row{}, e
			}
		}
		rows[in.Alias] = r
		if e = m.save(rows); e != nil {
			return Row{}, e
		}
		m.mu.Lock()
		m.records = rows
		m.mu.Unlock()
		if e = m.publishCatalog(true); e != nil {
			return Row{}, e
		}
		return m.row(r, false), nil
	}
	if password == "" || r.Username == "" {
		return Row{}, fail("needs_auth", "请填写 NAS 用户名和密码，验证成功后再挂载")
	}
	if e = m.ensureTarget(in.Alias); e != nil {
		return Row{}, e
	}
	stage, e := m.tempDir("stage-")
	if e != nil {
		return Row{}, e
	}
	defer m.cleanupTemp(stage)
	credential, remove, e := credentials(m.opts.WorkDir, r, password)
	if e != nil {
		return Row{}, e
	}
	defer remove()
	m.phase("mount", in.Alias, "verifying")
	if e = m.driver.Mount(ctx, r.Source, stage, credential, r.ReadOnly); e != nil {
		return Row{}, e
	}
	if e = m.driver.Probe(ctx, stage, in.TestWrite); e != nil {
		return Row{}, e
	}
	staged, stagedOK, e := m.mountAt(stage)
	if e != nil || !stagedOK || staged.ID <= 0 || !sameSource(mountSource(staged), r.Source) || staged.ReadOnly != r.ReadOnly {
		return Row{}, fail("operation_failed", "暂存挂载与申请的共享不一致，未发布到运行目录")
	}
	// Keep a private bind of the old live filesystem for rollback, including
	// imported mounts whose original password the platform does not know.
	backup := ""
	oldMounted := false
	oldTarget := filepath.Join(m.opts.Root, id)
	if id != "" {
		prior, ok, x := m.actual(id)
		if x != nil {
			return Row{}, x
		}
		if ok {
			if !sameSource(mountSource(prior), old.Source) || prior.ReadOnly != old.ReadOnly {
				return Row{}, fail("conflict", "原挂载已被外部修改，停止操作")
			}
			backup, e = m.tempDir("rollback-")
			if e != nil {
				return Row{}, e
			}
			defer m.cleanupTemp(backup)
			if e = m.driver.Bind(ctx, oldTarget, backup); e != nil {
				return Row{}, e
			}
			if e = m.driver.Unmount(ctx, oldTarget); e != nil {
				return Row{}, e
			}
			oldMounted = true
		}
	}
	target := filepath.Join(m.opts.Root, in.Alias)
	rollback := func(cause error) (Row, error) {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		current, ok, inspectErr := m.actual(in.Alias)
		if inspectErr != nil {
			return Row{}, fail("rollback_failed", "更新未完成且无法核对实际挂载，请刷新检查；原配置仍保留")
		}
		if ok {
			if current.ID != staged.ID {
				return Row{}, fail("rollback_failed", "更新时挂载被外部修改，已停止回退以免覆盖；请手动检查")
			}
			if m.driver.Unmount(rollbackCtx, target) != nil {
				return Row{}, fail("rollback_failed", "更新未完成且新挂载仍存在，请刷新核对；没有删除 NAS 文件")
			}
		}
		if oldMounted {
			if _, occupied, x := m.actual(id); x != nil || occupied {
				return Row{}, fail("rollback_failed", "原路径已被占用，停止回退以免叠加挂载；请手动检查")
			}
			if m.driver.Bind(rollbackCtx, backup, oldTarget) != nil {
				return Row{}, fail("rollback_failed", "更新失败，原挂载未能恢复，请检查挂载状态；原配置仍保留")
			}
		}
		return Row{}, cause
	}
	m.phase("mount", in.Alias, "mounting")
	if e = m.driver.Move(ctx, stage, target); e != nil {
		return rollback(e)
	}
	actual, ok, e := m.actual(in.Alias)
	if e != nil || !ok || !sameSource(mountSource(actual), r.Source) || actual.ReadOnly != r.ReadOnly {
		return rollback(fail("operation_failed", "挂载后校验失败，正在恢复原配置"))
	}
	if id != "" {
		delete(rows, id)
	}
	r.NetworkNamespace = m.opts.Namespace
	rows[in.Alias] = r
	if e = m.save(rows); e != nil {
		return rollback(e)
	}
	m.mu.Lock()
	m.records = rows
	delete(m.checks, id)
	m.mu.Unlock()
	m.remember(in.Alias, nil, true, in.TestWrite)
	if !recovering {
		if e = m.publishCatalog(true); e != nil {
			return Row{}, e
		}
	}
	if id != "" && id != in.Alias {
		m.cleanTarget(id)
	}
	return m.row(r, false), nil
}
func (m *Manager) Delete(ctx context.Context, id string) error {
	if e := m.begin("delete", id); e != nil {
		return e
	}
	defer m.end()
	release, e := m.acquireChange()
	if e != nil {
		return e
	}
	defer release()
	r, e := m.record(id)
	if e != nil {
		return e
	}
	live, exists, e := m.actual(id)
	if e != nil {
		return e
	}
	backup := ""
	target := filepath.Join(m.opts.Root, id)
	if exists {
		if !sameSource(mountSource(live), r.Source) || live.ReadOnly != r.ReadOnly {
			return fail("conflict", "实际挂载已变化，不会卸载其他共享")
		}
		backup, e = m.tempDir("rollback-")
		if e != nil {
			return e
		}
		defer m.cleanupTemp(backup)
		if e = m.driver.Bind(ctx, target, backup); e != nil {
			return e
		}
		m.phase("delete", id, "unmounting")
		if e = m.driver.Unmount(ctx, target); e != nil {
			return e
		}
	}
	rows := m.copyRecords()
	delete(rows, id)
	if e = m.save(rows); e != nil {
		if exists {
			rollbackCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			if m.driver.Bind(rollbackCtx, backup, target) != nil {
				return fail("rollback_failed", "保存失败且原挂载未能恢复，请刷新检查；原配置仍保留")
			}
		}
		return e
	}
	m.mu.Lock()
	m.records = rows
	delete(m.checks, id)
	m.mu.Unlock()
	m.cleanTarget(id)
	return m.publishCatalog(true)
}
func (m *Manager) Check(ctx context.Context, id string, write bool) (Row, error) {
	if e := m.begin("check", id); e != nil {
		return Row{}, e
	}
	defer m.end()
	r, e := m.record(id)
	if e != nil {
		return Row{}, e
	}
	if write && r.ReadOnly {
		return Row{}, fail("invalid", "只读挂载不能验证写入")
	}
	live, exists, e := m.actual(id)
	if e != nil {
		return Row{}, e
	}
	if !exists {
		return Row{}, fail("needs_auth", "目录尚未挂载，请编辑并验证账号")
	}
	if !sameSource(mountSource(live), r.Source) || live.ReadOnly != r.ReadOnly {
		return Row{}, fail("conflict", "实际挂载与记录不一致，不能进行目录测试")
	}
	m.phase("check", id, "verifying")
	e = m.driver.Probe(ctx, filepath.Join(m.opts.Root, id), write)
	m.remember(id, e, e == nil, write && e == nil)
	return m.row(r, m.copyRecords()[id].Alias == ""), e
}
