# 本地爬虫项目同步（v1）

本地修复代码后，无需手工打包、SSH 登录或重建管理平台。支持网页文件夹同步和独立 Python 命令行工具；两者复用相同的版本冲突、任务空闲、备份和恢复保护。不会运行代码、安装依赖或启动爬虫。此功能需要配套的新后端；旧版平台仍可使用原网页导出/上传。

## 网页使用（无需命令）

进入“爬虫详情 → 文件 → 本地项目同步”，沿用当前登录状态，**不用安装 Python 或另填 API 令牌**。

下载不是必经步骤。还没有本地代码时，在第一步的“还没有本地代码？”旁点击“下载项目 ZIP”，解压并修改后回到这里。ZIP 直接包含原相对路径和 `.crawlablite-sync.json` 版本记录，不是 CLI 内部的 `files/` 布局。原“导出/上传”入口仍保留。

1. **选择文件夹**：选择修改后的完整项目根目录，不是 ZIP。页面显示源码数、来源版本识别和排除文件数；不读取或上传排除文件的正文。点击“下一步：检查改动”，在本地计算 SHA256，**仅向平台发送路径、哈希、大小等清单，不发送源码正文**。预检成功才进入第二步。
2. **核对变更**：明确显示“本地 → 平台”的方向以及新增/修改/删除明细。本地缺少的文件**默认保留平台原件**；勾选删除后必须点击“重新检查变更”。点击“上一步”也会作废旧预检。最后点击“确认同步（N 个文件）”才上传变更源码，后台重复校验文件大小/哈希和版本，再备份发布。请先保存网页编辑；成功后文件视图会刷新。
3. **同步结果**：只有读取真实回执后才显示成功和实际更新数量。无改动时直接显示“没有需要同步的改动”，不上传源码、不创建发布；已恢复的失败发布不会显示成功。点击“完成”结束。

还要继续本地修改时，在结果页展开“还要继续在本地修改？”，点击“下载本地版本记录”，将下载文件命名为 `.crawlablite-sync.json` 后替换项目内原文件，或重新下载完整项目。浏览器可能会去掉下载文件名前的点或添加重名序号，须核对最终名称。**普通浏览器文件夹输入只能读，不能自动写回本地目录。**如果平台已有后续变化，不提供过时版本记录下载，请下载最新项目并合并代码。

“查看发布记录”和“高级说明”默认收起，不打断主流程；存在中断或待确认发布时自动展示处理入口，并阻止普通同步。恢复、回滚仍需明确的第二次确认。

### 已有文件夹没有基线

允许用户明确勾选“以当前平台版本为起点，仅新增和修改文件”。此模式不推断或删除缺少的文件；以比较时读取的当前平台版本为基线，仍会拒绝比较后的新冲突。

**没有历史基线就无法识别文件夹下载以来的旧平台改动。**页面明确提示先自行核对，不把此模式说成完整历史冲突检测。不提供静默强制覆盖。带有其他平台/爬虫基线、损坏基线或旧 CLI 待确认记录的文件夹会拒绝处理，请核对历史并下载当前项目。

### 网页回滚、恢复和异常

- 最近记录中，对当前版本支持“回滚”；中断记录支持“恢复原文件”，均需要第二次确认，不要求命令行。它们不写本地目录，完成后请重新下载项目。
- 发布超时、断网或离开页面时，用**当前账号 + API 地址 + 爬虫 ID**隔离的会话提醒记录发布 ID，不存源码、File 对象或令牌。重开弹窗只读查询真实回执，不自动重传；未确认时禁止重复发布。
- 若服务明确以 4xx 拒绝、且回执读取证明该 ID 未被接收，显示真实拒绝原因，不伪装成成功或自动重试。无法核对的提醒只能在读取记录后由用户明确清除；清除提醒不改变平台，下次发布仍检查版本。
- 切换账号、爬虫、关闭弹窗或卸载组件会使旧响应失效，取消无用读取，不把另一上下文的结果显示到当前项目。发布中的退出仍可能在服务器完成，需要回来核对回执。
- 浏览器无需安全上下文的 WebCrypto；自带 SHA256 回退支持可信 HTTP 内网。HTTP 仅限可信网络，外网请使用 HTTPS。
- 网页保持已有服务器可执行位，新文件默认普通权限；不能推断本机 chmod 变化。浏览器只提供用户选择的文件列表，不能像 CLI 一样检查本机所有符号链接/文件系统属性；平台侧仍拒绝链接和不安全路径。敏感文件排除不是完整秘密扫描，确认前仍应检查目录和清单。

## 命令行使用（可选）

在“本地项目同步 → 高级说明”下载 `crawlablite_sync.py`，需要 Python 3.10+，无第三方依赖。仓库内的同一份工具是 `core/projectsync/client.py`，后端直接嵌入，避免客户端与发布接口分开漏部署。

