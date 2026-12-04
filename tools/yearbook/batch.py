"""Bounded recursive archive traversal. Nothing is extracted to the filesystem."""
import csv
from io import BytesIO, StringIO
from pathlib import PurePosixPath
import re
import stat
import tarfile
import zipfile

from memory_io import ToolError, LimitedBuffer, MAX_FILE, MAX_EXPANDED, MAX_OUTPUT, convert

MAX_INPUT = 64 * 1024**2
MAX_ENTRIES = 1000
MAX_FILES = 500
ARCHIVES = ('.zip', '.tar', '.tar.gz', '.tgz', '.tar.bz2', '.tbz2', '.tar.xz', '.txz')
SUCCESS_ENTRY = b'crawlablite-yearbook:success:v1'
ORIGINAL_ENTRY = b'crawlablite-yearbook:original:v1'


def safe_path(name):
    name = name.replace('\\', '/')
    while name.startswith('./'): name = name[2:]
    parts = name.split('/')
    if (not name or len(name) > 512 or name.startswith('/') or re.search(r'[\x00-\x1f\x7f:]',name)
        or any(p in ('', '.', '..') or p.endswith(('.', ' ')) for p in parts)
        or any(re.match(r'^(?:CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(?:\.|$)',p,re.I) for p in parts)):
        raise ToolError('unsafe_path', '压缩包或文件夹含有不安全的相对路径。')
    return name


def archive_stem(name):
    for extension in sorted(ARCHIVES, key=len, reverse=True):
        if name.lower().endswith(extension): return name[:-len(extension)] or 'archive'
    return name


class Scan:
    def __init__(self):
        self.expanded = self.entries = self.ignored = 0
        self.files, self.errors = [], []

    def charge(self, size):
        if size < 0 or self.expanded + size > MAX_EXPANDED:
            raise ToolError('limit_exceeded', '解压后累计超过 128 MiB，请拆分压缩包。')
        self.expanded += size

    def error(self, name, error):
        self.errors.append({'source':name[:512], 'status':'failed', 'output':'', 'message':error.message,
                            'diagnostic': error.file_result(name)})

    def walk(self, name, data, depth=0):
        name = safe_path(name)
        lower = name.lower()
        if lower.endswith(('.xls', '.xlsx')):
            if PurePosixPath(name).name.startswith('~$'):
                self.ignored += 1
            elif len(data) > MAX_FILE:
                self.error(name, ToolError('limit_exceeded','单个 Excel 文件超过 20 MiB。'))
            elif len(self.files) >= MAX_FILES:
                raise ToolError('limit_exceeded', '一次最多解析 500 个 Excel 文件。')
            else:
                self.files.append((name,data))
            return
        if not lower.endswith(ARCHIVES):
            if lower.endswith(('.rar','.7z')):
                self.error(name, ToolError('format_not_supported','暂不支持 RAR、7z，请先转换为 ZIP。', kind='archive_format'))
            else: self.ignored += 1
            return
        if depth >= 3:
            self.error(name, ToolError('limit_exceeded','压缩包嵌套超过 3 层。'))
            return
        prefix = archive_stem(name)
        try:
            if lower.endswith('.zip'):
                with zipfile.ZipFile(BytesIO(data)) as archive:
                    for item in archive.infolist():
                        self.entries += 1
                        if self.entries > MAX_ENTRIES: raise ToolError('limit_exceeded','压缩包条目超过 1000 项。')
                        original = item.orig_filename.rstrip('/')
                        if item.is_dir() and original in ('.','./'): continue
                        relative = safe_path(original)
                        if item.is_dir(): continue
                        mode = item.external_attr >> 16
                        if stat.S_ISLNK(mode) or (stat.S_IFMT(mode) not in (0,stat.S_IFREG)):
                            raise ToolError('unsafe_path','不支持符号链接或特殊文件。')
                        if item.flag_bits & 1: raise ToolError('format_not_supported','不支持加密压缩包，请先解密。', kind='archive_format')
                        self.charge(item.file_size)
                        child = prefix + '/' + relative
                        if not relative.lower().endswith(('.xls','.xlsx') + ARCHIVES + ('.7z','.rar')):
                            self.ignored += 1; continue
                        if item.file_size > MAX_INPUT: raise ToolError('limit_exceeded','压缩包内文件过大。')
                        with archive.open(item) as stream: content = stream.read(MAX_INPUT+1)
                        if len(content) != item.file_size: raise ToolError('format_not_supported','压缩包内容长度不一致。')
                        self.walk(child, content, depth+1)
            else:
                with tarfile.open(fileobj=BytesIO(data),mode='r:*') as archive:
                    for item in archive:
                        self.entries += 1
                        if self.entries > MAX_ENTRIES: raise ToolError('limit_exceeded','压缩包条目超过 1000 项。')
                        if item.isdir() and item.name.rstrip('/') in ('.','./'): continue
                        relative = safe_path(item.name.rstrip('/'))
                        if item.isdir(): continue
                        if not item.isfile(): raise ToolError('unsafe_path','不支持符号链接、硬链接或特殊文件。')
                        self.charge(item.size)
                        if not relative.lower().endswith(('.xls','.xlsx') + ARCHIVES + ('.7z','.rar')):
                            self.ignored += 1; continue
                        if item.size > MAX_INPUT: raise ToolError('limit_exceeded','压缩包内文件过大。')
                        with archive.extractfile(item) as stream: content = stream.read(MAX_INPUT+1)
                        if len(content) != item.size: raise ToolError('format_not_supported','压缩包内容长度不一致。')
                        self.walk(prefix+'/'+relative,content,depth+1)
        except ToolError as error:
            # Invalid paths/bombs invalidate that whole archive, not a partial
            # apparently successful extraction. Other independent uploads may run.
            raise error
        except Exception:
            raise ToolError('format_not_supported','压缩包损坏或压缩格式不支持。', kind='archive_format')


