# 运行环境（0.2.27）

## 页面与使用

- 侧栏“运行环境”包含 **Python** 与 **Node.js**。Python 保留现有虚拟环境、手动装包、库清单与控制台；项目 requirements 仍在爬虫“项目依赖 → Python”安装。
- Node 页展示节点实际报告的 Node/npm 版本、路径和报告时间；不升级或切换版本，不安装全局包。旧节点显示“尚未上报”，离线节点不能安装。
- 上传包含 package.json 的爬虫项目，在 Node 页选择节点和爬虫，扫描清单并确认安装。也可进入爬虫“项目依赖 → Node.js / npm”，两个入口操作同一套项目依赖。
- 有 npm-shrinkwrap.json / package-lock.json 使用 npm ci；无锁文件使用 npm install，不生成或修改锁文件。扫描、安装和刷新页面均不启动爬虫；完成后手动运行，例如 `node main.js`，不用绑定 Python 环境。
- 旧 `#/env/deps`、Python、Node及设置链接保留查询参数，跳转到 `#/runtime-environments/python` 或 `#/runtime-environments/node`。失效的指定目标不会自动换成其他环境或节点。

## 安装位置与失败处理

- 依赖安装在所选节点持久化工作区的 `<爬虫ID>/<清单所在目录>/node_modules`。每个执行节点独立安装；多节点运行须逐个安装，或指定已安装的节点执行。
- 源码同步与文件树跳过 node_modules 和保留的 `.crawlablite-npm-*` 临时目录，避免复制节点专用二进制或删除已装依赖。
- npm先在项目内新建的临时目录安装，检查通过后才替换 node_modules；失败保留原依赖，可修复网络/registry/清单后重新扫描重试。失败状态禁止这个项目在相关节点启动；旧库清单不是本次成功证明。
- 有运行、排队或未释放执行声明的任务时拒绝安装；同项目已有安装时拒绝重复提交、项目修改、删除及新任务派发。进程读写锁保护 Python调用Node 和 Node任务，其他项目不受影响。
- 节点重启会标记未完成操作失败，不自动重复npm。操作最长15分钟，开始前至少预留256MiB空间；操作结束清理专属下载缓存。
- 控制台约每2秒更新，显示实际阶段和上报时间，最多保留最后64KiB。离开页面不会取消操作，返回可读取最近日志；不存在交互终端或猜测百分比。

## 权限与支持范围

- 扫描仅解析JSON，不执行代码或联网。管理员明确确认后才安装；API令牌还需无限定的平台管理权限。项目管理者可以扫描和读取日志。
- 提交时重新验证清单原始字节和摘要，变化返回409；节点仅使用冻结快照。节点通道由集群密钥保护，租约和冻结清单不返回用户API。
- **所有安装生命周期脚本禁用**。需要原生编译、下载浏览器等脚本的包，需要另行准备；本功能不是安装脚本安全沙箱。
- 支持 registry 包名/版本及 npm 锁文件1/2/3；暂不支持 workspaces、overrides、本地/Git/URL依赖、私有源认证、项目 .npmrc、pnpm/yarn 专用配置或 Git关联工作目录。软件源只接受不含账号密码、查询参数或片段的HTTP(S)地址，不自动关闭TLS检查。
- npm使用独立临时HOME、配置和缓存，不继承平台密钥、用户环境变量或项目npm配置。最多扫描5000目录项、50份package.json；单个package.json 256KiB、锁文件1MiB、依赖声明2000项。

## API 与发布

- `GET /api/spiders/:id/node-manifests`：扫描。
- `GET /api/spiders/:id/node-dependencies`：各节点的项目安装状态与最近成功库清单。
- `POST /api/spiders/:id/node-dependencies/install`：`node_id`、`path`、`digest`、`registry`，不接受任意命令、全局安装或脚本开关。
- `GET /api/node-dependency-jobs/:job_id`：授权项目的操作阶段、有界日志和结果。
- 内部通道 `/sync/node-dependencies/{poll,progress,result}`：上报运行时、领取操作、发送单调进度及最终结果。

上线前等待任务和安装结束，再重建执行容器。本次不自动给真实项目安装npm依赖，不改Python环境绑定、密钥、依赖和历史日志。回退旧后端前须先停止npm操作并处理失败状态，不能依赖旧版自动阻止运行。

命令说明：[npm ci](https://docs.npmjs.com/cli/v10/commands/npm-ci/)、[npm install](https://docs.npmjs.com/cli/v10/commands/npm-install/)、[配置与 ignore-scripts](https://docs.npmjs.com/cli/v10/using-npm/config/)。平台额外施加上述限制。
