# 共享表格列宽拖拽修复验收 · 2026-11-06

final result: passed

## 已复现的根因

- 爬虫名称/用户名/邮箱设置了 resizable:false，但之前的装饰性分隔线无差别显示，产生假拖拽入口。
- 修复前实测：缩短启动入口60px，名称从242px变302px，入口右边界仍为739px。Element Plus在拖动后向其它flex列重新分配剩余空间，并非用户拖错。
- 旧原生拖拽还可能缓存上一次 draggingColumn，点击固定表头时误触；旧 auto 列初始化只计算一次，容器/滚动条变化可能使重置前后差15px。

## 修复与验证

- 共享 sizing.ts 按稳定columnKey冻结全部可见列的真实像素宽度，再只改目标列；手动状态不再自动把差额补到其它列。宽度不保存到后端，离开页面/重置恢复默认。
- 名称/用户名/邮箱开放拖拽；选择列和操作列保持固定，且不显示可拖动指示。capture守卫防止普通表头点击/固定列点击误启动上次拖拽，不取消正常click与焦点行为。
- 表尾出现「重置列宽」；重置恢复来源配置和自动布局。新增ResizeObserver只在默认状态、容器宽度变化时重算auto列；手动状态跳过，卸载时断开观察器并取消计时/帧任务。
- 浏览器在同一1384×855、DPR1窗口验证爬虫/任务/用户/项目/节点/令牌/定时任务/数据源8个列表，每页扩展第一列48px、缩短第二列36px，逐列比较非目标宽度不变，并检验固定列守卫、指示线和重置。
- 验证通过真实页面的DOM MouseEvent链进入原生Element Plus处理器，不插桩或修改运行源码；不是物理鼠标/触屏兼容性认证。独立新页加载后默认布局稳定，项目auto列重置也一致。
- 生产正式入口重载后重复同一验证通过，无console error；不执行创建/启动/安装/删除业务操作，数据库记录保持不变。
- 36项前端回归、10项Docker存储测试及生产构建通过。单元测试还运行已安装Element Plus布局算法，检验fit开/关都不会把余量重新分配到其它列；覆盖隐藏/重排列、auto列、固定列误触和重置。
- assets、源码、未来重建镜像和离线包已同步，后端二进制与环境不变；09:55 CST热更新，Master/Mongo未重启。

证据目录：`artifacts/table-resize-release-20261106`，包含 browser-resize-checks.json、production-browser.json、comparison-resize.png、changes.patch、verification.json、deployed.json。比较图两侧为同一数据、同一viewport，已打开检查。

有意边界：手动拖动后固定像素宽度，表格可内部横向滚动或在右侧留下用户主动缩短后的空白；点「重置列宽」恢复默认布局。不新增跨页面/跨设备列宽持久化。

---

以下为此前历史报告，旧的“所有分隔线都代表可拖动”已由本轮真实可拖标记修正。

# 列表字体与启动入口独立列验收 · 2026-11-06

final result: passed

- 用户新要求：爬虫名称不再附带启动命令，新增默认可见的「启动入口」列；所有模块列表文字更清晰、有层级。本节优先于以下历史报告的字号说明。
- 名称只保留名称、管理指示器和非空的真实描述；启动入口直接展示 cmd，Python/Node/中文路径均作为转义文本处理，空值为破折号，长命令省略并保留完整 title，不执行也不改写命令。中英翻译均齐全。
- 字体：Microsoft YaHei UI / Microsoft YaHei 优先，Mac/Linux 提供无衬线回退，不下载外部字体。正文14px/400，表头13px/600，名称14px/600，辅助信息12–13px。时间、数量使用等宽数字，命令使用独立等宽字体。日志/编辑器、黑白按钮和状态语义颜色保持不变。
- 浏览器实测任务、爬虫、项目、节点、用户、令牌、定时任务、数据源、挂载、Python库列表共10个模块：正文14px、表头13px/600均核对，生产页无 console error。未提交创建/启动/安装/删除等业务操作。
- 同输入对照：artifacts/list-typography-release-20261106/comparison-spiders.png、comparison-tasks.png，两侧均1384×855、DPR1，真实同一批数据；合成图已经打开核对，不缩放截图。正式图为同目录 production-spiders.jpg。
- 新增列后同步调整列宽：名称最小240、入口最小180、操作204，保留全部5个原操作。真实1384px窗口内列表body为1078px，无横向溢出、无固定操作遮挡；599–2560px的布局算法回归通过，窄表允许内部滚动，不宣称本次完成全部移动设备验收。
- 35项前端回归、10项Docker存储测试和生产构建通过；修正了旧 :not(.task-list) 规则压制正文14px的问题，并用线上 computed style 验证，而非只检查源文件。
- 已在09:28 CST静态热更新，后端二进制、数据库记录、Python/Node环境及配置不变，Master/Mongo未重启。镜像/离线包已同步，上一版可回滚。证据见本次 artifacts 下 deployed.json、browser-font-checks.json、verification.json 和 changes.patch。

---

以下为此前历史报告，按时间倒序保留。

# 黑白按钮修正验收 · 2026-11-06

final result: passed

本次要求：用户明确要求将按钮由绿色改为黑色，优先于此前保留绿色主操作色的验收。主操作为 `#18181b` 黑底白字；次操作、表格图标和文本按钮采用白/透明底深色文字，禁用使用中性灰。状态标签、日志级别、进度图表仍保留语义颜色。

## 证据与边界

- 同状态前后对照：`artifacts/neutral-buttons-release-20261106/comparison-buttons.png`，两张输入均为 1384×855、DPR 1，任务列表均为同一组 7 条真实历史任务、导航展开、无弹窗；未缩放截图。已打开合成图检查。
- 正式页面截图：`artifacts/neutral-buttons-release-20261106/production-tasks.jpg`；入口 `/assets/index-70204c43.js`。线上主操作实测背景 `rgb(24,24,27)`、文字 `rgb(255,255,255)`。
- 字体、布局、图标和文案保持原版；只收敛按钮与选中导航/页签色彩，不改请求、事件、权限、表格列宽、运行参数或安装逻辑。
- 修复来源：旧全局主题和各功能 scoped CSS 写死绿色。新增 gated `refinedButtons.scss`，统一按钮本地颜色 tokens；仅绘制属性使用覆盖，不改变 `display`，继续保留 `[hidden]` 权限边界与移动端遮罩。
- 覆盖 Element Plus 的 primary/success/info/warning/danger、plain/text、原生按钮、弹窗、禁用和悬停；日志操作的 router-link 单独覆盖。登录页独立于主布局，单独修正其按钮，不依赖 root class。
- 已实测任务列表、创建抽屉打开/取消、运行弹窗及预设展开/取消、Python 环境和禁用安装、令牌 Skill 帮助、文件工具栏、挂载及隔离登录。主操作和登录悬停实测 `rgb(39,39,42)`，不返绿。未提交创建、运行、安装、删除、令牌或挂载操作；未退出用户登录。
- 34 项前端回归、10 项 Docker 存储测试、生产构建通过。真实浏览器样式矩阵验证 18 种按钮组合；正式页面无 console error。
- 已于 08:56 CST 热更新正式入口，后端二进制、Python/Node 环境及数据库记录不变；Master/Mongo 未重启。未来重建镜像及离线包同步更新，保留上一版回滚。详见 `artifacts/neutral-buttons-release-20261106/deployed.json` 和 `verification.json`。
- 本次未扩展响应式布局或宣称全量无障碍认证。此前窄屏验收仍为历史证据。

---

以下为上次全站改版的历史报告；其中“绿色主操作色”已被本次黑白按钮要求取代。

# 全站统一风格验收

final result: passed

用户已确认上一版任务页与公共导航，要求将同一视觉语言推广到其它模块并上线。本报告接受全站前端；不表示修改了后端业务或部署了新的 Python/Node 环境。

## 比较基准

- Source visual truth: `artifacts/refined-ui-preview-20261105/final-desktop.png`（用户已确认版本）。最初参考为 Shadcn Admin。
- Implementation: `artifacts/refined-ui-release-20261105/tasks.jpg`。
- 同状态比较：任务列表、浅色、管理员、导航展开、无弹窗；源图是 14 条示例任务，实际为 7 条既有任务，数据差异明确不作为视觉缺陷。实际旧任务未接入进度，保持未上报与灰色 ETA，不伪造百分比。
- 主比较两图均为 1440×900 像素、CSS 1440×900、DPR 1；无缩放，无浏览器外框。未通过缩放凑出一致密度。
- 全景同输入比较：`artifacts/refined-ui-release-20261105/comparison-full.png`。
- 局部同输入比较：同目录 `comparison-navigation.png`（导航）、`comparison-controls.png`（标题/搜索/表头）。均已打开检查。
- 跨模块同输入比较：同目录 `comparison-projects.png`。项目列表保留原有工具栏与回调，并非将任务状态筛选机械复制到项目。
- 真实浏览器：用户指定的已登录 9222 Chrome，仅操作管理平台页面；无关标签页未读取或操作。候选入口位于同平台的独立 HTML，正式入口在验收通过前保持原版。
- 窄屏实拍：同目录 `mobile-detail.jpg`、`tasks-mobile.jpg`，本轮 Chrome 窗口实际最小 viewport 为 500×844，DPR 1；不声称本轮全站完成 390px 验收。上一轮任务页 390px 证据仍保留。

