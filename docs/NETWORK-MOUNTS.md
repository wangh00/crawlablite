# 网络挂载（Linux / 按宿主机共享）

左栏「挂载」支持新增 SMB/CIFS 共享、显示唯一挂载标识、原始 UNC 路径及爬虫保存路径、检测、编辑、删除。无需额外显示名称。Python 可通过 SDK 0.4.0 查询动态路径；普通 Python/Node 文件 API 也可使用页面展示的 `/mnt/crawlablite/<目录名>/...`，不直接使用 UNC。NAS 账号需拥有目标目录权限。

**同一台 Debian 上的 Master / Worker 共用这些路径，只需认证、挂载一次。** 当前页面管理平台所在宿主机，不会把挂载或凭据复制到其他物理服务器。

## 容器内路径

统一前缀为 `/mnt/crawlablite`，例如目录名 `nas-shared` 对应 `/mnt/crawlablite/nas-shared`。页面从节点实际配置读取前缀，并非只替换显示文字。

部署脚本同时保留 `/mnt/storage` 作为旧路径兼容入口；两条路径映射到同一宿主机管理目录，不复制 NAS 文件，也不需要重新录入已有挂载凭据。新爬虫建议使用页面提供的新路径。两个入口的本地根目录均保持只读，NAS 子挂载保留原本的读写模式，避免断开后静默写入本地磁盘。

旧部署需在任务及依赖安装全部结束后，按原节点数量重新运行 `bash start.sh <workers> start lite`（非 lite 部署保持原启动模式），重建同机执行容器以应用目录映射。不会重建数据库。未启用本机挂载的节点不会因此启用挂载；未生成新配置的旧部署仍使用原路径。后端旧版的无配置回退路径保留用于兼容，正式启用配置会显式设置新前缀。

## Python 动态查询路径

SDK 0.4.0及以上可用唯一标识或精确原路径查询，返回 `pathlib.Path`：

```python
from crawlablite import mount_path
root = mount_path("nas_shared", writable=True)
# 或 root = mount_path(source=r"\\nas.example.test\shared", writable=True)
output_file = root / "crawler-output" / "result.json"
```

挂载标识默认沿用目录名（旧记录也如此），可独立修改，必须在**本机唯一**。更换目录名时保留标识，爬虫代码不必改。创建时的标识可自动跟随目录名生成，手动修改后不再联动。不要使用旧记录的显示名称作为标识。

新增挂载成功后，每次查询读取最新映射；不需重新安装 SDK 或启动新服务。查询同时校验当前宿主机、控制会话及容器实际 CIFS 挂载，无密码或管理员令牌。失败不返回本地目录。`writable=True` 只排除只读挂载，不保证 NAS ACL、在线状态或空间；SDK 不创建目录、不做写测试。同一原路径有多个映射时需用唯一标识消除歧义。

此功能需更新后端、执行节点及内置 SDK，已有自建虚拟环境不自动升级。首次需确认所选环境 SDK 已安装0.4.0；详见 [SDK 安装和异常语义](../sdk/python/README.md)。本机只保存不含凭据的映射投影到现有协调目录，仍不进入数据库或项目迁移包。

## 一次性启用

先部署包含 `cifs-utils` 和网络挂载后端/前端的新镜像；默认不会自动增加容器权限。Debian 宿主机执行：

```bash
sudo bash scripts/enable-network-mounts.sh
# 等待所有同机任务结束，再按原 Worker 数量启动/重建，例如：
bash start.sh 2 build
```

预编译 lite 发布应先准备对应的新后端和前端，再按原发布流程使用 lite，不要用旧 deployment 二进制覆盖新代码。首次启用时需同步更新、重建所有同机执行容器，不能混用没有任务保护接口的旧版 Worker。不要在有任务运行时重建。

脚本只初始化宿主机目录、CIFS 内核支持、开机一次性准备单元、宿主机专属启用配置，不安装常驻代理、不重启服务、不连接 NAS、不修改已有爬虫或数据库。开机单元执行后退出，不新增常驻进程。

`start.sh` 根据实际 Worker 数量生成本机 Compose 叠加配置，后续新增同机 Worker 会自动带上路径映射。只有 Master 获得 `SYS_ADMIN`、`DAC_READ_SEARCH`、AppArmor 例外和 `rshared` 映射，用于真正执行挂载。

