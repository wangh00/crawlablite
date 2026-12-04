"""Bounded, advisory static inspection. Never import or execute crawler code.
Findings prove a source pattern exists, not that a database write executes.
Python uses AST; JS/TS uses conservative lexical heuristics, not a full parser.
"""
import ast
import json
import os
import re
import stat
import sys
from pathlib import Path

VERSION = 1
MAX_FILE_BYTES = 1024 * 1024
MAX_TOTAL_BYTES = 32 * 1024 * 1024
MAX_FILES = 5000
MAX_ENTRIES = 20000
MAX_FINDINGS = 100
IGNORED = {'.git', 'node_modules', '.venv', 'venv', 'env', '__pycache__',
           '.pytest_cache', 'dist', 'build', 'vendor', '.mypy_cache', '.next'}
PY_LIBS = {
    'pymysql': 'mysql', 'mysql.connector': 'mysql', 'MySQLdb': 'mysql',
    'psycopg2': 'postgresql', 'psycopg': 'postgresql', 'asyncpg': 'postgresql',
    'sqlite3': 'sqlite', 'pymongo': 'mongodb', 'motor': 'mongodb',
    'sqlalchemy': 'sql-orm', 'flask_sqlalchemy': 'sql-orm', 'peewee': 'sql-orm',
    'django.db': 'sql-orm', 'pymssql': 'sqlserver', 'pyodbc': 'sql-odbc',
    'redis': 'redis', 'elasticsearch': 'elasticsearch',
}
JS_LIBS = {
    'mysql': 'mysql', 'mysql2': 'mysql', 'pg': 'postgresql', 'postgres': 'postgresql',
    'mongodb': 'mongodb', 'mongoose': 'mongodb', 'sequelize': 'sql-orm',
    'knex': 'sql-orm', 'typeorm': 'sql-orm', '@prisma/client': 'sql-orm',
    'sqlite3': 'sqlite', 'better-sqlite3': 'sqlite', 'mssql': 'sqlserver',
    'tedious': 'sqlserver', 'redis': 'redis', 'ioredis': 'redis',
    '@elastic/elasticsearch': 'elasticsearch',
}
DEPENDENCIES = {k.lower().replace('_', '-'): (k, v) for k, v in PY_LIBS.items()}
DEPENDENCIES.update({
    'mysql-connector-python': ('mysql.connector', 'mysql'),
    'psycopg2-binary': ('psycopg2', 'postgresql'), 'django': ('django.db', 'sql-orm'),
})
SQL_METHODS = {'execute', 'executemany', 'query', 'exec', 'executescript', 'raw'}
MONGO_WRITES = {'insert_one', 'insert_many', 'update_one', 'update_many', 'replace_one',
                'delete_one', 'delete_many', 'bulk_write', 'insertOne', 'insertMany',
                'updateOne', 'updateMany', 'replaceOne', 'deleteOne', 'deleteMany',
                'bulkWrite', 'findOneAndUpdate', 'findOneAndDelete', 'save', 'create'}
ORM_WRITES = {'add', 'add_all', 'bulk_save_objects', 'save', 'create', 'insert',
              'insert_many', 'update', 'delete', 'bulk_create', 'bulk_update',
              'bulkCreate', 'upsert', 'destroy', 'remove', 'insertMany', 'createMany',
              'updateMany', 'deleteMany', 'execute'}
REDIS_WRITES = {'set', 'setex', 'mset', 'hset', 'lpush', 'rpush', 'sadd', 'zadd',
                'delete', 'del', 'hSet', 'lPush', 'rPush', 'sAdd', 'zAdd'}
ES_WRITES = {'index', 'bulk', 'update', 'delete', 'update_by_query', 'delete_by_query'}


def provider(name, libraries):
    for key in sorted(libraries, key=len, reverse=True):
        if name == key or name.startswith(key + '.') or name.startswith(key + '/'):
            return libraries[key]
    return None