## Findings / 修复历史

- [P1，已修复] 窄屏详情二级侧栏占据一半宽度，字段输入框被挤到不足 80px。改为窄屏隐藏二级资源栏，保留返回入口与标签页；表单 flex-basis 和内联 content 宽度一并切换为全宽。500px 浏览器复测：详情内容宽度 485，字段宽度 453，无页面横向溢出。证据 `mobile-detail.jpg`。
- [P1，已修复] 登录页换为浅色后，旧白色品牌文字和装饰仍沿用暗色背景假设。复用原品牌资产并调整色彩，删除背景装饰，恢复深色标题与绿色强调色。已用隔离登录上下文复拍 `login.jpg`，未退出或修改用户的正常登录会话。
- [P2，已修复] 通用表单 label 色覆盖运行窗口的深色命令区，降低对比度。新增命令卡局部例外，label 实测 rgb(216,232,223)，保持深色代码区域、浅色表单与固定页脚。证据 `run-crawler.jpg`。
- [P1，既有问题已修复] 首页图表在 ResizeObserver/折叠侧栏时抛出 ECharts type 异常，原线上页面也可复现。原因是图表实例被 Vue 深层 Proxy 包装；改用 shallowRef，补充原始对象身份断言：修复前测试失败，修复后通过。浏览器折叠/展开、重载后无 console error；不是隐藏异常或去掉缩放功能。
- [P2，回归阻断已消除] 初次尝试修改所有 ListLayout 的 fit 默认值，违反既有嵌入列表约定。已恢复 false 默认值，不修改旧测试来掩盖回归；爬虫/用户原有显式 fit 保留，33 项最终回归全部通过。

## 五项 fidelity surface

1. 字体与排版：沿用批准版系统字体 Segoe UI / PingFang SC / Microsoft YaHei；主标题 25px/650、列表名称约 13–14px、标签与辅助信息更轻。中文真实业务名称、空状态、长路径均实际检查，未以英文占位内容冒充。
2. 间距与布局：248px 一级导航、60px 顶栏、30px 页签；公共页面统一边距、标题间距、轻边框和 6–8px 控件圆角。任务进度仍使用原三行密度，其它表格保留业务所需列宽和本身分页；未为模板一致而删除功能。原生表头拖拽命中区不受新指示线影响。
3. 颜色与 tokens：白色内容、极浅侧栏、深色正文、绿色主操作色。首页错误统计恢复语义红色；成功/警告/错误标签仍有区分。运行命令、文件编辑器和日志控制台保留适合代码阅读的深色区域，不强行刷白。
4. 图片与图标：使用项目既有品牌资产、Lucide 导航图标及原有功能图标；本轮无新增装饰图片、无占位头像或伪造功能插画。品牌图标清晰无缩放变形；不复制参考站品牌和私人头像。
5. 文案与内容：普通列表新增简短标题说明，保留项目/爬虫/任务的不同概念；创建仍为抽屉建档，运行仍为本次执行确认，结果集和依赖说明不与启动参数混淆。只统一设计，不更改表单提交字段。

## 浏览器与功能验证

- 首页、说明、节点、项目、爬虫、任务、定时任务、数据源、用户、令牌、Python 环境、Node.js 运行时、挂载均已打开核验。
- 令牌连接 Skill 帮助正常打开/关闭；未创建、撤销或删除任何令牌。
- 创建爬虫抽屉和运行窗口打开/取消正常；实际默认命令和参数保留；未点击创建提交或开始运行。
- 详情概览、文件树/工具栏、项目依赖及历史任务速览/完整日志均核验；未清空目录、编辑文件、安装依赖或重新执行任务。
- 真实环境 env1 就绪、Node.js v22.23.3 显示正常；保留安装控制台与记录。挂载为空时保留明确空状态，无发起挂载测试。
- 窄屏任务卡、详情全宽表单、折叠导航正常；最终相关页 console error 为 0。未进行完整读屏或所有缩放组合认证。
- 33 项前端回归通过；10 项 Docker 存储单元测试通过；生产入口构建通过。
- 前端资产使用独立候选镜像，318 个运行文件通过逐字节校验；镜像基于同一个固定环境基础构建，不叠加旧应用镜像；后端二进制哈希保持不变。

## 有意边界 / P3

- 任务示例与生产历史数据不同；无进度接口时不展示假的进度或 ETA。
- 其它模块主操作保留原位置和回调，统一字号、表面和间距，不为视觉复刻改变权限逻辑。
- 文件编辑器/日志主题与普通管理页面不同属于有意设计。
- 第三方依赖仍有原有的大 bundle 提示和旧深选择器警告，不作为本轮全站改版进行依赖升级或大规模打包重构。
- 本轮不调整运行参数、SDK、存储、NAS、环境管理等后端行为，不触发真实任务或软件安装。登录仅验证已有公开表单。

## Implementation checklist

- [x] 全景与局部成对视觉比较、五项 fidelity surfaces 已检查。
- [x] P1/P2 问题已修复并复拍，无剩余阻断项。
- [x] 真实数据页面与关键弹窗核验，不以构建成功替代浏览器检查。
- [x] 测试通过；发布采用静态入口原子替换，不重启执行容器；旧版和离线包保留回退。


## 2026-11-06: 实际内置字体，而不只是调整系统字体栈

- 上一版确实只有系统字体回退顺序、字号/字重调整；线上 `document.fonts` 没有注册任何自托管字体。
- 这次内置 Noto Sans SC 原始 WOFF2 可变字重 400–700，101 个 Unicode 分片合计 4,500,544 bytes；98 个散列静态文件、3 个小分片由 Vite 内联。原始二进制未修改；完整 OFL、官方来源 URL 与逐文件 SHA-256 随源码/离线包保存。正常构建、运行无需访问字体 CDN。
- 菜单、正文、表单、弹窗、登录页及列表使用统一字体；表头 13px/600、列表正文 14px/400、名称 14px/600，辅助信息保持层级。命令、ID、编辑器与日志保留原等宽字体，FontAwesome 图标族不变。
- 真实 Chrome 已验证 8 个列表、挂载/运行环境原生表格。正式入口加载了 12 个字体分片，零字体错误、零外部字体请求；实际样本文字宽度与原微软雅黑不同，不以系统 fallback 栈或 `document.fonts.check` 冒充换字体证明。
- 36 项前端回归 + 10 项 Docker 存储测试通过。任务与爬虫列表实际 DOM MouseEvent 列宽拖动验证通过，非目标列不变，固定列保护/重置正常；未声称物理触屏认证。一次过早执行的宽度断言发生在首帧布局结束前，等待布局稳定后原逻辑复测通过，没有为此修改生产代码。
- 正式页面无控制台错误；黑色按钮保持。服务器 HTTP 逐一校验 98 个字体文件的字节、MIME 与哈希；本地/服务器源码、预构建产物、后端二进制一致。
- 已原子切换静态首页，并更新后续容器镜像与离线安装包；未重启 Master/Mongo，也未变更任务、数据库、虚拟环境或运行配置。新首页 SHA-256：`137956323d0207f5540e3ed5855c0857227c84f131a7d38c5d57dd34c96fb8ac`。
- 审计证据：`artifacts/font-webfont-release-20261106/`。字体分片来源/许可证：`frontend/public/fonts/noto-sans-sc/`。


## 2026-11-06: 挂载路径前缀改为 /mnt/crawlablite

