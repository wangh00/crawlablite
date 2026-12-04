# 参数识别（0.2.13）

点击爬虫“运行”，自动读取入口脚本，在“本次参数”下方显示“参数说明”。有结果时点击“查看参数说明”，查看名称/别名、`help` 说明、必填状态、声明默认值及其来源、`type`、`choices`、`action`、`nargs` 和文件行号；没有结果时仅显示一行提示，不保证程序没有参数。编辑命令后350ms重新识别；代码修改后点击“重新识别”。仅提示，不自动填写/覆盖文本或 argv，不保存预设，不校验或阻止启动，不创建任务。

## 支持范围

- `python -u main.py`、带引号的路径、常见解释器选项；`python -m app.entry` 定位当前爬虫的 `app/entry.py` 或 `app/entry/__main__.py`，常规包优先于同名模块。不执行包初始化或解释器路径搜索；嵌套导入、命名空间包与动态修改搜索路径时仍可能与实际运行不同。只读当前爬虫目录内的常规文件，不追踪软链接或目录外入口；Shell 包装器、`-c` 内联代码、非 Python 入口显示不支持。
- 标准库 `argparse.ArgumentParser()` / `from argparse import ArgumentParser`，导入别名、已知 parser 别名、`add_argument()`、分组与互斥组、常见 action、字面量和简单常量。字面量 `*flags` / `**options` 可识别；动态构造不猜测。
- `default=0`、`False`、`''`、`None` 不按空值丢失。区分显式默认值、未显式设置时 argparse 的隐含默认值、`argument_default`、`set_defaults`、`SUPPRESS`。静态已知 `set_defaults` 与声明按源码顺序处理。非空 password/token/secret 等敏感参数默认值隐藏。
- 函数内/条件内声明有提示，多个 parser/子命令有上下文；不保证这些声明在实际启动时启用。这里只读取入口文件，不导入模块，不跨文件追踪辅助函数、parser 工厂返回值、继承类或 `parents` 的完整参数。
- 调用表达式、环境变量、复杂运算、重赋值常量、自定义 action/type、未知 kwargs 等显示“无法静态确定”或部分识别，不运行它们求值。存在项目内同名 `argparse` 模块时警告可能覆盖标准库。

**默认值是声明信息，不是运行结果。** 比如 `default='10', type=int` 展示 `'10'`，执行 `parse_args` 后可能转换为 `10`；位置参数 `nargs='*'` 的声明默认值 `None` 不等同于最终值 `[]`；后续代码也可以改写参数。必填互斥组至少选一项，不是每项均必填。程序隐式生成的 `-h/--help` 不枚举，因为本功能只识别源码中的声明。

## 实现与边界

只读接口：`GET /api/spiders/:id/argument-hints?cmd=python%20-u%20main.py`。省略 `cmd` 使用已保存命令；传入当前命令只影响本次读取。沿用认证和爬虫管理权限：创建者、管理员、已授权共同管理成员可读，撤销后后续读取403。响应包含 `status`、`arguments`、`warnings`、`partial`、入口内容摘要和扫描时间；不写 Mongo、代码或参数，不返回绝对工作目录、环境值或异常源码。

后端只启动项目自带的 stdlib AST 识别器，不启动入口、不执行 `--help`，使用 `python -I -S -B` 隔离爬虫的模块搜索路径。单入口1MiB、60,000 AST 节点、100个声明、输出大小限制、最多2个并发识别、6秒请求截止；Linux 子进程额外限制CPU/内存。必要时可配置 `arguments.inspector`（默认 `../tools/inspect_argparse.py`）和 `arguments.python`。不需要新增第三方 Python 包。

识别失败/未发现/命令不支持不会阻止手动运行；未发现不代表程序没有参数。Worker 和 SDK 的执行逻辑、启动 argv、超时、数据存储不变。实际采集进程仍不是多租户安全沙箱，本功能不会替代节点隔离。

复现：`python tools/test_inspect_argparse.py -v`、`go test ./core/argumenthints`、`node tools/test_argparse_hints.cjs`、`node tools/test_modern_ui.cjs`。真实权限集成需显式启用隔离 tmpfs Mongo，见 `artifacts/argparse-hints-20261013/run-integration.sh`；不要对生产数据库运行夹具。
