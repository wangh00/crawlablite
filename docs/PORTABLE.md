# Crawlablite 整文件夹迁移

## 当前方案

发布号见 [VERSION](../VERSION)，启动和认证说明见 [README](../README.md)。

保留 MongoDB 管理库与外部 MySQL/PostgreSQL 结果，不做 SQLite 重构。所有本机业务持久化改为 Compose 同目录相对路径 bind mount：

```
crawltablite/
  .env                         原账号密码、节点密钥（私有）
  .crawlablite-portable         初始化/缺失数据/CPU架构检查标记（必须一起带走）
  data/
    mongo/                     MongoDB物理数据与认证用户
    mongo-config/              Mongo镜像configdb目录；Standalone辅助目录
    metadata/                  Master config.json、result-sink.key
    files/                     平台文件仓储
    workspace/                 实际运行文件
    logs/                      历史任务日志
    workers/worker-1/{metadata,workspace}/
    workers/worker-2/{metadata,workspace}/
  images/crawlablite-images.tar 可选：两个运行镜像的离线包
  docker-compose.workers.generated.yml  启动脚本自动生成
  源码、SDK、依赖锁、Compose、启动脚本等
```

左侧 ./data 跟随 Compose 文件所在目录移动，容器内 /root/.crawlablite、/workspace、/data 等路径不变。不能只 git clone 来迁移实例：Git不包含私有.env、data、标记与镜像包。

## 新安装 / 更新

- Linux：`bash start.sh 0` 仅 Master + MongoDB；`bash start.sh 2` 加两个同机独立 Worker。标准源码更新用 `bash start.sh 0 build`。使用 lite 时先按[固定环境构建说明](DOCKER-STORAGE.md)准备同版预编译镜像，再用 `bash start.sh 0 start lite`。
- Windows：`./start.ps1 -Workers 0`；更新加 `-Build`，预编译UI加 `-Lite`。数据库目录需正确权限；本轮迁移验收目标为Linux→Linux，不承诺把正在运行的Linux Mongo文件直接复制到NTFS的安全性/性能。
- 脚本先建立数据目录。Compose长语法create_host_path=false，避免错误目录静默初始化空库；第一次不要跳过脚本直接compose up。
- 缺原.env、已初始化实例缺Mongo/身份文件、缺已要求保存的result-sink.key、CPU架构不匹配都会拒绝继续，而不是生成新账号/空库。
- 每个同机Worker用独立服务worker-N、独立metadata/workspace。不再用 `--scale worker=N`，启动脚本负责生成N个服务；缩容只停止对应容器，保留其data目录。直接增加共享metadata的实例会被节点文件锁拒绝，不允许多Worker共用身份。
- 默认Mongo认证、局域网27017映射、数据源路由、原save_items与专用save_items_mysql保持不变；容器stdout轮转日志、镜像/构建缓存不是业务状态，不需要迁移。

## 现有命名卷第一次转换

等待任务结束、暂停调度及所有外部写入进程。保存旧Compose/代码和回滚镜像后：

```bash
bash scripts/migrate-volumes.sh --apply
bash start.sh 0 start lite
```

转换脚本验证仍挂载原5个卷、没有pending/running任务、Mongo正常退出；复制到暂存目录，按文件内容/UID/GID/权限校验后才原子改名为data。原卷不删除、原.env不更换。如果失败，保留暂存文件供核查，不自动清空或覆盖data。Debian本次转换由代理执行并验收。

原卷只代表切换时的状态，不会随新的data同步更新。后续有新写入时，不能盲目切回旧卷，否则会缺少新增数据；回退应先停机、反向同步当前数据，再恢复旧部署配置。

## 以后整文件夹迁移

1. 暂停调度，等待任务结束，停止远程Worker及直接写外部数据库的脚本。
2. `bash stop.sh` 正常停止本项目。不要仅关浏览器，也不要docker kill Mongo。
3. 用tar保留所有者/权限打包目录；或者使用辅助命令：

```bash
bash scripts/pack-portable.sh /root/crawlablite-portable.tar.gz
# 新服务器不联网/不希望重新编译时：
bash scripts/pack-portable.sh /root/crawlablite-portable-offline.tar.gz --with-images
```

辅助命令拒绝项目仍在运行、覆盖已有包或包位于项目内部。包含.env、标记、data及源文件；省略node_modules、artifacts、旧deployment/frontend派生目录、frontend/dist和Git缓存。压缩包是私有数据，生成旁边的.sha256供传输校验。它不是在线/定时备份或跨库一致性事务。

4. 将包传到新Linux服务器，校验后解压到任意目录（需本地磁盘，保留UID/GID/权限），例如：

```bash
sha256sum -c crawlablite-portable.tar.gz.sha256
mkdir -p /srv/crawltablite
sudo tar --numeric-owner -xzpf crawlablite-portable.tar.gz -C /srv/crawltablite
cd /srv/crawltablite
bash start.sh 0
```