- 正式生成配置显式设置 `CRAWLABLITE_MOUNTS_ROOT=/mnt/crawlablite`，Master/同机 Worker 都映射同一宿主机管理根目录。保留 `/mnt/storage` 只读根、单向传播的兼容映射；未启用挂载的节点不自动启用。没有改动宿主机管理目录、凭据、NAS 文件或已存别名。旧前后端默认回退保持兼容，页面使用后端报告的真实新前缀。
- 36 项前端回归、4 项隔离 Bash/Compose 生成测试通过（Master、同机 Worker、独立 Worker、幂等与非法参数不覆盖）。
- 生效前两次确认任务/Python/npm 作业均为 0，并取得本机使用锁，只停止并重建 Master；Mongo 容器未重建，数据库持久记录、环境配置、挂载记录和凭据哈希保持一致。运行镜像使用先前已经验证的字体版本；后端和首页字节未改变，无额外镜像构建或离线大包导出。
- 实机临时 tmpfs 验证：两个入口看到同一 inode/设备，动态子挂载能互相读写；只读子挂载拒绝写入；卸载后两个入口都拒绝本地回落写入。只使用独立临时目录，没有连接 NAS、没有写入 NAS 文件；测试目录和子挂载已清理。
- 浏览器新增弹窗已显示 `/mnt/crawlablite/nas-shared`，未提交表单，随后取消；保留 Noto Sans SC 和黑色按钮。
- 审计与可回滚备份：`artifacts/mount-prefix-release-20261106/`。一次部署辅助脚本字符串的语法错误发生在执行前，没有修改线上状态，修复并通过语法检查后才执行变更。

已知旧问题：打开新增挂载弹窗时，当前 Chrome 对原有 `pattern="[a-z0-9][a-z0-9_-]{0,47}"` 的 Unicode Sets 解析发出校验警告。本次仅修改部署配置，没有改该输入框；服务端别名校验不变，不宣称该弹窗零控制台报错。


## 2026-11-06: 挂载标识与 Python SDK 路径查询（开发验收，尚未上线）

- 开发版本为平台0.2.31 / Python SDK 0.4.0。挂载新增本机唯一 `key`，与目录别名独立。旧记录默认沿用 alias，不复用不唯一的旧显示名称；原加密凭据保持不变。旧客户端改目录时未传 key 也保留原标识。
- 后端复用现有只含协调信息的 runtime 目录，将 key/alias/source/read_only 投影原子发布到 ready.json；不共享用户名、密码、密文或管理令牌。发布失败使控制租约失效，拒绝继续信任旧清单。32项长路径清单及同机 Worker 使用锁均已验证。
- `mount_path("nas_shared", writable=True)` 或 `mount_path(source=UNC, writable=True)` 返回 Path；逐次读取，无长期缓存、不新建服务。校验活跃 owner、会话、宿主机启动/目录身份和容器内实际 CIFS 挂载。未挂载、错共享/模式、只读写入要求、原路径歧义均明确失败，不回落本地。writable 仅排除只读，不作 NAS ACL/在线或空间保证。
- Runner 在全局环境之后注入当前节点的专用挂载配置，过滤伪造的同名前缀；禁用/异地主机不会继承 Master 的根路径。已有任务的使用锁继续阻止改已有映射和卸载，新增其他映射仍可供运行中的 SDK 查询。
- 前端增加挂载标识列、默认生成与独立编辑、简短可折叠 Python 用法；修复原 input pattern 在 Chrome Unicode Sets 中的无效连字符表达式。使用真实 SFC/SSR、Node v 原生正则和生产构建验证，没有把它冒充线上浏览器验收。
- 42组本地最终验证通过，含36项前端回归、Docker存储/构建器检查、Go单元/HTTP及目标包vet、skill校验。实际0.4.0 wheel在隔离Linux容器通过54项SDK测试，无skip；另验证新建0.4.0环境及已安装0.3.0/0.2.0的inspect与安装操作保留原pin，完全离线，不变更用户环境。
- 两次全新隔离 Samba/CIFS 基线验证通过：后端发布 → SDK 按标识/UNC解析 → 真实共享写入读回；改目录保留标识、只读拒绝、删除后不可查询/本地回落。没有联系用户 NAS；临时容器、网络及挂载全部清理。正式 Master/Mongo ID、StartedAt、首页/源码及挂载记录/凭据哈希均未改变。
- 已更新 crawlablite-adapt（含按需挂载适配引用及UI元信息），不要求管理令牌、不自动安装SDK或改原存储逻辑。前后端预构建目录、0.4.0 wheel与源码均分开保留。发布还需准备匹配SDK的新固定运行环境镜像并按空闲任务窗口更新容器；旧虚拟环境不自动升级。
- 已知非本次问题：扩展vet仍报 service_v2.go:254 的历史 RunnerV2 锁值复制；本次未顺带修改。生产构建仍有既有 CSS >>> 及大chunk警告。首次技能校验因Windows默认GBK失败，使用UTF-8重验通过；SDK测试包补齐schema fixture。隔离venv测试修正/tmp的noexec及256MiB容量不足后通过，未降低平台磁盘阈值。
- 证据：artifacts/mount-sdk-development-20261106/，含原文件备份、最小diff、最终回归、wheel逐文件哈希、Linux/真实CIFS与正式环境未变验证。此条仅记录开发和隔离验收，未声明已上线或已验证用户NAS写入。


## 2026-11-06: 挂载标识 / SDK 0.4.0 已上线（平台0.2.31）

- 上线前及切换前任务、Python/npm安装、定时任务均为0；实际仅Master运行，无在线Worker。只重建Master，Mongo容器和持久数据不变。Master从0be1f220切换为3b113b59，新镜像ebc95dc9、固定SDK环境59eeea0c；完整标识和哈希见发布审计。
- 内置SDK已真正安装0.4.0（非仅复制源码），离线固定环境只更换SDK，不下载包、不改OS/Node/Python依赖；保留旧SDK wheel。运行资源、环境变量、权限、端口与原版一致；.env仅追加新的固定构建环境引用。
- 现有nas-shared自动获得同名唯一key；映射的NAS原路径、目录、只读模式、凭据密文和AES密钥不变。宿主机CIFS挂载ID193保持，未重新挂载、未写用户NAS文件。已在真实容器用内置SDK分别按标识和UNC解析到/mnt/crawlablite/nas-shared，只作路径查询。
- 浏览器实际GET确认v0.2.31、五列新表头、key本机唯一。新增弹窗默认生成nas-shared-2，目录自动填充标识、手改标识后独立均验证；取消而未提交。原生Unicode Sets pattern通过，无页面错误；黑色按钮和12个已加载Noto分片保持。
- 原7个任务及用户/令牌/爬虫/环境等持久记录哈希一致。已有虚拟环境SDK文件、metadata、pyvenv.cfg逐项保持；线上env1实际仍使用SDK0.2.0且ready，没有自动升级。此环境需另行升级SDK后才能调用mount_path。
- 全部461个正式静态文件HTTP字节校验通过，其中135个旧哈希资源用于兼容已打开页面。离线包已原子更新，三镜像配置及27个压缩/解压层哈希均验证；不以Docker导出配置摘要冒充运行镜像ID，而是核验不可变rootfs层。
- 按此前授权清理4个旧生成构建目录及两代更早离线回滚包；保留当前包、最近一版59c4725f镜像/离线包，以及构建元数据。新候选重复构建目录也已移除，最终剩余空间约2.31GB。没有删除数据库、结果、爬虫、虚拟环境或无关容器。
- 发布证据及可回滚备份：artifacts/mount-sdk-release-20261106/。首次清理校验遇到Docker/containerd的导出配置摘要差异，在检查原镜像层与归档层一致后才删除更早回滚包；未据文件名盲删。

## 2026-11-06: 挂载页说明集中到「使用说明」（已上线）

- 移除标题介绍、同机范围徽标、迁移说明及表格下方常驻 SDK 入口；统一放到右上角「使用说明」按钮，点击后按「适用范围 / 使用方法 / Python SDK 用法」展示。初始化步骤也在说明中按需显示。错误、处理中、任务占用和表单校验仍就地反馈，不隐藏影响操作的原因。
- 帮助与新增/编辑共用一个有明确模式的 Element Plus 对话框，避免当前旧组件版本多个隐藏对话框争用焦点。帮助关闭动画保留原内容，不闪现凭据表单；打开时聚焦关闭按钮，Tab 循环留在弹窗，Escape/「知道了」均可关闭并返回触发按钮。只读帮助不提交挂载请求，也不覆盖正在编辑的凭据。
- 36 项前端回归、10 项 Docker 存储测试和 4 项构建器测试通过。真实 Chromium 验证默认说明隐藏、三个分组与代码显示、键盘焦点、开关及零业务写请求；正式入口已复验，原挂载标识、路径、状态和黑色按钮 / Noto 字体保留。未以模拟 DOM 或构建成功替代浏览器验收，未声称物理触屏认证。
- 静态入口原子更新；Master/Mongo 的 ID、StartedAt 和运行镜像不变，后端、持久数据、虚拟环境 SDK、配置、挂载密文和 CIFS ID 均未改变。未重挂 NAS、未做 NAS 文件写入。新首页 SHA-256 为 cd32409627c01d4c9f94cdb451a973b3040ff7dce8b66cf1966f7f50e600d778。
- 后续重建使用的新镜像为 715ae43d，仍基于 SDK 0.4.0 固定环境 59eeea0c，并非在旧应用镜像上叠加。731 个静态文件（含旧哈希兼容资源）全部 HTTP 字节核验；离线包三镜像配置及 27 个压缩 / 解压层校验通过，当前包与最近回退版保留。
- 初始候选触发已有「不发布 source map」守卫后，仅从派生发行目录排除 Vite 复制的第三方 vendor map，原文件保留。浏览器发现焦点问题后重新构建了候选，没有把首版候选切到正式入口。部分动画断言过早及 HTTP 页缺少 crypto.subtle 的辅助断言已按实际运行条件调整，未修改业务逻辑来迎合测试。
- 审计、测试、只读浏览器验收及可回滚备份：artifacts/mount-help-release-20261106/。

