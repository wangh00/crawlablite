# Crawlablite 变更记录

当前发布号以 [VERSION](VERSION) 为准；历史段落中的部署方式和验证状态仅代表当时。当前使用说明见 [README](README.md)。

## 未发布

- 统一二级弹窗的遮罩层级、标题、窗口宽度和滚动方式；数据源表单在窄屏改为单列，保存按钮保持可见。
- 点击窗外可关闭普通弹窗和抽屉；编辑过的表单关闭前确认，提交和连接测试期间防止误关。

## 0.2.33（2026-12-03）

- 定时任务详情显示下次触发、最近入队结果和关联任务；新建及编辑窗口收敛为基本字段、常用时间与可折叠高级设置，Cron 使用服务端预览。
- 修复 Master 重启未恢复已启用 Cron 条目、重复启用或修改计划时可能保留多个条目的问题；不补跑停机期间的计划。

- 年鉴批量结果页显示逐文件的成功、待复核、失败和下一步；待复核不导出 XLSX，ZIP 结构与唯一处理清单不变。
- 统一版本与部署说明，增加年鉴及本地项目同步的本地发布前检查。

## 已发布变更（按日期）

- 2026-12-02：网页本地项目同步改成三步流程，保留冲突检测、备份和回滚。
- 2026-11-18：年鉴支持横纵续表、带数据的父级汇总行及可追溯的解析说明。批量保留目录、输出唯一清单。
- 2026-11-17：年鉴支持 Excel 默认密码的旧 XLS、文本数字和双语单位识别。

## 早期版本记录

## 2026-10-08 命名与部署决策

- 产品名称 `crawlablite`；本地源码目录及 Debian 目录名为用户指定的 `crawltablite`，服务器路径 `/root/crawltablite`。
- Compose project 固定为 `crawlablite`，主镜像 `crawlablite:local`、数据库镜像 `crawlablite-mongo:4.2`；容器自动命名 `crawlablite-master-1`、`crawlablite-mongo-1`，扩展 Worker 使用相同前缀。
- 管理数据库改为 `crawlablite`，新数据卷与网络均使用 `crawlablite` 前缀；迁移保留原项目、爬虫、账号、节点身份和代码文件。
- 内部 Go 模块命名空间 `crawlablite.local/*`，全部解析到本仓库；服务器配置环境前缀 `CRAWLABLITE_`，节点 metadata 使用 `/root/.crawlablite`。
- 不再依赖 `crawlab-base`。Python 在 `/opt/crawlablite/venv`，Node.js 由官方 Node 镜像提供。Java、PHP、SeaweedFS 不包含在新运行镜像中；爬虫特定依赖不自动从旧容器复制，请维护 requirements.txt/package.json。
- 2026-10-09 起内置独立 `crawlablite-sdk`，仅支持 `from crawlablite import ...` 和 CRAWLABLITE_* 任务变量，不安装原 SDK，不提供旧导入/环境兼容；gRPC 协议沿用本仓库定义。
- 第三方库名、许可证及来源记录保留，独立维护不意味着抹去源代码来源。
- 本地通过安全复制建立新目录后，旧源码已移入 artifacts/legacy-local-source；根目录不再存在 crawltabV2。服务器旧容器和本项目旧镜像已移除；旧数据卷和迁移归档仅离线保留用于回滚，新部署不引用旧卷。

## UI 体验（2026-10-09）

- 左栏统一黑底白字，白色选中文字及标记；保留原菜单、折叠和权限行为。
- 栏目页面及详情子页使用共享 RouteMotion 淡入/短位移动效；按路由记录而非 fullPath 生成动画 key，避免筛选参数、实体 ID 或子页切换额外销毁父级表单/编辑器。
- 原运行/创建等弹窗统一面板缩放与遮罩淡入淡出，去掉共享 Dialog 关闭时提前加 hidden 的行为，保留原确认/取消事件。
- 按钮、输入框、下拉、提示和弹窗圆角统一；悬停/按压轻反馈，保留禁用、加载、危险按钮语义与键盘焦点标记。
- 使用 Vue/CSS 及现有 Element Plus，不新增动画依赖、轮询或后台服务；系统 prefers-reduced-motion 时减少装饰动效，功能性加载指示仍保留。
- 调整参数在 frontend/src/styles/variables.scss，公共效果在 experience.scss；此次不改调度、日志、入库和预估进度占位逻辑。

首次挂载前等待基础样式和主题样式加载，避免工具栏把未应用样式时的高度缓存成大块留白。

## Python 结果 SDK（2026-10-09）

镜像已内置本仓库 `sdk/python` 的 `crawlablite-sdk==0.1.0`。新爬虫只需要：

```python
from crawlablite import save_item, save_items
save_item({"title": "示例"})
save_items([{"title": "第一条"}, {"title": "第二条"}])
```

在爬虫表单填写独立结果集名称（如 `results_news`），上传代码，执行 `python -u main.py`，然后在任务“数据”或爬虫“数据”页查看。直接打印字典仍然只产生日志，不自动入库。默认结果保存在平台 MongoDB 的同名集合，`_tid` 由 Master 强制关联；读写均按 `col_name` 路由，不依赖旧 `col_id`。禁止使用平台元数据集合名作为结果集。