若带images包且本地没有运行镜像，启动脚本自动docker load；已有旧版本同名镜像时也会导入匹配VERSION的镜像，拒绝使用版本不匹配的包。未带镜像时，需要新机器已有镜像或能联网构建；源码可重建镜像，但不是“只有Docker即可完全离线编译”。如需强制构建，使用第2参数build。迁移不同时升级Mongo大版本，物理数据使用原镜像/相同CPU架构。

5. 检查登录、历史任务/结果/日志、MySQL可达、独立测试任务，再恢复调度。不要让新旧Master同时执行定时任务。

## 边界

- 外部 MySQL 的业务结果仍保存在原数据库。新Master可连接原地址就不必复制；若MySQL也迁移，要单独保存该库，不能从Mongo/data恢复MySQL结果。
- 远程物理Worker各自保存自己的文件夹：配置.env中的Master HTTP/gRPC及同一key，然后 `bash start-worker.sh`；停止使用 `bash stop.sh`。移机器时地址/授权来源IP可能需要更新。多个物理机不是一个共享SQLite文件或共享metadata目录。
- 不在运行中通过普通文件复制取得Mongo一致性快照。整文件夹迁移仍需要停写/正常停止；如果需要不停机迁移，另做Mongo逻辑导出/复制集切换方案。
- 临时pip/npm装在容器可写层的依赖不在data里。应固化到requirements、package-lock或自定义镜像；离线导出的镜像也不包含容器未固化的临时可写层。
- data/images/.env/标记已被Git及Docker构建忽略；迁移时不能误用只打包Git跟踪文件的命令，也不要把项目data提交或复制到公开仓库。

本次实际验收为同架构Linux/rootful Docker。Rootless Docker或把Linux数据经NTFS复制后迁移，需另核UID映射/权限，不应直接套用物理冷迁移。


## 0.2.5 删除与权限升级

- 成员默认仅查看、操作自己创建的爬虫及其任务；管理员可管理全部。创建者由服务端保存，修改请求不能转移归属。结果表共用时成员仅操作本爬虫/任务的记录，不能清空或删掉其他成员或不明归属的数据。管理员整表操作也需要确认。
- 删除爬虫前必须停止正在执行、准备中或停止中的任务，并取消已排队任务；未触发的定时计划不阻止删除，删除爬虫会连带清理这些计划、历史任务、队列、统计、主节点的爬虫目录和任务日志。Git 共享目录不删除，远端 Worker 本地缓存不保证同步清理。
- 删除爬虫/任务默认保留采集结果，不删除数据源、其他爬虫或整个数据库。若要删除结果表，应先在爬虫数据页完成独立删表操作，再删除爬虫；删除爬虫后原数据入口会消失。
- 结果页新增单条/批量永久删除、清空本任务数据、清空结果表（保留结构和索引）、删除结果表（含结构和索引）。整表操作不受页面筛选限制；需输入准确表名确认，且同表所有正在写入的任务需先停止。绑定不移除，开启自动建表时后续 SDK 入库可重新创建。
- 操作跨 Mongo/SQL/文件系统，standalone Mongo 无跨系统事务；依赖清理失败会报错，文件清理失败会返回警告，不宣称全链路原子回滚。外部进程直接写库不受平台执行锁保护，维护前仍需停止这些写入者。
- JWT 从旧公开固定密钥改为 `data/metadata/api-jwt.key` 中的随机密钥，首次升级后需重新登录，并重新生成原 API Token；账号密码不变。迁移必须保留原密钥文件、`.env`、`.crawlablite-portable` 和 `data/`，启动标记会检测必需密钥缺失。
- Master 与所有 Worker 应同步升级 0.2.5；Worker 文件同步需要原集群密钥认证，旧 Worker 需升级，不能只更新 Master。SDK API 与数据库配置不变。
- 这些是管理平台/API 的访问控制，不是恶意爬虫代码的安全沙箱：Python/JS 仍在共享节点环境执行，能够访问该节点运行环境。暂不适合彼此不信任的租户提交任意代码；需要另行做容器/进程级安全隔离。


## 0.2.6 删除爬虫时可选择同时删表

爬虫列表单条删除（或仅选中一条的删除）弹窗新增“同时删除当前结果表”复选框，默认不勾选，原始调用默认仍保留数据。勾选后需输入准确表名，服务端同一请求再次验证所有关联任务状态、创建者权限、共享表/未知归属行以及当前数据源ID和表名；不采取前端先DROP再DELETE的两步操作。

只删除当前绑定表/集合及其全部数据、结构和索引，不删除整个数据库。历史任务曾绑定的其他表仍保留。共用表不满足权限或仍有任务写入时，选项禁用或执行拒绝，但可以选择只删除当前爬虫。管理员明确确认后可以删除共用结果表，会影响同表其他爬虫数据，应注意弹窗警告。多条批量删除依然保留所有结果，若要连带删表请逐个确认。

