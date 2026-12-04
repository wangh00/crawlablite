# 自定义爬取结果存储

平台自身的项目、爬虫、任务、节点和统计保留 MongoDB。只有通过 SDK 提交的爬取结果根据每个爬虫配置路由。

## 页面操作
1. 在目标服务器预先准备数据库（平台不会执行 CREATE DATABASE）。Master 所在的 Debian 必须能访问目标地址；容器里 localhost 是容器自己，不是 Windows。
2. 左栏“数据源” → 新建：MySQL/PostgreSQL、目标 IP/端口、库名、用户名/密码；PG 的 Schema 默认 public，必须已存在。
3. 测试连接。未保存的创建表单测试当前输入，已保存配置测试持久化版本；编辑后先保存再测试。在线状态表示最近一次手动测试成功，不是持续监测，也不代表 SELECT/INSERT/CREATE 权限都满足。
4. 爬虫详情 → 数据 → 设置入库：选择数据源、专用结果表名（如 results_news）；默认 MongoDB 仍可选。
5. 爬虫用 `from crawlablite import save_item, save_items` 提交字典，正常运行新任务。
6. 左栏“任务” → 当前任务 → 数据：只显示当次任务结果；爬虫数据页查看当前目标表的所有结果。日志仍从日志页面查看。直接 print 不入库，直接 pymysql/ORM 写库也不会自动被平台统计。

## SQL 保存布局

第一版采用 envelope，不做用户业务表字段映射。业务字段完整保存在 data 内，页面将其展开显示；数据库中不是每个业务字段一个 SQL 列。

| 列 | MySQL | PostgreSQL | 用途 |
|---|---|---|---|
| _id | CHAR(24) PRIMARY KEY | CHAR(24) PRIMARY KEY | Master 生成的结果标识 |
| _tid | CHAR(24) NOT NULL | CHAR(24) NOT NULL | 关联任务，平台强制设置 |
| data | JSON NOT NULL | JSONB NOT NULL | 采集字典，不重复存放 _tid |
| created_ts | DATETIME(6) NOT NULL（UTC） | TIMESTAMPTZ NOT NULL | 入库时间 |

MySQL 使用 InnoDB；创建的表包含 _tid 索引。SQL 表名限 1–63 位字母/数字/下划线，不以数字开头，不支持跨 Schema table-name 格式；PG Schema 单独设置。默认 Mongo 集合继续禁止写入平台元数据集合。

默认开启自动创建专用结果表；关闭后需 DBA 按此布局预建表。没有 ALTER/DROP/TRUNCATE 或自动创建库操作，遇到不匹配的旧表拒绝写入。表结构检查不等于任意业务表的兼容保证；请不要直接选择业务表作为结果表。

每批 SDK 调用的 SQL 记录在一个事务内写入，整批提交后才返回确认；没有跨批事务/自动重试/去重/upsert。首次建表 DDL 可保留，即使随后该批写入失败。任务统计为 MongoDB 中的异步增量，不与外部 SQL 构成跨库事务。

## 账号与网络

建议使用专用账号，限定目标数据库和 Debian 来源地址，不建议开放 root@% 或全部数据库权限。
- 已预建表：SELECT、INSERT；MySQL 底层必须 InnoDB；PG 还需要数据库 CONNECT、Schema USAGE。
- 自动建表：另需目标库/Schema 的 CREATE 权限；PG 使用创建角色建索引。
- 无需 DELETE、UPDATE、ALTER、DROP 或管理其他数据库。
- `1045 Access denied`：服务可达但认证失败，应核对密码、实际匹配的 MySQL user@host、账号来源授权；不是继续开放端口就能解决。

默认 TLS disable 仅限可信局域网。MySQL verify-full 使用系统信任 CA；PG 支持 disable/require/verify-ca/verify-full，verify 模式须配置 lib/pq 可读取的 root CA（例如为 Master 挂载 /root/.postgresql/root.crt）。require 只加密不保证主机身份。第一版未提供上传证书 UI，也未实测 TLS。

