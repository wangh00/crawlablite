# 来源和改动边界

- 后端来自旁边的 `../crawlab-main`，保留 Go 多模块结构、MongoDB 主存储和原有数据源代码。
- 前端来自 npm 官方 registry 的 `crawlab-ui@0.6.3` 发布包；其中包含源代码，不是反编译产物。
- tarball SHA1: `2b3c042476d7d8f20d0f6a49d08f87088e016142`，已与 registry 元数据核对。
- 原始包、metadata 与未改动的展开包分别保存在开发工作区的 `vendor/archives` 和 `vendor/crawlab-ui`。这些本地上游对照材料不进入 Git；构建不依赖它们。
- 可编辑前端源码在 `frontend/src`，最初包含 237 个 `.vue` 文件、548 个 `.ts` 文件；应用构建直接使用这些文件，不依赖 npm `crawlab-ui`。
- 保留根目录和各 Go 模块原有 LICENSE，以及 `frontend/LICENSE.upstream`。
- 根目录的 Kubernetes 清单与 devops 集群配置未复制进新项目。原项目没有删除或修改。
- 上游浏览器统计脚本的调用在新前端中禁用；原文件保留在 vendor 快照。
- 初始二开不迁移 MySQL；2026-10-08 产品改名时以 mongodump/mongorestore 将现有 MongoDB 数据从 crawltab 迁入 crawlablite，保留记录 ID。

注意：此前聊天对默认密码长度的判断有误。`admin` 是 5 个字符，满足上游“至少 5 位”校验。

## Docker runtime

固定的上游 runtime digest：`sha256:57da0179d2ed1dbd2439c7a791604edbe19414ce680f914c7e98b2782f0f66a1`。Registry config 指向 Linux amd64、Ubuntu 22.04，镜像创建于 2024-06-11。后端构建阶段使用相同 base 和复制的 Go toolchain，避免 cgo 使用与 runtime 不同的 glibc；保留原 SQLite 等适配器。此 metadata 检查不等同于容器启动验证。


## Crawlablite 独立维护（2026-10-08）

前述是历史来源，不是当前构建依赖。内部模块已迁移至 crawlablite.local/*；UI 使用本地源码，不依赖 crawlab-ui npm 包。运行基础镜像替换为官方 Node/Debian，Go 构建采用同版本 Debian 的官方 Go 镜像，Crawlab runtime digest 不再用于当前 Dockerfile。历史原包/源码及各 LICENSE 保留，产品版本从 v0.1.0 独立维护。


## Python SDK（2026-10-09）

`sdk/python` 是本项目维护的 `crawlablite-sdk` 0.1.0，不安装或依赖上游 Python SDK 发行包，不提供 `crawlab` 模块或旧环境变量兼容。保存客户端、校验、错误处理和 Scrapy 适配器由本次开发实现；协议绑定由 `scripts/generate-python-sdk.py` 根据本仓库六个 `.proto` 文件生成，协议文件来自原项目并保留原有 BSD-3-Clause 许可。生成器版本、协议副本及哈希清单位于 SDK 源码；运行时仅需 grpcio/protobuf，不需生成工具。内部 gRPC wire 名称保留，避免无关重写节点协议。
