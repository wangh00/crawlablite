> 当前决策（2026-10-09）：执行中心、入口/参数解析、进度/ETA 已移除；以下早期相关测试是历史记录，不代表当前功能。当前使用原运行按钮和任务状态/日志页面，预估进度列留空。

# 验证记录（2026-10-08）

## 已通过

- 从 npm 官方 registry 下载 `crawlab-ui@0.6.3`，SHA1 与发布 metadata 一致；包包含真实 Vue/TypeScript 源码。
- 本地源码 Vite production build 成功；开发服务器运行并完成执行中心 UI smoke。
- Windows Go 后端编译成功。
- Linux Go 后端 `CGO_ENABLED=0` 交叉编译成功，仅用于检查 Linux 代码分支；不代表生产 Docker 内的 cgo 构建已验证。
- `core/sys_exec`：引号、Unicode、空参数、无隐式 Shell、参数边界校验、实际子进程 argv 回传测试通过。
- `core/task/progress`：结构化事件校验、真实百分比、上报 ETA、历史中位数 ETA、未知进度、超时预估、完成/取消状态测试通过。
- `core/entry`：工作目录路径及符号链接边界校验测试通过。
- `core/spider/admin`：多个节点产生不同任务 ID、正确节点分配、保留 argv、模板不被修改的回归测试通过。
- Python AST 静态识别 11 项测试通过（包括不执行目标代码、动态参数/子命令/条件/多个 parser 的降级处理）。
- AI API 客户端 5 项测试通过；skill frontmatter 校验通过，尚未全局安装。
- 前端参数序列化 7 项断言通过。
- Compose YAML 解析与 PowerShell 启动脚本语法检查通过；这不是 Docker Compose 运行验证。
- Docker registry 元数据确认 runtime 为 Linux amd64 / Ubuntu 22.04，并固定 digest。

## UI smoke 的范围

本地 UI 使用 `artifacts/mock_api.py` 作为明确标注的模拟 API：登录、选择示例、静态解析、生成参数表单、一键启动请求、任务状态/日志/进度显示。

启动 payload 已确认将 `中文 空格` 保留为一个 argv 元素，未按空格拆分。记录见 `artifacts/mock-ui-requests.jsonl`，截图见 `artifacts/run-center-ui-mock.jpg`。

此测试没有启动真实爬虫，没有连接 MongoDB，没有验证实际 Worker/gRPC 调度。主页模拟响应曾错误地返回对象而非每日统计数组；问题属于测试夹具，已修正，未因此修改业务统计代码。临时浏览器页和测试服务均已关闭。

## 未执行 / 待验收

- 本机没有 Docker CLI，因此尚未执行镜像构建、容器启动和 MongoDB + Master + 多 Worker 的完整链路验收。
- 原业务功能、第三方数据源、文件同步、任务取消、日志读取均需真实运行回归。
- 新的原子队列领取已编译，但并发领取和失败重入仍需真实 MongoDB 压力验证；幂等任务创建、租约/崩溃恢复不在本轮实现范围。
- 上游认证采用 MD5 密码存储、固定 JWT secret 等旧机制，尚未完整加固；只适合受控网络中的开发测试，不应直接公网部署。

下一步：安装/启动 Docker，执行 `start.ps1 -Workers 2`，使用 `examples/parameterized/main.py` 分别验收随机、指定多个节点及全部节点模式，确认日志、进度、取消和重启行为。

## 自主入库扫描增量验证（2026-10-08）

- Python 扫描测试 20 项：19 通过，1 项符号链接测试因当前 Windows 权限未执行。覆盖 MySQL 别名、MongoDB/ORM、只读 SQL 不标写入、动态 SQL 降级、依赖清单、JS require/ESM/template SQL、注释/普通字符串/常见正则字面量、无目标执行、输出无凭据及大小边界。
- `core/storagecheck` 6 项测试：5 通过，1 项符号链接测试跳过。真实启动隔离 Python 检查器检查临时源码，确认不执行目标且不被项目内 `json.py` 劫持；工作目录边界、输出上限、取消及注释枚举通过。
- 前端标记工具 12 项断言通过；既有 Go 参数/进度/路径/多节点任务构造测试通过。
- 本次 Windows 后端重新编译与 Vite production build 成功；没有据此确认 Docker 或 MongoDB 持久化成功。
- UI smoke 使用 `artifacts/storage_scan_mock_api.py`（明确模拟 API，人工注释仅保存在该进程内存）：确认列表标记、详情证据表、重新扫描、人工确认、上传一个不含凭据的测试文件后自动扫描。上传/扫描/确认请求见 `artifacts/storage-scan-ui-requests.jsonl`；截图 `artifacts/storage-scan-ui-mock.jpg`。
- 没有连接真实 MySQL/MongoDB，没有执行测试爬虫，也没有验收 scan revision 的真实数据库并发条件。应在 Docker 环境验证文件修改后 stale、表单保存保留标记、扫描期间上传及服务重启后的持久化。

### 既有待修问题（本轮扫描功能没有修复）

- `TaskV2` collection 标签顺序问题：已在本次部署准备中修复，并新增集合名回归测试。
- 上游结果缓存首次返回 nil 的问题：已在本次部署准备中修复，并新增首次缓存/命中测试（不连接数据库）。
- 时间戳索引/清理的 `create_ts` / `update_ts` 与模型 `created_ts` / `updated_ts` 不一致，新旧结果读写混用仍需处理。
- 本轮仅扫描/人工提示；Master 统一写局域网 MySQL 尚未实现。


## 识别入口精简（2026-10-08）

- 删除独立的“自主入库识别”列表列、概览常驻面板、执行中心独立识别行。只保留爬虫名称旁、详情工具栏、执行中心选择框旁的 28px 数据库图标按钮和状态圆点；点击打开弹窗，悬停显示标记。
- 打开弹窗只读取当前爬虫元数据，不自动执行重新扫描；原网页上传后的自动扫描、人工确认和后端存储逻辑未改。
- 前端标记 12 项、参数 7 项、按钮组件 setup 20 项断言通过。按钮测试的 HTTP 为 mock，覆盖初始不请求、无效 ID、点击读取、弹窗关闭/爬虫切换后的旧响应丢弃、旧爬虫事件隔离、父组件刷新和读取失败。
- 模拟 UI 验证列表无独立列、详情无常驻扫描面板、执行中心无独立识别行、按钮打开/关闭弹窗、扫描证据及人工确认；无控制台 error。截图 `artifacts/storage-button-ui-mock.jpg`。没有执行爬虫或连接任何真实数据库。
- 变更前源码备份：`artifacts/storage-button-backup`。原 `crawlab-main` 未修改。


## Debian 13 实机启动验收（2026-10-08）

- 项目按用户要求移动到 `原 Master 测试主机:/root/crawltabV2`，原 `/opt/crawltabV2` 已不存在；源码归档也移到 `/root`。
- 主机 4 核、约 2GB RAM。内存排查只读，启动前 RSS 前五为 mihomo 173.5MiB、dockerd 94.4MiB、cli-proxy-api 60.4MiB、containerd 50.4MiB、systemd-journal 16.8MiB。未修改交换区、Docker 守护进程或其他既有服务配置，原进程均仍存在。
- 2GB 主机的前端源码构建触发 Node 默认堆上限；改用开发机本项目源码构建 UI、上传 `deployment/frontend`，使用可选 `runtime-prebuilt` 镜像目标。正常默认镜像目标仍保留全源码构建。
- 官方镜像在开发机下载、逐层校验 SHA256，生成 OCI archive 传入后 `docker image load`。固定 runtime digest 与原配置一致，Go toolchain 为 Linux amd64 / Go 1.25.14；MongoDB 4.2。没有修改服务器镜像加速器或现有代理服务。
- 修复构建镜像中旧 Go 源码目录叠加问题：新工具链使用隔离 GOROOT；使用项目专用 Go module/build cache。后端在 Ubuntu runtime 基础上完成真实 cgo 编译并打包。
- 修复静态资源 403（目录 755、文件 644），前端默认 API `/api`；执行中心使用实际在线状态常量 `on`，不是模拟夹具的 `online`；补齐旧版 Element Plus 实心按钮主题变量，避免白字白底。
- Master + MongoDB 已实际启动，MongoDB healthy，额外 Worker 为 0，Master 初始任务并发 1。网页、启动 JS/CSS 资源、system-info 返回 HTTP 200；默认 admin 登录及 nodes/spiders/tasks API 校验通过，token 未保存或输出。
- 实际浏览器登录页已渲染，控制台无 error；截图 `artifacts/debian-live-login.jpg`。不是模拟 API。没有创建、上传或执行任何爬虫，任务和爬虫记录均为 0。
- 本次确认的是实机启动、认证与读取接口；多 Worker、真实采集、参数执行、进度落库、上传扫描及 MySQL 入库仍需单独验收。


## 顶部外链精简（2026-10-08）

- 按“只保留项目功能”移除顶部 GitHub Star iframe、专业版升级推广和外部文档链接；保留语言切换、账号菜单、我的设置及注销。没有删除爬虫 Git 集成、依赖源等业务功能，也没有修改原 `crawlab-main`。
- `tools/test_header.cjs`：模板编译和 mock store/router 的组件 setup 15 项断言通过；现有参数 7 项、入库标记 12 项、图标按钮 20 项断言仍通过。前端源码 production build 成功（关闭生成 sourcemap）。
- Debian `/root/crawltabV2` 已同步源码及本地源码生成的 UI，使用原有 lite 配置重新构建镜像并只重建 Master。重建前确认 pending/running 任务为 0；Mongo 容器未重建，项目/爬虫/任务记录未新增或删除。
- 实际 served index SHA256 `d4e8c42931d321eb06a2c5537523692f6030e01d6930c61e872c6a1e1b0a4c82` 与本地构建一致；system-info 成功，Mongo healthy。真实浏览器登录后顶部仅为“中文 / admin”，无 header iframe 或链接、无控制台 error；账号菜单展开和注销回登录页验证通过。
- 截图 `artifacts/debian-header-cleaned.jpg`；本地原 Header 备份 `artifacts/header-cleanup-backup/Header.vue`，服务器原源码/UI 备份 `artifacts/header-cleanup-backup`，旧镜像保留为 `crawltabv2:before-header-cleanup-20261008`。没有执行爬虫，不将本轮 UI 验证当作采集功能验收。


## MongoDB 局域网直连（2026-10-08）

- 按用户明确要求同步修改本地及 Debian `/root/crawltabV2/docker-compose.yml`，仅为 `mongo` 增加 `0.0.0.0:27017:27017` 发布端口；其余服务、镜像、环境和数据卷未改。没有修改防火墙、Docker daemon 或数据库认证。
- 修改前确认 pending/running 任务为 0；配置备份与 `crawltab` 数据库 mongodump archive 保存于服务器 `artifacts/mongo-port-backup-20261008`（目录 0700、数据库归档 0600），没有下载或展示数据库内容。
- Compose 校验通过，只重建 Mongo 服务，Master 容器 ID 未变；Mongo healthy，原 `crawltabv2_mongo_data` 卷未变。重建前后任务 0、爬虫 0、项目 1、用户 1；用户已有项目保留，没有由测试创建或删除记录。
- 从 Windows 经 LAN 直接连接 `原 Master 测试主机:27017`，真实 MongoDB ismaster、ping 及只读项目计数均成功；确认 standalone / maxWireVersion 8。原 Master 认证后的项目读取接口仍成功。没有操作 Navicat UI，不将网络/协议验证描述为 Navicat 界面已完成测试。
- 配置 SHA256 `d72d80f0edcd74cc2a412b153a9e96b8b7e486c604d7c32d5f96c191b8ff08d9`；只读探针 `artifacts/probe_mongo_direct.py`，结果 `artifacts/mongo-port-result-20261008.json`。所有测试只读，不保存或输出平台 token。
- `0.0.0.0` 监听所有 IPv4 接口，而不是只限制局域网或特定来源；当前仍无数据库认证，已告知用户可信网络使用及不做公网转发。未来正式使用需单独增加认证和来源限制。


## Crawlablite 独立命名与轻量运行时（2026-10-08）