Worker 只有 `rslave` 单向接收映射及只读协调目录，不获得额外挂载能力、宿主机网络命名空间或 NAS 凭据。其根目录保持只读，NAS 子挂载按实际配置读写。Compose 必须支持 `bind.recursive: writable`，否则较新内核可能把启动前已存在的 NAS 子挂载也变成只读；不能简单把整个 Worker 映射改成可写来绕过检查。参见 [Docker 递归 bind 说明](https://docs.docker.com/engine/storage/bind-mounts/#recursive-mounts) 和 [Compose 配置 schema](https://github.com/compose-spec/compose-spec/blob/main/schema/compose-spec.json)。此方案适用于可信爬虫，不是多租户安全沙箱。

## 页面操作

- 新增：原路径（如 `\\nas.example.test\shared`）、挂载目录名、NAS 用户名/密码；点击「验证并挂载」。按需勾选「验证写入」：只新建并删除一个唯一的 `.crawlablite-write-test-*` 测试文件，不覆盖业务文件。
- 编辑：修改共享/目录/账号、恢复失效挂载。保存的密码不返回页面，留空保持；换账号/域必须重新输入密码。
- 检测：只验证目录读取；「已挂载」不等于已验证写入，也不是实时网络可用保证。
- 删除：正常卸载并移除本机记录，不递归删除目录、不删 NAS 文件；卸载失败则保留记录。
- 本机任意 Master / Worker 有运行中的任务时，允许增加新目录，但拒绝改变已有映射、账号、只读模式或卸载。后端通过同一宿主机的文件锁保护整个任务进程生命周期，不依赖可能延迟的节点心跳或任务列表。外部自行启动的进程仍需自行停写；不使用强制/懒卸载。
- 操作中显示当前阶段；关闭页面不取消已提交操作。请求超时先刷新检查实际状态，不自动重发创建或删除。若内核仍在等待 NAS 返回，页面持续提示等待，暂不接受新挂载操作或启动新任务；已运行任务不因此被停止。

同机任务无需再限定只能安排到 Master。另一台服务器的 Worker 不会自动继承目录；跨物理主机需独立配置，不会传递 NAS 密码或冒称已挂载。单独使用 `start-worker.sh` 的容器，仅在本机已经启用挂载且有本机控制节点时加入共享；不会使用远程 Master 的 Linux 挂载。

控制进程使用独占文件锁防止同机重复管理；每个任务持有共享使用锁，编辑/删除需要独占使用锁。锁文件保持 inode 不变，Master 重启不会丢失其他 Worker 已持有的使用锁。Worker 启动任务前还会校验当前控制会话、宿主机启动标识和目录身份；旧就绪记录、控制进程缺失或映射错配均拒绝启动。重启时已有 Worker 任务仍在运行的，不替换它们正在使用的挂载；待任务结束后可手动恢复缺失挂载。

SMB 挂载命令借助只读映射的 `/proc/1/ns/net` 在宿主机网络命名空间建立连接，挂载目录仍在受控管理目录内；不共享宿主机 PID 空间、不暴露 Docker Socket。这样容器重建不会因旧 Docker 网络消失而使已经传播到宿主机的 CIFS 连接失效。NAS 主机名先按容器 DNS 解析，再传递固定 IP 给挂载工具。

## 已有挂载

统一管理根目录中的已有 CIFS 挂载可被发现，无需重复验证账号；点击编辑保存即可登记。没有保存凭据的条目在系统重启后若未恢复，需要重新输入账号。已有挂载不代表平台知道它的密码。

宿主机其他目录不是自动可见的，可显式导入一个已有 CIFS 挂载：

```bash
sudo bash scripts/import-network-mount.sh /原有挂载点 nas-shared
```

这只增加管理目录下的 bind 映射，不移动原挂载、不复制文件。删除该映射不卸载原始宿主机路径。

## 本机保存与迁移

配置、AES-GCM 加密凭据及本机密钥保存在 `/var/lib/crawlablite-host/mount-state`；管理根目录是 `/var/lib/crawlablite-host/mounts`；不含凭据的任务锁和就绪记录位于 `/var/lib/crawlablite-host/mount-runtime`。它们均在项目目录外，不进入 Mongo、项目导出或 `pack-portable.sh` 的迁移包。生成的 `docker-compose.mounts.generated.yml` 也明确排除迁移和构建。新服务器需重新启用并配置，列表不会沿用旧主机记录。不要手动把整个 `/var/lib/crawlablite-host` 迁过去。

临时明文认证文件只在 Master 的私有 `/run/crawlablite-mounts` 中使用，权限0600，正常操作结束删除。密码不出现在命令参数、API 返回或操作日志中。生产环境请通过 HTTPS 提交凭据，不要经公开明文 HTTP 使用账号密码。

统一根目录在容器内保持只读，NAS 子挂载按需读写。目录创建通过私有、本地、非递归 bind 视图完成。因此启动恢复失败、挂载被删除或目录缺失时，旧保存路径不能静默回落为本地输出；NAS 断线不主动卸载，正常由 CIFS 返回 I/O 错误。需先在目标内核验证传播、只读根、可写子挂载和容器重建行为，再正式上线。