standalone Mongo/SQL/文件系统没有跨系统事务；结果表删除失败不会先删除爬虫。若表已删除而后续关联资源清理失败，接口明确提示已删表、清理未全部完成；刷新后重试仅删爬虫，不宣称自动回滚。升级保持原 api-jwt.key 与账号密码，不再次强制失效原0.2.5登录/API Token。


## 0.2.15 令牌迁移注意事项

须保留原data/metadata/api-jwt.key、Mongo数据与其他data内容，不重新生成密钥。升级只迁移现存API令牌为摘要并设置90天兼容期；迁移幂等，不因重启延长。新式令牌只能由0.2.15及更新版本识别，回退旧版本前须考虑这一兼容限制。被撤销的旧令牌记录是拒绝JWT回退的墓碑，不应手工清理。完整新令牌无法回读，丢失后创建替代并撤销旧令牌。详见OPERATIONS.md的0.2.15章节。

安全回退提示：旧版本不会执行新式令牌鉴权及旧JWT撤销策略，回退旧鉴权可能使已撤销的旧JWT重新有效；不要自动回退鉴权版本。确需整体清除旧JWT时，应另行授权轮换原签名密钥并重新登录。

## 0.2.16 展示升级

运行与平台结果说明更新，不新增数据库迁移或存储模式；数据卷、SDK、自带入库和权限保持原有行为。预编译UI为deployment/frontend-v0.2.17。保留整个data目录和原JWT密钥，旧版令牌回退限制参见上节，不能因本次是UI升级就回退到0.2.15之前的认证后端。

## 0.2.17 创建与运行界面

本轮不新增后端字段或数据库迁移。预编译UI在deployment/frontend-v0.2.17；既有用户、任务、结果、令牌和数据卷按原方式保留。0.2.15令牌回退限制继续适用；不能用更早的认证后端回退本次界面变更。

## 0.2.18 界面区分

单个创建改为右侧建档抽屉，运行保留居中执行弹窗；预编译UI为deployment/frontend-v0.2.18。仅调整展示，不新增后端字段、存储模式或数据库迁移；原配置、令牌、权限、结果和data目录保持原有规则。回退应使用保留现有认证能力的版本，不应降至0.2.15之前。


## 0.2.19 Python虚拟环境

环境依赖 → Python 已接入真实的多环境管理、指定库安装与任务日志。创建爬虫或修改配置可绑定就绪环境，上传后手动扫描 requirements 并安装。默认共享环境保持兼容；安装不会自动运行爬虫。节点绑定、权限、清单边界、持久化和回退限制见 [Python环境说明](PYTHON-ENVIRONMENTS.md)。

## 0.2.20 项目依赖与安装控制台

- 爬虫详情“依赖”页统一使用虚拟环境安装器，不再调用失效的旧 `/env/deps/spiders` 接口。选择环境后先保存配置，再显式扫描 `requirements*.txt`、确认安装；不自动运行爬虫。
- 该页与“环境依赖 → Python”共用只读控制台，显示排队、阶段、节点上报时间及持续更新的 stdout/stderr；离开或刷新页面可恢复所选环境最近一次操作。日志保留最后64KiB，截断时明确提示。
- 节点和前端约每2秒同步/读取一次；这是日志轮询，不是可输入命令的Shell，不提供虚假百分比。旧节点只能回传结束日志时会明确提示。断开读取不取消或重复后台安装，点击“重试读取”即可。
- 完整流程与限制见 [PYTHON-ENVIRONMENTS.md](PYTHON-ENVIRONMENTS.md)。更新前仍须等待爬虫及环境操作结束，保留原Mongo、元数据和虚拟环境目录。

## 0.2.21 环境与项目依赖分工

- 侧边栏“Python 环境”是环境资源管理入口：创建、删除、手动装指定库、完整库清单。移除多余的“设置 / Python”二级菜单，旧设置及依赖地址仍保留兼容；不再展示未接通的旧Node.js安装入口。
- 爬虫“项目依赖”仅保留使用环境摘要、显式扫描/安装 requirements 和只读进度，不再重复完整库列表。创建/概览只选择并保存环境，引导到项目依赖页安装。
- “查看环境详情”带环境ID跳到对应环境；目标不存在时明确提示，不悄悄改选其他环境。共享环境最近日志仍复用原控制台，并说明可能来自其他爬虫或环境页。
- 本次为UI整理，未改变安装接口、解释器选择、任务调度或持久化位置。低磁盘增量发布可使用 `runtime-prebuilt-ui`，显式指定已验收的基础镜像；不重建Go或重新安装Python库。完整源码构建方式保持原样。

## Docker 固定环境与存储优化

业务版本仍为0.2.24；后端/UI字节不变，不新增数据迁移。镜像独立从固定环境构建，不再叠加上一版应用。lite使用预编译Linux后端；离线包同时保存声明的固定环境。发布前须等待任务和环境操作结束，保留运行版回滚镜像、所有data、.env和原密钥。构建、精确缓存清理与离线迁移细节见 [DOCKER-STORAGE.md](DOCKER-STORAGE.md)。