## 2026-11-06: 已有 Python 环境原地升级 SDK（平台 0.2.32，已上线）

- 运行环境 → Python 新增 SDK 版本和升级入口，显示最近检查版本及所属节点提供的兼容目标；确认弹窗明确环境、节点和版本，不自动升级任何旧环境。旧节点未声明升级能力时禁用入口，不把内置 SDK 已更新误当作虚拟环境已升级。正常已是目标版本时禁用；环境需处理时允许同版本重试修复。
- 新增管理员专用 POST /python-environments/:id/upgrade-sdk，绑定 expected_sdk_version / target_sdk_version，拒绝任意版本、旧快照和不支持的节点。沿用生命周期互斥、环境 CAS、任务/排队/执行占用检查和节点本机独占锁；复用异步租约、日志控制台及终态恢复，不新增服务。节点同一 agent 会话也能更新/清除能力。
- 升级仅使用节点自带的 SDK 0.4.0 wheel，预检 Python、wheel 元数据/允许路径、实际 SDK 版本、grpcio 1.84.0 / protobuf 7.36.2 及已有依赖。离线 --no-index --no-deps --force-reinstall 只更新 SDK，不运行项目代码、不升级第三方库、不改环境 ID 或爬虫绑定。普通依赖安装仍保护当前 SDK pin。
- 进度按准备、升级前检查、安装、兼容检查、库清单展示；不把预检当成已完成安装。升级失败不冒充成功或自动回滚/重放，环境保持需处理状态并保留旧成功清单；用户可显式重试，含 SDK 元数据缺失或目标版本部分安装的修复。安装完成后校验 SDK 导入、目标版本和依赖，再恢复就绪。
- 37 项前端回归、10 项 Docker 存储测试、4 项构建器测试及目标 Go 单元通过。两次隔离 Linux 基线均无 skip：真实 0.2.0/0.3.0 → 0.4.0、SDK-only 包清单保持、任务锁阻挡、旧快照拒绝、安装失败/缺失 SDK 后重试；真实 JWT HTTP → Mongo 租约 → 原 venv 离线执行 → 结果/版本更新 → 绑定不变闭环通过，同版本修复及 preflighting 上报也验证。
- Pythonenv 完整 vet 通过；controllers 的原有未具名 BSON 等复合字面量警告未顺带修改，排除此项后其余 vet 检查通过。最初全量 controllers 测试依赖未启动的 localhost:27017 而失败，随后使用独立 37023 Mongo 完成所需 HTTP 集成；没有连接生产数据库运行测试，也未掩盖已有检查问题。
- 仅在任务、安装作业和定时任务为 0 时重建 Master；Mongo、运行配置、虚拟环境 SDK 文件/metadata、爬虫等持久记录、NAS 挂载和凭据不变。正式平台 v0.2.32、新 Master f097c5f7、新镜像 1a822daa；固定 SDK 0.4.0 环境 59eeea0c 未改。用户 env1 仍是 ready / SDK 0.2.0，没有代用户提交升级。
- 正式 Chromium 已显示 env1 的 0.2.0 → 0.4.0 按钮和准确的确认提示；只点取消，零业务写请求、零页面错误，取消后按钮恢复可用，SDK 与关键依赖仍未改变。1001 个正式静态文件逐项 HTTP 校验，本地派生产物对齐；三镜像离线包的配置与 27 个压缩/解压层哈希校验通过，保留当前与最近回退版。
- 证据、源文件备份、可复现测试及发布回退：artifacts/python-sdk-upgrade-20261106/。所有 SDK 实际升级测试只在临时容器/环境中进行，未写 NAS 文件。

## 2026-11-10：日志阅读与用户弹窗（开发验收，尚未上线）

- 日志页采用紧凑任务摘要、页签右侧任务操作和单行日志工具栏；保留进度/节点/真实异常，移除当前日志页重复入口及普通取消的重复红色提示。下载、原文、每页行数、换行和保留说明集中到「…」，读取失败、配额/磁盘暂停仍就地告警。不修改服务端日志内容、轮转策略或存储上限。
- 同一隔离输入、1440×900 CSS 像素、DPR 1：日志可读高度由 286.125px 增至 530.5px（约 +85%），放大阅读为 756px。保留 14px 等宽字，行高从 21px 调整为 25.2px，默认换行；等级颜色与原文下载不变。新增加的放大视图可 Esc 返回，不重建编辑器；监听器/尺寸观察器随离开页面清理。
- 新增用户由默认 80vw / 15vh 的通用双列弹窗改为 520px 居中单列表单；批量创建按需加载并扩展至 920px。明确标题、黑色主按钮、置顶标签、统一输入高度、可显示密码，短屏只滚动内容且保留操作区。沿用单个/批量提交、普通用户默认角色及批量编辑的勾选字段语义，不改 API 权限。
- 发现并修复两个交互问题：暂停在途日志读取后旧请求可能留下永久 loading；旧 Element Plus 的隐藏表格弹窗会干扰批量创建时的 Tab 边界。前者继续使用现有版本号隔离迟到响应，后者仅在用户弹窗可见时管理 Tab 焦点并在卸载清理，不修改第三方包或全局弹窗。提交过程防重复和误关闭，失败保留输入并提示检查列表后再决定重试。
- 38 个前端回归脚本全部通过，生产构建通过。独立真实 Chromium 对生产构建验证：分页/最新、搜索/空结果、原文/下载/换行、读取失败重试、真实滚轮暂停跟随、轮询暂停/恢复、放大/Esc/焦点、单个/批量创建及选择性编辑。390px/768px/短屏弹窗居中，窄屏三个详情页签均可见，无页面横向溢出；页面异常为 0。必填/密码最小长度与一次创建仅使用内存模拟 API，没有生产用户写入，也没有实际启动/停止任务。
- 测试边界：9222 Chrome 的平台标签页 CDP 调用未响应，未继续强制恢复或修改该浏览器；本次不冒称线上验收。Vite 开发预打包曾出现 `RefImpl is not a constructor`，改用真实生产构建完成本次 UI 验证，未顺带升级/补丁依赖。生产构建无该异常，仍有原有旧深选择器及大 chunk 警告。首次几处定位/时序断言已按实际可访问名称、隐藏批量表单及真实布局修正；发现的 Tab 焦点和窄屏菜单问题修复后重新构建、完整复测。
- 尚未发布、未连接 SSH、未更新离线包，也未重启任何服务器容器。后续发布需按现有流程同步匹配的前端产物/镜像；当前任务、用户、虚拟环境和 NAS 不在本轮变更范围内。
- 备份、最小差异、构建日志、回归结果、浏览器脚本与截图：`artifacts/ui-logs-users-20261110/`。五项视觉检查：沿用本地 Noto Sans SC/等宽代码字体；收紧层级和留白；中性色主操作并保留日志语义颜色；仅使用原有图标/简单功能 SVG，无装饰素材；常规帮助按需显示，错误及功能边界不隐藏。

## 2026-11-10：日志阅读与用户弹窗已上线（静态更新，无容器重启）