def sql_verb(value):
    if not isinstance(value, str):
        return None
    # SQL comments are data; inspect only the initial operation, never expose SQL.
    text = re.sub(r'^\s*(?:(?:--[^\n]*(?:\n|$))|(?:/\*.*?\*/))\s*', '', value, flags=re.S)
    match = re.match(r'\s*(INSERT|UPDATE|DELETE|REPLACE|MERGE|CREATE|ALTER|DROP|TRUNCATE)\b', text, re.I)
    return match.group(1).upper() if match else None


class Report:
    def __init__(self):
        self.findings = []
        self.libraries = set()
        self.warnings = []
        self.partial = False
        self.scanned_files = self.skipped_files = 0
        self._keys = set()
        self._strong = self._suspect = False

    def warn(self, message):
        self.partial = True
        if len(self.warnings) < 30 and message not in self.warnings:
            self.warnings.append(message)

    def add(self, path, line, kind, library, operation=''):
        if library:
            self.libraries.add(library)
        self._strong |= kind == 'write_call'
        self._suspect |= kind == 'possible_write'
        key = (path, line, kind, library, operation)
        if key in self._keys:
            return
        self._keys.add(key)
        if len(self.findings) >= MAX_FINDINGS:
            self.warn('Evidence limit reached; only the first 100 findings are shown.')
            return
        # Do not include source lines, SQL text, literals, credentials or URLs.
        self.findings.append(dict(path=path, line=line, kind=kind,
                                  library=library or 'unknown', operation=operation))

    def result(self):
        status = ('write_detected' if self._strong else 'suspected' if self._suspect
                  else 'dependency_only' if self.libraries else 'not_detected')
        return dict(version=VERSION, status=status, libraries=sorted(self.libraries),
                    findings=sorted(self.findings, key=lambda f: (f['path'], f['line'], f['kind'])),
                    warnings=self.warnings, partial=self.partial,
                    scanned_files=self.scanned_files, skipped_files=self.skipped_files)


def py_name(node):
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        return py_name(node.value) + '.' + node.attr
    return ''


def inspect_python(source, path, report):
    try:
        tree = ast.parse(source, filename=path)
    except (SyntaxError, RecursionError, ValueError, MemoryError):
        report.warn(f'{path}: Python syntax could not be parsed; file not fully inspected.')
        return
    objects, aliases, strings = {}, {}, {}
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            for alias in node.names:
                family = provider(alias.name, PY_LIBS)
                if family:
                    name = alias.asname or alias.name.split('.')[0]
                    objects[name] = family
                    report.add(path, node.lineno, 'import', alias.name)
        elif isinstance(node, ast.ImportFrom) and node.level == 0:
            for alias in node.names:
                module = node.module or ''
                full_name = module + '.' + alias.name
                family = provider(module, PY_LIBS) or provider(full_name, PY_LIBS)
                if family:
                    if alias.name != '*': objects[alias.asname or alias.name] = family
                    report.add(path, node.lineno, 'import', module if provider(module, PY_LIBS) else full_name)

    def origin(node):
        if isinstance(node, ast.Call):
            return origin(node.func)
        if isinstance(node, (ast.Subscript, ast.Await)):
            return origin(node.value)
        name = py_name(node)
        if name in objects:
            return objects[name]
        if isinstance(node, ast.Attribute):
            return origin(node.value)
        return None

    def text(node):
        if isinstance(node, ast.Constant) and isinstance(node.value, str):
            return node.value
        if isinstance(node, ast.Name):
            return strings.get(node.id)
        if isinstance(node, ast.BinOp) and isinstance(node.op, ast.Add):
            a, b = text(node.left), text(node.right)
            return a + b if a is not None and b is not None else None
        if isinstance(node, ast.JoinedStr) and node.values and isinstance(node.values[0], ast.Constant):
            return node.values[0].value  # Prefix only; interpolation is never evaluated.
        return None

    nodes = sorted(ast.walk(tree), key=lambda n: (getattr(n, 'lineno', 0), getattr(n, 'col_offset', 0)))
    for _ in range(2):
        for node in nodes:
            if isinstance(node, (ast.Assign, ast.AnnAssign)):
                targets = node.targets if isinstance(node, ast.Assign) else [node.target]
                value = node.value
                family = origin(value)
                for target in targets:
                    name = py_name(target)
                    if name and family:
                        objects[name] = family
                    if isinstance(target, ast.Name):
                        literal = text(value)
                        if literal is not None:
                            strings[target.id] = literal
            elif isinstance(node, (ast.With, ast.AsyncWith)):
                for item in node.items:
                    name, family = py_name(item.optional_vars), origin(item.context_expr)
                    if name and family:
                        objects[name] = family
            elif isinstance(node, ast.ClassDef):
                for base in node.bases:
                    if origin(base):
                        objects[node.name] = origin(base)

    for node in nodes:
        if not isinstance(node, ast.Call):
            continue
        method = node.func.attr if isinstance(node.func, ast.Attribute) else ''
        family = origin(node.func.value) if isinstance(node.func, ast.Attribute) else origin(node.func)
        if method in SQL_METHODS:
            verb = sql_verb(text(node.args[0])) if node.args else None
            if verb:
                report.add(path, node.lineno, 'write_call' if family else 'possible_write',
                           family, f'{method}(SQL {verb})')
            elif family and node.args and text(node.args[0]) is None:
                report.add(path, node.lineno, 'possible_write', family, f'{method}(dynamic SQL/expression)')
        writes = (MONGO_WRITES if family == 'mongodb' else ORM_WRITES if family == 'sql-orm'
                  else REDIS_WRITES if family == 'redis' else ES_WRITES if family == 'elasticsearch' else set())
        if method in writes and method not in SQL_METHODS:
            report.add(path, node.lineno, 'write_call', family, method)
        if method == 'to_sql':
            # pandas/custom wrappers may write without importing a DB driver here.
            family = origin(node.args[1]) if len(node.args) > 1 else None
            report.add(path, node.lineno, 'write_call' if family else 'possible_write', family, 'to_sql')