结果 SDK 等待 Master 写入确认后返回条数，错误明确抛出；没有自动重试、跨批事务或全局去重，不得盲目重试超时批次。SDK0.3.0新增独立的可选进度，不改变结果确认协议。仅有官方Python SDK，Node.js爬虫仍可运行，JS保存SDK尚未开发。自建虚拟环境需在所选解释器中安装SDK。完整约束、Scrapy配置与测试见 [SDK README](sdk/python/README.md)，结果示例见 `examples/sdk-demo/main.py`。


## 首页统计（2026-10-09 修复）

结果数、日趋势和任务分布使用 V2 的 created_ts，最近 30 天窗口在每次请求时滚动计算；按日聚合采用 Asia/Shanghai。保留原范围：结果统计为最近 30 天，其他总览卡片沿用全量计数。统计来自平台任务/任务统计记录，不会自动统计爬虫直接写到外部数据库的数据。此修复不变更采集结果、任务记录或 SDK 写入协议。


## 自定义结果数据库（2026-10-09）

“数据源”支持添加 MySQL / PostgreSQL 的主机、端口、数据库、账号和 TLS 设置，并测试连接；默认 MongoDB 无需添加。爬虫详情 → 数据 → 设置入库，选择数据源和结果表名，然后运行新任务。SDK 调用不变，仍由 Master 统一入库；爬虫直接写库不受接管。

SQL 第一版为固定 envelope 表（业务记录保存在 data JSON/JSONB），不是自动把业务字段展开成关系列。每批 SQL 写入事务提交后才确认成功；任务记录目标快照，切换配置不会搬运数据。SQL 结果页支持任务/爬虫查询与分页，旧 Mongo CSV 导出、元数据推断和去重不在 SQL 第一版范围内，相关按钮隐藏。

平台不自动创建数据库，只可按配置创建专用结果表。管理信息和加密后的数据源配置保存在 MongoDB；密码 AES-GCM 加密密钥在 Master 的持久化 metadata 卷内，搬迁必须保留该卷/密钥。配置、权限、备份和功能边界见 `docs/RESULT-SINKS.md`。


### 节点列表（0.2.7）

默认展示当前在线节点；勾选“显示离线/历史节点”查看历史注册记录。`bash start.sh 0` 不会清空历史节点，也不屏蔽其他机器的在线 Worker。仅显示 Master 是本机没有额外 Worker 时的正常情况，Master 仍可执行爬虫。详见 [运维说明](docs/OPERATIONS.md)。


## 0.2.8 简约界面

- 正式前端采用浅色中性底、低饱和绿色操作、圆润按钮和轻量面板；保留已有页面切换/弹窗动效与减少动态效果设置。左栏继续使用原来的黑底白字、栏目文本与真实路由，不引入原版对照或演示账号。
- 爬虫列表增加清晰标题、描述摘要、采集条数和运行次数；原完整统计、描述和创建/更新时间可通过自定义列查看。运行/查看/上传文件/查看数据/删除仍为独立图标按钮，悬停说明，权限和真实操作入口不变。
- 原运行弹窗重排为命令、参数、预设和高级选项，保留节点/标签、优先级、超时、argv、原启动API。结果目标仅展示当前配置，不会自动改变数据库或替代爬虫保存数据。
- 登录、数据存储、创建者权限、任务日志、定时计划与启动方式不变。预览中的内存数据、模拟运行、对照切换未接入正式应用。小内存部署的预编译UI路径为 `deployment/frontend-v0.2.24/`。

## 0.2.9 爬虫列表宽度修复

爬虫名称列自适应填满剩余空间；操作按钮仍独立显示并固定右侧。窄窗口下保留列的最小宽度，表格内部横向滚动，不压缩按钮。公共表格默认布局不变，只有爬虫列表启用自适应。启动方式、存储和权限不变。

## 0.2.10 主页与爬虫标题

爬虫名称使用15px粗体，描述保持12px。主页统一为中性统计卡片、双轴采集趋势与状态/节点/爬虫任务分布；新增手动刷新和空数据/加载失败状态，失败时保留上次完整快照。概况中的资源及任务数是全部记录，结果卡片与趋势/任务分布明确标注近30天，统计API及其后端口径未变。分布条是任务数量占比，不是执行进度或ETA。左栏、列表操作、权限、保存数据和启动流程不变。


## 0.2.11 爬虫共同管理

爬虫列表名称旁和详情操作栏的“共同管理成员”按钮，可由创建者或管理员选择普通用户并保存授权。共同管理成员能维护代码/配置与文件、运行/停止任务、管理关联定时任务、查看日志和结果，并可删除爬虫、结果记录、清空或删除结果表。授权只作用于指定爬虫及其关联资源，不开放用户管理、全局设置或其他爬虫。

新增或移除成员仍只允许创建者/管理员；共同管理成员只能查看名单。移除后保存即撤销后续访问，但不会自动停止已运行任务或删除定时计划。并发修改名单会提示重新加载，不覆盖另一会话的授权。删除保护、共享表/历史任务归属和未知归属数据检查、表名二次确认仍有效。共用表必须具备全部关联爬虫的管理权限才能整表操作。

旧爬虫默认没有共同管理成员，创建者和管理员原权限不变；不轮换登录密钥、不修改账号密码。完整接口与验证边界见 [共同管理说明](docs/SPIDER-COLLABORATION.md)。


## 0.2.12 用户列表宽度