创建“爬虫管理”权限、仅绑定目标爬虫的 API 令牌；账号也必须有该爬虫的管理权限。只读令牌可拉取和查看差异，运行令牌不能发布。不要使用集群 Worker 密钥。

PowerShell（在存放工具的目录执行，令牌用隐藏输入，不写入命令历史）：

```powershell
$env:CRAWLABLITE_BASE_URL = 'http://localhost:8080/api'
$secret = Read-Host 'Token' -AsSecureString
$env:CRAWLABLITE_TOKEN = [Net.NetworkCredential]::new('', $secret).Password

python crawlablite_sync.py check
python crawlablite_sync.py pull <爬虫ID> --dir ./crawler-fix
# 在 crawler-fix 内修改并测试代码，再执行：
python crawlablite_sync.py diff --dir ./crawler-fix
python crawlablite_sync.py push --dir ./crawler-fix --yes
python crawlablite_sync.py status --dir ./crawler-fix

# 完成后清除当前终端的令牌
Remove-Item Env:CRAWLABLITE_TOKEN
```

示例地址是部署地址示例，**不表示此功能已经上线**。外网必须使用 HTTPS；HTTP 仅限可信网络。Linux/macOS 用 `export CRAWLABLITE_BASE_URL=...`、`read -rs -p 'Token: ' CRAWLABLITE_TOKEN; echo` 和 `export CRAWLABLITE_TOKEN`，命令其余部分相同。网络请求禁止重定向、自动写重试和盲目重传。

- `pull` 仅接受新目录或空目录，按原相对路径保存，不覆盖旧目录；已有本地改动时，重新拉取到**另一个新目录**再合并。
- `.crawlablite-sync.json` 保存平台 URL、爬虫 ID、各源码文件的 SHA256/权限和基线 revision，**不含令牌**。不同平台地址的绑定不能混用。
- `diff` 仅 GET；`push` **不加 `--yes` 也只预览**。改名表现为新增+删除。
- 本地存在删除时，普通 `push --yes` 拒绝发布；核对差异后使用 `push --dir ./crawler-fix --delete --yes` 明确确认整张删除清单，不会把本地缺失目录当作无条件清空。
- 发布成功才更新本地基线。服务器同期有任何纳管源码变化（包括其他文件）都返回冲突，不提供强制覆盖参数。
- 同一本地目录使用操作系统文件锁，禁止同时运行两个同步操作；进程退出自动释放，遗留的 `.crawlablite-sync.lock` 不是需要手工删除的 PID 锁。
- 新文件默认普通权限；Windows 保留已有文件的服务器可执行位，不因 Windows 缺少 POSIX 权限而误改。新可执行脚本在 POSIX 本地赋予执行位后发布；也可用 `python main.py` 等显式解释器运行。

## 纳管范围与限制

仅支持独立上传的爬虫项目，不支持共享 Git 根目录。同步的是源码文件，不包含爬虫名称、启动命令、参数预设、调度计划、数据库设置、Python 环境或任务结果。这些配置留在平台，依赖变化需另行安装。

v1 固定排除规则（客户端与服务端一致，暂不支持自定义覆盖）：

- 任意层级：`.git/.svn/.hg`、`.venv/venv`、`node_modules`、`__pycache__`、`.cache/.pytest_cache/.mypy_cache`、`.idea/.vscode`、`credentials.json`。
- 任意层级以 `.crawlablite-`、`.env`、`id_rsa`、`id_ed25519` 开头的名称，以及 `.pem/.key/.pyc/.pyo/.log` 后缀。
- 项目**顶层** `data/logs/output/outputs/downloads/results/artifacts/dist/build` 及其内容。

被排除的文件**既不拉取，也不上传、备份或删除**，平台原件不动。源码若确实依赖这些目录里的静态资源，需要另行维护；不能误以为首次拉取包含全部运行输入。排除规则只是防误传，不保证能识别任意名称或硬编码在源码中的秘密，发布前仍应审阅 diff。

每文件 ≤ 8 MiB，纳管源码 ≤ 2000 文件 / 64 MiB，ZIP ≤ 68 MiB；上传绝对期限 120 秒。源码及发布记录拒绝符号链接、非普通文件、路径穿越、大小写冲突、Windows 保留名及清单外 ZIP 内容；项目内包含挂载点时拒绝操作。文件/目录互换和仅大小写改名需拆为两次明确发布。空目录不纳管，不影响源码内容。

## 发布保护与恢复

1. 先校验 ZIP/JSON、目标爬虫 ID、路径、大小及每个文件的 SHA256。
2. 取得单 Master 的生命周期写锁，重新检查账号权限、任务空闲、npm 操作空闲，并取得本机项目排他文件锁。排队、运行、准备或停止中的任务都会阻止发布/回滚/恢复。
3. 在工作区内独立的 `.crawlablite-project-sync/<spider-id>/<release-id>` 暂存旧文件和发布日志；备份校验完成后才改源码。发布记录不进入爬虫目录，不会同步到 Worker。
   在正式写入发布意图前退出产生的 `.prepare-*` 仅是未完成备份，尚未改源码；下次发布/恢复时清理该项目自己的这些暂存目录。
