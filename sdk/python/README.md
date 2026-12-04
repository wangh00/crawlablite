# Crawlablite Python SDK 0.4.0

只提供 `crawlablite` 模块，不包含旧 `crawlab` 模块，也不读取旧环境变量。无需注册 PyPI 或 Docker 仓库账号。0.4.0 新增本机挂载查询，保留0.3.0的可选进度和原结果/gRPC协议。已有虚拟环境不自动升级；源码已开发不代表服务器、执行节点和所选解释器已更新。

```python
from crawlablite import save_item, save_items
save_item({"title": "示例", "value": 1})
save_items([{"title": "第一条"}, {"title": "第二条"}], batch_size=100)
```

返回值为本次调用收到 Master 明确确认的记录数。爬虫在平台中启动时自动获得 `CRAWLABLITE_TASK_ID`、`CRAWLABLITE_GRPC_ADDRESS` 和 `CRAWLABLITE_GRPC_AUTH_KEY`；每次任务的入库目标快照决定 MongoDB 集合或外部 SQL 表。缺配置、鉴权失败、入库失败和超时不会静默成功，未捕获异常会使普通 Python 爬虫非零退出。

SDK 不连接 MongoDB/MySQL/PostgreSQL；Master 负责写入。`print()` 只是日志，不会变成采集结果。直接使用 pymysql 等自主入库不受 SDK 接管。支持默认 MongoDB，以及配置在“数据源”中的 MySQL/PostgreSQL；在爬虫“数据”页“设置入库”选择目标和表名。SQL 结果以 JSON/JSONB 保存，完整配置流程见根目录 docs/RESULT-SINKS.md。名称型结果集无需 `data_collections` 元数据；没有已绑定元数据时隐藏依赖它的字段推断/去重按钮。

## 按挂载标识或原路径查询（0.4.0）

先在左栏「挂载」设置本机唯一标识，例如 `nas_shared`。标识独立于目录名，改目录时保留标识即可无需改爬虫代码：

```python
from crawlablite import mount_path

# 两种查询任选一种，返回 pathlib.Path；不会创建目录或文件。
base = mount_path("nas_shared", writable=True)
base = mount_path(source=r"\\nas.example.test\shared", writable=True)

output_dir = base / "crawler-output"
output_dir.mkdir(parents=True, exist_ok=True)  # 业务明确创建 NAS 子目录
(output_dir / "result.json").write_text('{"ok": true}', encoding="utf-8")
```

- 每次调用读取当前执行宿主机的映射，无需重启 SDK；新建挂载成功后同机 Master / Worker 可查询。其他物理服务器须单独配置，可使用相同标识指向各自路径。不从远程 Master 获取 Linux 路径。
- 只查询**精确共享/子目录**，不把任意完整文件 UNC 做最长前缀转换。支持 UNC、`//host/share[/subdir]`；主机和共享名忽略大小写，子目录保留大小写。同一原路径有多个映射时抛 `AmbiguousMountError`，改用唯一标识。
- 验证活跃控制进程的锁、当前会话、宿主机启动/目录身份以及容器实际 CIFS 挂载。旧就绪文件、未挂载、模式/共享不一致均拒绝；不会把未挂载空目录当可用目标，不用 NAS 密码或管理令牌。
- `writable=True` 仅排除只读挂载；不写测试文件，不承诺 NAS 当前在线、账号 ACL 或磁盘空间。实际文件读写异常必须按原业务处理，不能捕获后静默改存本地。
- `MountNotFoundError` 表示当前宿主机未配置此项；`MountUnavailableError` 表示挂载/协调信息不可用；`MountReadOnlyError` 表示不允许写；这些均继承 `MountError`。缺少平台注入的配置或旧协议抛 `ConfigurationError`。
- Runner 自动注入 `CRAWLABLITE_MOUNT_ROOT` 和 `CRAWLABLITE_MOUNT_RUNTIME`；不要在项目或全局环境伪造。平台任务生命周期内持有防卸载使用锁；返回的 `Path` 不是脱离任务后永久有效的文件句柄。
- 内置环境随新镜像升级；**已有自建虚拟环境仍保留旧 SDK**。发布后经管理员确认，可在目标环境用其实际解释器离线安装 `/opt/crawlablite/wheels/crawlablite_sdk-0.4.0-py3-none-any.whl`（`python -I -m pip --isolated install --no-index --no-deps /opt/crawlablite/wheels/crawlablite_sdk-0.4.0-py3-none-any.whl`），再核验 `importlib.metadata.version("crawlablite-sdk")`。只升级 SDK，不自动修改项目其他库；共用此环境的任务需先结束。未安装0.4.0时不能使用新导入。

## 数据约束与可靠性