# Tokens retain line numbers but strings are only used internally, never returned.
def js_tokens(source):
    tokens, i, line = [], 0, 1
    while i < len(source):
        c = source[i]
        if c.isspace():
            line += c == '\n'; i += 1; continue
        if source.startswith('//', i):
            end = source.find('\n', i + 2); i = len(source) if end < 0 else end; continue
        if source.startswith('/*', i):
            end = source.find('*/', i + 2); end = len(source) if end < 0 else end + 2
            line += source[i:end].count('\n'); i = end; continue
        # Skip common regexp literal contexts. JS remains a lexical heuristic.
        if c == '/' and (not tokens or tokens[-1][1] in {'=', '(', '[', ',', ':', 'return', '!'}):
            start, in_class, j = i, False, i + 1
            while j < len(source) and source[j] != '\n':
                if source[j] == '\\': j += 2; continue
                if source[j] == '[': in_class = True
                if source[j] == ']': in_class = False
                if source[j] == '/' and not in_class:
                    j += 1
                    while j < len(source) and source[j].isalpha(): j += 1
                    tokens.append(('regexp', '', line)); i = j; break
                j += 1
            if i != start: continue
        if c in "'\"`":
            quote, start_line, value = c, line, ''
            i += 1
            while i < len(source):
                c = source[i]
                if c == '\\' and i + 1 < len(source):
                    escaped = source[i+1]
                    value += {'n': '\n', 'r': '\r', 't': '\t'}.get(escaped, escaped)
                    line += escaped == '\n'; i += 2; continue
                if c == quote:
                    i += 1; break
                line += c == '\n'; value += c; i += 1
            # Preserve only a static prefix for template SQL, not executable expressions.
            if quote == '`' and '${' in value:
                value = value.split('${', 1)[0]
            tokens.append(('string', value, start_line)); continue
        match = re.compile(r'[A-Za-z_$][\w$]*').match(source, i)
        if match:
            value = match.group(); tokens.append(('id', value, line)); i += len(value); continue
        tokens.append(('punct', c, line)); i += 1
    return tokens


