# Crawlablite local project sync client v1
"""Explicit source pull/diff/push. Python 3.10+, standard library only.

Credentials are read from CRAWLABLITE_TOKEN, never saved to the workspace.
No redirects, automatic mutation retries, project execution or package installs.
"""
import argparse
from contextlib import contextmanager
import hashlib
import http.client
import io
import json
import os
from pathlib import Path
import re
import stat
import sys
import tempfile
import unicodedata
import urllib.error
import urllib.parse
import urllib.request
import uuid
import zipfile

VERSION = 1
MAX_FILES = 2000
MAX_FILE = 8 << 20
MAX_SOURCE = 64 << 20
MAX_BUNDLE = 68 << 20
MAX_JSON = 4 << 20
BINDING = '.crawlablite-sync.json'
PENDING = '.crawlablite-sync-pending.json'
LOCK = '.crawlablite-sync.lock'
HASH = re.compile(r'[a-f0-9]{64}\Z')
ID = re.compile(r'[a-f0-9]{24}\Z')
RELEASE = re.compile(r'[a-f0-9]{32}\Z')
EXCLUDED_PARTS = {'.git', '.svn', '.hg', '.venv', 'venv', 'node_modules', '__pycache__',
                  '.cache', '.pytest_cache', '.mypy_cache', '.idea', '.vscode', 'credentials.json'}
EXCLUDED_ROOTS = {'data', 'logs', 'output', 'outputs', 'downloads', 'results', 'artifacts', 'dist', 'build'}


def excluded(path):
    parts = path.lower().split('/')
    return (parts[0] in EXCLUDED_ROOTS or
            any(p in EXCLUDED_PARTS or p.startswith(('.crawlablite-', '.env', 'id_rsa', 'id_ed25519'))
                or p.endswith(('.pem', '.key')) for p in parts) or
            parts[-1].endswith(('.pyc', '.pyo', '.log')))


def validate_path(path):
    if (not isinstance(path, str) or not path or len(path.encode('utf-8')) > 1024 or
            unicodedata.normalize('NFC', path) != path or path.startswith('/') or
            any(c in path for c in '\\:<>"|?*') or excluded(path)):
        raise RuntimeError('不支持或被排除的源码路径: ' + repr(path))
    parts = path.split('/')
    if len(parts) > 16:
        raise RuntimeError('源码目录层级过深')
    for part in parts:
        if (part in ('', '.', '..') or len(part.encode('utf-8')) > 255 or part.rstrip(' .') != part or
                any(unicodedata.category(c) == 'Cc' for c in part) or
                re.fullmatch(r'CON|PRN|AUX|NUL|(?:COM|LPT)[0-9]', part.split('.')[0], re.I)):
            raise RuntimeError('无效或跨平台不兼容的源码路径: ' + repr(path))


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict_json(data):
    def pairs(items):
        result, seen = {}, set()
        for key, value in items:
            if key.casefold() in seen:
                raise RuntimeError('JSON 字段重复')
            result[key] = value
            seen.add(key.casefold())
        return result
    return json.loads(data, object_pairs_hook=pairs)


def validate_manifest(m, spider=None):
    if (not isinstance(m, dict) or set(m) != {'version', 'spider_id', 'revision', 'files'} or
            m['version'] != VERSION or not ID.fullmatch(m['spider_id']) or m['spider_id'] == '0' * 24 or
            (spider is not None and m['spider_id'] != spider) or not HASH.fullmatch(m['revision']) or
            not isinstance(m['files'], list) or len(m['files']) > MAX_FILES):
        raise RuntimeError('无效的项目基线清单')
    files, total, prefixes = {}, 0, {}
    for f in m['files']:
        if not isinstance(f, dict) or set(f) != {'path', 'sha256', 'size', 'mode'}:
            raise RuntimeError('无效源码条目')
        p = f['path']
        validate_path(p)
        if (not HASH.fullmatch(f['sha256']) or type(f['size']) is not int or not 0 <= f['size'] <= MAX_FILE or
                type(f['mode']) is not int or f['mode'] not in (0o644, 0o755) or p.lower() in files):
            raise RuntimeError('源码哈希、大小、权限或路径冲突')
        files[p.lower()] = f
        total += f['size']
        parts = p.split('/')
        for i in range(len(parts)):
            prefix = '/'.join(parts[:i + 1])
            if prefixes.get(prefix.lower(), prefix) != prefix:
                raise RuntimeError('目录名称大小写冲突')
            prefixes[prefix.lower()] = prefix
    if total > MAX_SOURCE:
        raise RuntimeError('源码超过 64 MiB')
    for p in files:
        if any('/'.join(p.split('/')[:i]) in files for i in range(1, len(p.split('/')))):
            raise RuntimeError('文件与目录路径冲突')
    if revision(m['files']) != m['revision']:
        raise RuntimeError('项目清单的 revision 校验失败')
    return m


