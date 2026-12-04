"""Read-only argparse declaration hints. Never import/eval/execute crawler code."""
import ast
import hashlib
import json
import os
import re
import stat
import sys
from pathlib import Path

MAX_FILE_BYTES = 1024 * 1024
MAX_NODES = 60000
MAX_ARGUMENTS = 100
UNKNOWN = object()
SUPPRESS = object()
SENSITIVE = re.compile(r'password|passwd|secret|token|credential|api[_-]?key|private[_-]?key', re.I)


def text(value, limit=300):
    value = str(value)
    return value if len(value) <= limit else value[:limit] + '…'


def symbol(node):
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        base = symbol(node.value)
        return base + '.' + node.attr if base else ''
    return ''


class Environment:
    def __init__(self, parent=None, scope='module'):
        self.bindings = dict(parent.bindings) if parent else {}
        self.scope = scope
        self.uncertain = set(parent.uncertain) if parent else set()


def literal(node, env, depth=0):
    if depth > 12:
        return UNKNOWN
    name = symbol(node)
    bound = env.bindings.get(name, UNKNOWN)
    if name and bound == ('argparse', 'SUPPRESS'):
        return SUPPRESS
    if isinstance(node, ast.Attribute) and node.attr == 'SUPPRESS' and env.bindings.get(symbol(node.value)) == ('argparse', 'module'):
        return SUPPRESS
    if isinstance(node, ast.Name):
        if node.id in env.uncertain:
            return UNKNOWN
        return bound if not isinstance(bound, (Parser, Receiver)) and not (isinstance(bound, tuple) and bound and bound[0] == 'argparse') else UNKNOWN
    if isinstance(node, ast.Constant):
        return node.value if isinstance(node.value, (str, bytes, int, float, bool, type(None))) else UNKNOWN
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, (ast.USub, ast.UAdd)):
        value = literal(node.operand, env, depth + 1)
        if type(value) in (int, float):
            return -value if isinstance(node.op, ast.USub) else value
    if isinstance(node, (ast.List, ast.Tuple, ast.Set)) and len(node.elts) <= 64:
        values = [literal(v, env, depth + 1) for v in node.elts]
        if any(v is UNKNOWN or v is SUPPRESS for v in values):
            return UNKNOWN
        if isinstance(node, ast.Set):
            try:
                return set(values)
            except TypeError:
                return UNKNOWN
        return tuple(values) if isinstance(node, ast.Tuple) else values
    if isinstance(node, ast.Dict) and len(node.keys) <= 64:
        result = {}
        for k, v in zip(node.keys, node.values):
            key, value = literal(k, env, depth + 1), literal(v, env, depth + 1)
            if key is UNKNOWN or value is UNKNOWN or value is SUPPRESS or not isinstance(key, (str, int, float, bool, type(None))):
                return UNKNOWN
            result[key] = value
        return result
    return UNKNOWN


class Parser:
    def __init__(self, label, keywords, unknown=False):
        self.label = label
        self.argument_default = keywords.get('argument_default', None)
        self.unknown = unknown
        self.defaults = {}
        self.arguments = []
        self.prefix = keywords.get('prefix_chars', '-')


class Receiver:
    def __init__(self, parser, group='', group_required=False, subparsers=False):
        self.parser = parser
        self.group = group
        self.group_required = group_required
        self.subparsers = subparsers


