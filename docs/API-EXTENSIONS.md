# API 扩展（沿用原 Authorization 请求头）

- 原 `POST /spiders/:id/run` 增加 `use_args` 和 `args`：例如 `{"cmd":"python main.py","args":["--label","中文 空格"],"use_args":true,"mode":"random"}`。`use_args=true` 时忽略原 param 字符串，参数作为独立 argv 传递。原 param 调用方式仍保留。

## 任务页面与可选进度 API（0.2.28）

沿用 `GET /tasks`、`GET /tasks/:id` 和 `GET /tasks/:id/logs` 查看任务状态和日志；原启动、取消、重启接口保留。

2026-10-09 移除了执行中心和旧日志推断式进度实现。当前版本没有恢复入口探测或日志猜测进度，只以显式 v1 业务快照计算阶段进度。

任务列表和详情接入真实 v1 阶段进度；未上报、总量未知和上报延迟均诚实降级，不按日志或结果条数推算。节点显示在爬虫名下方，阶段预估时间通过进度条末端按钮按需查看；未上报时按钮置灰。通用字段、HTTP响应和按需接入方式见 [可选任务进度契约](../skills/crawlablite-adapt/references/progress-adaptation.md)，Python 使用方法见 [SDK README](../sdk/python/README.md)。旧任务不追溯补算，旧SDK0.2.0不会自动获得新方法。

- `GET /tasks/:id/progress`：普通 Authorization 及任务/爬虫访问权限。`data` 含 `reported,snapshot,received_ts,task_status,phase_percent,rate_per_second,eta_seconds,stale,stalled,finishing`；不支持时数值为null，未接入为 `reported:false,snapshot:null`。
- `GET /task-progress/:id` / `POST /task-progress/:id`：仅接受 Runner 注入的本次执行专属 Bearer token，分别协商能力与报告v1绝对快照；不是平台管理令牌。`POST /sync/task-progress/start` 仅供受节点认证保护的 Runner 建立该执行绑定。
- 最大4KiB、同阶段至少2秒一次，64阶段封顶；相同快照幂等、旧序号忽略、同序号不同内容409、过快429、过期执行410。任务文档只保留最后快照、固定大小估速字段及有界阶段标识，不逐条新增历史记录。
- 未知/零总量不生成百分比；至少两个增量样本才估速。15秒无上报/30秒无新增进度清除ETA；任务达到total仍只是“收尾中”，最终状态由Runner负责。取消、错误或结束后拒绝新上报，不补假100%。
- SDK0.3.0 的进度故障可降级，原 `save_items`/`save_items_mysql` 的失败与确认语义不变。上线必须更新Master/Worker和SDK环境基础镜像；已有虚拟环境不自动升级，需为要使用SDK进度的爬虫显式准备0.3.0环境。复制 `/app/sdk/python` 并不等于更新虚拟环境已安装的SDK。

### 面板批量只读（可选，不改变原响应）

- `GET /tasks?stats=true&progress=true&summary=true&page=1&size=10`：沿用账户/协作者/API 令牌的原任务可见范围；`progress=true` 使每行新增 `progress`（同单任务进度 View），响应另有 `progress_schema_version:1`。只对授权分页的任务一次性读取快照，无逐任务 N+1 请求；不返回执行凭据或内部估速锚点。
- `summary=true` 增加 `status_counts`（all/pending/running/finished/error/cancelled/abnormal/other）和 `summary_scope:"filters_without_status"`。数量尊重其他筛选与权限，但排除状态条件，**不是当前页统计**。未知状态归到 other；聚合有超时。失败时返回 `summary_error`、不返回虚假零计数，任务列表仍可读。
- 以上可选面板读取限制分页 `page=1..1000000,size=1..200`，不支持 `all=true`；无效过滤返回400。未传可选参数的旧接口保持原行为。
- `GET /tasks/:id?progress=true`：在既有详情 DTO 附加同样的 `progress`；不传参数不新增该字段。旧服务忽略参数、未返回能力字段时，UI 显示“未上报进度”，不尝试枚举其他端点。
- 前端只在可见页面串行更新；刷新失败保留最后成功内容，切换筛选/任务或离开页面后忽略迟到响应。取消请求成功但 `execution_claimed` 尚未释放时显示“正在停止”，不能重跑或删除。
- “重新运行”仍调用原 restart 创建新任务，不替代爬虫断点或自动重试。提交超时、断网或5xx视为结果未确认，不自动重复提交；核对后可解除本地防重。依赖安装只显示真实阶段与不确定进度，不编造下载百分比。