def revision(files):
    return sha(''.join(f"{f['path']}\0{f['sha256']}\0{f['size']}\0{f['mode']}\n"
                       for f in sorted(files, key=lambda f: f['path'])).encode('utf-8'))


def base_url(value):
    value = value.rstrip('/')
    parsed = urllib.parse.urlsplit(value)
    if (parsed.scheme not in ('http', 'https') or not parsed.hostname or parsed.username is not None or
            parsed.password is not None or parsed.query or parsed.fragment or
            any(c in value for c in '\r\n\0')):
        raise RuntimeError('CRAWLABLITE_BASE_URL 必须是无凭据、查询参数的 API 根地址')
    return value


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise RuntimeError('为避免转发凭据，禁止 API 重定向')


class API:
    def __init__(self, base):
        self.base = base_url(base)
        self.token = os.environ.get('CRAWLABLITE_TOKEN', '').strip()
        if not self.token or any(c in self.token for c in '\r\n\0'):
            raise RuntimeError('请在当前终端设置 CRAWLABLITE_TOKEN（不会保存到本地文件）')
        self.opener = urllib.request.build_opener(NoRedirect)

    def request(self, method, path, payload=None, binary=False):
        data = payload if isinstance(payload, bytes) else (
            json.dumps(payload, ensure_ascii=False).encode('utf-8') if payload is not None else None)
        headers = {'Authorization': self.token, 'Content-Type': 'application/zip' if isinstance(payload, bytes) else 'application/json'}
        req = urllib.request.Request(self.base + path, data=data, headers=headers, method=method)
        try:
            with self.opener.open(req, timeout=150) as res:
                limit = MAX_BUNDLE if binary else MAX_JSON
                raw = res.read(limit + 1)
                if len(raw) > limit:
                    raise RuntimeError('平台响应超过大小上限')
                if binary:
                    return raw
                result = strict_json(raw)
                if not isinstance(result, dict) or result.get('status') != 'ok' or 'data' not in result:
                    raise RuntimeError('平台返回无效或失败的响应')
                return result['data']
        except urllib.error.HTTPError as exc:
            raw = exc.read(8192).decode('utf-8', errors='replace').replace(self.token, '[REDACTED]')
            raise RuntimeError(f'HTTP {exc.code}: {raw}') from exc
        except (urllib.error.URLError, http.client.HTTPException, TimeoutError, ConnectionError) as exc:
            hint = ' 发布可能已完成，请先执行 status 核对回执，不要盲目重复提交。' if method != 'GET' else ''
            raise RuntimeError('平台连接失败。' + hint) from exc


def source_root(value):
    path = Path(value).absolute()
    if path.is_symlink() or path == Path(path.anchor):
        raise RuntimeError('工作目录不能是根目录或符号链接')
    # Junctions/reparse points are not accepted as local project directories.
    if path.exists() and getattr(path.lstat(), 'st_file_attributes', 0) & 0x400:
        raise RuntimeError('工作目录不能是目录联接或重解析点')
    for parent in path.parents:
        if parent.is_symlink() or (parent.exists() and getattr(parent.lstat(), 'st_file_attributes', 0) & 0x400):
            raise RuntimeError('工作目录的父级不能是符号链接或目录联接')
    return path