用户表格填满面板，用户名与邮箱均为弹性列（最小180px），角色150px、操作200px保持固定。窄窗只在表格内部横向滚动，右侧操作保持可用；保留搜索、分页、列自定义、管理员保护和原请求/权限逻辑。只有用户列表启用自适应，不改公共表格默认行为。

## 0.2.13 参数识别

运行弹窗的“参数识别”自动只读扫描当前 Python 入口中的 `argparse.add_argument()`，展开查看作用、默认值/来源、必填状态、类型及可选值。不会运行脚本、自动填入参数、保存预设或启动任务；动态内容明确标为无法静态确定，识别失败仍可手动运行。支持和限制见 [参数识别说明](docs/ARGPARSE-HINTS.md)。

## 0.2.14 运行弹窗精简

运行窗口以“执行命令”和“本次参数”为主；参数框旁的“使用预设”把已保存模板填入当前参数，不是额外传入一套参数。“保存为预设/管理预设”按需展开，保留更新、删除、恢复默认和版本冲突保护；预设名称输入回车不会误启动爬虫。参数说明有结果才展开，未识别到参数时只显示一行提示。原运行API、argv、超时、节点/优先级和结果目标不变。


## 0.2.15 API令牌与Skill

- 新令牌采用独立随机凭证，数据库仅保存SHA256摘要；完整值只在创建响应中显示一次。默认30天（可选1..365天）、运行任务权限，支持只读/运行/爬虫管理/管理员显式平台管理及最多100个限定爬虫。权限与当前账号/共同管理权限取交集，API令牌不能读取或创建其他令牌，也不开放全局导出作业（结果使用具体任务游标读取）。运行档位不可替换执行命令；改命令需爬虫管理或平台管理权限。
- 令牌页显示掩码标识、权限、限定数量、有效/过期/撤销状态、到期时间和最近使用（最多每分钟更新一次）。撤销影响后续请求，不自动停止已启动的任务；修改密码使该账号API令牌失效。期限、权限不能原地扩大，需创建替代令牌。
- 升级时将仍在数据库中的旧JWT令牌转为摘要，并从首次迁移开始提供90天兼容期，不轮换原JWT密钥或重置账号密码，已有账号时也不会因管理员改名额外创建默认管理员；保留原凭证的使用方式。旧令牌可能与旧会话或其他旧令牌同值，撤销会连带使相同值失效。兼容令牌保留原账号权限，应尽快替换为新令牌。撤销行保留为拒绝旧JWT回退的凭证墓碑，不要手工删除。
- 升级前已经删除、数据库没有记录的旧JWT与旧登录会话无法区分，不能追溯撤销；若要整体清除这类历史凭证，需另行显式授权轮换签名密钥并重新登录。本次没有执行密钥轮换。新登录JWT带独立随机标识，避免与新API凭证混用；本次未把登录会话改成API令牌或强制登出。
- 限定爬虫令牌的管理员读结果也按关联任务隔离；为避免共用表越界，它不能整表清空/DROP。该范围是HTTP访问边界，不是任意爬虫代码/共享节点的安全沙箱；节点、文件执行、基础设施隔离仍需部署层保障。
- 令牌页“连接Skill”可下载仅含SKILL.md和标准库client.py的包，并提供安全输入令牌、设置环境变量及check的步骤；不会自动改AI工具配置或安装全局Skill。下载接口为GET /api/integrations/skill；只读身份/权限检查为GET /api/integrations/context。
- Skill新增check、hints和presets。默认run不再覆盖已保存参数/命令/节点；显式--args '[]'清空参数。--preset精确名称或ID只应用参数和超时，显式输入可覆盖，但不回写预设。hints只是静态argparse声明提示，不执行代码或填参。写操作仍需--yes，不自动重试。
- 服务端支持原Authorization裸令牌及Bearer形式。生产仍是既有HTTP部署；跨不可信网络使用令牌前应部署HTTPS。本次不修改TLS、Mongo版本、账号密码、任务/结果数据或集群密钥。


## 已有爬虫接入改造 Skill

需要让 AI 将其他已有爬虫接入平台时，使用独立的 [crawlablite-adapt Skill](skills/crawlablite-adapt/SKILL.md)；人或不支持 Skill 的 AI 可直接阅读其中的 [爬虫接入与改造规范](skills/crawlablite-adapt/references/adaptation-guide.md)。涵盖运行/结果接入、参数、SDK、Scrapy/异步/非Python边界、可选进度和分层验收。[可选任务进度契约](skills/crawlablite-adapt/references/progress-adaptation.md) 定义与语言、框架及存储无关的v1快照和新开发API/SDK0.3.0，指导AI核验真实能力后按需适配；源码实现不代表服务器/用户环境已升级，也不代表目标服务已经展示进度。它不依赖平台管理令牌，也不会自动部署或启动采集；现有 crawlablite-control 仍仅负责平台操作。此处是项目内可移植Skill源文件，不代表已安装到AI全局目录；现有页面“连接Skill”下载仍为控制Skill，不会自动包含本包。

## 0.2.16 运行面板与平台结果说明

- “运行”弹窗区分本次参数、预设、参数说明和执行摘要；高级选项收起时仍显示实际节点范围、优先级与超时。完整 SDK 目标独立展示，长名称可换行，页脚保持可见。
- 列表计数明确为“平台结果”：已知零值仍为0，缺少统计显示—。结果页说明自行写库的数据需查询原存储；入库识别或用户标记不会关闭SDK，也不会隐藏已有平台结果。
- 配置名称不等于已经建表，填写名称不会单独创建 MongoDB 结果集合。任务页区分目标快照与旧任务的兼容查询目标。本轮不新增存储模式，不改变运行参数、SDK保存、接口或权限，也不调整新建爬虫页面。