## 自主入库代码的静态提示

- `GET /spiders/:id/storage/scan`：读取最近持久化的报告；未扫描返回 `null`。
- `POST /spiders/:id/storage/scan`：扫描当前爬虫工作目录并保存。无请求体，沿用 `Authorization`；需 Python，超时 15 秒。网页上传全部完成后调用一次。
- `PUT /spiders/:id/storage/annotation`，body `{"value":"self_managed"}`：人工标记，可选值 `auto` / `self_managed` / `not_self_managed`。只是展示元数据，不代表切换真实结果存储。

报告：`status` 为 `not_detected` / `dependency_only` / `suspected` / `write_detected`；还有 `libraries`、`findings`（path/line/kind/library/operation）、`warnings`、`partial`、`stale`、`scanned_ts`、`scanned_files`、`skipped_files`。

扫描与注释字段由专用接口更新；普通 POST/PUT 爬虫表单不能伪造或覆盖。文件修改递增内部 revision 并使旧报告过期；扫描期间 revision 改变则不覆盖已有报告，返回 `stale:true` 提醒重扫。手动确认保留独立于自动报告。

Python 仅 AST，JS/TS 为词法启发式；不导入目标、不运行 `--help`、不执行包安装、不连接目标数据库、不返回源代码/SQL/凭据。对于数据库 SDK、动态封装及仅运行特定入口的判断不能保证完整，`not_detected` 不等于不存在自主入库。平台外磁盘变化/Git 拉取需要调用重扫。

`storage_annotation_stale`：代码文件变化后，历史人工确认也标记为待复核；重新扫描只刷新自动报告，不清除人工待复核状态。通过 annotation 接口重新确认后清除。


## SDK 结果读取（2026-10-09）

- `GET /spiders/:id/data?page=1&size=10`：按爬虫当前入库配置读取 MongoDB 集合或 SQL 结果表。
- `GET /tasks/:id/data?page=1&size=10`：优先解析任务入库目标快照，再强制按 `_tid` 限制当前任务（Mongo ObjectID / SQL 24位字符串）；请求中的 conditions 不能覆盖任务约束。
- 使用原 HTTP 认证，返回 `{data: [...], total: N, ...}`；size 最大 1000。结果集名称从爬虫配置解析，不接收任意数据库/集合名。默认存储不要求旧 `col_id`/`data_collections` 文档。
- 写入走 `crawlablite-sdk` 的 gRPC 流接口，每批半关闭后等待 `message=saved`、`total=本批条数`；后端写失败返回 RPC 错误，不返回假成功。SDK 不自动重试，也没有跨批事务或 exactly-once 保证。
- 支持默认 MongoDB 和 MySQL/PostgreSQL 外部结果库。结果保存接口不负责旧爬虫导入、Node 保存接口或进度；可选进度使用独立通道。


## 外部结果数据源（2026-10-09）