- 正式入口已原子切换，首页 SHA-256 为 `5724588625742500c6d1630c3e2d58382901e6104aa7fb5633f5a193ccb70fc8`。保留旧哈希资源以兼容已打开页面；1814 个静态文件逐项 HTTP 字节验证，本地/服务器派生发行目录一致，均不包含 source map。原后端二进制 SHA-256 不变。
- 发布前和切换前均确认运行/排队任务、Python/npm 作业为 0；未停止或新建任何真实任务。Master `f097c5f7`、Mongo `61842a12` 的完整容器 ID / StartedAt 不变，健康正常。用户/令牌/爬虫/任务等持久记录、环境 SDK 文件与 pyvenv.cfg、配置和 NAS 挂载凭据/CIFS ID 均通过前后校验。
- 候选入口和正式入口均使用独立 Chromium、真实后端只读验证：历史任务日志可读高度 530.5px、14px 等宽字与 25.2px 行距、默认换行、放大/Esc；新增用户弹窗 520px 居中、Tab 边界与取消；390px 页面三个详情页签可见、无横向溢出、弹窗适配正常。零业务写请求、零页面异常、零资源请求失败，没有创建真实账号或重新运行任务。使用 10 分钟、仅内存保存的临时会话，签名密钥未离开服务器，不创建令牌记录，也未操作用户原浏览器标签页。
- 重新通过 38 个前端回归脚本、10 个 Docker 存储测试和 4 个构建器测试。保留原固定 SDK 0.4.0 环境镜像，后续重建镜像为 `b404b2f3`，当前执行容器仍运行原镜像 `1a822daa`；并非重启容器或叠加旧应用镜像。默认预构建目录已同步为 `deployment/frontend-logs-users-20261110`。
- 离线包已原子更新，345214976 bytes，SHA-256 `5aab8ee11eeb2c79da0de6565c84023592423cc56604e396c27cc6d2d251f50e`；三镜像配置及 27 个压缩/解压层均验证。保留本次更新前镜像/329133568-byte 离线包作最近回退；按既有保留策略只清理更早离线备份和本次生成构建目录，不动用户数据、爬虫代码、环境或 NAS。
- 首次切换后，额外的运行配置校验因 Docker 挂载列表顺序不稳定而误报，已自动回退旧入口、源码与镜像标签，容器未重启。8 次只读采样重现原始完整哈希，Config/HostConfig 内容恒定、按 Destination 排序后的配置哈希唯一；据此仅修正无序挂载列表的规范化比较，保留真实配置/挂载身份校验，再次发布及正式浏览器验证通过。未隐藏或绕过配置差异。
- 审计、回退、真实浏览器截图/报告与校验结果：`artifacts/ui-logs-users-release-20261110/`。开发阶段记录仍保留在上一节，本节是最新上线状态；页面需刷新后加载新版资源。

## 2026-11-10：亮暗主题、鲜明图表、侧栏滑动选中与任务操作（开发验收，未上线）

### 范围与状态

- 任务详情返回/重新运行/删除统一为 34px；实测概览三个按钮 top 均为 405.1875px。删除为概览独立按钮，保留原权限、任务占用、互斥和二次确认；日志/数据页均无删除按钮和重复详情菜单。任务列表仍保留原操作菜单。
- 顶栏新增双语亮/暗切换，默认亮色；暗色采用黑绿基调、分层炭黑面板与可读的灰白文本。首屏脚本提前恢复浏览器偏好，刷新及跨标签页同步通过；存储不可用或偏好值异常不会阻断切换。仅保存外观，不写入账号、令牌或后端配置。
- 主页绿/蓝趋势线、实线/虚线区分两类指标；提高线宽、对比和悬浮信息清晰度，不使用可能制造峰值的平滑曲线。状态条使用语义色，节点/爬虫分布为蓝/紫，条高 10px，数量/占比保持原值。主题切换不重新请求统计；图表翻译不再修改调用方配置，保留主题/语言切换时的原始翻译键。
- 侧栏只保留一个持久的选中背景，按真实菜单位置做 280ms transform 动画；收缩、滚动、子路由、语言和可见菜单变化均重新测量。展开时 221×37px、收缩时 51×37px 与选中菜单位置吻合；减少动画偏好取消移动过渡，观察器/事件和未完成帧在卸载时清理。收缩后的图标菜单仍保留可访问名称。
- 不升级依赖、不更改 API/任务执行/日志存储/环境或挂载。没有 SSH 发布、容器重启或真实业务写入；本节是本地验收，不代表正式平台已经更新。

### 视觉依据与比较

- 参考图：用户提供的参考图（未纳入源码仓库），1522×1012。仅采用用户指定的黑绿视觉语言，不复制无关的套餐、计费或余额功能。
- 真实应用截图：`artifacts/ui-theme-navigation-20261110/` 内的 `before-home.png`、`final-home-light-top.png`、`final-home-dark-top.png`、`final-home-dark-charts.png`、`final-home-dark-distributions.png`，桌面 1280×720 CSS px / 1x；`final-user-dark-mobile.png`、`final-home-dark-mobile.png`、`final-logs-dark-mobile.png` 为 390×844 CSS px / 1x。
- 已把参考图与实际暗色截图同次打开对照；另按同一桌面视窗对比旧/新主页及亮/暗配色。来源是不同产品、不同截图区域，故不冒称整页像素级克隆。任务操作区用实际按钮坐标和截图做局部比较；用户弹窗、日志选项、运行环境等另有独立截图。
- 字体：保留本地 Noto Sans SC 和等宽命令/日志字体，不退回模糊的系统衬线字；标题、数量、辅助文字权重分层。
- 间距：保留既有页面和卡片布局，只调整操作对齐和图表可读性；窄屏三个任务页签完整可见，无页面横向溢出，用户弹窗宽约 366px / 左右各 12px，居中显示。
- 色彩：面板 #171b18、页面 #0c0e0d、选中 #22c55e；普通、辅助、选中控件、错误状态等代表性文本对比度单测均不少于 4.5:1。错误仍为红色、等待为琥珀色，不用绿色掩盖异常。日志/编辑器保留自身语法配色，不通过反相滤镜伪造暗色。
- 图像/图标：复用现有品牌图和图标库，日/月图标来自已安装 Lucide；无新增栅格资产、装饰占位图或伪造外部站点内容。
- 文案：开关动作与实际下一主题一致，双语齐备；数量、SDK 状态、数据来源和不可撤销确认不改业务含义。截图使用只读测试数据，不冒称线上统计或真实安装结果。

### 修复与复测记录

- 初版暗色中，新增用户的活动页签仍是黑字、部分运行环境提示过暗、日志选项按钮/结果说明和部分原生面板残留亮色。已补充对应 token/状态样式并重新生产构建，`final-user-dark.png`、`final-python-dark.png`、`final-log-options-dark.png`、`final-task-data-dark.png` 已复验。
- 侧栏深色 hover 曾被旧亮色 `!important` 规则覆盖而出现白块。已明确覆盖深色 hover，并令活动项保持透明以露出移动选中层；最后复测非活动 hover 为 rgb(37,49,42)，活动项背景透明，底层选中为 rgb(34,197,94)。收缩图标没有名称的问题同时通过显式 ARIA 标签修复。
- 原有测试中“详情必须含完整日志菜单”“减少动画媒体块必须只有一个”等断言已按新需求更新；原权限、占用、提交和减少动画行为断言保留并增加新行为测试。最初因新增组件依赖而缺失的测试 mock 已补齐，不是跳过测试。
- 浏览器只读评估沙箱不提供 requestAnimationFrame，曾导致逐帧采样辅助脚本失败并重建工具会话；未修改应用来迎合此工具。动画证据来自实际 geometry/transition 和模块测量/生命周期测试，不声称完成逐帧录制或物理触屏认证。

### 验证与边界

- 39 个前端回归入口通过，新增 `tools/test_theme_navigation.cjs`；Vite 生产构建通过。保留原有深选择器、大 chunk 和静态/动态 import 警告，不冒称所有警告清零或完成全库 typecheck。
- 应用内 Chromium 对真实生产构建 + loopback 内存 API 验证两主题、刷新/跨标签、删除确认后取消、日志放大/Esc、用户弹窗/Tab/Esc、手机导航和三个页签；`browser-qa.json` 为 passed、页面 error 日志 0、API 写请求 0。没有启动/停止任务、创建用户、安装依赖或向 NAS 写文件。
- 临时 viewport 已恢复，候选预览保留：`http://127.0.0.1:5188/#/home`。测试数据、脚本、截图、原始备份和可复现差异在 `artifacts/ui-theme-navigation-20261110/`。正式发布仍需派生无 source map 的发行目录，按既有基线/回退/静态校验流程上线；当前 Docker 默认发行路径没有擅自切换。
- 当前无待修复 P0/P1/P2；第三方编辑器的既有深色语法皮肤保留，未顺带全面重构旧组件库。
- 收尾另从全新 `build-final/` 构建，461 个文件；保留迭代 `build-current/`，不把多次构建残留当作必要文件。两次入口 hash 不同，主 JS source map 中 2048 个原始源文件/内容哈希集合完全一致；没有把两次产物冒称字节相同。干净最终入口 `/assets/index-6b0f34eb.js` 已重新验证双主题、按钮对齐、390px 日志、完整离开后重进及直接刷新自动读取日志。先前过早捕获的尺寸过渡/读取中截图已等待布局或读取完成后重拍，不为测试时序改动业务逻辑。