## 0.2.17 创建与参数层次

- 单个创建按基本信息、启动配置、结果保存分组；手动结果集名称不再必填，留空仍保存安全的自动名称以兼容现有任务执行，不代表关闭SDK或增加了存储模式。不提交平台结果，不会因此创建MongoDB结果集合。手填/选择的名称不会随爬虫改名覆盖，已有爬虫编辑同样保留原结果名。
- 运行弹窗突出启动命令与本次参数，常用参数和只读参数帮助按需展开，保存位置收进运行设置。旧“平台SDK预设目标”改称“平台结果保存位置”；它不是另一套运行参数，也不会接管原项目的写库逻辑。
- 结果数据优先展示，清空/删表等管理操作按需展开，只读用户不展示不可用的删除按钮。原接口、默认运行配置、参数载荷、SDK及权限保持不变；批量/编辑入口保留。

## 0.2.18 区分创建与运行

- **创建是建档**：单个创建改为蓝灰色右侧抽屉，项目资料和描述在前，保存默认启动配置在后；侧栏说明创建后的上传、依赖准备和手动运行步骤，并明确“本次只创建，不启动任务”。窄屏收为全宽抽屉，创建按钮固定在底部。
- **运行是执行**：保留绿色居中确认弹窗，以执行图标、命令块和本次参数为主，不混入项目资料；修改仍只影响本次执行，不回写默认配置。
- 本轮仅改布局和说明，原必填校验、结果名称、批量/编辑入口、运行载荷、参数预设、只读说明、SDK及权限不变，无数据库迁移。


## 0.2.19 Python虚拟环境

环境依赖 → Python 已接入真实的多环境管理、指定库安装与任务日志。创建爬虫或修改配置可绑定就绪环境，上传后手动扫描 requirements 并安装。默认共享环境保持兼容；安装不会自动运行爬虫。节点绑定、权限、清单边界、持久化和回退限制见 [Python环境说明](docs/PYTHON-ENVIRONMENTS.md)。

## 0.2.20 项目依赖与安装控制台

- 爬虫详情“依赖”页统一使用虚拟环境安装器，不再调用失效的旧 `/env/deps/spiders` 接口。选择环境后先保存配置，再显式扫描 `requirements*.txt`、确认安装；不自动运行爬虫。
- 该页与“环境依赖 → Python”共用只读控制台，显示排队、阶段、节点上报时间及持续更新的 stdout/stderr；离开或刷新页面可恢复所选环境最近一次操作。日志保留最后64KiB，截断时明确提示。
- 节点和前端约每2秒同步/读取一次；这是日志轮询，不是可输入命令的Shell，不提供虚假百分比。旧节点只能回传结束日志时会明确提示。断开读取不取消或重复后台安装，点击“重试读取”即可。
- 完整流程与限制见 [PYTHON-ENVIRONMENTS.md](docs/PYTHON-ENVIRONMENTS.md)。更新前仍须等待爬虫及环境操作结束，保留原Mongo、元数据和虚拟环境目录。

## 0.2.21 环境与项目依赖分工

- 侧边栏“Python 环境”是环境资源管理入口：创建、删除、手动装指定库、完整库清单。移除多余的“设置 / Python”二级菜单，旧设置及依赖地址仍保留兼容；不再展示未接通的旧Node.js安装入口。
- 爬虫“项目依赖”仅保留使用环境摘要、显式扫描/安装 requirements 和只读进度，不再重复完整库列表。创建/概览只选择并保存环境，引导到项目依赖页安装。
- “查看环境详情”带环境ID跳到对应环境；目标不存在时明确提示，不悄悄改选其他环境。共享环境最近日志仍复用原控制台，并说明可能来自其他爬虫或环境页。
- 本次为UI整理，未改变安装接口、解释器选择、任务调度或持久化位置。低磁盘增量发布可使用 `runtime-prebuilt-ui`，显式指定已验收的基础镜像；不重建Go或重新安装Python库。完整源码构建方式保持原样。

---

# Crawlab 上游历史

# 0.6.0 (TBC)

(TBC)

# 0.5.1 (2020-07-31)

### 功能 / 优化
- **加入错误详情信息**.
- **加入 Golang 编程语言支持**.
- **加入 Chrome Driver 和 Firefox 的 Web Driver 安装脚本**.
- **支持系统任务**. "系统任务"跟普通爬虫任务相似，允许用户查看诸如安装语言之类的任务日志.
- **将安装语言从 RPC 更改为系统任务**.

