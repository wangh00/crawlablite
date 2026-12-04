# Crawlablite

Crawlablite 是基于 Crawlab 独立维护的爬虫运行管理平台。它把代码同步、运行环境、任务、日志、定时计划和结果浏览放在一个网页里。平台配置保存在 MongoDB；业务爬虫可以保留自己的入库逻辑，也可以用 Python SDK 把结果交给平台。

[快速开始](#快速开始) · [跑通一个示例](#跑通一个示例) · [主要功能](#主要功能) · [开发和回退](#开发和回退) · [变更记录](CHANGELOG-zh.md)

![Crawlablite 首页：监控指标、任务与结果趋势](docs/screenshots/overview.jpg)

> 本文截图来自当前前端的本地演示，使用合成数据。可运行的版本号见 [VERSION](VERSION)；本仓库记录的是源码，不包含任何已部署实例的数据或凭据。

## 快速开始

准备 Docker Engine（Linux）或 Docker Desktop（Windows，切到 Linux 容器），以及 Docker Compose v2。本项目的 Docker 运行环境以 Linux amd64 为主要验证范围。首次从 Git 克隆后走完整构建，不需要预编译包。

```sh
git clone https://github.com/wangh00/crawlablite.git
cd crawlablite

# Linux：从源码构建并启动 Master 和 MongoDB
bash start.sh 0 build
```

Windows PowerShell 在仓库目录执行：

```powershell
.\start.ps1 -Workers 0 -Build
```

1. 打开 [http://localhost:8080](http://localhost:8080/)，全新实例用 `admin / admin` 登录，然后立即修改默认密码。对外开放前先配置访问范围及 HTTPS。
2. 用 [健康接口](http://localhost:8080/api/health) 确认返回 `{"status":"ok"}`。
3. 启动脚本会生成私有 `.env`，并在 `data/` 持久化运行状态。已有实例升级时保留这两个位置。不要用清空数据库或 `docker compose down -v` 代替升级。

`0` 表示不额外启动 Worker，Master 仍可执行任务。需要一个同机 Worker 时，把参数改成 `1`；修改访问端口用 `CRAWLABLITE_PORT`。MongoDB 启用认证；如不需要 LAN 直连，可在私有 `.env` 中把 `CRAWLABLITE_MONGO_BIND` 设为 `127.0.0.1`。更多见 [运维与备份](docs/OPERATIONS.md) 和 [整目录迁移](docs/PORTABLE.md)。

## 跑通一个示例

用 [Python SDK 示例](examples/sdk-demo/main.py) 熟悉平台。它只生成 4 条演示结果，不访问外部网站。

1. **准备环境**：进入「运行环境 → Python」，选择在线节点，新建环境并勾选安装平台 SDK。
2. **建爬虫**：在「爬虫」新建一项，绑定刚创建的 Python 环境，启动命令写 `python main.py`。
3. **放入代码**：把示例的 `main.py` 上传到该爬虫的文件根目录。如需维护整个独立项目，使用「爬虫详情 → 文件 → 本地项目同步」。
4. **运行与核对**：回到爬虫列表点「运行」。在「任务」查看这次执行的日志；打开任务的数据页，应能看到 4 条示例结果。

![爬虫列表：启动入口、最近状态及常用行操作](docs/screenshots/spiders.jpg)

![任务速览：查看执行状态、日志尾部和详情入口](docs/screenshots/tasks.jpg)

## 主要功能

| 入口 | 用途 |
| --- | --- |
| **爬虫 → 文件** | 管理项目代码。[本地项目同步](docs/LOCAL-PROJECT-SYNC.md) 支持预检差异、确认发布、查看回执和回滚；同步本身不会启动任务或安装依赖。 |
| **定时任务** | 选常用时间或填写五段 Cron；预览按服务端时区计算。详情可查实际触发记录及关联任务。已入队不等于执行成功，最终结果看任务页。[定时任务](docs/SCHEDULES.md) |
| **任务** | 查看排队、执行、状态、日志和结果；使用 SDK 的爬虫可按阶段上报进度。[任务日志](docs/TASK-LOGS.md) · [Python SDK](sdk/python/README.md) |
| **运行环境／挂载** | 管理节点上的 Python 环境和项目依赖，或把已配置的共享目录提供给同机执行节点。远程 Worker 的挂载需独立配置。[运行环境](docs/RUNTIME-ENVIRONMENTS.md) · [局域网挂载](docs/NETWORK-MOUNTS.md) |
| **数据源** | 用平台默认的 MongoDB，或让 SDK 结果写入已有 MySQL／PostgreSQL 库中的专用结果表。脚本自己写库不会自动出现在平台结果页。[结果存储](docs/RESULT-SINKS.md) |
| **工具 → 年鉴解析** | 导入 XLS/XLSX、文件夹或受支持的压缩包，转为可预览的 XLSX／ZIP。支持 Excel 默认密码的旧 XLS 及可可靠对齐的续表；不确定的文件列为待复核。[输入与导出规则](docs/YEARBOOK-TOOLS.md) |
| **用户／令牌** | 按权限管理用户、爬虫共同管理和 API 访问。[爬虫共同管理](docs/SPIDER-COLLABORATION.md) · [API 令牌](docs/TOKENS.md) |

<details>
<summary>查看定时任务、本地项目同步和年鉴解析截图</summary>

**定时任务：** 先确认 Cron 和下次触发，再保存计划。

![定时任务窗口：常用时间、Cron 及服务端预览](docs/screenshots/schedules.jpg)

**本地项目同步：** 选择目录 → 核对改动 → 查看回执。默认保留只在平台存在的文件。

![本地项目同步向导：选择目录、核对改动、查看结果](docs/screenshots/project-sync.jpg)

**年鉴解析：** 选择文件或文件夹，处理后查看逐文件结果，再预览、下载。

![年鉴解析工具：输入选项与输出说明](docs/screenshots/yearbook.jpg)

</details>

## 开发和回退

`frontend/src/` 是 Vue 前端；Go 项目由 `go.work` 管理；SDK 和独立工具位于 `sdk/python/`、`tools/`。

```sh
npm --prefix frontend ci
npm --prefix frontend run dev
```

Vite 默认把 `/api` 转发到本地 `8000`，单独启动前端不包含业务 API。默认的前端 API 前缀是同源的 `/api`；本地环境覆盖不提交到 Git。发布前可在安装 [年鉴工具依赖](tools/yearbook/requirements.txt) 的隔离 Python 环境，配合 Go、Node 执行：

```sh
python -B scripts/check-release.py --synthetic-only
```

有固定哈希的私有加密 XLS 样本时，可用 `--encrypted-xls <样本路径>` 执行真实样本回归。合成样本不能代替真实文件验证。[发布检查](docs/OPERATIONS.md)

要查看或恢复期刊库设计之前的可回退基线，新建分支即可，不必重置当前分支：

```sh
git fetch origin --tags
git switch -c restore/pre-journal baseline-before-journal-20261204
```

Git 只还原源码和文档，不会回退 MongoDB、业务 SQL 库、挂载或运行中的容器。私有 `.env`、`data/`、日志、浏览器会话、离线镜像和预编译产物均应另行保存。

## 许可与来源

仓库保留 [BSD 3-Clause 许可证](LICENSE) 及上游版权声明。参阅 [源码与许可证来源](docs/SOURCE-PROVENANCE.md) 和 [安全说明](SECURITY.md)。
