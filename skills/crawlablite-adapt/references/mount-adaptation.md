# NAS / 局域网输出路径适配

仅在原项目确实保存文件到局域网共享、且用户需要平台动态映射时使用。保持原存储逻辑；SDK 查询不等于平台结果入库。

## 先核验

- 真实执行节点与所选 Python 解释器已安装 `crawlablite-sdk>=0.4.0`，平台已部署挂载 catalogue v1；仅查看源码不能证明线上可用。已有虚拟环境不随平台升级。
- 目标执行**宿主机**的「挂载」页中有唯一标识及对应原路径。Master / 同机 Worker 共用；其他服务器需自行配置。优先用稳定标识，目录名变化无需改爬虫。
- 明确哪些是 NAS 输出、哪些是项目资源或断点状态，不能全局替换所有路径。不能把相同 basename 的不同共享混在一起。

## 薄改造

```python
from crawlablite import mount_path

# 二选一；不要把两者同时传入。
output_root = mount_path("nas_shared", writable=True)
# output_root = mount_path(source=r"\\nas.example.test\shared", writable=True)

# 保留项目原有子目录、文件命名、追加/覆盖/原子替换策略。
output_file = output_root / "crawler-output" / "result.json"
```

`mount_path` 返回 `pathlib.Path`，不会建目录或写测试文件。原库仅接受字符串时在其边界使用 `str(output_file)`；不要把 Linux 路径转回 UNC。只读输入不要求 `writable=True`；输出明确要求可写。

按原路径查询只匹配配置的完整共享或子目录，不自动把任意 `\\NAS\share\a\b.json` 做最长前缀转换。应查对应共享根，然后显式拼接原相对子路径。共享的主机/共享名称忽略大小写，子目录保持大小写。同一原路径多个映射会报歧义，改用标识而非随机选一项。

## 不能改变的失败语义

- `MountNotFoundError`：当前宿主机没有该映射。`MountUnavailableError`：控制器/映射/真实挂载不可用。`MountReadOnlyError`：写入要求遇到只读挂载。歧义为 `AmbiguousMountError`，均属于 `MountError`。旧平台/无注入环境为 `ConfigurationError`；旧 SDK 可能直接无法导入该函数。
- 不捕获这些异常后 `mkdir` 原挂载路径、本地回退或仍报告保存成功。平台外独立运行必须保留**显式选择的原输出模式**，而非以 SDK 失败自动选择本地路径。
- `writable=True` 只核对挂载不是只读，不验证 NAS ACL、在线状态或剩余空间。保留真实文件 I/O 的报错、断点和原有安全恢复策略，不盲目重试或覆盖已有文件。
- SDK 不需要 NAS 密码/管理令牌。不在项目内存储这些凭据、不伪造 `CRAWLABLITE_MOUNT_*`，不替用户部署、挂载、写真实 NAS 文件或升级共享虚拟环境。

## 验收与交付

先用隔离目录/mock 验证原相对子路径和异常传播，再在授权的测试共享下做最小写入、读回和清理；未授权不做真实 NAS 写测试。不执行真实采集来证明一个路径函数。

报告实际 SDK 版本、标识/原路径、相对子目录规则及验收层级。将“代码已适配”“目标环境已升级”“真实 NAS 写入已验证”分开，不能用模拟 mountinfo 冒充真实 SMB 成功。