沿用 Authorization，所有接口要求登录。
- `GET /data-sources`（page/size/conditions/all）：配置列表；`GET /data-sources/:id`：详情。响应不含明文密码或密文。
- `POST /data-sources`：创建配置；`PUT /data-sources/:id`：编辑配置，省略或留空 password 保留旧密码。
- `POST /data-sources/:id/change-password`：`{"password":"..."}`，显式允许空密码。
- `POST /data-sources/test`：未保存配置的连接测试；`POST /data-sources/:id/test`：测试已保存配置（忽略请求体）。返回 data.connected/status/error，不建表、不写行。
- `DELETE /data-sources/:id`：删除未被爬虫/历史任务引用的配置；不会删除外部表。没有批量修改/删除接口。
- `GET /spiders/:id/data-source`：当前入库目标。
- `POST /spiders/:id/data-source/:ds_id`：`{"col_name":"results_news"}`；全零 ds_id 表示默认 MongoDB；一次更新目标和集合/表名，清除旧 col_id。修复原路径错误地 InsertOne 的行为。

字段：name/type(mysql|postgresql)/connect_type(standard)/host/port/database/schema/username/password/tls_mode/auto_create_table/description。SQL 表名和 PG Schema 必须匹配 `[A-Za-z_][A-Za-z0-9_]{0,62}`。只支持标准 host/port，不接受 DSN URL/hosts 列表。

任务入队时保存 `result_sink:{data_source_id,col_name}`。编辑爬虫入库目标时，为同爬虫尚无快照的历史任务补记旧目标；不搬运记录。历史任务引用的数据源不能更换 type/host/port/database/schema，也不能删除；凭据可更新。爬虫批量 PATCH 禁止修改结果目标，请使用专用入口。

外部写失败不会退回 MongoDB，SQL 批次失败不会增加结果数。SQL 已提交和 Mongo 任务统计不是跨库事务，Master 崩溃等极端情况仍可能导致统计不一致。SDK 不自动重试，提交超时仍存在未知结果，不保证 exactly-once。


### MySQL 专用 SDK 协议

新增 `StreamMessageCode.INSERT_DATA_MYSQL=13`，仍使用 TaskService.Subscribe 单消息流并半关闭。JSON 包含 `task_id,data,mysql_options`。mysql_options 只允许 unique_by/index_fields/field_types/unique_scope/on_conflict，严格拒绝未知字段；scope 仅 task，conflict 仅 error/skip。普通 INSERT_DATA=3 禁止附 mysql_options。

新确认 `message=saved_mysql,total=inserted,data={version:1,submitted,inserted,skipped}`；只有事务成功提交才返回。SDK校验 submitted=本批长度、inserted+skipped=submitted。额外流消息在写入前拒绝。旧 saved/total 协议完全保持。数据源只能来自任务快照，不能通过 SDK 覆盖目标，非 MySQL 显式失败。


## 0.2.4 参数预设与只读结果浏览

- `GET /spiders/:id/run-presets` 返回 `{presets: [], revision: 0}`。`PUT` 同路径提交 `{presets: [...], revision: 当前版本}`，冲突返回409，不自动重试或覆盖。预设字段为 `id/name/param/use_args/args/timeout_seconds`；新增时id可为空，由服务端生成。每爬虫最多20个，名称1..60字符且不重复，参数边界沿用256项/64KiB，超时0..604800秒。预设只保存参数和超时，不保存执行命令、节点、优先级或数据源。保存/选择预设不会启动任务。
- 预设持久化在原MongoDB `spiders` 文档的独立 `run_presets/run_preset_revision` 字段；不新建数据库、表或服务。普通爬虫编辑保留这些字段，批量PATCH禁止直接改预设；现有平台账号权限不变，预设不是个人私有密码存储。
- 结果游标接口增加可选 `summary=1`，将长文本及对象/数组转为最长180字符的展示摘要，另返回 `summary_fields`。原 `preview=1` 与页码 `/data` 不变，原存储从不截断。列表不COUNT、不OFFSET，不支持直接跳任意页；可上一页/下一页，刷新返回最新首页。游标不是数据快照，外部更新/删除仍可能改变后续页。
- 新只读 `GET /tasks/:id/data-items/:item_id` 与 `/spiders/:id/data-items/:item_id` 读取完整记录。使用平台绑定/任务快照的保存目标，不接受自选数据库或表；任务接口强制task范围，跨任务ID返回404。
- 游标接口另支持 `search_field/search_op/search_value`，值为JSON标量；操作支持eq/ne/gt/gte/lt/lte/contains，字段必须为顶层平面字段。普通24位hex业务值不自动转ObjectID，只有_id/_tid转。contains按字面文本搜索，SQL绑定参数并转义通配符，Mongo转义正则。缺失字段/null遵循相应数据库语义；包含查询不保证走索引。
- 新结果页面使用本地组件状态，记住当前用户/浏览器的显示字段与每页条数；字段由已读取的页面发现。完整内容按需读取、JSON/文本安全展示，不执行采集的HTML或自动加载外部图片。大详情默认展示前100,000字符，可主动展示全部、复制或下载完整记录。HTTP局域网的剪贴板权限可能不可用，可手动复制或下载。
- 这轮没有加入单条删除、批量删除、清空或DROP结果表的API/UI；没有恢复执行中心、入口自动解析、进度/ETA或更改save_items/save_items_mysql。