class Inspector:
    def __init__(self, path):
        self.path, self.arguments, self.warnings, self.parsers = path, [], [], []

    def warn(self, code, line=0):
        item = {'code': code, 'path': self.path, 'line': line}
        if item not in self.warnings and len(self.warnings) < 30:
            self.warnings.append(item)

    def keywords(self, call, env):
        values, nodes, unknown = {}, {}, False
        for kw in call.keywords:
            if kw.arg is None:
                value = literal(kw.value, env)
                if isinstance(value, dict) and all(isinstance(k, str) for k in value):
                    for key, item in value.items():
                        if key in values:
                            unknown = True
                        values[key] = item
                else:
                    unknown = True
            else:
                if kw.arg in values:
                    unknown = True
                values[kw.arg] = literal(kw.value, env)
                nodes[kw.arg] = kw.value
        return values, nodes, unknown

    def call(self, node, env, conditional=False, label=''):
        if not isinstance(node, ast.Call):
            return None
        kw, nodes, unknown = self.keywords(node, env)
        func = symbol(node.func)
        bound = env.bindings.get(func)
        constructor = bound == ('argparse', 'ArgumentParser') or (
            isinstance(node.func, ast.Attribute) and node.func.attr == 'ArgumentParser' and env.bindings.get(symbol(node.func.value)) == ('argparse', 'module'))
        if constructor:
            parser = Parser(text(env.scope + ':' + (label or 'parser'), 100), kw, unknown)
            self.parsers.append(parser)
            if 'parents' in kw or unknown or parser.prefix != '-':
                self.warn('parser_configuration_dynamic', node.lineno)
                parser.unknown = True
            return parser
        if not isinstance(node.func, ast.Attribute):
            return None
        owner = self.call(node.func.value, env, conditional) if isinstance(node.func.value, ast.Call) else env.bindings.get(symbol(node.func.value))
        receiver = Receiver(owner) if isinstance(owner, Parser) else owner
        if not isinstance(receiver, Receiver):
            if node.func.attr == 'add_argument':
                self.warn('unknown_receiver', node.lineno)
            return None
        parser, method = receiver.parser, node.func.attr
        if method in ('add_argument_group', 'add_mutually_exclusive_group'):
            group = literal(node.args[0], env) if node.args else kw.get('title', '')
            if not isinstance(group, str):
                group = ''
            return Receiver(parser, text(group, 80), kw.get('required') is True if method == 'add_mutually_exclusive_group' else receiver.group_required)
        if method == 'add_subparsers':
            self.warn('subcommands', node.lineno)
            return Receiver(parser, subparsers=True)
        if method == 'add_parser' and receiver.subparsers:
            command = literal(node.args[0], env) if node.args else UNKNOWN
            child = Parser(text(parser.label + '/' + (command if isinstance(command, str) else '?'), 100), kw, unknown)
            self.parsers.append(child)
            if 'parents' in kw:
                child.unknown = True
                self.warn('parser_configuration_dynamic', node.lineno)
            return child
        if method == 'set_defaults':
            for dest, value in kw.items():
                value = UNKNOWN if conditional else value
                parser.defaults[dest] = value
                for hint in parser.arguments:
                    if hint['dest'] == dest:
                        hint['_override_default'] = value
            if unknown:
                parser.unknown = True
                self.warn('parser_configuration_dynamic', node.lineno)
                for hint in parser.arguments:
                    hint['_override_default'] = UNKNOWN
            return None
        if method != 'add_argument':
            return None
        flags = []
        for arg in node.args:
            value = literal(arg.value if isinstance(arg, ast.Starred) else arg, env)
            if isinstance(arg, ast.Starred) and isinstance(value, (tuple, list)):
                flags.extend(value)
            else:
                flags.append(value)
        if not flags or len(flags) > 8 or any(not isinstance(f, str) or not f or len(f) > 80 for f in flags):
            self.warn('dynamic_names', node.lineno)
            return None
        if len(self.arguments) >= MAX_ARGUMENTS:
            self.warn('argument_limit', node.lineno)
            return None
        positional = not flags[0].startswith('-')
        inferred_dest = flags[0] if positional else next((f.lstrip('-') for f in flags if f.startswith('--')), flags[0].lstrip('-')).replace('-', '_')
        dest = kw.get('dest', inferred_dest)
        if not isinstance(dest, str) or not dest:
            dest = ''
        action_node = nodes.get('action')
        action = kw.get('action', 'store')
        if action is UNKNOWN and action_node:
            if symbol(action_node).endswith('BooleanOptionalAction'):
                module = symbol(action_node.value) if isinstance(action_node, ast.Attribute) else ''
                if env.bindings.get(symbol(action_node)) == ('argparse', 'BooleanOptionalAction') or env.bindings.get(module) == ('argparse', 'module'):
                    action = 'BooleanOptionalAction'
        if not isinstance(action, str):
            action = 'dynamic'
        if action == 'BooleanOptionalAction':
            flags = [item for f in flags for item in ([f, '--no-' + f[2:]] if f.startswith('--') else [f])]
        nargs = kw.get('nargs', None)
        if unknown or parser.prefix != '-' or nargs is UNKNOWN or action not in ('store', 'store_true', 'store_false', 'store_const', 'append', 'append_const', 'count', 'extend', 'BooleanOptionalAction', 'help', 'version'):
            required = None
        else:
            required = nargs not in ('?', '*') if positional else kw.get('required', False)
            if not isinstance(required, bool):
                required = None
        hint = dict(names=flags, dest=text(dest, 80), positional=positional, required=required,
                    help='', help_state='missing', default_kind='unknown', default_text='',
                    type_name='not_specified', action=action, nargs_text='', choices_text='', choices_state='none',
                    group=receiver.group, group_required=receiver.group_required,
                    parser=parser.label, path=self.path, line=node.lineno, notes=[])
        help_value = kw.get('help', None)
        if help_value is SUPPRESS:
            hint['help_state'] = 'suppressed'
        elif isinstance(help_value, str):
            hint.update(help=text(help_value), help_state='known')
        elif help_value is UNKNOWN or unknown:
            hint['help_state'] = 'dynamic'
        if 'type' in nodes:
            type_node = nodes['type']
            hint['type_name'] = type_node.id if isinstance(type_node, ast.Name) and type_node.id in ('str', 'int', 'float', 'bool') and type_node.id not in env.bindings else 'dynamic'
        elif 'type' in kw or unknown:
            hint['type_name'] = 'dynamic'
        if 'nargs' in kw:
            hint['nargs_text'] = 'dynamic' if nargs is UNKNOWN else text(repr(nargs), 80)
        choices = kw.get('choices', None)
        if isinstance(choices, (list, tuple, set, str, dict)):
            hint.update(choices_text=text(repr(choices), 200), choices_state='known')
        elif 'choices' in kw and choices is UNKNOWN or unknown:
            hint['choices_state'] = 'dynamic'
        if env.scope != 'module':
            hint['notes'].append('scoped_declaration')
        if conditional:
            hint['notes'].append('conditional_declaration')
        if unknown:
            hint['notes'].append('dynamic_options')
            self.warn('dynamic_options', node.lineno)
        if dest in parser.defaults:
            hint['_prior_default'] = parser.defaults[dest]
        hint['_kw'], hint['_unknown'], hint['_parser'] = kw, unknown, parser
        self.arguments.append(hint)
        parser.arguments.append(hint)
        return None

    def walk(self, statements, env, conditional=False):
        for node in statements:
            if isinstance(node, ast.Import):
                for item in node.names:
                    env.bindings[item.asname or item.name.split('.')[0]] = ('argparse', 'module') if item.name == 'argparse' else UNKNOWN
            elif isinstance(node, ast.ImportFrom):
                for item in node.names:
                    env.bindings[item.asname or item.name] = ('argparse', item.name) if node.module == 'argparse' and node.level == 0 else UNKNOWN
            elif isinstance(node, (ast.Assign, ast.AnnAssign)):
                targets = node.targets if isinstance(node, ast.Assign) else [node.target]
                value_node = node.value
                alias = env.bindings.get(symbol(value_node))
                value = self.call(value_node, env, conditional, symbol(targets[0])) if isinstance(value_node, ast.Call) else alias if isinstance(alias, (Parser, Receiver)) else literal(value_node, env)
                if value is None and isinstance(value_node, ast.Call):
                    value = UNKNOWN
                for target in targets:
                    if isinstance(target, (ast.Name, ast.Attribute)):
                        env.bindings[symbol(target)] = value
            elif isinstance(node, ast.Expr) and isinstance(node.value, ast.Call):
                self.call(node.value, env, conditional)
            elif isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
                local = Environment(env, node.name)
                for arg in node.args.posonlyargs + node.args.args + node.args.kwonlyargs + ([node.args.vararg] if node.args.vararg else []) + ([node.args.kwarg] if node.args.kwarg else []):
                    local.bindings[arg.arg] = UNKNOWN
                self.walk(node.body, local, conditional)
                env.bindings[node.name] = UNKNOWN
            elif isinstance(node, ast.ClassDef):
                self.walk(node.body, Environment(env, node.name), True)
                env.bindings[node.name] = UNKNOWN
            elif isinstance(node, (ast.If, ast.For, ast.AsyncFor, ast.While, ast.With, ast.AsyncWith, ast.Try)):
                branches = [getattr(node, key, []) for key in ('body', 'orelse', 'finalbody')]
                branches += [handler.body for handler in getattr(node, 'handlers', [])]
                assigned = set()
                for branch in branches:
                    for child in branch:
                        assigned.update(n.id for n in ast.walk(child) if isinstance(n, ast.Name) and isinstance(n.ctx, ast.Store))
                    self.walk(branch, Environment(env, env.scope), True)
                for name in assigned:
                    env.bindings[name] = UNKNOWN
            elif isinstance(node, (ast.AugAssign, ast.Delete)):
                for child in ast.walk(node):
                    if isinstance(child, ast.Name) and isinstance(child.ctx, (ast.Store, ast.Del)):
                        env.bindings[child.id] = UNKNOWN

    def finish(self):
        for hint in self.arguments:
            kw, parser, unknown = hint.pop('_kw'), hint.pop('_parser'), hint.pop('_unknown')
            if '_override_default' in hint:
                value, kind = hint.pop('_override_default'), 'set_defaults'
            elif 'default' in kw:
                value, kind = kw['default'], 'explicit'
            elif '_prior_default' in hint:
                value, kind = hint['_prior_default'], 'set_defaults'
            elif unknown or parser.unknown:
                value, kind = UNKNOWN, 'dynamic'
            elif parser.argument_default is not None:
                value, kind = parser.argument_default, 'parser'
            elif hint['action'] == 'store_true':
                value, kind = False, 'implicit'
            elif hint['action'] == 'store_false':
                value, kind = True, 'implicit'
            elif hint['action'] not in ('store', 'store_const', 'append', 'append_const', 'count', 'extend', 'BooleanOptionalAction', 'help', 'version'):
                value, kind = UNKNOWN, 'dynamic'
            else:
                value, kind = None, 'implicit'
            if value is UNKNOWN:
                hint.update(default_kind='dynamic', default_text='')
            elif value is SUPPRESS:
                hint.update(default_kind='suppressed', default_text='')
            elif SENSITIVE.search(' '.join(hint['names']) + ' ' + hint['dest']) and isinstance(value, (str, bytes, list, tuple, set, dict)) and value:
                hint.update(default_kind='redacted', default_text='')
            else:
                hint.update(default_kind=kind, default_text=text(repr(value), 200))
            hint.pop('_prior_default', None)
            if hint['default_kind'] == 'dynamic' or hint['help_state'] == 'dynamic' or hint['type_name'] == 'dynamic' or hint['choices_state'] == 'dynamic' or hint['required'] is None:
                self.warn('dynamic_values', hint['line'])
        if len(self.parsers) > 1:
            self.warn('multiple_parsers')
        return self.arguments