### Bug 修复
- **修复在爬虫市场中第一次下载爬虫时会报500错误**. [#808](https://github.com/crawlab-team/crawlab/issues/808)
- **修复一部分翻译问题**.
- **修复任务详情 500 错误**. [#810](https://github.com/crawlab-team/crawlab/issues/810)
- **修复密码重置问题**. [#811](https://github.com/crawlab-team/crawlab/issues/811)
- **修复无法下载 CSV 问题**. [#812](https://github.com/crawlab-team/crawlab/issues/812)
- **修复无法安装 Node.js 问题**. [#813](https://github.com/crawlab-team/crawlab/issues/813)
- **修复批量添加定时任务时默认为禁用问题**. [#814](https://github.com/crawlab-team/crawlab/issues/814)

# 0.5.0 (2020-07-19)
### 功能 / 优化
- **爬虫市场**. 允许用户下载开源爬虫到 Crawlab.
- **批量操作**. 允许用户与 Crawlab 批量交互，例如批量运行任务、批量删除爬虫等等.
- **迁移 MongoDB 驱动器至 `MongoDriver`**.
- **重构优化节点逻辑代码**.
- **更改默认 `task.workers` 至 16**.
- **更改默认 nginx `client_max_body_size` 为 200m**.
- **支持写日志到 ElasticSearch**.
- **在 Scrapy 页面展示错误详情**.
- **删除挑战页面**.
- **将反馈、免责声明页面移动到顶部**.

### Bug 修复
- **修复由于 TTL 索引未创建导致的日志不过期问题**.
- **设置默认日志过期时间为 1 天**.
- **`task_id` 索引没有创建**.
- **`docker-compose.yml` 修复**.
- **修复 404 页面**.
- **修复无法先创建工作节点问题**.

# 0.4.10 (2020-04-21)
### 功能 / 优化
- **优化日志管理**. 集中化管理日志，储存在 MongoDB，减少对 PubSub 的依赖，允许日志异常检测.
- **自动安装依赖**. 允许从 `requirements.txt` 和 `package.json` 自动安装依赖.
- **API Token**. 允许用户生成 API Token，并利用它们来集成到自己的系统中.
- **Web Hook**. 当任务开始或结束时，触发 Web Hook http 请求到预定义好的 URL.
- **自动生成结果集**. 如果没有设置，自动设置结果集为 `results_<spider_name>`.
- **优化项目列表**. 项目列表中不展示 "No Project".
- **升级 Node.js**. 将 Node.js 版本从 v8.12 升级到 v10.19.
- **定时任务增加运行按钮**. 允许用户在定时任务界面手动运行爬虫任务.

### Bug 修复
- **无法注册**. [#670](https://github.com/crawlab-team/crawlab/issues/670)
- **爬虫定时任务标签 Cron 表达式显示秒**. [#678](https://github.com/crawlab-team/crawlab/issues/678)
- **爬虫每日数据缺失**. [#684](https://github.com/crawlab-team/crawlab/issues/684)
- **结果数量未即时更新**. [#689](https://github.com/crawlab-team/crawlab/issues/689)

# 0.4.9 (2020-03-31)
### 功能 / 优化
- **挑战**. 用户可以完成不同的趣味挑战..
- **更高级的权限控制**. 更细化的权限管理，例如普通用户只能查看或管理自己的爬虫或项目，而管理用户可以查看或管理所有爬虫或项目.
- **反馈**. 允许用户发送反馈和评分给 Crawlab 开发组.
- **更好的主页指标**. 优化主页上的指标展示.
- **可配置爬虫转化为自定义爬虫**. 用户可以将自己的可配置爬虫转化为 Scrapy 自定义爬虫.
- **查看定时任务触发的任务**. 允许用户查看定时任务触发的任务. [#648](https://github.com/crawlab-team/crawlab/issues/648)
- **支持结果去重**. 允许用户配置结果去重. [#579](https://github.com/crawlab-team/crawlab/issues/579)
- **支持任务重试**. 允许任务重新触发历史任务.

### Bug 修复
- **无法注册**. [#670](https://github.com/crawlab-team/crawlab/issues/670)
- **CLI 无法在 Windows 上使用**. [#580](https://github.com/crawlab-team/crawlab/issues/580)
- **重新上传错误**. [#643](https://github.com/crawlab-team/crawlab/issues/643) [#640](https://github.com/crawlab-team/crawlab/issues/640)
- **上传丢失文件目录**. [#646](https://github.com/crawlab-team/crawlab/issues/646)
- **无法在爬虫定时任务标签中添加定时任务**.

# 0.4.8 (2020-03-11)
### 功能 / 优化
- **支持更多编程语言安装**. 现在用户可以安装或预装更多的编程语言，包括 Java、.Net Core、PHP.
- **安装 UI 优化**. 用户能够更好的查看和管理节点列表页的安装.
- **更多 Git 支持**. 允许用户查看 Git Commits 记录，并 Checkout 到相应 Commit.
- **支持用 Hostname 作为节点注册类型**. 用户可以将 hostname 作为节点的唯一识别号.
- **RPC 支持**. 加入 RPC 支持来更好的管理节点通信.
- **是否在主节点运行开关**. 用户可以决定是否在主节点运行，如果为否，则所有任务将在工作节点上运行.
- **默认禁用教程**.
- **加入相关文档侧边栏**.
- **加载页面优化**.

### Bug 修复
- **重复节点**. [#391](https://github.com/crawlab-team/crawlab/issues/391)
- **重复上传爬虫**. [#603](https://github.com/crawlab-team/crawlab/issues/603)
- **节点第三方模块安装失败导致 节点安装第三方部分无法使用**. [#609](https://github.com/crawlab-team/crawlab/issues/609)
- **离线节点也会创建任务**. [#622](https://github.com/crawlab-team/crawlab/issues/622)

# 0.4.7 (2020-02-24)
### 功能 / 优化
- **更好的支持 Scrapy**. 爬虫识别，`settings.py` 配置，日志级别选择，爬虫选择. [#435](https://github.com/crawlab-team/crawlab/issues/435)
- **Git 同步**. 允许用户将 Git 项目同步到 Crawlab.
- **长任务支持**. 用户可以添加长任务爬虫，这些爬虫可以跑长期运行的任务. [425](https://github.com/crawlab-team/crawlab/issues/425)
- **爬虫列表优化**. 分状态任务列数统计，任务列表详情弹出框，图例. [425](https://github.com/crawlab-team/crawlab/issues/425)
- **版本升级检测**. 检测最新版本，通知用户升级.
- **批量操作爬虫**. 允许用户批量运行/停止爬虫任务，以及批量删除爬虫.
- **复制爬虫**. 允许用户复制已存在爬虫来创建新爬虫.
- **微信群二维码**.

### Bug 修复
- **定时任务爬虫选择问题**. 字段不会随着爬虫变化而响应.
- **定时任务冲突问题**. 两个不同的爬虫设置定时任务，时间设置成相同的话，可能会有bug. [#515](https://github.com/crawlab-team/crawlab/issues/515) [#565](https://github.com/crawlab-team/crawlab/issues/565)
- **任务日志问题**. 在同一时间触发的不同任务可能会写入同一个日志文件. [#577](https://github.com/crawlab-team/crawlab/issues/577)
- **任务列表筛选选项不全**.

# 0.4.6 (2020-02-13)
### 功能 / 优化
- **Node.js SDK**. 用户可以将 SDK 应用到他们的 Node.js 爬虫中.
- **日志管理优化**. 日志搜索，错误高亮，自动滚动.
- **任务执行流程优化**. 允许用户在触发任务后跳转到该任务详情页.
- **任务展示优化**. 在爬虫详情页的最近任务表格中加入了“参数”列. [#295](https://github.com/crawlab-team/crawlab/issues/295)
- **爬虫列表优化**. 在爬虫列表页加入"更新时间"和"创建时间". [#505](https://github.com/crawlab-team/crawlab/issues/505)
- **页面加载占位器**. 

### Bug 修复
- **定时任务配置失去焦点**. [#519](https://github.com/crawlab-team/crawlab/issues/519)
- **无法用 CLI 工具上传爬虫**. [#524](https://github.com/crawlab-team/crawlab/issues/524)

# 0.4.5 (2020-02-03)
### 功能 / 优化
- **交互式教程**. 引导用户了解 Crawlab 的主要功能.
- **加入全局环境变量**. 可以设置全局环境变量，然后传入到所有爬虫程序中. [#177](https://github.com/crawlab-team/crawlab/issues/177)
- **项目**. 允许用户将爬虫关联到项目上. [#316](https://github.com/crawlab-team/crawlab/issues/316)
- **示例爬虫**. 当初始化时，自动加入示例爬虫. [#379](https://github.com/crawlab-team/crawlab/issues/379)
- **用户管理优化**. 限制管理用户的权限. [#456](https://github.com/crawlab-team/crawlab/issues/456)
- **设置页面优化**.
- **任务结果页面优化**.

### Bug 修复
- **无法找到爬虫文件错误**. [#485](https://github.com/crawlab-team/crawlab/issues/485)
- **点击删除按钮导致跳转**. [#480](https://github.com/crawlab-team/crawlab/issues/480)
- **无法在空爬虫里创建文件**. [#479](https://github.com/crawlab-team/crawlab/issues/479)
- **下载结果错误**. [#465](https://github.com/crawlab-team/crawlab/issues/465)
- **crawlab-sdk CLI 错误**. [#458](https://github.com/crawlab-team/crawlab/issues/458)
- **页面刷新问题**. [#441](https://github.com/crawlab-team/crawlab/issues/441)
- **结果不支持 JSON**. [#202](https://github.com/crawlab-team/crawlab/issues/202)
- **修复“删除爬虫后获取所有爬虫”错误**.
- **修复 i18n 警告**.

# 0.4.4 (2020-01-17)

### 功能 / 优化
- **邮件通知**. 允许用户发送邮件消息通知.
- **钉钉机器人通知**. 允许用户发送钉钉机器人消息通知.
- **企业微信机器人通知**. 允许用户发送企业微信机器人消息通知.
- **API 地址优化**. 在前端加入相对路径，因此用户不需要特别注明 `CRAWLAB_API_ADDRESS`.
- **SDK 兼容**. 允许用户通过 Crawlab SDK 与 Scrapy 或通用爬虫集成.
- **优化文件管理**. 加入树状文件侧边栏，让用户更方便的编辑文件.
- **高级定时任务 Cron**. 允许用户通过 Cron 可视化编辑器编辑定时任务.

### Bug 修复
- **`nil retuened` 错误**.
- **使用 HTTPS 出现的报错**.
- **无法在爬虫列表页运行可配置爬虫**.
- **上传爬虫文件缺少表单验证**.

# 0.4.3 (2020-01-07)

### 功能 / 优化
- **依赖安装**. 允许用户在平台 Web 界面安装/卸载依赖以及添加编程语言（暂时只有 Node.js）。
- **Docker 中预装编程语言**. 允许 Docker 用户通过设置 `CRAWLAB_SERVER_LANG_NODE` 为 `Y` 来预装 `Node.js` 环境.
- **在爬虫详情页添加定时任务列表**. 允许用户在爬虫详情页查看、添加、编辑定时任务. [#360](https://github.com/crawlab-team/crawlab/issues/360)
- **Cron 表达式与 Linux 一致**. 将表达式从 6 元素改为 5 元素，与 Linux 一致.
- **启用/禁用定时任务**. 允许用户启用/禁用定时任务. [#297](https://github.com/crawlab-team/crawlab/issues/297)
- **优化任务管理**. 允许用户批量删除任务. [#341](https://github.com/crawlab-team/crawlab/issues/341)
- **优化爬虫管理**. 允许用户在爬虫列表页对爬虫进行筛选和排序.
- **添加中文版 `CHANGELOG`**.
- **在顶部添加 Github 加星按钮**.

### Bug 修复
- **定时任务问题**. [#423](https://github.com/crawlab-team/crawlab/issues/423)
- **上传爬虫zip文件问题**. [#403](https://github.com/crawlab-team/crawlab/issues/403) [#407](https://github.com/crawlab-team/crawlab/issues/407)
- **因为网络原因导致崩溃**. [#340](https://github.com/crawlab-team/crawlab/issues/340)
- **定时任务无法正常运行**
- **定时任务列表列表错位问题**
- **刷新按钮跳转错误问题**

# 0.4.2 (2019-12-26)
### 功能 / 优化
- **免责声明**. 加入免责声明.
- **通过 API 获取版本号**. [#371](https://github.com/crawlab-team/crawlab/issues/371)
- **通过配置来允许用户注册**. [#346](https://github.com/crawlab-team/crawlab/issues/346)
- **允许添加新用户**.
- **更高级的文件管理**. 允许用户添加、编辑、重命名、删除代码文件. [#286](https://github.com/crawlab-team/crawlab/issues/286)
- **优化爬虫创建流程**. 允许用户在上传 zip 文件前创建空的自定义爬虫.
- **优化任务管理**. 允许用户通过选择条件过滤任务. [#341](https://github.com/crawlab-team/crawlab/issues/341)

### Bug 修复
- **重复节点**. [#391](https://github.com/crawlab-team/crawlab/issues/391)
- **"mongodb no reachable" 错误**. [#373](https://github.com/crawlab-team/crawlab/issues/373)

# 0.4.1 (2019-12-13)
### 功能 / 优化
- **Spiderfile 优化**. 将阶段由数组更换为字典. [#358](https://github.com/crawlab-team/crawlab/issues/358)
- **百度统计更新**.

### Bug 修复
- **无法展示定时任务**. [#353](https://github.com/crawlab-team/crawlab/issues/353)
- **重复节点注册**. [#334](https://github.com/crawlab-team/crawlab/issues/334)

# 0.4.0 (2019-12-06)
### 功能 / 优化
- **可配置爬虫**. 允许用户添加 `Spiderfile` 来配置抓取规则.
- **执行模式**. 允许用户选择 3 种任务执行模式: *所有节点*, *指定节点* and *随机*.

### Bug 修复
- **任务意外被杀死**. [#306](https://github.com/crawlab-team/crawlab/issues/306)
- **文档更正**. [#301](https://github.com/crawlab-team/crawlab/issues/258) [#301](https://github.com/crawlab-team/crawlab/issues/258)
- **直接部署与 Windows 不兼容**. [#288](https://github.com/crawlab-team/crawlab/issues/288)
- **日志文件丢失**. [#269](https://github.com/crawlab-team/crawlab/issues/269)

# 0.3.5 (2019-10-28)
### 功能 / 优化
- **优雅关闭**. [详情](https://github.com/crawlab-team/crawlab/commit/63fab3917b5a29fd9770f9f51f1572b9f0420385)
- **节点信息优化**. [详情](https://github.com/crawlab-team/crawlab/commit/973251a0fbe7a2184ac0da09e0404a17c736aee7)
- **将系统环境变量添加到任务**. [详情](https://github.com/crawlab-team/crawlab/commit/4ab4892471965d6342d30385578ca60dc51f8ad3)
- **自动刷新任务日志**. [详情](https://github.com/crawlab-team/crawlab/commit/4ab4892471965d6342d30385578ca60dc51f8ad3)
- **允许 HTTPS 部署**. [详情](https://github.com/crawlab-team/crawlab/commit/5d8f6f0c56768a6e58f5e46cbf5adff8c7819228)

### Bug 修复
- **定时任务中无法获取爬虫列表**. [详情](https://github.com/crawlab-team/crawlab/commit/311f72da19094e3fa05ab4af49812f58843d8d93)
- **无法获取工作节点信息**. [详情](https://github.com/crawlab-team/crawlab/commit/6af06efc17685a9e232e8c2b5fd819ec7d2d1674)
- **运行爬虫任务时无法选择节点**. [详情](https://github.com/crawlab-team/crawlab/commit/31f8e03234426e97aed9b0bce6a50562f957edad)
- **结果量很大时无法获取结果数量**. [#260](https://github.com/crawlab-team/crawlab/issues/260)
- **定时任务中的节点问题**. [#244](https://github.com/crawlab-team/crawlab/issues/244)


# 0.3.1 (2019-08-25)
### 功能 / 优化
- **Docker 镜像优化**. 将 Docker 镜像进一步分割成 alpine 镜像版本的 master、worker、frontendSplit docker further into master, worker, frontend.
- **单元测试**. 用单元测试覆盖部分后端代码.
- **前端优化**. 登录页、按钮大小、上传 UI 提示. 
- **更灵活的节点注册**. 允许用户传一个变量作为注册 key，而不是默认的 MAC 地址.

### Bug 修复
- **上传大爬虫文件错误**. 上传大爬虫文件时的内存崩溃问题. [#150](https://github.com/crawlab-team/crawlab/issues/150)
- **无法同步爬虫**. 通过提高写权限等级来修复同步爬虫文件时的问题. [#114](https://github.com/crawlab-team/crawlab/issues/114)
- **爬虫页问题**. 通过删除 `Site` 字段来修复. [#112](https://github.com/crawlab-team/crawlab/issues/112)
- **节点展示问题**. 当在多个机器上跑 Docker 容器时，节点无法正确展示. [#99](https://github.com/crawlab-team/crawlab/issues/99)

# 0.3.0 (2019-07-31)
### 功能 / 优化
- **Golang 后端**: 将后端由 Python 重构为 Golang，很大的提高了稳定性和性能.
- **节点网络图**: 节点拓扑图可视化.
- **节点系统信息**: 可以查看包括操作系统、CPU数量、可执行文件在内的系统信息.
- **节点监控改进**: 节点通过 Redis 来监控和注册.
- **文件管理**: 可以在线编辑爬虫文件，包括代码高亮.
- **登录页/注册页/用户管理**: 要求用户登录后才能使用 Crawlab, 允许用户注册和用户管理，有一些基于角色的鉴权机制.
- **自动部署爬虫**: 爬虫将被自动部署或同步到所有在线节点.
- **更小的 Docker 镜像**: 瘦身版 Docker 镜像，通过多阶段构建将 Docker 镜像大小从 1.3G 减小到 700M 左右.

### Bug 修复
- **节点状态**. 节点状态不会随着节点下线而更新. [#87](https://github.com/tikazyq/crawlab/issues/87) 
- **爬虫部署错误**. 通过自动爬虫部署来修复 [#83](https://github.com/tikazyq/crawlab/issues/83) 
- **节点无法显示**. 节点无法显示在线 [#81](https://github.com/tikazyq/crawlab/issues/81) 
- **定时任务无法工作**. 通过 Golang 后端修复 [#64](https://github.com/tikazyq/crawlab/issues/64) 
- **Flower 错误**. 通过 Golang 后端修复 [#57](https://github.com/tikazyq/crawlab/issues/57) 

# 0.2.4 (2019-07-07)
### 功能 / 优化
- **文档**: 更优和更详细的文档.
- **更好的 Crontab**: 通过 UI 界面生成 Cron 表达式.
- **更优的性能**: 从原生 flask 引擎 切换到 `gunicorn`. [#78](https://github.com/tikazyq/crawlab/issues/78)

### Bug 修复
- **删除爬虫**. 删除爬虫时不止在数据库中删除，还应该删除相关的文件夹、任务和定时任务. [#69](https://github.com/tikazyq/crawlab/issues/69)
- **MongoDB 授权**. 允许用户注明 `authenticationDatabase` 来连接 `mongodb`. [#68](https://github.com/tikazyq/crawlab/issues/68)
- **Windows 兼容性**. 加入 `eventlet` 到 `requirements.txt`. [#59](https://github.com/tikazyq/crawlab/issues/59)


# 0.2.3 (2019-06-12)
### 功能 / 优化
- **Docker**: 用户能够运行 Docker 镜像来加快部署.
- **CLI**: 允许用户通过命令行来执行 Crawlab 程序.
- **上传爬虫**: 允许用户上传自定义爬虫到 Crawlab.
- **预览时编辑字段**: 允许用户在可配置爬虫中预览数据时编辑字段.

### Bug 修复
- **爬虫分页**. 爬虫列表页中修复分页问题.

# 0.2.2 (2019-05-30)
### 功能 / 优化
- **自动抓取字段**: 在可配置爬虫列表页种自动抓取字段.
- **下载结果**: 允许下载结果为 CSV 文件.
- **百度统计**: 允许用户选择是否允许向百度统计发送统计数据.

### Bug 修复
- **结果页分页**. [#45](https://github.com/tikazyq/crawlab/issues/45)
- **定时任务重复触发**: 将 Flask DEBUG 设置为 False 来保证定时任务无法重复触发. [#32](https://github.com/tikazyq/crawlab/issues/32)
- **前端环境**: 添加 `VUE_APP_BASE_URL` 作为生产环境模式变量，然后 API 不会永远都是 `localhost` [#30](https://github.com/tikazyq/crawlab/issues/30)

# 0.2.1 (2019-05-27)
- **可配置爬虫**: 允许用户创建爬虫来抓取数据，而不用编写代码.

# 0.2 (2019-05-10)

- **高级数据统计**: 爬虫详情页的高级数据统计.
- **网站数据**: 加入网站列表（中国），允许用户查看 robots.txt、首页响应时间等信息.

# 0.1.1 (2019-04-23)

- **基础统计**: 用户可以查看基础统计数据，包括爬虫和任务页中的失败任务数、结果数.
- **近实时任务信息**: 周期性（5 秒）向服务器轮训数据来实现近实时查看任务信息.
- **定时任务**: 利用 apscheduler 实现定时任务，允许用户设置类似 Cron 的定时任务.

# 0.1 (2019-04-17)

- **首次发布**