- `save_item(*items)` 接收一个或多个字典；`save_items(iterable, batch_size=100)` 接收字典序列/生成器，批量大小 1–1000。
- 使用 JSON 数据类型；datetime、bytes、Decimal、ObjectID 等需自行转换。字典键不可包含 NUL、点或以 `$` 开头；拒绝 NaN/Infinity。当前 Master/浏览器按双精度数处理 JSON，超出 ±9007199254740991 的整数必须转成字符串，避免长 ID 静默丢失精度。
- `_id` 保留给 Master；`_tid` 由 SDK 添加，Master 强制绑定到当前任务。不会修改调用者的原字典。
- 单批 JSON 最大 3 MiB；默认 RPC 超时 30 秒。没有自动重试、去重或后台队列。
- 成功表示该批已写入并得到记录数确认；不是跨多个批次的事务。后续批次失败时此前批次可能已经提交。
- `SaveError.confirmed_count` 表示本次调用此前已确认的条数；超时/断线的当前批次可能已经写入，不能盲目重试。日志和状态仍在原任务页面查看；结果保存本身不统计进度，需显式接入下文可选接口。
- gRPC 使用共享节点密钥和明文传输，只在受控 Docker/局域网使用，不暴露公网。

## Scrapy

```python
ITEM_PIPELINES = {"crawlablite.CrawlablitePipeline": 300}
```

Scrapy 是爬虫自己的依赖，不随 SDK 强制安装。Pipeline 返回原 item，保存异常不被 SDK 吞掉。

## 独立安装 / 配置

```bash
python -m pip install ./sdk/python
```

发布镜像中的内置SDK可直接使用；自建虚拟环境的爬虫需要在自己的解释器中安装所需版本，开发源码不会自动替换已部署的SDK。

预编译应用镜像沿用固定环境基础镜像：本次 SDK 升级必须重新构建 `crawlablite-runtime-environment` 并向构建器指定新 `--environment-image`。构建器会比对已安装 SDK 的版本与 Python 文件哈希，拒绝复用旧基础镜像；只复制源码不能让系统/用户虚拟环境自动更新。用户已建虚拟环境由用户选择是否升级，不自动改动共享环境。

平台外调试可使用 `Client(TaskConfig(task_id, address, auth_key), timeout=30)`，必须使用真实测试任务及可信的 Master 地址；不能仅随便生成一个 task_id 期望入库。

## 源码与生成

SDK 根据本仓库 `grpc/proto` 生成协议代码，沿用原 Python SDK 的任务作用域 gRPC 保存方式，但不依赖原发行包、CLI、数据库连接器或 `grpcio-tools` 运行环境。源码和协议保留 BSD-3-Clause 许可证。

开发虚拟环境安装 `grpcio-tools==1.84.0`、`protobuf==7.36.2` 后运行 `python scripts/generate-python-sdk.py`，再执行 `python -m unittest discover -s sdk/python/tests -v`。生成器同步六个协议文件，写入哈希清单用于检测协议漂移。生产镜像只安装 grpcio 和 protobuf 等运行依赖，不安装生成工具。

## MySQL 专用保存（0.2.0）

```python
from crawlablite import save_items_mysql
result = save_items_mysql(items, batch_size=100,
    unique_by=["product_id"], unique_scope="task",
    index_fields=["price", "title"], field_types={"price":"number"},
    on_conflict="skip")
print(result.submitted, result.inserted, result.skipped, result.batches)
```

- 原 `save_item` / `save_items` 签名、返回整数、批次与确认协议不变，MongoDB/PostgreSQL/旧 MySQL 表继续使用原路径。
- 新函数也有 `Client.save_items_mysql`，仅允许平台任务绑定的 MySQL；不连接数据库、不接受账号/密码、不回退其他数据库。空序列不发送 RPC。
- `unique_id="field"` 是 `unique_by` 的单字段别名；`index_field="field"` 是 `index_fields` 的单字段别名；同类参数不能同时使用。
- `unique_by` 列表表示联合唯一；仅支持任务范围，通过 `_tid` + 业务值 SHA-256 键约束防重，不覆盖旧任务。哈希理论存在极低碰撞概率，冲突保守拒绝/跳过而不覆盖。
- `index_fields` 表示多个独立普通索引，不表示联合普通索引。最多八个配置字段，字段名为 ASCII 字母开头的字母/数字/下划线（最长63），不支持嵌套路径或系统字段。
- 配置字段默认 `string`，数值字段明确指定 `field_types={"price":"number"}`；本版仅这两类，不自动猜类型。数值遵循 JSON 安全范围；不是精确金额 DECIMAL 映射。
- 唯一值必填且不可为 null/空字符串；普通索引可缺失/null，字符串最长191字符，超过显式报错而非截断；原完整 JSON 不变。
- `on_conflict="error"`（默认）使当前 SDK 批次事务回滚；`skip` 只跳过该表受控唯一索引冲突，绝不使用 `INSERT IGNORE` 吞掉其他错误。大量重复时会退回逐条确认，吞吐可能下降。
- 返回 `MySQLSaveResult`，任务结果计数仅增加 `inserted`。异常附 `confirmed_count`（先前已确认提交数量）、`confirmed_inserted`、`confirmed_skipped`，不包含失败/断线批次的不确定写入。
- 新接口按条数和3MiB字节数切批；Master 复用有界写连接池，在事务内按 MySQL 报文上限进一步切分多行 INSERT；RPC/事务仍不是跨批次或跨库的 exactly-once。
- 必须选择一个新的专用结果表名，自动创建生成列/索引和不可变表策略；要求 MySQL 8.0.17+。不 ALTER 原四列表、不删除重复历史数据、不修改其他库表或全局参数。更改字段/索引策略请换新表，不同模式不要在同一表混用。
- 原始数据仍在 `data` JSON，生成列仅作为查询索引；平台原爬虫/任务数据页面继续显示业务字段，分页、筛选、任务隔离不变。不新增 UI 设置页。
- 新增专用消息码 `INSERT_DATA_MYSQL=13`；旧 Master 会拒绝该消息，SDK 不自动退回 `save_items`。需要将 Master/Worker 更新到同一版本。