final result: passed

## 2026-11-10 暗色表格分隔线修复与主题发布

- 证据：浏览器实测定时任务暗色表头的右边框为 `rgb(229,233,239)`、拖拽线为 `rgb(184,195,204)`；旧列表选择器优先级高于通用暗色覆盖。
- 修改：所有共用表格、任务列表的列边界/拖拽线/悬停/拖拽代理读取统一主题变量；暗色边框 `#303a33`、常态拖拽线 `#46584b`，悬停略增强，正在拖动时保留绿色定位线。亮色的原颜色回退值完整保留。
- 本地验收：定时任务亮色表头实测与修复前逐项一致；暗色定时任务、任务、用户列表计算样式通过；真实拖拽名称列增加 50px，所有其他列宽不变；390px 页面无外层横向溢出。39 个前端脚本、4 个构建器测试、10 个存储测试通过。生产构建成功，保留现有大 chunk/旧深选择器警告。
- 本轮同时发布已验收的亮暗切换、图表配色、导航滑动高亮和任务详情按钮整理；发布证据单独记录在 `artifacts/ui-theme-release-20261110/`，本地示例验收不冒称真实生产浏览器验收。
- 发布采用固定运行环境 + 原后端二进制；静态入口原子替换、保留旧 hash 资源，后续重建镜像/离线包同步，执行容器不重启。最终状态以该目录的 `deployed.json` / `verification.json` 为准。

## 2026-11-11 采集视图 · 本地实现验收（未发布）

### 视觉依据与证据

- 本轮目录：`artifacts/ui-collection-view-20261111/`。
- Source visual truth：该目录的 `visual-target.png`（1717 × 916），以用户最后“去掉大标题整行、把新建项目和刷新下移到查看全图同排”的批注覆盖原图。
- Rendered implementation：`http://127.0.0.1:5193/#/collection-view`，现有 Vue 应用生产构建，独立合成数据，不代理生产接口。
- 桌面截图：`final-dark.png` / `final-light.png`，1664 × 916 pixels；CSS viewport 1664 × 916，DPR 1。窄屏截图 `mobile-dark.png` / `mobile-light.png` 为 390 × 844 pixels，CSS 尺寸相同，DPR 1。
- 归一化：原参考保留不动；`source-normalized.png` 仅裁掉参考右缘 53px，以得到 1664 × 916 的等密度比较。不重绘、不缩放截图。参考被裁掉的旧工具按钮原位置已被用户批注覆盖；新按钮的完整显示由实际 DOM 尺寸与独立工具栏近景核验。画布是可自由平移缩放的实时布局，不将原图的世界坐标或画布缩放数字当成固定像素规格。
- Full-view comparison：`comparison-final.png`。原图与最终实现放在同一张对照板中打开检查；并非凭记忆或分别查看图片作结论。
- Focused comparison：`comparison-active-branch.png` 核对项目 / 爬虫 / 任务卡片、连线、状态、进度与操作条；`comparison-toolbar.png` 核对删除标题行后的工具栏。
- 其他状态：`empty-light.png`、`non-manager-light.png`、`read-error.png`。最终实际浏览器交互记录在 `browser-interactions.json`，最新预览页控制台 error / warn 为 0。
- 原先 CSS viewport 1717 但截图只取到 1664px、以及快速切换后旧合成帧的截图不作最终裁切或字体验收依据。最终重新打开预览，在 CSS 与 PNG 宽度一致时采集；没有为截图修改业务 DOM。

### Findings 与迭代历史

1. **[P1，已修复] 暗色画布仍为亮底。** 初版 `iteration-1-dark.png`、`comparison-iteration-1.png` 中卡片变暗但画布仍白。原因是 Vue scoped CSS 仅将 `:root` 而非整个后代选择器置为 global；修为完整的根主题后代选择器，新增 SFC 编译断言防回归。最终 canvas 背景计算值 `rgb(12,16,14)`，见 `final-dark.png`；亮色仍为 `rgb(250,252,251)`。
2. **[P2，已修复] 节点文字在全图缩放下过小。** 初版与 `iteration-2-before-typography.png` 的主标签偏小。节点从 280 加宽为 300 world px，主标题从 14 提到 17px，项目标题 19px、650 字重；命令、状态、元信息与操作文字同步增强。最终实际字体为 `Noto Sans SC / PingFang SC / Microsoft YaHei / system`，节点字重与现有主题一致。后修复证据为最终全图和卡片近景，不把原 mock 的大号侧栏文字生搬到现有应用。
3. **[P2，已修复] 缩小后的背景点阵过密，窄屏初始全图难读。** 改为缩小时跳过次级网格，使点距至少 16px；小视口首次进入优先给可读的首项目视角，而不是把所有节点压成小字。保留手动查看全图与相机恢复，不在每次刷新或窗口变更时强制跳回。新会话 390px 实测初始 75% 视角、18px 网格，见 `mobile-light.png` / `mobile-dark.png`。窄屏画布内的截断属于可平移视口，外层没有横向溢出，工具栏和缩略图始终完整可用。
4. **[已验证] 展开、拖动和定位不会修改归属。** 展开舆情项目之前 / 之后根节点屏幕坐标完全相同；拖动任务只改变该节点坐标，连线随动；资源请求记录写入数为 0。定位 / 再次定位仅改变相机，缩略图仍保留全部项目节点。

### 五项必查表面

- **字体 / 排版**：沿用本地加载完成的 Noto Sans SC 与中文系统回退，不新增字体下载；主标签 17 / 19px、650 字重，命令等宽、状态和数字独立层级。长标签省略且保留 title；实际标题与命令不使用 `v-html`。最终近景可读，低倍全图允许概览，提供缩放和定位恢复可读视角。
- **间距 / 布局**：无可见 h1 / h2 大标题；桌面工具栏“定位项目 / 自动布局 / 查看全图 / 新建项目 / 刷新”top 均为 107px、height 均为 34px，刷新最右边为 1644px，小于 viewport 1664px。单画布、无分区框、项目树之间至少 320 world px；独立爬虫为虚拟根。现有侧栏、顶栏和标签栏原样复用。390px 工具栏自然两行，不把操作按钮挤出窗口。
- **颜色 / tokens**：亮色中性面板、暗色黑绿元素，读取既有主题 tokens；活动路径绿色、其余连线低对比灰绿，待执行 / 失败状态使用语义色。新建按钮亮色黑、暗色绿。无亮白竖线或白色画布残留。
- **图像 / 图标质量**：没有需要新生成的位图；沿用平台既有品牌资源和已安装的 Lucide 图标。数据相关连线、端口和缩略图使用真正的 SVG 图形层，节点为可交互 DOM，不用静态图片冒充界面，也没有用自绘 logo / emoji 替代设计资产。
- **内容 / 信息真实性**：保留项目 → 爬虫 → 任务关系与“独立爬虫”；项目选择是定位而非筛选。任务阶段进度只来自有效 v1 API 上报，不按耗时、结果量或完成状态推算。未上报显示未上报；这比概念图多的状态说明是业务真实性约束，不是设计漂移。演示数据明确隔离，不冒称生产任务。

### 交互、权限与回归

- 实际指针验证节点拖动、空白处平移、滚轮缩放、缩略图定位；实际键盘验证画布平移、节点把手移动；布局 / 视角重新载入后恢复。
- 搜索已加载节点可展开所属层级并聚焦；项目展开后根节点不跳位；反复定位同一项目有效，其他项目不被筛除。
- 打开现有新建项目、运行爬虫、停止任务确认并取消；没有提交创建、运行、停止或重跑请求。非管理者不显示运行 / 停止入口。
- 验证 236 个爬虫按 100 → 200 → 236 加载；历史任务 8 → 16 按需增加，前端上限与后续列表入口有单测。失败时保留资源并可重试；空状态有明确创建入口。隐藏页轮询清理、并发上限、失败退避、迟到响应及无效 / 越界布局记录由既有轮询测试和新增单测覆盖。未额外模拟浏览器策略禁止 storage；写入异常的代码路径会回退为当前会话布局。
- 41 个前端测试脚本通过；Vite 生产构建通过。既有深度选择器 / 大包警告保留。全库类型检查仍受既有 typeRoots / i18n 声明问题阻塞，不声称全库 typecheck 已通过。
- 临时视口与浏览器可见性已恢复，临时测试页已关闭；保留最终预览标签。发布路径和 Docker 容器未改动，不影响现有生产任务。

### Open Questions / Follow-up Polish