def secure_read(workspace, root, entry):
    base, target = Path(workspace).absolute(), Path(root).absolute()
    relative = target.relative_to(base)
    parts = list(relative.parts) + list(Path(entry).parts)
    if not relative.parts or not parts or any(p in ('', '.', '..') for p in parts) or Path(entry).is_absolute():
        raise ValueError('outside root')
    if os.name == 'posix':
        fd = os.open(base, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            for part in parts[:-1]:
                child = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=fd)
                os.close(fd)
                fd = child
            file_fd = os.open(parts[-1], os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=fd)
            with os.fdopen(file_fd, 'rb') as handle:
                if not stat.S_ISREG(os.fstat(handle.fileno()).st_mode):
                    raise ValueError('not a regular file')
                return handle.read(MAX_FILE_BYTES + 1)
        finally:
            os.close(fd)
    current = base
    for part in parts:
        current /= part
        if stat.S_ISLNK(current.lstat().st_mode):
            raise ValueError('symlink')
    if not current.is_file():
        raise ValueError('not a regular file')
    with current.open('rb') as handle:
        return handle.read(MAX_FILE_BYTES + 1)


def inspect(workspace, root, entry):
    report = dict(version=1, status='not_detected', entry=entry, arguments=[], warnings=[], partial=False, source_sha256='')
    try:
        source = secure_read(workspace, root, entry)
        if len(source) > MAX_FILE_BYTES:
            raise OverflowError()
        tree = ast.parse(source, filename=entry)
        if sum(1 for _ in ast.walk(tree)) > MAX_NODES:
            raise OverflowError()
    except (OSError, ValueError):
        report.update(status='unavailable', partial=True, warnings=[{'code': 'entry_unavailable'}])
        return report
    except (SyntaxError, UnicodeError):
        report.update(status='unavailable', partial=True, warnings=[{'code': 'syntax_error'}])
        return report
    except (OverflowError, RecursionError, MemoryError):
        report.update(status='unavailable', partial=True, warnings=[{'code': 'input_limit'}])
        return report
    inspector = Inspector(entry)
    # An entry can shadow stdlib argparse at execution time. Do not import it to check.
    for folder in {Path(root), Path(root) / Path(entry).parent}:
        if os.path.lexists(folder / 'argparse.py') or os.path.lexists(folder / 'argparse'):
            inspector.warn('local_argparse_shadow')
            break
    env = Environment()
    assignments = {}
    for node in ast.walk(tree):
        if isinstance(node, ast.Name) and isinstance(node.ctx, (ast.Store, ast.Del)):
            assignments[node.id] = assignments.get(node.id, 0) + 1
    env.uncertain = {name for name, count in assignments.items() if count > 1}
    inspector.walk(tree.body, env)
    report['arguments'] = inspector.finish()
    report.update(warnings=inspector.warnings, partial=bool(inspector.warnings), source_sha256=hashlib.sha256(source).hexdigest())
    report['status'] = 'partial' if report['partial'] else 'ok' if report['arguments'] else 'not_detected'
    while len(json.dumps(report, ensure_ascii=False).encode()) > 192 * 1024 and report['arguments']:
        report['arguments'].pop()
        report.update(partial=True, status='partial')
        if {'code': 'output_limit'} not in report['warnings']:
            report['warnings'].append({'code': 'output_limit'})
    return report


if __name__ == '__main__':
    if sys.platform.startswith('linux'):
        import resource
        resource.setrlimit(resource.RLIMIT_AS, (256 * 1024 * 1024, 256 * 1024 * 1024))
        resource.setrlimit(resource.RLIMIT_CPU, (3, 4))
    if len(sys.argv) != 4:
        raise SystemExit(2)
    print(json.dumps(inspect(*sys.argv[1:]), ensure_ascii=False))