可导入 `examples/mysql-optimized-demo/main.py`，选择 MySQL 数据源及新表名运行。

## 可选任务进度（0.3.0）

不要求平台结果集或 `save_items`，自写SQL/文件存储可保持原样。进度按原项目真实工作单元统计，不解析普通日志、不猜站点总量。Master/Worker需部署新的进度API，所选Python环境需安装0.3.0。

```python
from crawlablite import Progress

with Progress() as progress:
    progress.start_phase("detail", total=len(urls), unit="url", phase_label="采集详情")
    for url in urls:
        original_collect_and_save(url)  # 保留原采集、保存、重试和异常语义
        progress.advance()             # 一个单元真正结算后累计
```

已有统计时用绝对上报，不要再对同一工作量调用advance：

```python
from crawlablite import report_progress, flush_progress

report_progress(completed=450, total=1000, phase="detail", unit="url", failed=2, skipped=3)
confirmed = flush_progress(timeout=3.5)
```

- `Progress.report` / `report_progress` 的 `completed`、`total` 是必需关键字；`total=None` 表示未知，不是沿用上一值。`completed` 含成功、最终失败和明确跳过，重试尝试不重复计数；`failed+skipped<=completed<=total`（已知总量时）。
- `start_phase(phase,total=...,unit=...)` 开启阶段；同阶段完成/失败/跳过累计不能下降、单位不能改变。新阶段可重置，不能重开关闭的阶段，单执行最多64阶段。没有依据不做多阶段总体权重。
- `advance(count=1,failed=0,skipped=0)` 只修改本地累计；网络永远发送绝对快照。现有累计统计也可直接 `report(...)`。这些调用线程安全、不等待HTTP，可在asyncio完成回调调用。
- 同一执行仅使用一个汇总上报者，不混用多个 `Progress` 实例或实例加模块级函数。多进程在原协调者汇总；继承到fork子进程的对象不发送请求。
- 后台单槽合并约2秒发送，10秒空闲心跳，短超时、最多3次连续上报传输失败后停止telemetry。`True` 仅表示已入本地槽；`flush`/`close` 的True才是目标快照已确认。context退出默认最多等待3.5秒，SIGKILL不保证flush。
- 无Runner配置或 `enabled=False` 不联网；旧服务器404/能力不匹配会停用并提示，不假成功。`status` 提供 `pending/active/disabled/unavailable/closed`；pending不表示已协商。
- 进度传输故障只警告、不改变采集结果/退出码；本地参数错误抛 `ValueError`，业务异常和结果SDK异常不会被吞。结果保存仍不自动重试。
- Runner 注入 `CRAWLABLITE_PROGRESS_URL`、`CRAWLABLITE_PROGRESS_TOKEN`、`CRAWLABLITE_PROGRESS_SCHEMA_VERSION`；业务不要改写或打印。SDK不使用管理API令牌、不跟随重定向、不经环境HTTP代理发送任务capability。
- 百分比/ETA由服务端按阶段计算，未知总量、样本不足、停滞/过期或任务已结束时不编造剩余时间。平台0.2.28的任务列表/详情支持阶段展示，旧任务没有上报时不会追溯补算。

完整的跨语言协议和AI改造口径见 [任务进度接入契约](../../skills/crawlablite-adapt/references/progress-adaptation.md)；纯模拟、无外部采集的示例见 [progress-demo](../../examples/progress-demo/main.py)。