def atomic_json(path, value):
    raw = json.dumps(value, ensure_ascii=False, indent=2).encode('utf-8')
    if path.exists() and (path.is_symlink() or not path.is_file()):
        raise RuntimeError('本地同步元数据不能是链接或目录')
    fd, temp = tempfile.mkstemp(prefix='.crawlablite-txn-', dir=path.parent)
    try:
        with os.fdopen(fd, 'wb') as f:
            f.write(raw)
            f.flush()
            os.fsync(f.fileno())
        os.replace(temp, path)
    finally:
        if os.path.exists(temp):
            os.unlink(temp)


def read_json(path):
    if path.is_symlink() or not path.is_file() or path.stat().st_size > MAX_JSON:
        raise RuntimeError('本地同步元数据无效；请先 pull 到新目录')
    return strict_json(path.read_bytes())


def binding(root):
    b = read_json(root / BINDING)
    if not isinstance(b, dict) or set(b) != {'version', 'base_url', 'manifest'} or b['version'] != VERSION:
        raise RuntimeError('本地绑定无效')
    validate_manifest(b['manifest'])
    saved = base_url(b['base_url'])
    env = os.environ.get('CRAWLABLITE_BASE_URL', '')
    if env and base_url(env) != saved:
        raise RuntimeError('当前平台地址与本地绑定不同，拒绝向其他平台同步')
    return b, API(saved)


def endpoint(b):
    return '/spiders/' + b['manifest']['spider_id'] + '/local-sync'


def state(api, path):
    result = api.request('GET', path)
    if not isinstance(result, dict) or result.get('version') != VERSION or not isinstance(result.get('history'), list):
        raise RuntimeError('平台未提供兼容的本地同步功能')
    if result.get('ready') is True:
        validate_manifest(result.get('manifest'), path.split('/')[2])
    return result


def scan_local(root, baseline):
    old = {f['path']: f for f in baseline['files']}
    files, data, total = [], {}, 0
    for directory, dirs, names in os.walk(root, followlinks=False):
        parent = Path(directory)
        kept = []
        for name in dirs:
            p = parent / name
            rel = p.relative_to(root).as_posix()
            if excluded(rel):
                continue
            validate_path(rel)
            if p.is_symlink() or getattr(p.lstat(), 'st_file_attributes', 0) & 0x400:
                raise RuntimeError('源码包含符号链接或目录联接: ' + rel)
            kept.append(name)
        dirs[:] = kept
        for name in names:
            p = parent / name
            rel = p.relative_to(root).as_posix()
            if excluded(rel):
                continue
            validate_path(rel)
            fi = p.lstat()
            if not stat.S_ISREG(fi.st_mode) or getattr(fi, 'st_file_attributes', 0) & 0x400 or fi.st_size > MAX_FILE:
                raise RuntimeError('源码不是普通文件或超过 8 MiB: ' + rel)
            with p.open('rb') as f:
                opened = os.fstat(f.fileno())
                if not os.path.samestat(fi, opened):
                    raise RuntimeError('读取期间文件发生变化: ' + rel)
                raw = f.read(MAX_FILE + 1)
            if len(raw) != fi.st_size or len(raw) > MAX_FILE:
                raise RuntimeError('读取期间大小变化或超过上限: ' + rel)
            # Windows does not preserve POSIX executable bits. Keep server mode.
            mode = old.get(rel, {}).get('mode', 0o644) if os.name == 'nt' else (0o755 if fi.st_mode & 0o111 else 0o644)
            files.append({'path': rel, 'sha256': sha(raw), 'size': len(raw), 'mode': mode})
            data[rel] = raw
            total += len(raw)
            if len(files) > MAX_FILES or total > MAX_SOURCE:
                raise RuntimeError('本地源码超过 2000 个文件或 64 MiB')
    m = {'version': VERSION, 'spider_id': baseline['spider_id'], 'revision': revision(files), 'files': sorted(files, key=lambda f: f['path'])}
    return validate_manifest(m), data


def changes(before, after):
    old = {f['path']: f for f in before['files']}
    new = {f['path']: f for f in after['files']}
    return {'added': sorted(p for p in new if p not in old),
            'modified': sorted(p for p in new if p in old and new[p] != old[p]),
            'deleted': sorted(p for p in old if p not in new)}