def inspect_js(source, path, report):
    tokens = js_tokens(source)
    objects, strings = {}, {}
    def tok(i):
        return tokens[i] if 0 <= i < len(tokens) else ('', '', 0)
    def import_lib(name, bindings, line):
        family = provider(name, JS_LIBS)
        if family:
            for binding in bindings:
                objects[binding] = family
            report.add(path, line, 'import', name)
    for i, (kind, value, line) in enumerate(tokens):
        if kind != 'id': continue
        if value == 'require' and tok(i+1)[1] == '(' and tok(i+2)[0] == 'string':
            # const db = require(...) / const {Client} = require(...)
            start = i-1
            if tok(start)[1] == '=':
                start -= 1
                if tok(start)[1] == '}':
                    end = start
                    while start >= 0 and tok(start)[1] != '{': start -= 1
                    bindings = [t[1] for t in tokens[start+1:end] if t[0] == 'id']
                else:
                    bindings = [tok(start)[1]] if tok(start)[0] == 'id' else []
            else: bindings = []
            import_lib(tok(i+2)[1], bindings, line)
        elif value == 'import' and tok(i+1)[1] != '.':
            if tok(i+1)[1] == '(' and tok(i+2)[0] == 'string':
                bindings = [tok(i-2)[1]] if tok(i-1)[1] == '=' else []
                import_lib(tok(i+2)[1], bindings, line)
            else:
                end = i+1
                while end < min(len(tokens), i+50) and tok(end)[1] != ';':
                    if tok(end)[0] == 'string':
                        bindings = [t[1] for t in tokens[i+1:end] if t[0] == 'id' and t[1] not in {'from', 'as', 'type'}]
                        import_lib(tok(end)[1], bindings, line); break
                    end += 1
    for _ in range(2):
        for i, token in enumerate(tokens):
            if token[1] != '=' or tok(i-1)[0] != 'id': continue
            j = i+1
            while tok(j)[1] in {'await', 'new'}: j += 1
            if tok(j)[0] == 'id' and tok(j)[1] in objects:
                objects[tok(i-1)[1]] = objects[tok(j)[1]]
            if tok(j)[0] == 'string':
                strings[tok(i-1)[1]] = tok(j)[1]
    for i, (kind, method, line) in enumerate(tokens):
        if kind != 'id' or tok(i-1)[1] != '.' or tok(i+1)[1] != '(': continue
        # Resolve the root of a dotted/chained receiver. Lexical only: advisory.
        start = i-2
        depth = 0
        while start > max(0, i-100):
            v = tok(start)[1]
            if v in {')', ']'}: depth += 1
            elif v in {'(', '['}:
                if depth: depth -= 1
                else: break
            if depth == 0 and v in {';', '=', '{', '}', ',', 'return', 'await'}: break
            start -= 1
        family = next((objects[t[1]] for t in tokens[start+1:i] if t[0] == 'id' and t[1] in objects), None)
        argument = tok(i+2)
        literal = argument[1] if argument[0] == 'string' else strings.get(argument[1])
        if method in SQL_METHODS:
            verb = sql_verb(literal)
            if verb:
                report.add(path, line, 'write_call' if family else 'possible_write', family, f'{method}(SQL {verb})')
            elif family and literal is None and argument[1] != ')':
                report.add(path, line, 'possible_write', family, f'{method}(dynamic SQL/expression)')
        writes = (MONGO_WRITES if family == 'mongodb' else ORM_WRITES if family == 'sql-orm'
                  else REDIS_WRITES if family == 'redis' else ES_WRITES if family == 'elasticsearch' else set())
        if method in writes and method not in SQL_METHODS:
            report.add(path, line, 'write_call', family, method)


def inspect_manifest(source, path, report):
    name = Path(path).name.lower()
    if name == 'package.json':
        try:
            data = json.loads(source)
            if not isinstance(data, dict): raise ValueError()
            for section in ('dependencies', 'optionalDependencies', 'devDependencies'):
                deps = data.get(section, {})
                if not isinstance(deps, dict): continue
                for package in deps:
                    if provider(package, JS_LIBS): report.add(path, 1, 'dependency', package)
        except (ValueError, TypeError):
            report.warn(f'{path}: package manifest could not be parsed.')
    else:
        for line, text in enumerate(source.splitlines(), 1):
            if text.lstrip().startswith('#'): continue
            if name.startswith('requirements'):
                match = re.match(r'\s*([\w.-]+)', text)
                packages = [match.group(1)] if match else []
            else:
                packages = re.findall(r'[\"\']([\w.-]+)(?:\[.*?\])?(?:[<>=!~ ;\"\'])', text)
            for package in packages:
                known = DEPENDENCIES.get(package.lower().replace('_', '-'))
                if known: report.add(path, line, 'dependency', known[0])