- 无需要用户澄清的核心行为；没有待修复 P0 / P1 / P2。
- P3：双指缩放代码及锚点数学已实现，但没有触摸硬件实测；未来可针对重度使用补充触屏设备兼容验证。已有指针、键盘和按钮替代方式。
- 本轮是已接真实 API 结构的本地实现，不是生产部署。上线前仍按既有发布校验与回滚流程处理。

**Implementation Checklist**
- [x] 删除大标题行，新增 / 刷新与全图按钮对齐。
- [x] 同一画布、独立爬虫、项目定位、可拖动 / 缩放 / 折叠节点。
- [x] 复用原操作权限、弹窗和任务提交守卫。
- [x] 分批读、只读布局、刷新保留状态、失败重试。
- [x] 源图与实际渲染的整图及近景对照，亮暗 / 窄屏 / 空 / 错误 / 权限状态核验。
- [x] 保留原模块操作和既有本地去副标题变更，不擅自上线。

final result: passed


---

## ui-collection-polish-20261111

# 采集视图交互与弹窗修复 · 2026-11-11

## 证据与范围
- Source visual truth：`artifacts/ui-collection-polish-20261111/user-feedback.png`（用户截图，1850×805）。这是待修复的问题参考，不是要求逐像素复制的大弹窗。
- 同视口修复前重现：`artifacts/ui-collection-polish-20261111/before-project-light.png`（1664×916）。
- 修复后：同目录 `after-project-light.png`、`after-project-dark.png`、`after-canvas-light.png`、`after-canvas-dark.png`、`after-run-settings.png`、`after-project-mobile-dark.png`。
- 合并对照：同目录 `comparison-user-final.png`（用户参考 + 实际整图 + 弹窗近景）、`comparison-project.png`（同视口前后）、`comparison-themes.png`（亮暗画布）。对照图已实际打开检查，未把分开查看冒充并排比较。
- CSS 视口：桌面1664×916、移动390×844；实际PNG分别1664×916、390×844，1像素/CSS像素。整图对照缩小至832px宽以并排，弹窗近景保留1:1；用户截图与实现视口不同，不据此判定布局偏差。
- 状态：同一合成管理员、两个项目/独立爬虫、已有任务，项目创建弹窗打开；覆盖亮暗、批量标签、空名称校验、运行设置打开/取消、任务折叠/展开。
- 最终构建：`build-release`；浏览器已确认加载 `index-f4837d6b.js`。`manifest.json` 保存完整入口SHA256与变更清单。
- 仅本地只读示例预览，不是生产部署，没有连接或改动生产任务。

## 比较历史 / Findings
1. **初始：blocked**
   - [P1] 项目弹窗80vw、横向表单、空弱标题，覆盖画布大部分内容。用户参考与同视口旧版截图都显示缺少层级。
   - [P2] 绿色密点背景抢占注意力。
   - [P1] 节点角落“＋”与创建任务混淆。实际源码及请求证明该按钮只展开已有任务，没有自动创建；预览中的任务原本就在示例数据中。
2. **候选1：blocked → 继续修正**
   - 弹窗改为传送到BODY的原生面板，520px、视口双向居中、垂直表单；保留批量创建和编辑契约。
   - 背景改为低对比中性细网格，缩小时跳过细分，保持相机锚定。
   - 角落改为展开箭头，标签“展开已有任务”；选择爬虫后的“新建任务”复用运行设置弹窗。
   - [P2] 浏览器空名称测试暴露原有英文 `name is required`，补充中文/英文项目名校验。
3. **候选2代码复核：blocked → 继续修正**
   - [P1] 全局required规则可能阻止不提供名称的批量描述编辑。核对本地Element Plus实际规则合并行为后，改为有条件的自定义校验；只在创建/单条编辑要求非空名称，选择式批量编辑允许省略名称。
   - 新增真实async-validator回归，覆盖undefined、空串、空白名称及省略名称的批量编辑。
4. **最终：passed**
   - 修复后对照无剩余P0/P1/P2。最终版本重新检查中文校验、取消后干净表单、“新建任务”打开设置、取消、折叠/展开相同任务ID。
   - 桌面弹窗矩形 `(572,238.90625,520,438.171875)`，中心与视口中心重合；两项表单宽度均470px。
   - 移动弹窗矩形 `(12,202.90625,366,438.171875)`，无文档横向溢出；批量表格在弹窗内横向滚动，桌面批量宽920px。

## 五项视觉检查
- **字体 / 层级**：沿用平台的Noto Sans SC / PingFang SC / Microsoft YaHei等字体栈。实际标题20px/650；标签13px/500、输入14px。标题、模式、字段和操作层级清晰，未新增无关副标题。
- **间距 / 布局**：桌面面板520px、24px内边距、40px输入；移动外边距12px。操作区独立、按钮同排；遮罩不再受侧栏/路由堆叠上下文影响。
- **颜色 / Token**：浅色画布`#f8fafb`与细网格`#e9edf0`，深色`#101411`与`#1b231e`；面板、边框、文字继承`--ui-*`。浅色黑按钮、暗色绿按钮保持既有主题，不使用白色高对比分隔线。
- **图像 / 图标质量**：没有照片、插图或品牌资产替换需求。使用已有Lucide图标；节点连线是实际数据几何，背景是功能性网格，非截图贴图。PNG清晰，窄屏未拉伸或栅格化应用。
- **文案 / 内容**：“新建项目/创建项目”明确；单个/批量模式可辨；“展开已有任务”与“新建任务”分开。错误就地显示，读取运行配置失败可见且可重试，无需长篇常驻说明。

## 交互、请求与测试
- 实测键盘Tab依次进入描述、取消、创建、关闭、模式选项，始终留在当前弹窗；代码回归覆盖首尾循环及监听移除。
- 项目：空名称阻止提交，中文提示；取消不保存；批量添加行只修改本地表单；关闭重开不保留校验错误。真实单条/批量服务调用以隔离注入测试，不向生产提交。
- 任务：展开只是GET；同一任务 `task:000000000000000002b4026c` 收起消失、展开恢复。`browser-ui-evidence.json` 保存前后节点ID。
- “新建任务”：刷新配置后展示命令、参数、节点/优先级/超时设置；只有既有弹窗中的“开始运行”执行提交。浏览器测试只打开和取消，未启动爬虫。
- `request-audit.json`：本轮示例服务请求全部GET，写请求0；fixture本身也拒绝一切写操作，不用页面节点变化冒充后台创建成功。
- 控制台：`browser-console.json` 中3条Object为3次刻意触发空表单时共用useForm原有的校验输出；未发现新增未捕获异常或网络失败。
- 42个`tools/test_*.cjs`脚本全部通过，含新`test_collection_polish.cjs`及原图布局/权限/日志/运行设置回归。Vite生产构建成功，只有既有大包与旧选择器警告；不声称全量tsc通过（既有typeRoots/TS2688配置问题未在本轮改动）。
- 没有执行真实创建/删除/停止/运行请求，未验证生产写入或实际爬虫执行；这不是生产上线验收。

## Implementation Checklist
- [x] 背景亮暗同步，降低颜色与密度干扰。
- [x] 项目弹窗居中、紧凑、窄屏可用，保留单条/批量/编辑。
- [x] 明确区分展开已有任务和设置后新建任务。
- [x] 防重复提交、忙碌时禁止关闭和切换模式，错误保留表单。
- [x] 验证无意外写请求，保存差异、原文件、截图、日志和构建指纹。
- [x] 保留原QA历史，不擅自上线。

final result: passed

---

## ui-detail-dark-release-20261111

### 结果：passed / 已上线

- 用户问题参考：`artifacts/ui-detail-dark-release-20261111/user-feedback.png`。实际生产 `/#/spiders/6ad5cb4bad5f32182f38519b/overview` 复现了搜索底线、标签栏左右竖线的浅色硬编码；采用实际 CSS 优先级而非仅追加弱选择器。
- 共用 `--ui-detail-divider` 暗色取 `--ui-border` / `#303a33`；导航、侧栏、工具栏拥有规则消费该变量。六个实际边界全部核对。亮色所有对应颜色和几何与修复前完全一致；活动标签绿色保留。
- 视觉证据：上述审计目录的 `production-before-light.png`、`production-before-dark.png`、`production-after-light.png`、`production-after-dark.png`。同一 Chrome 9222 登录会话、同一实际爬虫配置，1384×855、DPR 1；正式截图已实际打开检查，不将候选截图冒充正式截图。
- 主题与间距沿用现有设计令牌，没有新增字体、图像、图标或业务提示。高亮边界降低对比而非移除功能分隔，按钮和表单保留既有行为。
- 同批发布前面已批准的采集视图及交互修复。实际数据树可展开；新建项目 520px、视口双向居中；“新建任务”先打开 700px 运行配置，命令/参数正确带入。两弹窗仅打开和取消，没有提交创建或运行。
- 43 个 Node 回归脚本、4 个构建器测试、10 个 Docker 存储测试及 Vite 构建通过。保持前次既有构建警告/TypeScript 检查边界的如实记录，不新增“全量 tsc 通过”声明。
- 正式入口 `index-39827715.js`；HTML SHA256 `16bf3f7012752fbbe6a807dcf2e9599733fa544a662447a2a139d2f7254d5684`。根 HTML 浏览器缓存确实曾命中旧版，强制刷新后验收通过；用户需 Ctrl+F5。
- 2,092 个完整静态资源逐个 HTTP 哈希验证；未登录 API 仍 401。服务器源文件、默认构建目录、新镜像、离线包一致。
- Master/Mongo ID 和启动时间未变，健康；后端、配置、挂载、元数据记录和虚拟环境 SDK 未变。没有启动任务、写 NAS、修改凭据或重启无关容器。
- 已保留当前版和最新回滚，删除生成构建上下文、临时 review 页并关闭本轮示例服务器和独立验收标签。用户原标签未关闭，亮色偏好恢复。