def _unique_output(name, used, directories):
    # Only rename a generated leaf, never an existing source directory.
    original = PurePosixPath(name)
    candidate, suffix = name, 1
    while candidate.casefold() in used or candidate.casefold() in directories:
        suffix += 1
        candidate = str(original.with_name(f'{original.stem}_{suffix}{original.suffix}'))
    used.add(candidate.casefold())
    return candidate


def _unique_directory(name, used, directories):
    candidate, suffix = name, 1
    while candidate.casefold() in used or candidate.casefold() in directories:
        suffix += 1
        candidate = name + f'_{suffix}'
    directories.add(candidate.casefold())
    return candidate


def _report_csv(items):
    report = StringIO(newline='')
    writer = csv.writer(report)
    writer.writerow(['原始路径', '状态', '导出路径', '说明'])
    for item in items:
        values = [item['source'], '成功' if item['status']=='success' else '失败', item['output'], item['message']]
        writer.writerow(["'"+v if v.startswith(('=', '+', '-', '@')) else v for v in values])
    return b'\xef\xbb\xbf' + report.getvalue().encode('utf-8')


def _stored_zip_size(entries):
    # Seekable ZIP_STORED: local/central headers, per-entry comments and EOCD.
    return 22 + sum(len(entry[1]) + 76 + 2*len(entry[0].encode('utf-8'))
                    + (len(entry[2]) if len(entry) > 2 else 0) for entry in entries)