def bundle_bytes(b, local, data, release):
    diff = changes(b['manifest'], local)
    selected = set(diff['added'] + diff['modified'])
    m = {'version': VERSION, 'spider_id': local['spider_id'], 'release_id': release,
         'base_revision': b['manifest']['revision'], 'files': [f for f in local['files'] if f['path'] in selected],
         'deletes': diff['deleted']}
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, 'w', compression=zipfile.ZIP_DEFLATED) as z:
        z.writestr('manifest.json', json.dumps(m, ensure_ascii=False).encode('utf-8'))
        for f in m['files']:
            z.writestr('files/' + f['path'], data[f['path']])
    raw = buf.getvalue()
    if len(raw) > MAX_BUNDLE:
        raise RuntimeError('变更包超过 68 MiB')
    return raw


def pull(opts):
    base = base_url(os.environ.get('CRAWLABLITE_BASE_URL', 'http://127.0.0.1:8080/api'))
    api = API(base)
    root = source_root(opts.dir)
    if root.exists() and (not root.is_dir() or any(root.iterdir())):
        raise RuntimeError('pull 只写入新目录或空目录，不覆盖本地文件；请指定新的 --dir')
    if not root.parent.is_dir():
        raise RuntimeError('目标目录的父目录必须已存在')
    blob = api.request('GET', f'/spiders/{opts.id}/local-sync/snapshot', binary=True)
    with zipfile.ZipFile(io.BytesIO(blob)) as z:
        entries = z.infolist()
        if len(entries) > MAX_FILES + 1 or len({f.filename for f in entries}) != len(entries):
            raise RuntimeError('快照条目过多或重复')
        metadata = next((f for f in entries if f.filename == 'manifest.json'), None)
        if metadata is None or metadata.file_size > MAX_JSON:
            raise RuntimeError('快照缺少清单')
        m = validate_manifest(strict_json(z.read(metadata)), opts.id)
        expected = {'manifest.json'} | {'files/' + f['path'] for f in m['files']}
        if {f.filename for f in entries} != expected:
            raise RuntimeError('快照包含清单外的文件')
        with tempfile.TemporaryDirectory(prefix='.crawlablite-pull-', dir=root.parent) as temp:
            staging = Path(temp) / 'project'
            staging.mkdir()
            for f in m['files']:
                entry = z.getinfo('files/' + f['path'])
                if entry.file_size != f['size'] or entry.file_size > MAX_FILE or entry.flag_bits & 1 or stat.S_ISLNK(entry.external_attr >> 16):
                    raise RuntimeError('快照文件大小、类型或加密状态无效')
                raw = z.read(entry)
                if sha(raw) != f['sha256']:
                    raise RuntimeError('快照文件校验失败')
                target = staging.joinpath(*f['path'].split('/'))
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_bytes(raw)
                target.chmod(f['mode'])
            atomic_json(staging / BINDING, {'version': VERSION, 'base_url': base, 'manifest': m})
            if root.exists():
                root.rmdir()  # Only the explicitly selected and still-empty directory.
            staging.rename(root)
    return {'pulled': True, 'directory': str(root), 'spider_id': opts.id, 'files': len(m['files']), 'revision': m['revision']}


def resolve_pending(root, b, remote):
    path = root / PENDING
    if not path.exists():
        return None
    p = read_json(path)
    if (not isinstance(p, dict) or p.get('version') != VERSION or not RELEASE.fullmatch(p.get('release_id', '')) or
            p.get('base_url') != b['base_url'] or
            b['manifest']['revision'] not in (p.get('base_revision'), p.get('manifest', {}).get('revision'))):
        raise RuntimeError('待确认发布与当前绑定不一致，请保留元数据并人工核对')
    validate_manifest(p['manifest'], b['manifest']['spider_id'])
    record = next((r for r in remote['history'] if r['release_id'] == p['release_id']), None)
    if record and record['status'] == 'succeeded':
        if record['result_revision'] != p['manifest']['revision']:
            raise RuntimeError('发布回执与本地待确认清单不一致')
        b['manifest'] = p['manifest']
        atomic_json(root / BINDING, b)
        path.unlink()
        return {'confirmed': True, 'release_id': p['release_id'], 'receipt': record}
    if record and record['status'] == 'reverted':
        path.unlink()
        return {'confirmed': False, 'reverted': True, 'release_id': p['release_id']}
    if record:
        return {'confirmed': False, 'recovery_required': True, 'release_id': p['release_id']}
    if remote.get('ready') and remote['manifest']['revision'] == b['manifest']['revision']:
        path.unlink()
        return {'confirmed': False, 'not_recorded': True, 'release_id': p['release_id'],
                'note': '当前未找到回执且平台仍为原基线；未重试提交，下次 push 仍会重新检查冲突。'}
    return {'confirmed': False, 'unresolved': True, 'release_id': p['release_id']}