final result: passed

---

# 本地项目同步三步向导：2026-12-02

## Scope and visual truth

- 用户确认的目标：下载为辅助入口，同步分成选择文件夹、核对变更、结果；不改变版本冲突、默认保留、备份和恢复保护。
- Source visual truth: `artifacts/project-sync-ux-20261202/01-current-dialog.png`。
- Written flow: 本会话 2026-12-02 经用户“继续”确认的三步方案。不是对旧布局的逐像素复刻。
- Implementation: `http://127.0.0.1:5198/project-sync-preview`，真实应用组件与 composable，独立内存 API。
- Production accessed: no. Production deployed: no. No real crawler source was published.

## Accepted evidence

- Empty selection, no fixture controls: `19-matched-select-final.jpg`。
- Native directory picker followed by review: `21-review-accepted.jpg`。
- Native picker → publish → result and continuation: `18-native-result-final.jpg`。
- No-op: `09-unchanged.jpg`; interrupted release: `10-interrupted.jpg`; recovery result: `11-recovery-result.jpg`。
- Narrow selection: `13-mobile-select-stable.jpg`; narrow review: `14-mobile-review.jpg`; English: `15-english-mobile.jpg`。
- Downloaded actual workspace: `native-workspace-download.zip`；内容核对见 `native-picker-verification.json`。
- Source and final empty-state images were opened together in one comparison call; final review was separately opened and inspected. These are original screenshots, not edited or generated illustrations.

## Viewport, density and state

- Source pixels: 902 × 692; original source CSS viewport / DPR are not supplied.
- Matched comparison: browser CSS viewport 902 × 692, devicePixelRatio 1, screenshots 902 × 692. No rescaling or crop was applied.
- Compare the source empty state with `19-matched-select-final.jpg`; intentional structural changes are judged against the approved flow rather than treated as fidelity defects.
- Responsive check: 390 × 844. Document width 390; dialog width 366; body has no horizontal overflow; footer stays inside viewport. Review publish button right edge 362.
- A new tab initially did not inherit the viewport override. `16-final-select-clean.jpg` / `17-native-review.jpg` / `18-native-result-final.jpg` are supplementary 1280 × 720 captures, not the matched 902 × 692 comparison.
- `12-mobile-select.jpg` was captured during the opening animation and rejected; `13-mobile-select-stable.jpg` replaces it.
- `20-matched-review-final.jpg` captured a stale selection frame and is rejected; `21-review-accepted.jpg` replaces it. The accepted frame was observed, then those exact screenshot bytes were saved.

## Findings and iteration history

1. **[P2, fixed] Disabled primary button looked enabled under the existing global skin.**
   - Evidence: `01-select-desktop.jpg`; the input was disabled but the button remained solid green.
   - Fix: scoped disabled styling, with a visible prerequisite hint.
   - Post-fix: `02-select-fixed.jpg` and final `19-matched-select-final.jpg` show the subdued disabled action; computed background is rgb(237,240,235).
2. **[P2, fixed] The review step inherited the previous scroll position.**
   - Evidence: `03-review-desktop.jpg` omitted the stepper at the top.
   - Fix: after a step / outcome changes, reset the dialog body scroll and focus its heading without a second scroll. This also covers rollback/recovery while already on step 3.
   - Post-fix: `21-review-accepted.jpg`, scrollTop 0, focused heading “核对即将更新的平台代码”.
3. **[P2, fixed] The save-browser-edits warning could fall below the fold while publication remained available.**
   - Fix: review safety text is in the persistent footer.
   - Post-fix: accepted desktop review and narrow review keep the warning next to the actions.
4. **[P2, fixed] A normal pending write intent could be presented as an uncertain/interrupted operation.**
   - Fix: while the write is active, keep the review and progress visible. Force the recovery panel only for genuinely unconfirmed / interrupted states.
   - Post-fix: a 900 ms preview publication showed review=true, uncertainBanner=false; real interrupted fixture automatically exposed history and recovery without a toggle.
5. **[P2, fixed] Closing / result changes could briefly show an unavailable warning or lose the result focus.**
   - Fix: do not show closed-dialog availability/footer warnings; watch outcome identity as well as step changes.
   - Post-fix: recovery focused “平台原文件已恢复”; ordinary close completes without a false prerequisite warning.

Additional implementation checks: the installed Element Plus result slot is `subTitle`; the result summary uses that slot. Version-record guidance explicitly names `.crawlablite-sync.json`, because a browser can remove a leading dot or add a duplicate suffix to downloaded filenames. No automatic local writeback is claimed.

## Required fidelity surfaces

- **Typography:** existing Segoe UI / Microsoft YaHei system stack retained. Primary headings 17px, main copy 13–14px, file paths monospace 12px. Future step labels remain readable instead of extremely pale.
- **Spacing/layout:** existing rounded modal and fixed footer retained. Selection has a single prominent chooser; review and result are mutually exclusive. History and advanced content are secondary. Body and file tables scroll within bounded areas.
- **Colors/tokens:** existing platform green `#2f6b50` and Element Plus tokens reused, neutral surfaces preserved; warning/deletion semantics remain distinct.
- **Images/icons:** no raster assets required. The existing `UiIcon` component and native Element Plus icons are used, not hand-drawn replacements. Icons remain sharp at both checked widths.
- **Copy:** direction “本地 → 平台” is explicit. Actions change with the step; confirmation includes the file count. No-op, publish, rollback, recovery and reverted publication have distinct truthful outcomes. Continuation instructions are separate from success. Chinese and English key sets match.

## Primary interactions tested

1. Real directory chooser selected the task-owned `native-folder`, recognized version metadata, and excluded `.env`.
2. Preview displayed two changes and zero default deletions. Only metadata was sent before confirmation.
3. Back invalidated preview; changing deletion options required rechecking.
4. Publication kept the normal in-flight view, then showed success only after an authenticated receipt read.
5. Version-record download and complete project ZIP download worked; the ZIP preserved `keep.py` and included the dot-prefixed binding.
6. No-op skipped source upload and release creation.
7. Rollback and recovery required second confirmation; interrupted history was not hidden behind disclosure controls.
8. Chinese and English narrow layouts did not overflow; persistent buttons remained accessible.

## Console and limits

- Final clean-tab browser errors: 0. One inherited vue-i18n esm-bundler tree-shaking warning in the local development preview; not a workflow failure.
- Existing frontend chunk-size / inherited CSS build warnings remain; no new runtime dependencies or unrelated source edits.
- This is not a full accessibility certification. Heading focus, names, labels and contained scrolling were checked; screen-reader / OS / browser combinations are not exhaustive.
- Browser UI uses the isolated in-memory preview backend. The real Vue → HTTP → Go store workflow also passed locally in the existing Go fixture. Live JWT/Mongo and production writes were not exercised.

## Implementation checklist

- [x] Three-step flow; download outside the mandatory sequence.
- [x] One context-appropriate primary action, no early “确认同步”.
- [x] Default keep policy and explicit revalidation for deletion.
- [x] Scoped result state and preserved permission/conflict/recovery gates.
- [x] Browser walkthrough, native chooser, downloads, responsive and console checks.
- [x] 28 UI checks, 10 protocol checks, 49 Go tests, strict selected-module TypeScript, full frontend build.
- [x] 154 yearbook + 20 CLI Python regressions, three yearbook UI suites.
- [ ] Deploy after the user reviews the local flow; not done in this change.

**Follow-up polish:** existing development-only vue-i18n warning can be silenced in a separate preview configuration task. No actionable P0/P1/P2 findings remain.

final result: passed