4. 按文件临时写入+rename，删除仅操作普通文件；整批结束再校验完整源码 revision。普通失败自动恢复所有被触及的原文件，保留失败回执。通过生命周期锁，平台上传和任务入队不会与此交错。
5. 最近 **5 条已结束记录**（含发布、回滚和失败后恢复记录）保留备份，超过后删除最旧完成记录；未恢复记录永不自动清理。每次最多备份 64 MiB，不备份虚拟环境或运行数据。工作区必须是单 Master 控制的本地文件系统；v1 不支持多 Master 共同发布。

这不是跨文件系统的原子事务，也不承诺第三方 SSH/直接磁盘写入与发布并发安全。运行中的爬虫不做热更新，不对来源站点发测试请求。平台任务不会执行发布中的半套文件；不要绕过平台从磁盘直接执行。

### 提交断网/超时

`push` 会先写 `.crawlablite-sync-pending.json` 再发送发布请求。网络失败不自动重传：

```text
python crawlablite_sync.py status --dir ./crawler-fix
```

工具按发布 ID 核对真实回执，确认成功后仅推进本地基线，不覆盖后续本地改动。没有证据时不会显示成功。若记录尚不存在且平台仍是原基线，解除本地待确认标记，但不提交；下一次显式 push 仍重新检测冲突。服务器同一发布 ID/同一包返回原成功回执，复用 ID 配不同包则拒绝。回执超过 5 次保留范围且平台已变化时需人工核对，不能盲目修改本地元数据。

### 回滚已成功发布

先从 `status` 的 `history` 获取 `release_id`，检查后：

```text
python crawlablite_sync.py rollback --dir ./crawler-fix --release <发布ID> --yes
```

仅当平台当前 revision 仍等于这次发布结果时允许回滚，避免覆盖此后更改。回滚也创建新的带备份发布记录；不会更改本地代码或自动重新运行爬虫。请 pull 到新目录核对后再继续。

### 进程在发布中途退出

日志先于源码修改落盘。重启后发现 prepared/applying/recovery_required 记录，任务入队和原文件修改接口会失败关闭，需显式恢复：

```text
python crawlablite_sync.py recover --dir ./crawler-fix --release <未完成发布ID> --yes
```

恢复会先校验全部备份，当前被触及文件只能是已知的发布前/后版本。备份损坏或发现外部编辑时不强行覆盖，保留现场交管理员处理。只有校验回到原基线并记录成功恢复后才解除阻止。

## 接口

均沿用原 `Authorization`；管理者 ACL 与令牌 scope/爬虫绑定同时生效。

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/integrations/project-sync-client` | 下载与后端同版本的单文件 Python 工具 |
| GET | `/spiders/:id/local-sync` | 当前清单、是否可用、最近 5 次回执 |
| GET | `/spiders/:id/local-sync/snapshot` | 仅含纳管源码和清单的快照 ZIP |
| GET | `/spiders/:id/local-sync/snapshot?format=workspace&base_url=...` | 网页可直接解压的项目 ZIP；API 地址只写入无凭据的基线，不在服务器发起外部请求 |
| POST | `/spiders/:id/local-sync/preview-manifest` | 网页 JSON 哈希清单预检，不上传源码、不发布 |
| POST | `/spiders/:id/local-sync/publish-files` | 网页内存 multipart 增量发布；manifest 在前，其后为 file_0、file_1… |
| POST | `/spiders/:id/local-sync/preview-files` | 保留的完整 multipart 预检接口，网页默认不用它以免提前传源码 |
| POST | `/spiders/:id/local-sync/preview` | 校验增量包并返回差异，不改源码 |
| POST | `/spiders/:id/local-sync/publish` | ZIP 增量发布 |
| POST | `/spiders/:id/local-sync/rollback` | 指定发布 ID、expected_revision、operation_id 回滚 |
| POST | `/spiders/:id/local-sync/recover` | 按发布 ID 恢复未完成事务 |

CLI 的变更包为 `manifest.json` + `files/<原相对路径>`；网页发布按顺序读取内存 multipart，不用 MultipartForm 或临时磁盘解包。两者都通过 `deletes` 清单声明删除。网页记录哈希与随机 multipart boundary 无关，版本基线和每个文件的已验证 SHA256 共同绑定发布内容；元数据预检对象不能用于真正发布。

路径和根目录由服务端固定；不接受客户端指定服务器目录。大包处理槽位覆盖整个解析/备份/响应阶段，忙时返回 429；冲突/任务忙/待恢复返回 409；慢上传 408。JSON 预检上限 8 MiB，变更上传上限 68 MiB，均有 120 秒绝对读取期限，multipart 尾部也受保护。不新增数据库表，不修改 SDK 保存结果协议。
