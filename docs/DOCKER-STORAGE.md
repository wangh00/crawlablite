# Docker 存储与固定环境构建

固定环境机制最初在 0.2.24 引入。发布号以 [VERSION](../VERSION) 为准；候选构建必须显式提供同一次验证的前后端产物，Dockerfile 预编译目标的默认路径是历史兼容入口，不是当前发布产物。

## 发布结构

- 固定环境镜像只保存 OS、Node、Python、SDK 安装环境及离线 wheels。
- 每次应用镜像独立从这个固定环境构建，复制当前配置、工具、后端和 UI；禁止再使用上一版应用镜像作为下一版基础。
- 后端使用 COPY --chmod，预编译构建上下文在复制前规范权限；不再在最终镜像复制后递归 chmod，避免额外文件层。
- 标准全源码构建仍可用；lite 改用已有 Linux/amd64 后端和 UI，不运行 Go 编译。没有预编译文件时明确失败，而非偷偷使用旧文件。
- SDK/系统依赖变更须创建新环境标签并重新验收；不要把环境标签指向应用镜像。

## 小内存服务器推荐流程

首次准备固定环境可走正常依赖构建：

    docker build --target crawlablite-runtime-environment -t crawlablite-runtime:node22-py311-sdk020 .

已有经过验证的镜像，也可由脚本一次性重整环境，避免联网重装或改变 Python ABI：

    python3 scripts/build-runtime-image.py --prepare-environment-from <可信应用镜像标签> --expected-source-image sha256:<完整ID> --environment-image crawlablite-runtime:node22-py311-sdk020 --environment-only --audit artifacts/<本次审计>

重整只导出一个新建、从未启动、没有用户挂载的容器；不导出正在运行的 Master，不复制 data、workspace、密钥或应用文件。保留系统/语言/已安装 SDK 文件字节，移除应用负载、apt/pip 缓存和容器专属 hosts 等文件。原镜像不修改。该环境须经过库/解释器/SQLite/真实任务验收才能使用。

0.2.29 的挂载支持还要求固定环境中包含 `cifs-utils` 和 `util-linux`。这些工具在环境准备阶段安装；预编译应用构建始终断网，不能用缺少工具的旧环境。当前固定环境标签为 `crawlablite-runtime:node22-py311-sdk030-cifs1`，Python/Node/SDK 版本保持不变。

之后每次发布：

    python3 scripts/build-runtime-image.py --environment-image crawlablite-runtime:node22-py311-sdk030-cifs1 --tag crawlablite:build-candidate --backend deployment/候选后端/crawlablite-server --frontend deployment/候选前端 --audit artifacts/本次审计

脚本：
1. 检查环境标签、架构、层数及无应用负载；拒绝把应用当基底，拒绝覆盖运行标签。
2. 检查 Linux/amd64 ELF、预编译 UI 和无源映射，只发送规范化的必要构建文件，不发送 .env/data/历史构建目录。
3. 离线构建候选，并校验层数和固定基底；不安装库，不运行 Go/npm。
4. 默认按精确 ID 清理本次新建且确认属于本项目的可回收缓存；--keep-build-cache 可保留。不是全局 prune，也不清理其他项目缓存。构建上下文使用加锁的固定路径，避免每次随机目录额外留下约57MB源缓存；退出时移除临时文件。
5. 候选通过独立验收后才能切换生产；保留最近回滚镜像、原 data、.env 和原密钥。

bash scripts/export-images.sh 自动保存应用、Mongo（Master）以及声明的固定环境，核对环境 ID 并原子替换离线包。仅运行不要求额外下载；包含环境镜像便于离线后续构建。

## 清理边界

- 构建缓存按归属和精确记录 ID 选择；不以整台服务器 global prune 代替筛选。
- Go 构建镜像只在确认没有容器使用、镜像 ID 未变化时移除；今后全源码构建会重新拉取，预编译运行不需要它。
- 永不默认 prune volumes。未挂载的 Mongo 卷也可能保存旧数据，不能当垃圾删除。
- 镜像、缓存的显示体积有共享部分，以 filesystem 可用空间和实际目录占用验证回收结果。
- 保留回滚版会暂时保留其旧层，这是回滚保障，不承诺磁盘永远固定不增长；业务数据、用户虚拟环境和历史任务另有生命周期。
- 不修改全局 Docker daemon GC 设置，不安装定时清理任务，不触碰无关容器。

缓存 ID 筛选语义参考 [Docker buildx prune 官方文档](https://docs.docker.com/reference/cli/docker/buildx/prune/)；层与构建定义参考 [Dockerfile 官方文档](https://docs.docker.com/reference/dockerfile/)。