## 搬迁与历史数据

数据源配置存在平台 MongoDB 的 data_sources；密码 AES-GCM 加密，响应永不回传密码或密文。Master 首次保存配置生成 /root/.crawlablite/result-sink.key（0600），随 master_metadata 卷持久化。可用 CRAWLABLITE_RESULT_SECRET_KEY_FILE 指定绝对路径，但必须持久化、限制权限。

备份须同时保留平台 MongoDB、Master metadata 卷（尤其该密钥）、外部 SQL 数据库；源码/镜像和平台 Mongo 备份不会包含外部 SQL 记录。丢失密钥会使既有密码无法解密，需恢复密钥或重新设置密码。不要把密钥或数据库密码提交进源码。

新任务入队时冻结 data_source_id/col_name；切换爬虫目标不迁移旧数据，旧任务仍查询当时的目标。旧任务没有快照时，切换前补记旧目标。被历史任务引用的数据源不能改地址/库/Schema/类型或删除；换库应新建一个数据源，原配置保持历史可读，允许更新原密码。

## 第一版边界与验证状态

仅外部 MySQL/PostgreSQL；默认 Mongo 保留，不提供其他八种数据库的虚假选项。SQL 结果可查看/分页，支持平面字段比较、IN、字面包含搜索；复杂正则、嵌套路径、Mongo 特有操作明确报错。SQL 暂不支持旧 Mongo CSV 导出、元数据推断/去重，相关按钮隐藏。Node 写结果 SDK 尚未实现，Node 爬虫可使用自有驱动自主保存。

2026-10-09：旧测试库的远程登录返回 1045，随后按用户要求切换到另一台 MySQL 测试库（MySQL 8.0.42）。确认不存在同名库后新建 crawlablite，只建专用 results_mysql_demo_20261009 表。部署后的平台实际运行示例两次，每次 SDK 确认 4 条，共 8 条；直接 SQL 查询与任务/爬虫数据页结果一致，日志、分页、任务隔离、配置切换后旧任务仍可读均通过。原 Mongo 8 条结果和 4 个任务未变。没有对其他 SQL 数据库执行 DDL/DML 或更改账号权限。PostgreSQL 适配器已编译及单元验证，尚未连接真库；TLS 亦未实测。

存储格式依据：[MySQL JSON](https://dev.mysql.com/doc/refman/8.4/en/json.html)、[PostgreSQL JSON/JSONB](https://www.postgresql.org/docs/current/datatype-json.html)。


## MySQL 专用接口（SDK 0.2.0）

`save_items_mysql` 增加任务内唯一约束、独立业务索引、严格重复报错/跳过、多行 INSERT 和仅供新写入路径使用的有界连接池。原 `save_items` 不变。示例与完整参数在 `sdk/python/README.md`。

为隔离旧表，必须选择新专用结果表；表策略写入受控 COMMENT，新增列均为从 `data` 派生的生成列。首次合法批次只创建不存在的表；已有表策略不符立即拒绝，无 ALTER/DROP/TRUNCATE 或自动迁移。字段/索引配置在各批次及各任务保持一致；冲突处理 error/skip 可以切换。原四列表继续走旧接口。

页面读取完整 JSON 并补回 `_id` / `_tid`，不会把内部生成列作为采集字段。注册的 string/number 业务筛选可映射到普通索引列，未知字段/类型不符/JSON null 保留原 JSON 筛选语义；分页、准确总数和任务快照逻辑不变。不能跨任务覆盖或全表去重更新；任务计数只增加已提交的新增行，skip 不增加结果数。

MySQL 8.0.17+，本次验证实例为8.0.42。每数据源写连接池最多4个连接、1个空闲连接，空闲连接1分钟回收、生命周期5分钟，缓存最多16个池，5分钟未使用移除；配置指纹变化淘汰旧池。旧写路径及列表读连接暂不改变。大量重复的 skip 批次会逐条回退，性能不保证；重试仍由调用方谨慎决定。