def _package(successes, failures, reports):
    directories, failed_parents = {'解析结果'}, set()
    for item in reports:
        try:
            path = PurePosixPath(safe_path(item['source']))
        except ToolError:
            continue
        parent = path.parent
        if item['status'] == 'failed':
            failed_parents.add(parent)
        while parent != PurePosixPath('.'):
            directories.add(('解析结果/' + str(parent)).casefold())
            parent = parent.parent
    used = set()
    report_name = _unique_output('解析结果/处理清单.csv', used, directories)
    groups, entries = {}, []
    for parent in sorted(failed_parents, key=str):
        base = '解析结果' if str(parent) == '.' else '解析结果/' + str(parent)
        success_dir = _unique_directory(base + '/成功', used, directories)
        failure_dir = _unique_directory(base + '/失败', used, directories)
        groups[parent] = success_dir, failure_dir
        entries.extend([(success_dir + '/', b'', b''), (failure_dir + '/', b'', b'')])
    for name, data, item in successes:
        path = PurePosixPath(name)
        base = groups[path.parent][0] if path.parent in groups else str(PurePosixPath('解析结果') / path.parent)
        target = _unique_output(base + '/' + path.with_suffix('.xlsx').name, used, directories)
        item['output'] = target[len('解析结果/'):]
        entries.append((target, data, SUCCESS_ENTRY))
    originals = []
    for name, data, item in failures:
        path = PurePosixPath(name)
        target = _unique_output(groups[path.parent][1] + '/' + path.name, used, directories)
        item['output'] = target[len('解析结果/'):]
        originals.append((target, data, item))
    while True:
        packaged = entries + [(name, data, ORIGINAL_ENTRY) for name, data, _ in originals]
        packaged.append((report_name, _report_csv(reports), b''))
        if _stored_zip_size(packaged) <= MAX_OUTPUT:
            break
        if not originals:
            raise ToolError('limit_exceeded', '导出结果超过 32 MiB，请减少文件数量后重试。')
        _, _, item = originals.pop()
        item['output'] = ''
        item['message'] += ' 原文件未附：为保留成功结果，避免结果包超过 32 MiB；请按原始路径重新选取。'
    output = LimitedBuffer()
    with zipfile.ZipFile(output, 'w', compression=zipfile.ZIP_STORED, allowZip64=False) as archive:
        for name, data, comment in packaged:
            entry = zipfile.ZipInfo(name)
            entry.compress_type = zipfile.ZIP_STORED
            entry.comment = comment
            entry.external_attr = ((0o40775 << 16) | 0x10) if name.endswith('/') else (0o600 << 16)
            archive.writestr(entry, data)
    return output.getvalue()


def process(inputs, numbered, emit, emit_result=None):
    scan = Scan()
    emit({'phase':'scanning','total':0,'completed':0,'current':'','success':0,'failed':0,'ignored':0})
    for name, data in inputs:
        checkpoint = len(scan.files)
        try: scan.walk(name,data)
        except ToolError as error:
            del scan.files[checkpoint:]
            scan.error(name,error)
    data = b''
    total = len(scan.files) + len(scan.errors)
    if total == 0:
        scan.error('',ToolError('format_not_supported','没有找到 XLS、XLSX 文件。',kind='no_workbooks'));total=1
    reports = list(scan.errors)
    success, failed, completed = 0, len(scan.errors), len(scan.errors)
    successes, failures, output_bytes = [], [], 0
    for index, (name,data) in enumerate(scan.files):
        emit({'phase':'parsing','total':total,'completed':completed,'current':name,'success':success,'failed':failed,'ignored':scan.ignored})
        try:
            content = convert(data,name,numbered)
        except ToolError as error:
            if error.code == 'runtime_unavailable': raise
            scan.error(name,error)
            item = scan.errors[-1]
            reports.append(item)
            failures.append((name, data, item))
            failed += 1
        else:
            output_bytes += len(content)
            if output_bytes > MAX_OUTPUT:
                raise ToolError('limit_exceeded', '导出结果超过 32 MiB，请减少文件数量后重试。')
            item = {'source':name, 'status':'success', 'output':'', 'message':''}
            reports.append(item)
            successes.append((name, content, item))
            success += 1
        finally:
            scan.files[index] = (name,b'')
        completed += 1
        emit({'phase':'parsing','total':total,'completed':completed,'current':name,'success':success,'failed':failed,'ignored':scan.ignored})
    emit({'phase':'packaging','total':total,'completed':completed,'current':'','success':success,'failed':failed,'ignored':scan.ignored})
    output = _package(successes, failures, reports)
    if emit_result is not None:
        # Report metadata is separate from the stable CSV and ZIP layout.
        # Prioritize exceptions if the server runs out of display space.
        for item in sorted(reports, key=lambda row: row['status'] == 'success'):
            diagnostic = item.get('diagnostic')
            emit_result({**diagnostic, 'message': item['message'][:600]} if diagnostic else
                        {'source': item['source'], 'status': 'success'})
    emit({'phase':'finished','total':total,'completed':total,'current':'','success':success,'failed':failed,'ignored':scan.ignored})
    return output