## 0.2.5 删除接口

以下接口需要登录，并在每次执行时重新校验当前爬虫创建者、管理员角色、实际结果目标与运行状态（不能仅依赖前端预检）。ID 均为 24 位 ObjectID。

- `GET /spiders/:id/delete-policy`：关联任务/计划数、是否可删除及原因。
- `DELETE /spiders/:id` / `DELETE /spiders`：批量请求 `{"ids":[...]}`，1..100；先验证全批权限/活动任务再清理，采集结果保留。
- `DELETE /tasks/:id` / `DELETE /tasks`：只删已停止任务、队列/统计/日志，保留采集结果。
- `GET /tasks|spiders/:id/data-delete-policy`：可删除、清空/删表权限及同表引用提示。
- `DELETE /tasks|spiders/:id/data-items/:item_id`：删当前范围的一条结果。
- `DELETE /tasks|spiders/:id/data-items`：`{"ids":[...]}`，1..500；空列表拒绝，不等于清空。
- `POST /tasks/:id/data-clear`：`{"confirm":"准确任务ID"}`，只清当前任务结果。
- `POST /spiders/:id/data-clear`：`{"confirm":"准确结果表名"}`，清整表数据但保留结构/索引。
- `DELETE /spiders/:id/result-table`：`{"confirm":"准确结果表名"}`，删除整张绑定结果表/集合及结构，绝不删除整个数据库。

运行/排队/准备/停止中返回 409，权限不足 403，确认不匹配 400。删除成功后的统计修复若失败返回 `stats_warning`，不要因此盲目重复删表。成员爬虫数据页按当前爬虫历史任务的 `_tid` 限定，超过 10,000 历史任务请使用具体任务页；管理员整表查询不加该成员限制。旧登录和 API Token 在首次升级随机 JWT 密钥后失效。


## 0.2.6 可选爬虫删表

`GET /spiders/:id/delete-policy` 新增 `data.result_table`（can_drop/name/data_source_id/reason/affected_spiders/historical_tables_retained）。不可确认数据源时只禁用可选删表，不阻止安全的爬虫-only删除。

`DELETE /spiders/:id` 可选 JSON：`{"delete_result_table":true,"confirm_table":"准确当前表名","result_data_source_id":"弹窗查询返回的24位ID"}`。默认/false 保留结果；true 要求三项确认且仅单条ID路由支持。表名或数据源ID已变化返回400；成员不能删他人/不明归属数据，所有引用此表的运行/排队任务需先停止或取消。成功响应新增 `result_table_deleted`、`deleted_results`；`results_retained` 表示当前绑定表是否保留，历史不同结果表始终不连带删除。多条批量 DELETE 不接受 true，仍保留结果。