def scan_project(root):
    root = Path(root).resolve(strict=True)
    if not root.is_dir(): raise ValueError('scan root must be a directory')
    report, total, visited = Report(), 0, 0
    stack = [root]
    while stack:
        directory = stack.pop()
        # Never follow directory/file symlinks (including a replaced directory).
        if directory != root and (directory.is_symlink() or not directory.resolve().is_relative_to(root)):
            report.skipped_files += 1; report.warn('Symbolic links were skipped.'); continue
        try:
            with os.scandir(directory) as entries:
                from itertools import islice
                entries = sorted(islice(entries, MAX_ENTRIES - visited + 1), key=lambda e: e.name)
        except OSError:
            report.warn('A directory was unreadable.'); continue
        for entry in entries:
            visited += 1
            if visited > MAX_ENTRIES:
                report.warn('Directory entry limit reached.'); return report.result()
            path = Path(entry.path)
            relative = path.relative_to(root).as_posix()
            if len(relative) > 512:
                report.skipped_files += 1; report.warn('An excessively long path was skipped.'); continue
            if entry.is_symlink() or not path.resolve().is_relative_to(root):
                report.skipped_files += 1; report.warn('Symbolic links were skipped.'); continue
            if entry.is_dir(follow_symlinks=False):
                if entry.name not in IGNORED: stack.append(path)
                continue
            name, ext = entry.name.lower(), path.suffix.lower()
            manifest = name == 'package.json' or (name.startswith('requirements') and ext == '.txt') or name == 'pyproject.toml'
            if not manifest and ext not in {'.py', '.js', '.mjs', '.cjs', '.ts', '.tsx', '.jsx'}: continue
            if report.scanned_files >= MAX_FILES:
                report.warn('Scanned file limit reached.'); return report.result()
            try:
                # O_NOFOLLOW where supported; fstat avoids trusting file size before open.
                flags = os.O_RDONLY | getattr(os, 'O_NOFOLLOW', 0) | getattr(os, 'O_NONBLOCK', 0) | getattr(os, 'O_BINARY', 0)
                fd = os.open(path, flags)
                with os.fdopen(fd, 'rb') as stream:
                    st = os.fstat(stream.fileno())
                    if not stat.S_ISREG(st.st_mode) or st.st_size > MAX_FILE_BYTES:
                        report.skipped_files += 1; report.warn('Oversized or non-regular files were skipped.'); continue
                    if total + st.st_size > MAX_TOTAL_BYTES:
                        report.warn('Total source byte limit reached.'); return report.result()
                    raw = stream.read(MAX_FILE_BYTES + 1)
                if len(raw) > MAX_FILE_BYTES:
                    report.skipped_files += 1; report.warn('A growing source file exceeded the size limit.'); continue
                total += len(raw)
                source = raw.decode('utf-8-sig')
            except (OSError, UnicodeError):
                report.skipped_files += 1; report.warn(f'{relative}: file was unreadable or not UTF-8.'); continue
            report.scanned_files += 1
            if manifest: inspect_manifest(source, relative, report)
            elif ext == '.py': inspect_python(source, relative, report)
            else: inspect_js(source, relative, report)
    return report.result()


if __name__ == '__main__':
    try:
        if len(sys.argv) != 2: raise ValueError('expected one project directory')
        print(json.dumps(scan_project(sys.argv[1]), ensure_ascii=False))
    except (OSError, ValueError, RecursionError, MemoryError):
        print(json.dumps({'error': 'static storage inspection failed'}, ensure_ascii=False))
        sys.exit(1)