@contextmanager
def workspace_lock(root):
    """OS leases survive neither a crash nor process exit; no stale-PID removal."""
    path = root / LOCK
    try:
        fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_RDWR, 0o600)
    except FileExistsError:
        fi = path.lstat()
        if not stat.S_ISREG(fi.st_mode) or getattr(fi, 'st_file_attributes', 0) & 0x400:
            raise RuntimeError('本地同步锁不能是链接或非普通文件')
        fd = os.open(path, os.O_RDWR | getattr(os, 'O_NOFOLLOW', 0))
        if not os.path.samestat(fi, os.fstat(fd)):
            os.close(fd)
            raise RuntimeError('本地同步锁在打开期间变化')
    with os.fdopen(fd, 'r+b', buffering=0) as f:
        if os.fstat(f.fileno()).st_size == 0:
            f.write(b'0')
        f.seek(0)
        try:
            if os.name == 'nt':
                import msvcrt
                msvcrt.locking(f.fileno(), msvcrt.LK_NBLCK, 1)
            else:
                import fcntl
                fcntl.flock(f.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
        except OSError as exc:
            raise RuntimeError('同一本地目录已有同步操作，请等待完成，不要同时 push/status') from exc
        try:
            yield
        finally:
            if os.name == 'nt':
                f.seek(0)
                msvcrt.locking(f.fileno(), msvcrt.LK_UNLCK, 1)
            else:
                fcntl.flock(f.fileno(), fcntl.LOCK_UN)


def execute(opts):
    if opts.action in ('check', 'pull'):
        return execute_locked(opts)
    root = source_root(opts.dir)
    with workspace_lock(root):
        return execute_locked(opts)


def execute_locked(opts):
    if opts.action == 'check':
        api = API(os.environ.get('CRAWLABLITE_BASE_URL', 'http://127.0.0.1:8080/api'))
        return api.request('GET', '/integrations/context')
    if opts.action == 'pull':
        return pull(opts)
    root = source_root(opts.dir)
    b, api = binding(root)
    path = endpoint(b)
    remote = state(api, path)
    if opts.action == 'status':
        resolution = resolve_pending(root, b, remote)
        return {'spider_id': b['manifest']['spider_id'], 'platform': b['base_url'], 'pending': resolution, 'remote': remote}
    if (root / PENDING).exists() and opts.action != 'recover':
        raise RuntimeError('上次提交结果尚未确认，请先执行 status；不会自动重复提交')
    if opts.action in ('rollback', 'recover'):
        if opts.action == 'recover' and (root / PENDING).exists():
            pending = read_json(root / PENDING)
            if pending.get('release_id') != opts.release or pending.get('base_url') != b['base_url']:
                raise RuntimeError('请先恢复本地待确认的同一次发布，不得混用其他发布 ID')
        if not opts.yes:
            return {'dry_run': True, 'action': opts.action, 'release_id': opts.release,
                    'note': '未修改平台；请核对 status 后加 --yes。回滚/恢复不修改本地源码。'}
        payload = {'release_id': opts.release}
        if opts.action == 'rollback':
            if not remote.get('ready'):
                raise RuntimeError('请先 recover 未完成的发布')
            payload.update(expected_revision=remote['manifest']['revision'], operation_id=uuid.uuid4().hex)
        receipt = api.request('POST', path + '/' + opts.action, payload)
        if (opts.action == 'recover' and (root / PENDING).exists() and
                receipt.get('release_id') == opts.release and receipt.get('status') == 'reverted'):
            (root / PENDING).unlink()
        return {'receipt': receipt, 'note': '平台处理完成，本地源码未改动；回滚后请 pull 到新目录核对，不会自动覆盖本地修改。'}
    if not remote.get('ready'):
        raise RuntimeError('项目有未完成发布，请 status 查看后 recover')
    local, data = scan_local(root, b['manifest'])
    diff = changes(b['manifest'], local)
    result = {'spider_id': b['manifest']['spider_id'], 'platform': b['base_url'], 'local': diff,
              'remote': changes(b['manifest'], remote['manifest']),
              'conflict': remote['manifest']['revision'] != b['manifest']['revision']}
    if opts.action == 'diff' or not opts.yes:
        result['dry_run'] = True
        return result
    if result['conflict']:
        raise RuntimeError('平台代码已变化；请 pull 到新目录进行合并，未上传或覆盖文件')
    if not any(diff.values()):
        return {'unchanged': True, 'note': '源码没有变化，未创建发布'}
    if diff['deleted'] and not opts.delete:
        raise RuntimeError('发现本地删除文件，请先 diff 核对；只有加 --delete --yes 才会删除平台对应文件')
    release = uuid.uuid4().hex
    blob = bundle_bytes(b, local, data, release)
    preview = api.request('POST', path + '/preview', blob)
    if preview.get('release_id') != release or preview.get('result_revision') != local['revision']:
        raise RuntimeError('平台预检结果与本地变更不一致，未发布')
    # Write pending intent before a network mutation. status reconciles a lost
    # response using the receipt; never silently resend an uncertain operation.
    atomic_json(root / PENDING, {'version': VERSION, 'base_url': b['base_url'],
                               'base_revision': b['manifest']['revision'], 'release_id': release, 'manifest': local})
    receipt = api.request('POST', path + '/publish', blob)
    if receipt.get('status') != 'succeeded' or receipt.get('release_id') != release or receipt.get('result_revision') != local['revision']:
        raise RuntimeError('发布结果未获精确确认，请执行 status 核对')
    b['manifest'] = local
    atomic_json(root / BINDING, b)
    (root / PENDING).unlink()
    return {'published': True, 'receipt': receipt, 'changes': diff, 'uploaded_bytes': len(blob)}


def object_id(value):
    value = value.lower()
    if not ID.fullmatch(value) or value == '0' * 24:
        raise argparse.ArgumentTypeError('ID must be a nonzero 24-character ObjectID')
    return value


def release_id(value):
    if not RELEASE.fullmatch(value):
        raise argparse.ArgumentTypeError('Release ID must be 32 lowercase hex characters')
    return value


def parser():
    p = argparse.ArgumentParser(description='Crawlablite 本地项目同步（源码，不含环境/凭据/数据）')
    sub = p.add_subparsers(dest='action', required=True)
    sub.add_parser('check', help='只读检查连接、账号和令牌权限')
    pull_p = sub.add_parser('pull', help='拉取一个爬虫到新目录或空目录')
    pull_p.add_argument('id', type=object_id)
    pull_p.add_argument('--dir', required=True)
    for action in ('diff', 'push', 'status', 'rollback', 'recover'):
        cmd = sub.add_parser(action)
        cmd.add_argument('--dir', default='.')
        if action in ('push', 'rollback', 'recover'):
            cmd.add_argument('--yes', action='store_true', help='核对后显式执行；不加则仅预览')
        if action == 'push':
            cmd.add_argument('--delete', action='store_true', help='确认删除 diff 中列出的平台文件')
        if action in ('rollback', 'recover'):
            cmd.add_argument('--release', required=True, type=release_id)
    return p


def main():
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, 'reconfigure'):
            stream.reconfigure(encoding='utf-8', errors='replace')
    try:
        print(json.dumps(execute(parser().parse_args()), ensure_ascii=False, indent=2))
    except (RuntimeError, OSError, ValueError, TypeError, KeyError, zipfile.BadZipFile, RecursionError) as exc:
        token = os.environ.get('CRAWLABLITE_TOKEN', '')
        message = str(exc).replace(token, '[REDACTED]') if token else str(exc)
        print(message, file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