- 产品 crawlablite / v0.1.0；源码目录 crawltablite，Debian /root/crawltablite。Windows 原目录直接改名被拒绝，采用完整复制建立新工作目录，最后将旧目录移入 artifacts/legacy-local-source；工作区根目录已无 crawltabV2。原 crawlab-main 未改动。
- 内部八个 Go 模块统一为 crawlablite.local/*，全部使用本地 workspace/replace；前端包 @crawlablite/app、标题/Logo/版本与服务器 CLI 均独立命名。第三方库和许可证保持原名，历史来源说明保留。
- 服务配置前缀 CRAWLABLITE_，metadata /root/.crawlablite、日志 /var/log/crawlablite；迁移保留原节点密钥/身份，不展示密钥。子进程仅为旧爬虫 SDK 保留 CRAWLAB_TASK_ID/GRPC_ADDRESS/GRPC_AUTH_KEY 别名，进度接受新旧标记，gRPC wire protocol 不变。
- Docker runtime 改用官方 Node/Debian，固定 amd64 digest efd0ab5780c2d9ab1f0f869571a00d5edb17793bff4cce4a2792e3eb0ffc7562；后端在官方 Go 1.25/Debian 上以 CGO_ENABLED=1 重新编译。不再使用 crawlab-base，也不启动 SeaweedFS；Python 3.11.2 / Node v22.23.3，Python venv /opt/crawlablite/venv。镜像 crawlablite:local 约 578MB，对比旧镜像约 4.91GB；镜像大小不等同于独占磁盘使用。
- Windows 后端编译、前端 production build、五个 Go 包的参数/进度/路径/多节点构造/扫描测试通过；进度前缀兼容测试通过；环境变量 helper 用 Go 文件模式测试通过；前端 15/7/12/20 项断言、skill 客户端 5 项及 frontmatter 校验通过。
- 限制：上游 core/task/handler/runner_test.go 仍引用已不存在的旧 Runner，整包测试编译失败；本次没有修改旧测试或据此宣称全量 Go 测试通过。没有执行用户爬虫或验收多 Worker 实采。
- 停机前确认活动任务为 0，备份数据库及四个 Master 卷。通过 mongorestore nsFrom=crawltab.* / nsTo=crawlablite.* 恢复到全新 crawlablite_mongo_data 卷；恢复后逐集合 count/记录 ID 与停机前快照完全一致。迁移保留 1 项目、1 爬虫、1 用户、1 节点，任务 0。
- 新容器 crawlablite-master-1 / crawlablite-mongo-1，Mongo healthy、节点在线；原账号登录及项目 API读取成功，真实浏览器显示 Crawlablite / Lite v0.1.0，截图 artifacts/crawlablite-live-page.jpg。Windows 经 LAN 对 原 Master 测试主机:27017 的 ismaster/ping/项目计数成功；仅有新 crawlablite 业务库，无旧 crawltab 库。
- 移除旧 crawltabv2 容器/网络及 crawltabv2:local、before-header-cleanup、crawlabteam/crawlab-base:debian-pinned、mongo:4.2 标签和临时 cache-seed 镜像；未全局 prune 或修改其他既有服务。旧命名数据卷仅离线保留用于回滚，不是新部署依赖。
- 私有回滚归档 /root/crawltablite/artifacts/migration-20261008，目录 0700；原服务器源码移入其中的 legacy-source；旧环境及数据库归档 0600。源码 provenance/archive 不当作当前执行配置。
- 当前仍沿用旧平台认证机制；MongoDB LAN端口仍无数据库认证，未进行公网转发或添加来源限制。爬虫特定 Python/Node 依赖不会从旧容器安装目录自动复制，应通过 requirements.txt/package.json 在新镜像安装。

## 2026-10-09：统一任务工作流（当前）

- 按用户要求移除执行中心路由、侧栏菜单和页面；删除入口候选扫描、静态 argparse 解析、结构化进度处理/持久化、通用 ETA 及三个专用 API，保留原运行/取消/重启/日志链路。
- 任务表增加默认显示的“预估进度”列，所有状态均返回空字符串。没有百分比、ETA、轮询或新增任务字段。自主入库提示保持原样；共享工作目录 helper 移至 workspace_v2.go，扫描解释器配置改为 storage.python。
- 历史任务的 args/use_args 保持兼容，避免重启旧任务时丢失参数；AI 客户端去掉 entries/inspect/progress，只使用现有任务状态和日志 API。
- 本地 Vue 回归：不同任务状态甚至带旧估计值时单元格仍为空；原详情/日志按钮导航、侧栏删除、日志模板编译通过；Header 15、数据库标记 12、扫描按钮 20 断言通过。
- Python 扫描 20 测试（19 通过、1 跳过），AI 客户端 7 测试通过，skill frontmatter 校验通过。
- Go sys_exec、spider/admin、storagecheck、task/stats 包通过；controllers 包编译检查通过（-run '^$'）。直接运行 controllers 的数据库集成测试因为本机没有 localhost:27017 MongoDB 而失败；未改指向真实用户数据库运行其建库/清理测试，不声称完整测试套件通过。
- 本地 Windows 后端编译、Vite 生产构建通过；生产构建未包含执行中心 bundle 或专用解析调用。没有启动爬虫。

### Debian 实际部署验收

- 同步到 /root/crawltablite 后使用 lite 配置构建新镜像并仅重建 Master，MongoDB 容器及数据卷未重建。新镜像 ID：sha256:d3c143fe9976ac0c12566212aee426dd2a5f9006dc4fb9cd1d6ce2850c999fcf。
- 切换前后 projects=1、spiders=1、tasks=2，两个任务的 ID、状态和命令完全一致；task_progress 记录为 0。两条任务的状态均为 finished，原日志接口各读取到 1 条日志。
- 实际 API 验证：任务列表、任务详情、日志和入库扫描读取可用；已删除的 entrypoints、parameters/inspect、tasks/:id/progress 返回 404。没有创建、重启或取消任务，没有运行爬虫。
- 真正浏览器登录后，左栏无执行中心，任务表“预估进度”两行 DOM 文本均为空；原查看日志按钮打开日志详情并显示原输出，爬虫列表运行按钮及入库标记按钮仍在。浏览器 console error 列表为空。已注销并关闭临时验证标签页。
- 真实截图：artifacts/task-workflow-20261009/tasks-live.jpg。源码/UI 备份和回滚镜像标签：artifacts/task-workflow-20261009、crawlablite:before-task-workflow-20261009；备份不参与运行或构建。

## 2026-10-09：UI 动效与圆角

- 正常布局和详情布局使用共享 RouteMotion；真实元素 wrapper 兼容历史 fragment-root 组件，静态不设置 transform/will-change，以免改变固定定位弹窗及编辑器。
- 本地测试通过：路由 key 保持父组件、实体 ID 和 query 复用；子页切换可区分；6 个 Vue 模板编译；Dialog 确认/取消事件不变；黑白菜单、按钮圆角、遮罩/面板动画及 reduced-motion 的编译 CSS 规则。
- 任务工作流回归、Header 15、入库标记 12、扫描按钮 20 断言通过。Vite 生产构建（关闭 sourcemap）通过，未新增依赖或恢复已移除的执行中心。

- 实际首次加载曾发现工具栏缓存未加载样式时的高度；修正启动顺序，等待基础 CSS，再加载主题覆盖，最后挂载应用。延迟导入单元测试覆盖此顺序。
- 详情运行弹窗保持挂载，让关闭动画完整执行；结果集 watcher 跳过未配置/全零 MongoDB ID，避免运行弹窗触发无效集合请求。真实 ID 沿用原读取逻辑，测试覆盖，未改入库协议、数据库及爬虫配置。

### Debian UI 实机验收

- 本地前端源码最终生产构建 13.93 秒通过（不生成应用 sourcemap；已有第三方静态文件保留）。存在上游 deprecated deep selector 和大 chunk 警告，不将其当作构建失败或完整性能基准。
- Debian `/root/crawltablite` 同步源码及预构建 UI，重新构建 `crawlablite:local` 后只重建 Master；当前镜像 `sha256:846fd4eccaf1863dabee2f2e28e2156a46b0aa15761ab4017455fc5426266d5d`。MongoDB 容器未重建，原记录、文件及卷保留。
- 重启前活动任务 0，项目 1、爬虫 1、任务 2；重启后 ID、状态和命令与备份快照相同。两条任务仍 finished，日志接口各读取到 1 条记录；删除的执行中心接口仍 404。未创建、执行、重启、取消爬虫任务。
- 真正浏览器重新打开页面：侧栏 `rgb(0,0,0)` / 菜单文字 `rgb(255,255,255)`，小按钮圆角 9px，弹窗圆角 16px。首次加载工具栏实测高度 52px，消除了曾出现的 270px 留白；主侧栏 clientHeight/scrollHeight 均 720px。
- 实测栏目和详情页 opacity/transform 离开过渡 140ms，详情切换不会触发父页面动画；列表及详情“运行”弹窗进入 240ms、退出 140ms，退出期间面板没有 hidden 类且仍 display:block。只打开并取消，未按确认。
- 原任务页“预估进度”两行 DOM 文本仍为空，原查看日志按钮正常展示 `66666`。最终新标签页所验证流程控制台 error/warn 列表为空；中间版本的空集合请求错误已通过跳过全零 ID 修正，不声称全站所有接口已验收。
- reduced-motion 是编译 CSS 规则及单测验收；没有更改用户 OS 偏好或声称在系统减弱动画模式中实测。没有 FPS、长时间低端机性能基准或完整 Go 测试套件验收。
- 真实截图 `artifacts/ui-experience-20261009/spiders-live.jpg`、`run-dialog-live.jpg`；浏览器验证结果 `live-ui-result.json`。已注销测试会话并关闭临时标签页。
- 原源码/UI 备份 `artifacts/ui-experience-20261009/source-before.zip` / `frontend-before`，回滚镜像 `crawlablite:before-ui-experience-20261009`；旧备份不参与运行或构建，原 `crawlab-main` 未修改。


## 2026-10-09：独立 Python SDK 与统一结果链路

- 按用户决定不兼容旧爬虫：新增 `sdk/python`，发行包 `crawlablite-sdk` 0.1.0，仅提供 `crawlablite` 模块。生产镜像安装本地源码及 grpcio/protobuf，不安装原 SDK 或 grpcio-tools。只注入 CRAWLABLITE_* 任务变量，不再注入 CRAWLAB_* 别名。Master/Worker 共用相同镜像，不增加服务或 SDK 专用镜像。
- 提供同步 `save_item`、分批 `save_items` 和可选 Scrapy Pipeline。每批提交后等待 Master 的实际写入确认；配置、校验、鉴权、数据库和超时错误不静默成功。保留原 gRPC wire 定义，不增加 stdout JSON/进度协议。无自动重试、去重或跨批事务；发生超时的当前批次可能已入库。
- Master 强制将 `_tid` 绑定到任务 ObjectID，拒绝用户 `_id`。默认结果集按爬虫 `col_name` 定位，保护平台控制集合，外部数据源返回明确错误。SDK 接受 JSON 类型，拒绝不安全字段名、非有限数字、过大批次，以及会被当前 JSON/浏览器双精度链路损坏的大整数；长 ID 需转字符串。
- 打通 `GET /spiders/:id/data` 和原 `GET /tasks/:id/data`；读写共用结果集名称解析，不要求旧 col_id 或 data_collections 元数据。任务查询强制隔离 `_tid`，用户过滤不能覆盖它；前端使用对应实体作用域，忽略过期请求响应。
- 实机初测发现旧字段推断组件在普通名称型结果集上自动 PUT /data/collections/undefined。增加已绑定元数据守卫，没有元数据时隐藏字段推断/去重按钮，避免只读浏览触发无效写入。旧数据源选择器请求不存在的 /data-sources，改成诚实的只读“默认 MongoDB”标签；此 SDK 版本没有宣称支持外部统一入库。

### 本地验证

- Python SDK 14 项测试通过，使用真实 loopback gRPC fixture 覆盖中文、批次/生成器、ACK 数量、旧 ACK 拒绝、错误/超时、不自动重试、已确认条数、字段约束和大整数、Scrapy 适配器、配置及协议哈希。根据本仓库六个 proto 生成绑定，生产运行不需要生成器。
- Go 重点包 core/grpc/server、core/result、core/task/stats、core/controllers 的流确认/错误传播、任务绑定、结果集解析、首次缓存及查询隔离测试通过；环境 helper 以 Go 文件模式测试通过。Windows 后端编译成功。
- 限制：上游 core/task/handler/runner_test.go 仍引用已不存在的 Runner 等字段，整包测试编译失败；没有为本次 SDK 重写旧 Runner 测试，不声称全量 Go 测试通过。本机无独立 Mongo 集成实例，未将通用集成测试的建库/清理操作指向用户数据库。
- SDK 结果 UI 测试覆盖 6 个模板、作用域请求、分页、过期响应和元数据守卫。Header 15、入库标记 12、扫描按钮 20 断言及任务工作流/UI 动效回归通过。最后 production build 13.31 秒成功，不生成应用 sourcemap；上游 deep selector、静态动态混用和大 chunk 警告仍存在。

### Debian 窄链路实测

- 源码同步到 /root/crawltablite，以 runtime-prebuilt / lite 配置重新编译后端及镜像；仅重建 Master，每次切换前活动任务均为 0。MongoDB 容器和数据卷未重建，原项目、爬虫、两条任务及日志没有改动。SDK 原版源码和派生构建分别保存，没有修改 crawlab-main。
- 创建独立“SDK 验证示例 20261009”（不访问外部站点），上传 examples/sdk-demo/main.py，经原运行 API 连续执行两次。每次先单条保存 1 条，再批量保存 3 条；均 finished，任务结果数 4、数据接口 4、两条日志含 Master acknowledged 4 results。第二次运行采用新的任务上下文，再次独立保存和确认；没有改现有 spider1。
- MongoDB crawlablite.results_sdk_demo_20261009 实际有 8 条，task_stats 合计 8；每个任务只读到自己的 4 条。size=2 的第 2 页返回 2 条；传另一任务的 _tid 过滤得到 0，而不是越过强制任务条件。data_collections 仍为 0，证明没有依赖旧集合元数据。
- 容器 Python 3.11 中 crawlablite 0.1.0 实际可导入，crawlab 和 grpc_tools 不存在。平台任务外缺配置显式报错；错误节点密钥提交被拒绝，confirmed_count=0，集合仍 8 条；超大整数在发送前拒绝。验证脚本未向输出或产物保存平台 token / 节点密钥。
- 最终真实浏览器：示例爬虫数据页显示默认 MongoDB / 共 8 条；任务页显示已完成 / 4 条；日志显示写入确认。最终验收会话 console error/warn 均为空，已注销并关闭临时标签页。未重新运行任何现有任务，也没有扩展 Worker 实采验收。
- 新增的示例爬虫和两条任务保留供用户查看：projects=1、spiders=2、tasks=4、SDK 结果 8 条。这是本次验证新增的记录，不是原记录被迁移或重复执行。
- 发现独立的既有首页统计问题：stats_v2 过滤 create_ts，但 V2 模型保存 created_ts，所以 /stats/overview 的 results 仍为 0；任务结果统计和实际集合正确。本次不扩展重构首页统计，后续单独修复。Node SDK、MySQL 统一入库、外部结果源、ETA 仍未实现。

证据：
- 运行镜像 sha256:a13111552b834c0f72284557fcaf03935b79a9e4fb29594437d9dd8c6e12f95b；served UI assets/index-e78cc790.js。
- 示例爬虫 6ac86c418baf0e137dd50cd6；任务 6ac86c418baf0e137dd50cd8 / 6ac86c428baf0e137dd50cde。
- artifacts/sdk-python-20261009：api-live-result.json、final-readonly-result.json、live-ui-result.json、spider-data-release.png、task-data-release.png、最终源码哈希清单和构建日志。
- 服务器 artifacts/sdk-python-20261009/mongo-before.archive / source-before.tar.gz / ui-followup-before.tar.gz / sink-selector-before.tar.gz；本地 source-before.zip / ui-followup-before.zip；回滚镜像 crawlablite:before-sdk-python-20261009 指向原 sha256:846fd4eccaf1863dabee2f2e28e2156a46b0aa15761ab4017455fc5426266d5d。没有删除这些备份、数据卷或其他应用镜像。


## 2026-10-09：首页统计时间字段修复（当前）

- 修复上节记录的首页结果数 0 问题：查询统一使用 V2 持久化的 created_ts，不再过滤不存在的 create_ts。原进程启动时计算的固定时间下限改成每次请求重新计算最近 30 天窗口；保留原统计范围，不迁移或改写数据库记录。
- 每日统计按同一 created_ts 字段分组，替代从 ObjectID 推导日期；保留 Asia/Shanghai、日格式和任务/结果求和逻辑。未改前端、任务调度、SDK、进度或数据存储。
- 新增 3 个统计单元测试，覆盖字段与 V2 BSON schema 一致、滚动窗口与独立 query、日分组时间/时区/计数/排序；连同既有任务查询隔离测试通过。Windows 后端编译成功；SDK 结果 UI 和任务工作流回归通过。没有宣称全量 Go/数据库集成测试通过。
- Debian 修复前真实接口 overview.results=0、daily=null、三类任务分布为空，但 SDK 集合有 8 条。修复后 overview.results=8，daily=[{date:2026-10-09,tasks:4,results:8}]，按节点/爬虫/状态分布各自合计 4 个任务，与真实任务及 task_stats 一致。
- 修改前保存 scoped Mongo archive、两个原源码文件和回滚镜像；源码哈希校验后重新构建 crawlablite:local，仅重建 Master。切换前活动任务 0，MongoDB 容器和卷未重建。部署前后 4 个任务的状态、命令、创建时间和完整 stat 快照，以及 8 条 SDK 结果完全一致，没有创建/执行/取消/删除任务，没有迁移或增删结果数据。
- 真实浏览器首页显示任务总数 4 / 结果总数 8，日趋势绘制恢复；验收会话 console error/warn 为空。已注销并关闭临时标签页。浏览器截图 home-live.png 与接口对比 before.json / after.json 保存于 artifacts/stats-fix-20261009。
- 当前结果总数/日趋势/任务分布继续沿用最近 30 天口径，其余总览计数维持原全量逻辑；没有新增日期选择或改变产品统计口径。

证据：core/controllers/stats_v2.go、core/stats/service.go 及相应 test；运行镜像 sha256:26b830762b73f7f490140d42ec2c34881a1ac145e9c169254bc11c9607d44b6b；UI 沿用 assets/index-e78cc790.js。回滚镜像 crawlablite:before-stats-fix-20261009 指向原 sha256:a13111552b834c0f72284557fcaf03935b79a9e4fb29594437d9dd8c6e12f95b。服务器备份 artifacts/stats-fix-20261009/source-before.tar.gz / mongo-before.archive；本地 source-before.zip，均保留。


## 自定义结果数据源（2026-10-09）
- 新增独立 result sink 路由、data_sources API、MySQL/PostgreSQL 驱动适配；平台管理库仍是 MongoDB，未新增数据库容器/镜像或改端口。
- SQL 表为四列 JSON envelope，不迁移已有业务表、不自动建库。实际验证中的 crawlablite 库是用户明确授权后单独创建的。
- 单元覆盖配置验证、SQL 标识符/DSN 输入限制、密码 AES-GCM/隐藏字段、任务目标快照、参数化过滤、事务整批成功/行失败回滚/提交失败不确认；前端构建与原页头/动画/自主入库标记/任务流程回归通过。未宣称完整上游 Go 测试全部通过。
- 旧 MySQL 测试主机:3306 可达但认证 1045；用户改为 MySQL 测试主机:3306 后，Master 容器实际登录 MySQL 8.0.42 成功。
- 新库 crawlablite 初始不存在，创建时确认 0 表；只建立 results_mysql_demo_20261009。示例两次运行各 4 条，SQL 实查 8 条，按两个 task_id 各 4 条；爬虫页共 8、任务页各 4、日志确认各 4、分页与过滤通过。保留数据源/示例/两个任务供查看。
- 只切换新建示例爬虫到默认 Mongo 再切回：当前默认目标为空，但首个任务仍显示其 MySQL 4 条，证明任务快照有效。被引用的数据源改地址/删除都被拒绝。
- SQL 记录未落入 Mongo（同名 Mongo 集合 0）；原 SDK Mongo 集合 8 条及 4 个任务/统计指纹不变。首页现在是 3 爬虫、6 任务、16 结果（含 Mongo 8 + MySQL 8）。
- 数据源 API 响应无明文密码/密文；持久化配置只有 AES-GCM 密文。Master 持久化密钥 0600/root/32 字节，服务器备份亦 0600，无明文数据库凭据写入仓库。
- PostgreSQL 真库、多节点外部入库和 TLS 暂未实测；SQL CSV 导出、业务字段映射、去重/upsert 非第一版范围。SDK 和单批 SQL 均不保证跨库统计事务或 exactly-once。
- 本地证据在 artifacts/sql-sinks-20261009；服务器回退镜像 crawlablite:before-sql-sinks-20261009，source-before.tar.gz 与变更前 Mongo archive 保留。还原版本不会删除外部 MySQL 库和结果表。


## 2026-10-09 MySQL 专用 SDK 0.2.0

- 原 Client 所有既有方法 AST 比较不变；旧 InsertData/InsertSQL/insertBatch/ensureTable 代码比较不变；单独新增 MySQL 保存路径。
- Python SDK 24 项测试通过（原14项+新10项）。Go resultsink/grpc/server/task/stats/result/scheduler 测试通过，控制器数据源绑定针对性测试通过；Windows 后端完整编译及 Debian Docker 构建成功。
- 整个 controllers 测试包含原上游 localhost:27017 集成测试，当前电脑没有该 MongoDB，整包执行超时失败；未针对测试改平台数据库或强行连线上运行该上游测试。
- 对 MySQL 测试主机:3306/crawlablite 实例执行两次独立真实 MySQL 集成测试，生成列/任务唯一/重复跳过/全批回滚/NULL/字段筛选/任务隔离均通过；仅创建测试自有新表，并在每次完成后删除该精确测试表。
- 已部署镜像 `crawlablite:local` 的 ID：`sha256:e0e0c3f823a465be5d53d3f46623e5738bba034907d3273ea59fc433d6ea10b0`。Master 内 SDK=0.2.0；Mongo 容器未重建，前端资源未改。
- 平台独立示例 MySQL 优化 SDK 连续运行两次，各提交5条、新增3条、跳过2条；重复报错测试批次完整回滚，旧商品A不覆盖，各任务结果页/统计均3，全爬虫6。
- 原 save_items 在独立 MySQL / MongoDB 回归示例各保存3条（重复业务值保留）；MySQL专用接口拒绝 MongoDB，没有回退入库。原6个任务/统计、原Mongo8条、原MySQL8条逐项保持不变。
- API 页码分页、数值/字符串/包含筛选、任务隔离及完整嵌套JSON通过。全部10任务完成、平台总结果28；测试没有改其他库、旧表结构、全局MySQL配置或账号权限。
- 没有大数据/多节点吞吐压测，不声明百万级性能或跨库 exactly-once；本次数据库实际为MySQL8.0.42。
- 证据：`artifacts/mysql-sdk-20261009/` 中 before-api.json、api-live-result.json、SDK/Go/真实MySQL日志及页面截图。服务器目录中保留源代码和Mongo备份（0600）及旧镜像回退标签 `crawlablite:before-mysql-sdk-20261009`。


## 2026-10-09 运维优化 0.2.1

- 范围：Mongo开启认证；平台登录/JWT/TLS/角色、Mongo大版本与完整备份不动。保留 save_items 和任务原页面、分布式 Worker，不恢复执行中心或填充 ETA。
- Debian 已有 Mongo卷先创建独立管理/应用账号，再配置 .env 和 --auth；原 crawlablite_mongo_data 与4个Master卷保留。LAN真实读取成功，匿名13/错误密码18拒绝，服务配置authorization=enabled；空卷初始化另用隔离容器验证含特殊字符密码成功，测试容器已清理、不碰生产卷。
- 默认资源上限/日志轮转/健康检查、普通启动不再每次强制编译、私有随机凭据和缺.env保护落地。Python/Node运行环境及SDK保留。修复 Mongo客户端map并发读取；SQL查询与写入共享有上限连接池，探测连接仍用独立新连接。
- Mongo结果按任务复合非唯一索引；SQL/Mongo新增_id游标、显式文本preview和结果规则接口。原页码API仍精确COUNT、完整字段；总数缓存、页面游标UI、对象按需加载、自动入口参数解析仍待下一轮。
- MySQL提交/新增/跳过统计、局部时间戳更新、结束任务定时/手动实际行数校准通过。SQL与Mongo不承诺跨库原子事务或exactly-once，不盲目重放失败批次。
- 原运行弹窗手动argv、提交防重、超时；任务数据页显示表/unique/index/类型/批次计数。文件日志50MiB截断、30天TTL；长行分段、关闭日志流、修复计数文件泄漏。
- 修复增量字段破坏collection标签反射（不依赖Field(0)），所有V2表名回归通过。多优化表首次实际建表触发MySQL schema级CHECK名冲突，现按表SHA派生；既有表不ALTER。
- 精简镜像没有pgrep，旧子进程枚举可能只杀父进程；现任务拥有独立进程组、安全校验组归属后停止，同时Docker init回收孤儿。Linux真实两项进程组测试通过；最终平台2秒超时任务6ac8b56645a9d90e6e158370的子进程PID121已完全回收。自行setsid逃离组不保证；不是逐任务容器隔离。
- 重点Go包、控制器限定纯测试、collection元数据、Windows后端编译通过。Python SDK24/24；存储识别19通过/1平台条件跳过；Skill验证通过；Vite构建通过。真实MySQL生成列/索引/重复跳过/回滚/筛选/任务隔离重新通过，只创建并删除新fixture表。不宣称全部上游数据库集成测试或性能压测通过。
- 同机独立Worker实际提交5/新增3/跳过2，原save_items Mongo保留重复、2000字符完整存储，preview501；游标2+1无重复、强制task范围、policy及手动校准幂等通过。临时Worker验收后scale=0；跨第二台物理机与PostgreSQL真库尚未测。
- 原10任务状态/命令/创建时间/结果目标、所有旧结果27条逐项无变化。任务6ac884945c9d86a91dd345d2部署前SQL已仅3条、旧stat却4；校准4→3符合真实行数，不是数据删除。原总数28为旧计数，真实27；新增MySQL3+Mongo2后总览32。
- 保留2个测试爬虫、6个任务：1首次建表失败和3次故意超时共4个错误历史，最后修复已验证；没有运行中的遗留采集进程。当前16任务/8爬虫/32结果，原用户/项目/业务结果未动。
- 最终镜像crawlablite:local：sha256:7a09e1e2d29418d29bfe461e0d7ce843651aca802e01ded876a1ceaf1ba7948b；served UI assets/index-e0ec6717.js。Master/Mongo healthy。源码/Compose更新均从本机源文件同步后编译，不在容器里手改业务代码。
- 证据 artifacts/ops-optimization-20261009：baseline.json、api-result.json、mongo-auth-result.json、Go/SDK/MySQL/build日志、界面截图和最终哈希清单。服务器source-before.tar.gz/compose-before.yml/env-before以及回滚镜像crawlablite:before-ops-20261009保留；本轮无完整DB备份。
- 迁移清单见 docs/OPERATIONS.md；必须保留.env、Mongo数据卷、metadata/result-sink.key、上传文件及必要工作目录；外部MySQL按实际迁移范围另行保存，源码不包含这些数据。

- 最终全新浏览器标签验收结果页：3行、提交5/新增3/跳过2及规则可见，console error/warn为空；手动argv弹窗预览通过且取消未提交。验收会话已注销，临时标签页已关闭。


## 2026-10-10 整文件夹迁移 0.2.2

- 未换SQLite、未改平台存储模型/SDK/外部MySQL表。主机持久化由命名卷改为Compose同目录data下的bind：mongo、mongo-config、metadata、files、workspace、logs；所有活动Master/Mongo挂载均为bind，Mongo默认configdb也不再生成匿名卷。
- 同机Worker由启动脚本生成worker-N独立服务、独立metadata/workspace。实测worker-1/worker-2在线、各完成一个仅打印不保存结果的任务，容器重建后ID不变。真实Go进程持有节点目录排他锁，尝试共享目录的重复实例被拒绝。没有删除原节点或结果。
- 启动/停止/打包/离线镜像辅助脚本已落地；已有实例缺.env、Mongo文件、节点身份、所需result-sink.key或CPU架构不同会拒绝启动。Bash与PowerShell都支持多Worker目录生成和旧标签镜像包版本匹配；不再用--scale worker=N。源目录和启动位置无关，容器内路径不变。
- 切换前确认0个pending/running任务。Mongo正常退出后，5个旧卷复制至暂存目录；143/2/64/16/32个路径分别完成内容、symlink、UID/GID、权限逐项比较后才提交到data。原5卷及回退镜像crawlablite:before-portable-20261010仍保留，没有执行down -v或删除其他服务卷。
- 原.env账号密码和原32字节result-sink.key保留，私有配置/标记/密钥均0600。切换后Master/Mongo healthy；原16任务状态/命令/参数/存储目标及结果计数、所有32条结果完全一致，日志接口可读取，SQL结果查询可解密原数据源凭据并访问原MySQL。只新增2个零结果Worker验收任务，平台18任务/32结果，错误任务仍4。
- Linux隔离生命周期测试10/10通过（含旧镜像标签导入及独立随机密码）；Windows纯检查3通过/7Linux条件跳过，另PowerShell模拟新安装/2Worker生成/缺数据与原.env保护通过；后端Docker重新构建成功。不宣称全量Go数据库集成或第二台物理机实测。
- 真正执行停机整目录打包（含原.env、标记、data、源文件与images），在不同绝对路径artifacts/portable-20261010/rehearsal/relocated-folder解压。使用独立Compose项目、18080/37017端口启动克隆；每个挂载都指向新路径、没有Docker数据卷依赖。原16任务/32结果/历史日志逐项复核通过。原项目已恢复运行，临时克隆容器、网络与其解压数据已清理，不让两个实例同时调度（原计划数0）。
- 离线镜像包images/crawlablite-images.tar约321MiB，只含crawlablite:local与crawlablite-mongo:4.2两个运行标签；停机演练压缩包/root/crawlablite-portable-proof-20261010.tar.gz约355MiB，权限0600。包是含凭据/数据的私有迁移包，不纳入代码提交，不自动备份外部MySQL。包不包含临时pip/npm容器可写层，依赖需要固化。
- 新代码和脚本来自本机源码同步，没有在容器内手改业务代码。运行镜像sha256:cbfc6c1a6c1554b7238e5f372aaabc86a57f5cda23e77090ee4acbfea7050558；当前版本0.2.2，SDK仍0.2.0，前端业务UI资源不变。data/images/.env/标记均排除Git与镜像构建上下文。
- 迁移支持同CPU架构、原Mongo版本、正常停机并保留权限的Linux/rootful Docker场景；跨架构/Rootless/跨NTFS需另核权限与逻辑导出。不保证运行中直接文件复制一致性。外部MySQL 测试主机的MySQL不在此目录，仍需可达或单独迁移。
- 证据：artifacts/portable-20261010内baseline.json、verify-8080.json、verify-18080.json、worker-tests.json、源码哈希/构建/转换/生命周期测试日志；迁移说明以docs/PORTABLE.md为准。旧卷是切换时的回退副本，并不随着新data继续同步，后续不能盲目回退旧卷。


## 2026-10-10 登录页优化 0.2.3

- 删除登录页默认账号/密码提示与中英文对应词条；不是修改管理员密码，也没有修改后端认证、Token或存储。深色品牌区、圆角表单、浅色背景、入场/悬浮动效、密码显隐、中英文切换及手机布局落地，不引入新依赖。
- 原login函数、用户名/密码校验函数及规则通过TypeScript AST逐项比较完全一致。仅完善提交事件异常处理与异步校验阶段防重；登录提交使用原生按钮，避免旧Element Plus按钮在语言切换时的inject错误。
- 本地Vite构建通过；静态核验、空表单按钮/回车校验、语言切换、密码显隐、390px手机无横向溢出通过；非真实测试账号单次登录返回验证失败。没有尝试用户的新管理员密码，也没有使用旧admin/admin做成功登录测试。
- 本轮未执行全量Go/数据库集成测试或运行爬虫任务，后端业务逻辑与SDK未改；源码与旧页面截图备份在artifacts/login-ui-20261010。
- Debian从同步源码重新构建并重建Master，Mongo容器ID不变，用户集合部署前后SHA256摘要完全一致（未输出账户或密码散列内容）。任务18、爬虫8、用户1、运行中0保持不变；健康检查通过，system-info显示v0.2.3。
- 线上空表单/回车、密码显隐、中英文切换和非真实账号单次拒绝均通过，测试标签console error/warn为空。桌面最终截图与DOM确认默认密码提示不存在、无横向溢出，原input自动填充语义保留。用户新密码未知，未验证成功登录，也未触碰账号密码。
- 运行镜像crawlablite:local：sha256:db8bc0443b876680f7fde77990ebfad2c5ef3460331eef1f35fba03948f52294；主UI资源assets/index-b4e98645.js。images/crawlablite-images.tar已刷新到0.2.3（335571968 bytes、0600），保持整文件夹离线迁移一致性。回退标签crawlablite:before-login-ui-20261010与服务器源码备份已保留；没有回退到旧named volumes。


## 2026-10-10 运行参数预设与结果页 0.2.4

- 范围严格为原运行弹窗的参数预设与原任务/爬虫数据页的只读优化；没有新菜单/执行中心、自动入口解析、ETA或结果删除功能。原SDK/写入逻辑、结果目标绑定、任务启动API和页码数据API保留。
- 参数预设使用spiders独立字段与CAS revision，保存参数/超时，不改命令、节点、优先级和数据源；大小/数量/名称/ID/参数/超时校验及冲突防丢更新通过。
- Windows限定Go包/控制器纯测试、前端helper测试及Vite构建通过。独立模拟API中使用真实运行弹窗和结果组件，命名预设保存/再次打开/Unicode含空格和空参数、结果游标翻页、数值筛选、完整JSON详情和不执行采集HTML已检查；不是线上业务数据压测。
- Debian构建独立限定控制器测试二进制，临时Mongo仅绑定127.0.0.1:37018、tmpfs且没有生产挂载。preset持久化/409并发、Mongo与真实MySQL游标/摘要/完整详情/字面包含筛选/任务隔离/原页码查询通过。MySQL只创建crawlablite内新命名results_ui_fixture_*表，测试结束已删除该精确fixture表；临时Mongo容器已清理。不宣称PostgreSQL真库、全量上游集成或百万级压测通过。
- 上游controller测试依赖testify在Debian下载遇EOF；独立验证镜像改为文件模式只编译本次测试和生产控制器代码，避免执行上游Mongo集成测试。Windows限定包测试仍通过。测试用秘钥只在临时容器中生成，不使用生产result-sink.key。

- Debian以同步后的源文件重新编译并仅重建Master，system-info为v0.2.4；Mongo容器ID未变，Master/Mongo healthy。users/tasks/spiders完整文档的排序JSON SHA256与部署前逐项一致，任务18/爬虫8/用户1/结果总览32/运行中0保留；本轮生产验收没有运行爬虫或保存测试预设。
- 已连接用户授权的Chrome 9223现有已登录标签，不读取/保存登录Token或尝试新密码。真实页面验收：原运行按钮的预设GET/逐项argv中文空格/恢复默认/取消、MySQL任务3条结果及price>=2数值筛选2条、完整JSON详情、Mongo爬虫2条结果及2000字符全文按需读取均通过；原采集结果未写入/删除，页面未新增执行中心，预估进度仍为空。游标跨页用独立52条模拟数据验证，生产案例不足25条，未伪造生产翻页或做大规模性能压测。
- 首次浏览器在后台隐藏，动画requestAnimationFrame被暂停导致栏目切换未完成；激活用户指定的标签后原动画正常完成，未为测试注入CSS/关闭动画。Vue运行弹窗及结果页本轮监控未捕获console error/warn；不把监控开始前历史日志算作已验证。
- 运行镜像crawlablite:local为sha256:88286c16a06b44759110eb01ea072fc9c83910f5486a8405c99f9c928376fda6；主UI assets/index-ac2fbb25.js的线上SHA256与本机/服务器prebuilt一致。离线镜像包已刷新到0.2.4，335613952 bytes、0600，仍只包含两个运行标签。保留source-before.tar.gz、旧0.2.3镜像标签crawlablite:before-presets-results-20261010及原data，不回退旧卷。
- 参数保存/CAS409与MySQL/Mongo查询隔离由独立集成测试验证；生产页面仅只读和取消弹窗，没有给现有spider写入测试参数。证据位于artifacts/presets-results-20261010，包括源码备份/哈希清单、构建与测试日志、Chrome 9223真实截图及deployment-result.log。临时测试Mongo已移除，临时验证镜像清理，不影响生产镜像。


## 2026-10-10 删除与创建者权限 0.2.5

- 删除爬虫/任务时服务端检查 pending、running、准备/停止阶段的 execution_claimed；409 明确要求停止/取消。尚未触发的定时计划不阻止删除，关联 cron 入口立即移除。修复原先删除文档后不能再获取目录信息的残留问题；清理任务/队列/统计及主节点代码/日志，Git共享目录和远端Worker缓存不冒险删除，默认保留采集结果。
- MongoDB/SQL 结果页新增单条、批量记录删除、任务数据清空、整表清空与 DROP。后两项输入准确名称确认；整表操作不受当前筛选影响。只维护绑定且结构验证通过的平台结果表，不删除整个数据库或其他业务表。共享表/历史快照/外部SQL同库别名及未知归属行有额外检查；管理员也必须停止同表正在写入的任务。
- 成员默认仅查看并管理自己创建的爬虫及关联任务/结果，服务器强制校验创建者。批量混入他人ID整体预检拒绝，PUT/PATCH不能转移创建者或用用户设置提升角色。管理员可管理全部，但仍受运行状态与删表确认约束。用户管理与全局设置写入限管理员；成员API Token/导出与读取范围受约束。
- 为避免固定公开密钥伪造管理员JWT绕过新权限，首次升级生成 data/metadata/api-jwt.key（随机32字节、0600）；认证严格 HS256，原账号/密码不变，旧登录/API Token需重新登录/生成。迁移要求保留该密钥，启动标记增加必需密钥检查。Worker 文件同步新增集群密钥鉴权和路径边界；所有 Worker 应与 Master 同版本升级。这不是任意恶意爬虫代码的安全沙箱，节点仍是共享Python/Node执行环境。
- Windows限定控制器 TestOwnsResource、JWT持久化/损坏拒绝、文件路径/符号链接、结果维护ID以及 resultsink/task-handler/task-stats/gRPC/fs 包测试通过（真实数据库测试按原opt-in条件跳过），后端编译和前端 Vite 构建通过；不宣称全量上游集成测试通过。
- Debian独立 tmpfs Mongo + 真JWT认证的权限/删除集成通过：Alpha/Beta/Admin权限、旧固定密钥伪签名401、读取列表/共享结果_tid隔离、导出限制/Worker同步认证、running/claimed/pending409、未来计划、批量预检、统计校准、代码/日志/队列清理且采集结果保留。真实MySQL只在crawlablite库创建独立 results_delete_fixture_* 表，验证legacy/optimized查询范围、删记录/任务清空/整表清空/DROP后清理自己的fixture表；未改已有业务表。不宣称PostgreSQL真库、外部直接写入并发或大规模压测通过。
- 新镜像在独立 Docker 网络/临时 Mongo/两个 tmpfs 节点完整运行真实 Python：Master 和 Worker 各通过 SDK 保存1条测试数据、运行删除409、取消后PID确实消失/execution_claimed释放、未来计划连带删除、爬虫删除保留结果。Worker认证文件同步成功；没有连接生产 API/Mongo挂载或采集站点。所有精确fixture容器/网络和测试镜像已清理，未删除生产/回退镜像。
- 真实结果组件的独立浏览器模拟验收：单条确认取消不发送删除、确认后更新列表、DROP输入错误阻止请求/正确名称后空列表、普通成员仅看自己的3条并禁止共用表整表操作、运行时禁用并提示停止、另一个成员403且不显示数据。监控期间无console error/warn；角色隔离真正安全性由后端认证集成验证，模拟UI不冒充真实多用户安全测试。临时浏览器标签与本机8002/5174测试监听均已关闭。
- Debian从同步源码重新编译，runtime-prebuilt版本0.2.5，镜像 sha256:bc8e38d3903ae4c1eeb4897883fbbd820f62125034d519cc35b53e229c21747b；只重建Master，Mongo容器ID与users/tasks/spiders完整文档排序摘要、默认Mongo结果内容不变，18任务/8爬虫/1用户/32结果/0活动任务保持不变。health/system-info通过，匿名sync401；UI assets/index-3c2f273e.js 的线上SHA256与本机prebuilt一致。
- 离线 images/crawlablite-images.tar已刷新为0.2.5（335742976bytes、0600），只含crawlablite:local与crawlablite-mongo:4.2。source-before.tar.gz、原本机 source-before-corrected.zip 和0.2.4回退标签crawlablite:before-deletion-access-20261010保留，.env/result-sink.key与所有在线data不动。Windows生成脚本的CRLF在同步前已转换LF并bash -n核验，两个失败的同步预检未修改生产源码/数据。
- 用户旧浏览器仍加载0.2.4页面；已提示刷新重新登录，新管理员密码未知，未代填/重置，也未在生产删除现有记录或创建测试用户。当前生产成功登录后的新UI只读复测尚待用户本人重新登录。不将独立模拟验收冒充生产登录验收。
- 证据：artifacts/deletion-access-20261010 内备份/源码哈希、限定Go和前端构建、真实集成与完整节点runtime日志、模拟请求和截图、deployment-result.log。默认留存数据删除后原入口消失，若需删表应先在数据页完成独立操作，再删爬虫。standalone Mongo/SQL/文件系统不具有跨系统原子事务，外部直接写库不受平台锁控制。


## 2026-10-12 爬虫删除弹窗可选删表 0.2.6（当前）

- 单个爬虫删除弹窗新增“同时删除当前结果表（含全部数据、结构和索引）”，默认不勾选。勾选后必须准确输入表名；原无body/false DELETE保持保留数据。只选中一条的批量按钮复用同弹窗，多条批量删除仍保留结果并明示需逐个确认删表。曾使用的其他历史表不连带删除，绝不删除整个数据库。
- 后端单个DELETE可携带 delete_result_table/confirm_table/result_data_source_id，在同一生命周期锁内先验证所有权限、运行/队列/准备状态、共用表/未知归属数据、当前名称和data_source_id，然后才执行DROP及爬虫关联清理。复用独立结果维护的整表权限与统计校准逻辑，没有前端先DROP后DELETE的时序漏洞。结果表删除失败不先删爬虫；表已删而清理失败会明确提示部分完成，standalone Mongo/SQL/文件系统仍非跨系统原子事务。
- 前端Vite构建、控制器纯 ownership 和 resultsink/task-stats/fs 限定测试通过。Debian临时loopback/tmpfs Mongo与真实JWT角色、真实MySQL独立 results_delete_fixture_*表的扩展集成通过：默认/false留数据、true删表及结构、错误/缺失确认/数据源ID变化400且不删资源、running409、未来计划删除、跨成员共享/孤儿数据403、管理员共用表仍检查其他写入任务、MySQL当前表连同爬虫删且其他爬虫保留。只创建清理自己的fixture表，不改已有业务表；不宣称PostgreSQL真库或全量上游集成通过。
- 独立模拟API使用真实弹窗/前端helper验收：默认不勾选、取消不发DELETE、仅删爬虫保留3条、勾选后空/错误名称不提交、正确名称单个DELETE同时删除爬虫/表、共用表禁用并显示原因、运行时提示停止。浏览器后台隐藏导致click工具等待，后续用原DOM输入/点击事件完成，不关闭或篡改原动画/CSS；截图检查通过，监控期间无console error/warn。临时浏览器标签与8002/5174监听已关闭。
- Debian源文件同步前逐项比较0.2.5基线，均一致；备份选中源码与镜像crawlablite:before-spider-delete-option-20261012后重新编译，仅重建Master，Mongo容器未重建。health/版本v0.2.6正常，users/tasks/spiders完整文档、默认Mongo结果内容与JWT密钥摘要不变；18任务/8爬虫/1用户/32结果/0活动任务保持不变。没有在生产确认删除、运行爬虫或改用户密码。
- 新镜像sha256:e916d6a5bfdd4ce4b80e79195c51ac5e55e09a7501ee11d65e1ed4b01bb096a6；线上assets/index-1450959c.js的SHA256 e4b99e6d5612aef460f6a45452f5c27faa5919842b3d904e426d253d13955e8d与本机prebuilt一致。images/crawlablite-images.tar刷新到0.2.6，335752192bytes、0600，仍只含两个运行标签。
- 本次不再轮换原api-jwt.key，已用0.2.5登录的会话/API Token不因升级而失效。用户9223原标签仍缓存0.2.4资源，未擅自刷新/代填密码，新界面的生产成功登录后人工操作待用户刷新；不把隔离弹窗验收冒充生产破坏性验收。
- 证据在artifacts/spider-delete-option-20261012：source-before.zip/源码摘要、真实集成、构建/部署日志、独立UI请求和截图。测试Mongo容器及测试镜像已清理，生产/回退镜像保留。


## 2026-10-12 节点列表在线/历史范围（0.2.7）

- 改动仅在节点列表UI/Vuex查询范围与版本配置，不改后端注册、心跳、调度或启动脚本。默认列表发送 `status=on`、`active=true`；历史开关去掉这两个隐式条件。完整节点字典、按ID查询不变。
- 真实 TypeScript helper / node store 的纯逻辑测试通过：筛选不修改原条件、默认范围、重置页码、关闭清状态条件、保留历史字典、远程节点不排除、迟到响应不覆盖新范围/已卸载页面、同查询慢轮询复用。未宣称全量TypeScript类型检查。
- 真实控制器 + AuthorizationMiddlewareV2 + PlatformMutationGuard +独立loopback Mongo集成通过。20条自建节点记录中默认范围17条，10+7分页、远程/停用但在线节点保留、过期active=false记录排除、组合搜索、全量字典20条、离线详情及历史任务node_id保留；查询后节点仍20条。测试数据库强制独立且空，结束删除自建fixture，未挂载/更改生产数据。
- 9223 Chrome独立localhost模拟验收使用真实NodeList组件和真实node store：当前场景默认1条Master/历史4条；离线筛选3条，返回默认后1条；模拟远程上线2条，离线后原5秒轮询读回1条；多页场景在线15条10+5，切历史重置第1页18条，再回在线15条；中文/英文控件及最终截图复核。模拟不是生产节点运行测试，未启动生产Worker。测试期间的layout未注册/过宽CSS均为独立harness的问题，修正后最终console无新增error/warn。
- Vite生产构建成功，既有主bundle偏大警告仍在（约7.37MB未压缩），本轮没有做全应用拆包。新增预编译UI在 `deployment/frontend-v0.2.7`，旧派生产物保留。证据目录：`artifacts/node-visibility-20261012`。

- Debian正式更新：从0.2.6升级至0.2.7，镜像 `sha256:fc14f56ca7a2c49ebbb6a14b23d599da10040b1662db53a6cfea85bcd83c0188`；仅Master重建，Mongo原容器未重建，二者healthy，health返回ok。生产HTTP实际返回 `assets/index-1677d1f5.js`，SHA256 `6eea893e1947971eb0ec0116981b9be4527eea836a25cd6317215264c15c56e7` 与本机v0.2.7预编译文件一致。
- 以本轮实时状态建立基线（用户此前已自行删除部分旧案例）：9任务、5爬虫、1用户、结果计数24、0活跃任务。升级前后users/tasks/spiders完整摘要、Mongo默认结果内容、节点固定身份/配置与原api-jwt.key一致。注册节点仍4条，在线1条、离线3条，未删除任何节点、任务、爬虫或结果；未执行外部SQL写入/表结构变更，也未修改管理员密码。
- 离线镜像包已刷新为0.2.7，335752192字节，权限0600，仅含crawlablite:local与crawlablite-mongo:4.2。源码回退包及镜像crawlablite:before-node-visibility-20261012保留。
- 生产登录页面验收未替用户重新登录，未读取/导出其Token或猜测新密码；线上验证包含实际静态资源/健康检查与数据库保全，控件交互在明确标注的独立localhost模拟页完成。请用户Ctrl+F5刷新应用；若原登录已过期，使用自己的当前账号密码重新登录。


## 2026-10-12 简约界面正式化（0.2.8）

- 已确认的中性浅色/低饱和绿色风格应用于真实布局、列表和运行弹窗。原黑底白字侧栏、栏目文字、账号/语言菜单与真实路由保留；正式入口不导入独立预览的模拟adapter、演示账号或原版对照分支。
- 原5个爬虫操作按钮及回调/权限不变。新建、上传、结果页与删除确认仍使用真实组件；完整统计、描述、创建/更新时间保留在自定义列。getOptions、onClose、patchParameters和5按钮描述符与源码回退快照逐段完全一致，94项侧栏/认证/创建者权限/存储/SDK/启动相关源文件未修改。
- 原启动API、argv、超时、节点/标签、优先级和预设保存接口保留；新增呈现层校验与提交防重回归通过。绑定的结果目标只读显示，不改变数据源或采集代码的保存行为。
- 原UI动效/日志/结果sink/入库识别测试以及新现代UI模板/双语/原payload/校验/提交防重测试通过。Vite生产构建通过，仍有原大bundle警告；没有宣称全量TypeScript类型检查、性能压测或全量数据库集成通过。
- 独立localhost验收使用正式路由、NormalLayout、SpiderList、RunSpiderDialog及原创建/上传/删除/自定义列组件；演示数据由拒绝网络转发的内存adapter提供。空命令和空指定节点阻止提交，Unicode空格argv/预设/900秒超时/选择Master后仅创建模拟任务；列表1条搜索及清空6条、新建/上传/删除取消、自定义列保留原统计均通过。监控范围console无error/warn。模拟验收不是生产破坏性操作或真实多用户安全验证。
- 当前生产版本/容器/数据的升级前后核验保存在 artifacts/ui-modern-release-20261012，部署结果另附。不会因本次UI修改轮换JWT、修改用户密码或更换存储。

- Debian已从同步源码重编译后端并打包本机构建的UI，仅重建Master至0.2.8，Master/Mongo均healthy。Mongo原容器、users/tasks/spiders完整排序摘要、Mongo默认结果内容、JWT密钥及节点身份/配置均不变；9任务/5爬虫/1用户/结果计数24/0活动任务，注册4节点（在线1、离线3）保留。没有运行或删除生产爬虫、写外部SQL或更改用户密码。
- 新镜像 `sha256:7f6a422e9ec10677b27c1d830e5df42861812c1df38d366939fb02db984b90ec`；实际HTTP返回 `assets/index-5861829b.js`，SHA256 `799b3478a1825de385c792756fa54807be8496c34a5e8bc78cb28538a106c487` 与本机预编译一致；主题CSS `assets/index-004245a3.css` 也逐字一致。正式bundle不包含预览模拟adapter/对照/模拟账号代码。371项发布文件的服务器SHA校验通过，94项受保护源文件保持不变。
- `images/crawlablite-images.tar`已刷新为0.2.8（347112960字节、0600），仅两个运行标签；保存服务器源码回退包及旧镜像 `crawlablite:before-modern-ui-20261012`。首个部署尝试因Windows生成的路径清单CRLF，在备份阶段停止且未更新源码或重建容器；统一LF并核验archive后才重新部署成功，失败日志单独保留。
- 生产实际页面显示v0.2.8，本次IAB会话未登录，自动转至登录页；未代填/读取Token、猜测或重置管理员新密码。生产登录后UI人工操作待用户刷新/登录；不把独立模拟提交冒充生产执行验证。原JWT未轮换，现有有效会话无需因UI升级而重置。

## 2026-10-12：0.2.9 爬虫列表宽度修复

- 根因：公共表格关闭 fit，简约列表的默认固定列宽合计 958px，宽屏剩余空间未分配。新增可选 fit/tableFit（默认 false），仅爬虫列表开启；名称改用 minWidth 240，其余辅助列/操作列固定宽度。
- 保留左栏、操作回调、权限、分页、数据和启动行为；未改容器内文件或管理员凭据。
- 回归：6组既有/新测试通过；真实默认列定义配合已安装 Element Plus TableLayout 验证 599–2560px、重复增减宽度、滚动条和增减辅助列。正式前端构建成功。
- 浏览器：正式组件隔离数据验收，1920px时容器/表体/表头均1614px、名称896px、操作224px且右侧间隙0；1280px时表格959px。599px窄窗表体保底958px，容器314px、名称240px，操作sticky/right0px，整页无横向溢出。添加统计列后仍填满1614px。未对生产爬虫执行或删除。
- 验收浏览器需重新加载后视口覆盖才生效；记录以实际 innerWidth 和 DOM 宽度为准，不把未生效的resize尝试当成通过。当前源代码、旧预构建与回退镜像保留。
- 已同步 Debian `/root/crawltablite`，服务器源码构建 `crawlablite:local` 0.2.9（`sha256:9a3abc884dfc55467a053fb642a950b85e7457f9450e30055493901207d6a4b9`），仅重建 Master，Master/Mongo 均 healthy；无活动任务时重启。账号1、爬虫5、任务9、结果聚合24及其完整内容摘要、JWT密钥/节点身份一致，Mongo容器未重建。
- 局域网 /api/health 与 /api/system-info 正常；实际应用主包 `/assets/index-92bd5d97.js` SHA256 `94afe39bb02d60230a9741a71c46dc7234609b4bd96bdec1065f161a4fe10fa0` 与本地新预构建完全一致，应用CSS同样核验。未读取Token、代登录或重置管理员密码。
- 离线镜像包更新为0.2.9（347110400字节、0600，仅两个运行标签）；保留源码回退包与 `crawlablite:before-table-width-20261012`。截图为真实正式组件、明确标识隔离演示数据，不是生产数据截图。

## 2026-10-12：0.2.10 主页与爬虫标题

- 爬虫标题15px/700/深色，描述12px/常规字重；保留0.2.9自适应名称列及224px固定操作列。
- 主页统计卡片、趋势、分布统一中性视觉；原3个只读统计API及后端统计逻辑未变，明确全部记录/近30天的区别；比例条只表示任务分布，不引入进度/ETA。无新数据库、依赖或自动轮询。
- 手动刷新防重复；全部请求结算且成功后发布完整快照；失败保留旧值并提示，首次失败不伪装成0，空数据明确展示；离开页面不再更新。图表保留自定义图例、响应容器变化、语言切换和减少动画偏好，并回收观察器/事件/实例。
- 7组既有及新增回归通过（真实SFC与脚本、数字/占比、刷新/失败/空数据/卸载、路由/图表生命周期、宽度/运行/日志/权限/数据源回归）。正式入口不包含隔离数据或模拟API。
- 浏览器正式组件隔离验收：标题实际15px/700/深色，描述12px/400；原表格宽度959px、操作224px不变。主页1280/1920px无整页横溢，1920px图表Canvas与容器均1559px，卡片4列/分布3列；599px卡片2列/分布1列，空数据与失败/重试提示通过。每次刷新只有原3个GET，爬虫卡片跳转原列表。
- Debian `/root/crawltablite` 源码构建0.2.10，仅重建 Master；无活动任务时重启，Master/Mongo healthy。用户1、爬虫5、任务9、结果聚合24及完整文档摘要/Mongo结果、JWT密钥和节点身份不变，Mongo容器未重建。镜像 `sha256:a8fe69b5cee328dbfff7b218a50ef3af6f08986758730c9efa8975e2dbc1dfe5`；离线包347129856字节、0600、仅两个运行镜像标签，保留 `crawlablite:before-home-ui-20261012` 和源码回退包。
- 局域网 /api/health 与版本正常；实际应用主包 `/assets/index-693662dd.js` SHA256 `9704da19837c0926d74157afca046c21ebc735e5538423e84495c60fd29adcc0` 和应用CSS均与本地新预构建一致。未代登录/读取Token/重置密码；截图明确标注演示数据，不能视作生产数据库截图。

## 2026-10-13：0.2.11 爬虫共同管理

- 列表名称旁、详情操作栏新增共同管理入口；创建者或管理员指定普通用户，成员共享代码/配置/文件、运行/停止、任务/计划、日志与结果权限，包括删除爬虫、清空/DROP结果表。授权不转移创建者，不扩展到账号、全局设置或其他爬虫；成员仅能查看名单。旧记录默认无授权，原角色与凭据不变。
- 授权字段不允许借创建/PATCH/普通PUT修改；名单检查最多100人、重复/空/创建者/管理员/不存在账号。候选仅返回最小用户名标签，成员不能枚举候选。版本CAS冲突409必须重新加载，前端防重复提交、保留冲突提示并忽略关闭/切换/卸载后的迟到响应。撤销等待已准入修改，成功后新请求检查新ACL；不自动停止已运行任务或删除计划。
- 限定Go能力/规范化/版本查询/字段保护及既有owner、preset、filter、统计、数据源测试通过；resultsink/runpreset/task-stats/user/fs限定包测试与Windows后端编译通过。真实SFC/helper新增测试及8组既有前端回归通过；正式Vite构建通过，应用bundle关闭source map、静态第三方原资产不改，保留原大bundle警告。旧test_header.cjs缺少utils/path模拟仍不能执行，本轮未修改该既有测试夹具；不宣称全量上游测试或全量TypeScript检查通过。
- Debian独立tmpfs/loopback Mongo + 真实持久化用户/JWT/中间件/控制器集成通过：授权/只读名单/编辑与文件写入/任务能力/列表、筛选和导出范围，普通PUT保留ACL/创建者、并发CAS仅一次提交、撤销等待在途修改且后续403、running/shared/orphan保护、共同管理清空与级联DROP。既有删除权限集成亦通过。本轮仅Mongo真库；没有重新验证MySQL/PostgreSQL真库或性能压测。
- 新镜像在独立网络、临时Mongo与两个tmpfs节点完成真实运行：普通创建者授权成员，成员上传Python、Master和Worker各运行SDK保存1条并读取日志/结果；撤销后资源/运行/取消返回403且已有任务继续运行，重新授权后取消PID确实消失、execution_claimed释放，再由成员确认级联删除爬虫/任务/未来计划及结果表。未连接生产API/Mongo卷或采集目标；临时容器/网络自动清理。
- 浏览器正式组件+本地隔离adapter验收：选择成员、保存仅1次PUT、名单人数/版本更新；成员仅只读，无成员候选时明确提示、取消不发送PUT；409禁用保存并要求重新加载，重新加载读回另一会话名单；读取失败可重试且无保存按钮。599px真实视口无整页横向溢出，弹窗宽563px；详情共同管理入口可用、成员运行按钮启用。监控期间无console error/warn；浏览器截图为隔离演示，不是生产多用户登录验收。
- Debian源码构建并只重建Master，v0.2.11、health正常，Master/Mongo healthy。1用户/5爬虫/9任务/结果聚合24/活动0、完整用户/爬虫/任务文档摘要、Mongo结果内容、原Mongo容器、JWT密钥及节点身份/配置不变；4注册节点（在线1、离线3）保留。新增权限索引不修改原文档；未创建生产成员或保存测试授权，没有改密码或运行/删除现有爬虫。
- 镜像 `sha256:40927d7e7dcecca0bd6ecc4d239c13bdf7e0504b9d5091f01e1091fb5d8b79f9`；线上 `/assets/index-3fb5af07.js` SHA256 `68c373d069a63f2c95b2496192a9d30a7503be51be16ac1d45e16b7b2f022291` 与本机新prebuilt一致，CSS `/assets/index-9f4afdf3.css`亦核验。匿名GET/PUT共同管理路由均401，正式bundle不包含隔离fixture标记。离线包335808000字节、0600、仅两个运行标签；保留原0.2.10镜像 `crawlablite:before-collaboration-20261013` 和服务器源码回退包，不回退数据卷。
- 证据目录 `artifacts/spider-collaboration-20261013`：初始/续做源码快照、测试与构建日志、隔离API/runtime脚本、上线资源及数据保全摘要、最终源码清单与diff。105项受保护源文件保持不变。生产登录后授权交互留给用户本人，Ctrl+F5刷新后按当前密码登录；旧有效JWT不因本次升级失效。

## 2026-10-13：0.2.12 用户列表宽度

- 仅用户列表启用tableFit=true；用户名/邮箱改为180px最小宽度的弹性列，禁用这两列拖拽以免退化为固定宽。角色150px、操作200px固定右侧；公共Table/ListLayout默认fit仍false，爬虫列表及其他业务源码不改。原过滤/导航/删除回调、管理员不可选择/删除的保护逻辑与备份源码逐段一致。
- 真实列定义配合已安装Element Plus TableLayout验证314–2560px、反复缩放、滚动条及隐藏单个辅助列；10组新增/既有限定前端回归和正式Vite构建通过。仍有原大bundle警告，未宣称全量TypeScript/上游测试或新数据库权限集成通过。
- 正式UserList组件+本地隔离adapter浏览器验收：1920px时表头/表体/容器均1614px，用户名/邮箱各612px，角色150px、操作200px、右边间隙0。599px时容器329px、表体保底750px、用户名/邮箱各180px，操作sticky/right间隙0，无整页横溢；空列表及长用户名/邮箱也无外部横溢，监控期间无console error/warn。早期resize尚在动画中，最终以等待尺寸收敛后的真实DOM指标为准，不禁用原动效。管理员复选框/删除按钮保持disabled。模拟页/测试监听已关闭，不冒充生产登录验收。
- Debian从同步源码构建并仅重建Master至v0.2.12，health及Master/Mongo正常。用户1、爬虫5、任务9、结果聚合24、活动0，以及users/tasks/spiders完整摘要、Mongo结果/容器、JWT密钥、节点固定配置均保持不变；未运行爬虫、创建用户、保存授权或修改密码。127项受保护源码一致。
- 实际HTTP返回 `/assets/index-674eff11.js`，SHA256 `4b3b30f19972d6811c68ee6a9dc1481d89890c10d6398bc9217bce0b71b12bfc` 与本机新预构建一致，应用CSS亦核验，正式入口无隔离fixture标记。镜像 `sha256:7285ea4b32209360e8d47e734b79dc385dc9b113b381a5c6ab41bfb573711d9d`；离线包335808512字节、0600、仍只有两个运行标签，保留 `crawlablite:before-user-table-width-20261013` 及源码回退包。证据在artifacts/user-table-width-20261013。

## 2026-10-13：0.2.13 argparse 参数识别

- 运行弹窗自动读取当前 Python 入口中的 argparse.add_argument 声明；默认折叠以保持原参数输入可见，展开查看名称/别名、作用、必填状态、声明默认值及其来源、类型、可选值、action、nargs与相对文件行号。命令修改后350ms重读，代码修改后可重新识别；仅GET提示，不自动填写/覆盖参数、保存预设、创建任务或阻止手动运行。
- 标准库 AST 静态分析，不启动入口、不执行 --help、不导入爬虫模块/读取环境变量；支持常见 import 别名、parser/分组、字面量/简单常量与源码顺序的 set_defaults。0/False/空字符串/None保留，SUPPRESS/敏感默认值/动态值明确区分。函数/条件、多个parser/子命令标注不确定性；仅入口文件，不承诺跨模块、工厂返回值、继承、复杂动态配置或完整解释器模块解析。声明默认值不等于 parse_args 后的最终值；详见 docs/ARGPARSE-HINTS.md。
- 单入口1MiB、60,000 AST节点、100个声明、输出上限、2并发/6秒截止，LinuxCPU/内存限制；爬虫目录内常规文件、拒绝穿越/软链接。原认证/共同管理权限保留，无新增持久化字段；创建者/管理员/获授权成员可读，撤销后新读取403。
- Python13项本机限定测试通过（Windows跳过POSIX项），真实Go扫描子进程/命令定位/路径/取消/输出上限测试、既有owner/sharing/preset/filter限定测试、Windows后端编译通过。11组新增/既有前端回归及正式Vite构建通过，原getOptions、patchParameters、onConfirm与备份源码逐段相同；原大bundle警告仍在。不宣称全量TypeScript或全量上游/数据库测试通过。
- Debian临时loopback/tmpfs Mongo +真实持久化用户/JWT/中间件/控制器/AST子进程验收通过：owner/admin/co-manager读取、匿名401/外人403/撤销403、当前命令覆盖只读、动态环境值不求值、敏感默认值不泄露、软链接/穿越拒绝、源码未执行，命令/参数/预设/权限文档与任务/结果状态不变。Linux Python13项含symlink/fifo及Go扫描测试全通过。没有挂载/写生产数据库或使用生产Token。
- 正式组件+隔离localhost adapter，使用实际识别器生成的7条报告验收：1920/599px无整页横溢，弹窗宽700/563px且页脚按钮可见；None/10/False/空字符串、choices、动态/敏感值正常，HTML help仅文本无img注入。失败/未发现/不支持不禁用运行；修改命令实际重读other.py且只发GET，手动Unicode参数全过程不变，取消无POST/PUT。监控期间console无error/warn；截图仅inline视觉复核，非生产数据截图。测试标签与5180监听已关闭，用户原标签/窗口尺寸恢复，未代登录。
- 原12项快照保持不变，因旧“不会扫描入口参数”说明已不适用，额外备份两种语言的文案后做最小修改；effective-before/protected清单用于上线核验，其他126项受保护源码保持不变。构建与数据保全证据在 artifacts/argparse-hints-20261013；正式部署结果另附。

- Debian从核验的同步源码构建并仅重建Master至v0.2.13；启动前活动任务为0，Master/Mongo均healthy。用户1、爬虫5、任务9、结果聚合24、活动0，完整users/tasks/spiders文档摘要、Mongo结果及原容器、JWT密钥、节点固定身份/配置均不变；4节点（在线1、离线3）保留。未运行/删除生产爬虫、改参数/授权、重置密码或读生产Token。
- 实际HTTP主包 `/assets/index-8809c240.js` SHA256 `9bbecadd39bf66e559ada024bbdc7fb335da9d59f5202983f6d159c0030d00cd` 与本机v0.2.13新预构建逐字相同，CSS `/assets/index-feee7e9d.css` 同样核验；正式入口无隔离adapter/账号标记，无应用source map。匿名参数识别GET返回401，health/版本正常。
- 镜像 `sha256:08a4f20537d6535ed7fff46a9fada9c254dcd6d56c3b583cfe07c75c6002ae7e`；离线包335854080字节、0600、仍只有crawlablite:local与crawlablite-mongo:4.2两运行标签。保留旧镜像 `crawlablite:before-argparse-hints-20261013`、服务器14项源码回退包和本机原始/补充快照；不回退或替换数据卷。245项发布文件与126项受保护源码核验通过，最后的部署记录使用final-source清单校验。

## 2026-10-14：0.2.14 运行弹窗精简

- 去掉顶部独立“运行参数预设”大区块，以执行命令/本次参数为主；预设选择、保存及管理位于同一参数区，选择只套用参数与超时，不额外重复传参。预设管理默认收起，保留另存/更新/删除确认、恢复默认、刷新与版本冲突保护；输入预设名称回车不再可能提交外层运行表单。所有这些按钮type=button。
- “参数识别”改为紧凑的“参数说明”；有结果默认折叠，空/不支持/失败仅一行状态，重新识别仍可用。不改参数识别后端、运行API、args/超时/节点/优先级、存储或权限，原getOptions/onConfirm/patchParameters与7个预设业务函数逐段/逐行一致；其他134项源码受保护。
- 12组新增/既有前端限定测试通过，覆盖真实SFC/helpers、参数/argv恢复、预设保存更新revision与提交防重、409保留编辑内容、删除仅预设且需确认、失败/迟到/卸载、双语文案和名称回车防误运行。Python13项本机回归通过（Windows跳过POSIX项），Go扫描限定测试通过。正式Vite构建成功，原大bundle及/deep/警告仍在；未宣称全量TypeScript/上游测试或重新进行真库权限/SQL集成。
- Chrome调试连接Network.enable超时，不能作为本次验收证据；改用Codex IAB，在明确标识的localhost内存adapter中验证真实组件及本次生成的真实AST样例报告。预设选择只填参，名称回车无PUT/POST，另存只有1个预设PUT；逐项Unicode/空字符串、900秒超时及显式运行只有1个模拟POST，弹窗关闭、模拟运行数24变25。生产账号/Token/任务均未参与。
- 默认1280x720视口弹窗700x约597px，正文428px无需滚动，管理与说明均折叠，页脚可见；599px展开7条说明后无整页/说明区横溢、弹窗563px且页脚可见，HTML help仅文本、无img注入。375px默认弹窗343px、预设工具条279px且无横溢，允许控件自然换行。说明失败仍保留参数且运行按钮可用，监控IAB上下文console无error/warn。默认/窄屏/小窗JPEG均已保存和视觉复核，非生产数据截图；临时IAB标签关闭、视口重置、5181监听关闭。
- 本轮源码原始快照、限定回归/构建/浏览器记录在 artifacts/run-dialog-simplify-20261014。正式部署与数据保全结果另附。

- Debian核验原0.2.13源码/镜像后从同步源码重编译，仅重建Master至v0.2.14；启动前活动0，Master/Mongo healthy。用户1、爬虫5、任务9、结果聚合24、活动0，users/tasks/spiders完整文档摘要、Mongo默认结果/原容器、JWT密钥及节点固定配置全部不变；4节点（1在线/3离线）保留。未登录生产账号、写预设/参数、启动或删除生产任务、改权限或密码。
- 实际HTTP主包 `/assets/index-f455e131.js` SHA256 `f151ef3902fb9477ae95c1d39f75887f6f5a6cd6c67b67a52bd72e0984da4f49` 与本机构建逐字相同，CSS `/assets/index-f890efa9.css` 同样核验；正式入口无compactRunFixture/模拟账号/adapter标记，无应用source map。health/版本及匿名参数说明GET的401正常。
- 镜像 `sha256:e72806c13bde9f82fab5eebe95ca3aa60b5ed56aad30cc5ea091659c47eaeb01`；离线包335859200字节、0600、仍只有两个运行标签。保留 `crawlablite:before-run-dialog-simplify-20261014`、15项服务器源码回退包及本机原始快照；不替换数据卷。239项发布文件与134项受保护源码核验通过，最新部署记录以final-source清单为准。


## 2026-10-15：0.2.15 令牌与 Skill 完善

- 新建 API 令牌使用独立随机凭据、只存 SHA256、默认运行权限和30天有效期。支持只读/运行/爬虫管理/管理员显式平台管理、可选限定爬虫、最近使用、到期与真正撤销；列表和详情不返回原值/哈希/密码指纹，修改权限需重新签发。新增凭据不能调用令牌管理或全局通用导出；权限始终与账号和实时共同管理权限取交集，运行档位不能替换命令。限制属于HTTP访问控制，不是任意爬虫代码的隔离沙箱。
- 旧持久化JWT原值迁移为哈希、首次升级设置90天兼容期，不改原JWT密钥或密码。旧同值记录联动撤销，可能连带同值旧登录；已经删除且未留记录的旧JWT与旧登录无法区分，不声称升级能追溯撤销它们。撤销不自动停止已运行任务。改密使API凭据失效，独立登录会话行为保持兼容。用户表非空时不再因管理员改名自动创建默认admin账户。
- 绑定爬虫的管理员令牌同样限制列表、任务、计划和共享结果表；禁止用清空/DROP整张共享表绕过范围。不区分大小写及Unicode大小写等价的重复JSON键在权限判断前拒绝，避免与Go绑定器解码差异；多目标请求整体校验。
- 令牌页面改为专用创建弹窗和撤销操作，完整密钥仅创建时显示，关闭/卸载清除，不默认写剪贴板或本地存储；高权限需明确确认，防重复提交、回车误提交和迟到响应。连接Skill提供固定两文件ZIP、当前API根地址、安全输入令牌的环境变量示例和连接检查，不自动安装到用户AI环境。
- Skill标准库客户端新增check、argparse只读hints、预设查询及按精确名称/ID应用预设。默认运行不再发送空参数覆盖已保存配置，显式空argv才清空；预设仅套用参数/超时，支持Unicode、空字符串和手动覆盖。网络写入不自动重试/重定向，错误输出脱敏，读取大小有限制；下载ZIP与已验收脚本逐字一致。
- Go user/controllers限定测试、13组真实前端组件/helpers回归、23项Python客户端和真实loopback传输测试、Skill结构校验通过；正式Vite构建成功且不发布应用source map。既有大bundle和deep CSS警告仍在；未宣称全量上游测试、性能压测、PostgreSQL或外部SQL真库复测。
- 最新源码在Debian全新tmpfs Mongo/独立网络/loopback Master执行14组真实REST/JWT/SDK集成检查：原JWT哈希迁移、同值撤销、独立新令牌/登录、过期/改密、角色/绑定/别名键/共享结果隔离、静态说明不执行入口、预设、真实任务进程/日志/SDK写入3行、游标2页无重叠、取消及2秒超时确认PID退出；改名管理员不生成默认账户。固定容器/网络退出清理，不挂载生产数据。
- IAB真实页面组件配本地内存adapter隔离验收：默认运行/30天、高权限确认、限定爬虫、创建后列表3变4、关闭密钥输入消失，连接帮助与桌面/375px布局、固定页脚及正文滚动均通过，监控console无error/warn。没有使用生产令牌/账号、改用户剪贴板或授予实际新权限；截图明确为演示数据。新测试标签关闭，旧连接失败标签因浏览器URL策略无法关闭，未绕过策略；测试监听关闭。
- 原始/补充26项源码快照、138项保护清单、构建/测试/浏览器证据在 artifacts/token-skill-improve-20261014。部署及数据保全结果另附；不能直接回退旧认证后端而宣称撤销仍有效，回退安全限制已写入迁移文档。


- Debian核验原0.2.14源码/镜像后从同步源码重新编译，仅重建Master至0.2.15，无活动任务时重启，Master/Mongo均healthy，Mongo原容器未重建。1用户、5爬虫、9任务、结果聚合24、活动0，users/tasks/spiders完整排序摘要、Mongo默认结果内容、JWT密钥和节点固定身份/配置一致；4节点（1在线/3离线）保留。未登录用户生产账号、运行/删除生产爬虫、修改参数/授权/密码或外部SQL数据。
- 原有1枚令牌的ID/名称/创建更新元数据与原凭据SHA256完全一致，明文token字段已移除，记录为有效legacy/full、90天到期。校验器只在内存计算原值摘要，没有保存/打印/使用原值登录；有意修改的只有令牌迁移字段及哈希查询索引，不能称整个数据库零变更。现有旧JWT会话不因轮换密钥失效，旧JWT同值限制如上。
- 生产镜像 `sha256:083ab583992101da701b84f98375a5de0cf765eb1250eb0ab599d23db9a0e3eb`，后端二进制SHA256 `779a7533ad40798f439a88332f1d6718122a34a6ea8400300e7ff9016e35a7dd` 与全新隔离环境实际测试的二进制逐字一致；镜像内Skill两文件也与已验收发布清单相同。实际HTTP主包 `/assets/index-7d2bdca7.js` SHA256 `6f7dcc805746117d01d2c548f2d93f90b9d96f6e5234743daee2e2717fbf8f6d`、CSS `/assets/index-6f7f1f3e.css` 均与本机预构建逐字一致，正式包无隔离模拟标记。匿名tokens、integration context、Skill下载及参数说明均401，health/版本正常。
- 发布预处理先发现公共目录自带的vendor source map：保留原构建输出/首份派生结果，仅在新发布副本中排除所有.map，未修改源码或旧发布。首个服务器部署因Windows生成的路径清单CRLF在源码备份阶段停止，尚未更新源码/镜像/容器；失败日志和失败备份单独保留。统一Linux脚本/路径/校验清单为LF，并复核包内全部SHA后重新部署成功。258项发布文件与138项受保护源码通过校验，服务器26项原始源码回退包与本机两份原始快照完全匹配，后补验证记录以final-source清单为准。
- 离线镜像包已刷新至333649920字节、0600，只含crawlablite:local和crawlablite-mongo:4.2；保留旧镜像 `crawlablite:before-token-skill-20261014` 与源码回退包，但旧认证后端回退可能重新启用已撤销的旧JWT，不能自动安全回退。验收容器/网络与本机5182监听均已退出；未代替用户安装Skill或创建/撤销生产令牌。

## 2026-10-19：0.2.16 运行面板与平台结果展示

- 本轮仅改“运行”弹窗和平台结果展示，不改新建表单、运行API、后端/SDK逻辑或权限。getOptions/onConfirm/patchParameters的归一化源码逐段一致；其余1634项本机源码摘要受保护（含已有接入改造Skill）。
- 完整目标从易截断的页脚移至独立卡片，注明“配置名称≠已建表”、仅SDK提交使用、自带入库/文件/print不会被接管。高级选项收起时显示实际模式、优先级和超时；所有节点重复采集提示、提交期间防误关闭、正文滚动与固定页脚。
- 计数改称“平台结果”，已知零值保持0、缺少统计显示—，不因静态扫描/用户自带入库标记禁用SDK或隐藏结果。空结果说明区分未保存、未产出及筛选无匹配，不推断原项目没有采集或物理表不存在。任务结果使用原策略响应；只有真实result_sink才标为快照，无快照旧任务明示兼容查询目标，不伪造历史信息；重复存储目标行已收敛。
- 15组真实前端组件/工具回归通过，覆盖SSR转义、双语、未返回/零统计、长名称、双存储/过时标记、历史/兼容目标、既有游标/权限/默认值/运行载荷、防重复提交及忙时关闭保护。Go resultsink目标快照及SQL过滤限定测试通过。正式Vite构建成功；既有大bundle、deep CSS等警告仍在，未宣称全量上游测试、TypeScript全量检查、SQL真库复测或性能改善。
- IAB在明确标识的localhost内存adapter中验证真实组件：默认1280×720弹窗700×约643px，默认正文无需滚动；375×812弹窗343px宽、长目标换行且无横溢，展开说明正文可滚动、页脚可见。预设只填参数/超时不改变所有节点范围，摘要即时更新；模拟运行仅内存派发一次，运行数24变25。自带入库+SDK示例仍显示平台记录；任务快照不同于最新爬虫目标。截图均为隔离演示，不是生产数据。开发模式旧翻译、布局及初始空id等warn已记录，不冒称零警告。
- 原始19项本机源码快照、1634项保护清单、回归/构建/截图/浏览器记录位于artifacts/run-results-ui-20261019。Debian预检19项待改源码与1631项已有受保护源码逐字一致、仍为0.2.15，后续部署和数据保全结果另附。

- Debian从核验源码重新编译，仅无活动任务时重建Master至v0.2.16，Master/Mongo healthy，Mongo原容器未重建。1用户、5爬虫、9任务、结果聚合24、活动0；users/tasks/spiders/tokens/schedules及两类数据源集合完整排序文档摘要、Mongo默认结果内容、物理集合名称、JWT密钥、节点固定身份配置不变，4节点（1在线/3离线）保留。没有登录生产账号、使用/创建/撤销令牌、启动/删除生产爬虫或修改入库设置。节点心跳等运行状态正常更新，不宣称整个数据库零写入。
- 生产镜像sha256:bbc969c2c1d33cf1c532f89dcebee7349c768df946fb137ab188a182d3d0aa76；后端二进制SHA256仍为779a7533ad40798f439a88332f1d6718122a34a6ea8400300e7ff9016e35a7dd，与v0.2.15逐字一致。镜像内control Skill两文件摘要也不变，SDK0.2.0/grpcio1.84.0/protobuf7.36.2保持固定版本；既有adapt Skill三份源码文档随先前README链接一同同步，不改变平台Skill下载白名单或自动安装。
- 实际HTTP入口、主包/assets/index-f8060319.js（SHA256 eaa2430124c08c9613fd1a52aa7c6301a8f1895fc87bb009975123ac77994900）与CSS/assets/index-417f4753.css均与本机发布副本逐字一致；正式包无隔离fixture标记或应用source map。health/版本正常，匿名tokens、integration context、Skill和参数说明仍401。
- 离线镜像包已更新至333664256字节、0600，仍只有crawlablite:local与crawlablite-mongo:4.2两个运行标签；保留crawlablite:before-run-results-ui-20261019及19项服务器源码回退包，不回退或替换数据卷。247项发布清单和1631项服务器原有受保护源码核验，1634项本机保护清单（另含先前本地adapt文档）不变。服务器回退包对应预检v0.2.15基线，本机原始快照另存，最终源码以final-source清单为准。临时IAB验收标签关闭、视口重置、5182监听退出。

## 2026-10-19：0.2.17 创建页、运行参数与结果文案

- 按用户纠正后的范围改“新建爬虫”单个创建页：名称/项目、启动命令/默认参数、结果保存三组；节点、优先级、描述按需展开。结果集名称可不手填，使用新的前端草稿助手解析为手动值或自动拼音/ASCII名称（自动名≤63字符），仍提交原col_name字段，不引入存储模式、禁用SDK或新后端字段。创建不会自动运行、上传或安装依赖。手动结果名改名覆盖、旧编辑表单同类覆盖及重复cmd输入ID已修正。
- 保留原批量/编辑能力；隔离浏览器首次验证发现懒挂载批量弹窗错误停在空单个页，最小修正通用弹窗的初始tab取传入值，已在重新加载后的干净页面确认首次选中批量且5行可见，返回单个正常；未提交真实批量创建。新单个提交有防重/忙时防关闭，原通用表单服务及接口不变。
- 运行弹窗默认只有启动命令、本次运行参数和三条次要入口：常用参数、只读参数帮助、运行设置。常用参数只填本次输入及已保存超时；程序说明不填参、不执行入口。“平台SDK预设目标”不再出现在主界面，改称平台结果保存位置并收进运行设置。结果页删除/清空/删表管理按需展开，只读时不展示不可用删除按钮；结果数据和原确认/权限规则保留。
- 16组前端回归通过，新增真实草稿助手、单个/批量初始状态与提交防重用例，既有令牌、共同管理、参数说明、预设、默认参数、游标/结果、表宽回归保留。Run getOptions/onConfirm/patchParameters、预设业务函数、参数说明请求逻辑、结果CRUD/游标/权限脚本（除文案字典）归一化源码逐段一致。23项原始源码快照与1670项保护摘要已保存，后端代码/SDK/ACL不改。正式Vite构建成功，旧deep CSS及大bundle等警告仍在，不宣称全量TypeScript检查或性能提升。
- IAB使用本地内存adapter和明确演示标记验收真实组件：空必填校验不创建；手工名results_news_custom在改爬虫名后保留，创建请求原样带入；另一干净单个创建不碰结果输入，自动提交results_zi_dong_jie_guo_yan_shi，均未自动调用运行。选择少量测试只把--limit 5和120秒填入，只有显式开始运行产生一次模拟POST；7项只读说明展开后当前--limit 50仍不变，HTML help无img节点。375px创建/运行无正文横溢、页脚可见，默认桌面创建与运行正文无需滚动。已有自带入库标记不隐藏示例平台记录，只读结果不再铺满禁用删除按钮。
- 浏览器记录含一次故意空表校验产生的既有useForm console.error(Object)，以及旧布局/翻译等warn，不声称零日志错误或完整无障碍合规。截图和载荷均为隔离演示，不是生产账号/数据。桌面标签/for已实际核对，未使用用户凭据、剪贴板或生产爬虫。原始、测试、构建与浏览器证据位于artifacts/create-run-clarity-20261019。
- Debian部署前确认仍为0.2.16，两容器healthy；23项待改原始文件和1670项受保护源码均与本机升级前摘要逐字相同。后续部署与数据保全另附。

- Debian从同步源码重新构建Master为v0.2.17，启动前活动0，Master/Mongo均healthy，Mongo原容器未重建。1用户、5爬虫、9任务、结果聚合24、活动0，users/tasks/spiders/tokens/schedules/两类数据源集合完整排序文档摘要、Mongo默认结果内容及物理集合名称、JWT密钥和节点固定配置均不变，4节点（1在线/3离线）保留。未登录生产账号、创建/运行生产爬虫、改授权、令牌或结果保存配置。节点心跳照常变化，不声称数据库完全零写入。
- 镜像sha256:38471fc3ffa7dc7f99131dc4da062a02aab5242888b8b549a5286c912a4d6235；后端二进制SHA256仍是779a7533ad40798f439a88332f1d6718122a34a6ea8400300e7ff9016e35a7dd，与0.2.16逐字一致。HTTP入口、/assets/index-bb0dfe67.js（SHA256 7e0471acfa3a5f240a300304ded83801cc0af611a8d3f0c664abf980a734d7cf）及/assets/index-8c24fe3d.css与本机发布副本完全一致；正式包不含旧“平台SDK预设目标”文案、隔离fixture标记或应用source map，health和版本正常，匿名令牌/连接context/Skill/参数说明接口仍401。
- 离线镜像包已刷新为333671424字节、0600、仍只有crawlablite:local与crawlablite-mongo:4.2两个运行标签；保留crawlablite:before-create-run-clarity-20261019和23项服务器原始源码回退包。249项发布文件及1670项受保护源码完成摘要核对，后补验证记录以final-source清单为准。新测试IAB标签关闭、视口重置、5183监听退出；没有代替用户上传代码、配置SQL、接入SDK或运行生产任务。

## 2026-10-19：0.2.18 创建建档与运行执行分开

- 单个创建改为蓝灰色右侧全高抽屉：项目资料/描述在前，默认启动配置在后；辅助侧栏明确“本次只创建，不启动任务”并说明后续上传代码、环境准备和手动运行。窄屏使用全宽抽屉，隐藏辅助侧栏但保留不运行说明。正文独立滚动，创建按钮固定底部；批量和编辑仍走原入口。
- 运行保持绿色居中确认弹窗，新增执行图标/用途标题和深色启动命令块，突出本次参数；不展示项目资料表单。运行设置展开后只让正文滚动，底栏仍可见。默认值、预设、只读参数帮助、结果名称/保存、原必填与防重复提交均不改。
- 17组前端回归与正式Vite构建通过，含新增布局/用途语义用例、真实命名助手、预设/参数说明、令牌、共同管理、SDK/结果和表宽回归。3个相关组件的完整业务脚本归一化后与0.2.17原始快照逐字相同。13项原始文件快照、1683项受保护源码和独立回归测试已保存。原deep CSS与大bundle警告仍在，不声称全量TypeScript检查或性能提升。
- IAB隔离内存adapter验收真实组件：空必填不提交；创建仅一次POST /spiders，手工结果名改爬虫名后仍保留。另一次显式运行才发POST /spiders/:id/run，传--limit 9；重新打开运行仍带创建时--limit 7，无PUT/DELETE，也没有自动运行。批量首次切换选中批量，返回单个为新抽屉，Escape可取消。桌面1280×720创建为右贴边860px全高，运行为700px居中；375×812创建为全宽抽屉、运行仍有四周留白，均无正文横溢且底栏可见。展开运行设置有独立滚动。截图/请求全部为隔离演示，不是生产登录或真实采集。
- 浏览器仅一次故意空表校验触发既有useForm console.error(Object)；未据此修改原通用业务脚本，也不宣称完整无障碍验收或零警告。证据在artifacts/create-run-distinct-20261019；后端/SDK/ACL不改。
- Debian部署预检为健康0.2.17，13项待改和1683项受保护源码逐字匹配。磁盘剩余约836MiB，未清理镜像、构建缓存或数据卷；上一版333671424字节离线tar经完整压缩/解压SHA256核对后保留到本机同名证据目录，再移除服务器精确旧包，腾出后续构建/新离线包空间。Docker镜像ID与导出包config摘要不是同一层级，先前错误的相等断言在任何包写入/删除前停止；修正为核对config引用摘要、实际镜像ID及完整config/rootfs一致，再执行备份。源码、运行镜像和业务数据均未因此改动。后续部署与数据保全另附。
- Debian已从同步源码构建并只重建Master为v0.2.18，启动前活动任务0，Master/Mongo均healthy；原Mongo容器和数据卷未重建。1用户、5爬虫、9任务、结果聚合24、活动0，users/tasks/spiders/tokens/schedules/两类数据源完整排序文档摘要、Mongo默认结果内容与物理集合名称、JWT密钥及节点固定配置均不变；4节点（1在线/3离线）保留。未登录生产账号、创建或运行生产爬虫、修改授权、令牌或存储配置，正常心跳不计作数据保全失败。
- 运行镜像sha256:abe6bbb03a177c9d391ca21542527f15af429b3af0ee20505073edfedd8eefee，后端二进制SHA256仍779a7533ad40798f439a88332f1d6718122a34a6ea8400300e7ff9016e35a7dd，与0.2.17逐字一致。HTTP入口与/assets/index-c165db67.js、/assets/index-b37ee26a.css全部和本机发布副本逐字匹配；JS SHA256 cdd8d899319fffd087400cff5289618f0ec6d261fd060f411602abb8ba154c3d。正式包不含隔离fixture标记、旧SDK目标文案或应用source map；health/版本正常，匿名令牌/context/Skill/参数说明接口仍401。
- 新离线包333676032字节、0600、仅crawlablite:local和crawlablite-mongo:4.2两个运行标签。保留crawlablite:before-create-run-distinct-20261019、13项服务器原始源码回退包及本机已核对的上一版离线包；237项发布文件、1683项受保护源码和最终后补验证记录以final-source清单核对。隔离IAB标签已关闭，视口重置，5184监听退出。截图不是生产登录验收，也没有代替用户上传代码、接入SDK或启动生产采集。


## Python 多虚拟环境（2026-10-19，0.2.19）

- 已实现真实节点环境管理：创建多个venv、编辑环境配置、安装包/版本约束、异步状态与结束日志、检查库清单、受保护的精确删除。新建和已有爬虫可绑定环境；默认共享Python兼容旧行为，不自动改动已有爬虫。
- requirements扫描与安装分开：只读 `requirements*.txt`，支持项目内 `-r`/`-c`；路径、符号链接、引用循环和大小有界限，安装重新校验所有引用内容摘要，用冻结清单传给环境节点。管理员确认安装，未保存的环境选择禁止安装；不会启动爬虫。
- 18组前端回归通过，真实SFC编译与响应式状态校验覆盖GET-only扫描、保存目标、过期响应、取消/重复提交、管理员权限、异步任务和创建绑定。Vite生产构建成功；发布副本无`.map`。沿用的 `/deep/`、CSS压缩和大chunk警告未冒称修复。
- Linux实际venv/pip测试通过：两个隔离环境，测试自建纯Python wheel仅装入A，B不可导入，执行锁阻止改依赖，删除限定目标。Windows仅编译及可运行单元测试，未据此宣称Windows原生环境运行已验收。
- 真实JWT/路由/Mongo控制器测试使用专用空数据库，验证普通账号/创建者ACL、管理员修改、租约单次领取与幂等回报、私有字段不外泄、过期requirements 409、活动任务阻止、失败检查修复、旧PUT保留绑定、显式清空和引用删除保护。
- 完整隔离Master+Worker实际创建环境并离线安装SDK；两个节点分别通过扫描清单安装测试wheel，运行测试采集器，检查实际`sys.executable`、节点、任务快照、导入和各1条SDK结果。另验证指定库安装、SDK约束冲突失败后检查、A/B及内置Python不串库、活动任务409、取消清理、绑定变更不改旧任务而新任务使用新绑定。
- 删除并重建隔离Master/Worker容器，复用各自测试专用元数据/工作区卷，节点ID、venv和库保留；再次真实执行SDK任务成功。结束删除且检查所有测试容器和测试卷，无生产目录挂载，也未运行用户现有爬虫。
- 浏览器使用真实路由与组件、内存适配器和明确“隔离验收”标记。验证新建、取消安装不发POST、确认目标、requirements安装、未保存选择禁用及运行窗口只读环境说明。375px环境弹窗底部可见；面板窄屏在收起全局侧栏后验收，未将原有展开导航遮挡问题写成全站移动端修复。控制台留存既有i18n警告，不宣称零警告。
- 初期夹具补齐软件索引Content-Type、回环端口TIME_WAIT兼容及既有日志API必需页码后从空DB/独立卷重跑，未为迁就测试改动生产日志接口或数据。失败记录与成功结果分别保留；实际验收结果以 `artifacts/python-environments-20261019/runtime-result.json` 和分组日志为准。
- 环境随节点元数据持久化，使用节点已安装的基础解释器，不自动下载任意Python版本。venv只隔离依赖，不是进程安全沙箱；安装失败可能部分更新，日志不是实时pip终端。详见 `docs/PYTHON-ENVIRONMENTS.md`。

### 本轮发布的磁盘事件与恢复

最终镜像重建再次生成Go对象缓存，耗尽原本余量不足的19GB系统盘；环境创建被256MiB预检拒绝，生产Mongo因`No space left on device`退出，健康接口短暂503。停止发布后仅按已验证的精确BuildKit ID清理本项目可重建对象缓存和可重新下载的模块缓存，再重启原Mongo容器。未删除/修复数据库文件、未重建数据库容器、未更换密钥或改动其他服务；恢复健康200后，重新比较原用户/任务/爬虫/令牌/计划/数据源/结果/节点配置/集合名及JWT摘要，全部保持原值。失败记录按attempt单独保留，最终候选镜像不再重建，需在清理后的空夹具上复测通过才发布。

本轮发布脚本增加导出前1GiB余量检查；重放冷缓存构建的前置空间改为3GiB，不再把暖缓存的小余量当作冷构建预算。建议正式环境扩容，或在独立构建机完成镜像再导入。256MiB是依赖安装的最低预检，不代表足以安装任意大型库。

## 项目依赖页与安装控制台（2026-10-20，0.2.20）

- 旧页面只请求未注册的 `/env/deps/spiders/:id`（当前运行返回404）；“无依赖类型”时按钮已禁用，不会创建安装操作。替换为现有 Python 虚拟环境 / requirements 安装入口，扫描、安装和运行分开。
- `node tools/test_dependency_console.cjs` 验证真实SFC的排队/执行/失败、日志更新、跟随与暂停、断线保留日志及GET重试、不重复提交、最近操作恢复、目标切换、过期响应/卸载隔离、纯文本输出；与既有前端分组一并回归。旧Header测试桩补齐既有路由/路径工具依赖，未修改Header产品代码。
- `go test ./core/pythonenv` 的进度测试覆盖64KiB尾部、UTF-8跨写入、非阻塞输出、取消并回收上报协程、单调序号与静默心跳。控制器集成测试仅允许指定回环Mongo夹具，覆盖节点认证/租约、运行中可读日志、乱序、超限、结束后拒绝进度覆盖及旧节点结束日志兼容。
- 真实Linux/Docker验收入口 `tools/test_dependency_console_runtime.py`；使用独立回环端口、专用数据库/容器/卷及自制测试wheel，刻意延迟下载验证“仍在安装时”已可读取pip日志和心跳，再验证成功/缺包失败、主节点与Worker执行、SDK入库、环境隔离和容器重建。生产爬虫与现有用户环境不参与测试。
- 本机交叉构建保持Linux/amd64、CGO开启并验证SQLite查询，避免低磁盘服务器重建Go缓存；沿用已验收的0.2.19基础运行镜像。正式部署须核对候选镜像与运行验收的image_id相同，用户环境文件、Mongo管理记录、结果、密钥与节点身份保持不变，导出离线包时继续保留可回退镜像。
- 详细结果、截图与hash记录集中在 `artifacts/dependency-console-20261020/`；界面隔离演示数据不作为真实pip成功的证据。

## 环境 / 项目依赖职责整理（2026-10-20，0.2.21）

- `node tools/test_dependency_roles.cjs` 验证真实SFC与侧栏配置：设置模式不能扫描/安装，项目模式保留原安装流程，不再有重复的完整库列表；详情链接精确定位、无效/删除目标无回退、URL切换/忙碌/过期响应保护、全局完整库清单保持可用、旧路由保留。
- 继续执行既有环境安装/实时控制台和其他前端回归分组。浏览器使用真实应用/路由/Store与显式隔离数据，检查三个入口职责、选定环境跳转、安装控制台及窄屏；隔离演示不作为真实pip安装证据。
- 本次业务后端与安装执行器不改动，UI候选镜像复用已通过真实Linux/Master/Worker/pip/SDK验收的0.2.20后端。发布须验证后端sha256完全一致、原用户环境/任务/数据/密钥不变、候选来源正确，且离线包包含新UI。证据集中在 `artifacts/dependency-roles-20261020/`。
