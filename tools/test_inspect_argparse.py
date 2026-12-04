"""Only trusted test fixtures execute argparse; the inspector never executes sources."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

import inspect_argparse as scanner


class HintsTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix='argparse-hints-')
        self.workspace = Path(self.temp.name)
        self.root = self.workspace / 'crawler'
        self.root.mkdir()

    def tearDown(self):
        self.temp.cleanup()

    def scan(self, source, entry='main.py'):
        path = self.root / entry
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(source, encoding='utf-8')
        return scanner.inspect(str(self.workspace), str(self.root), entry)

    def test_normal_declarations_and_falsy_defaults(self):
        report = self.scan('''import argparse as ap
LIMIT = 10
p = ap.ArgumentParser()
p.add_argument('-l', '--limit', type=int, default=LIMIT, help='最多采集条数')
p.add_argument('--format', choices=['json', 'csv'], default='json', help='输出格式')
p.add_argument('--retry', default=0)
p.add_argument('--empty', default='')
p.add_argument('--flag', default=False)
p.add_argument('--maybe', default=None)
p.add_argument('--verbose', action='store_true')
p.add_argument('--enabled', action='store_false')
p.add_argument('--auto', action=ap.BooleanOptionalAction)
p.add_argument('url', help='目标地址')
p.add_argument('extras', nargs='*')
p.add_argument('--auth', required=True)
''')
        self.assertEqual(report['status'], 'ok')
        hints = {a['dest']: a for a in report['arguments']}
        self.assertEqual(hints['limit']['names'], ['-l', '--limit'])
        self.assertEqual((hints['limit']['type_name'], hints['limit']['help']), ('int', '最多采集条数'))
        self.assertEqual(hints['format']['choices_text'], "['json', 'csv']")
        for key, value in [('limit', '10'), ('retry', '0'), ('empty', "''"), ('flag', 'False'), ('maybe', 'None')]:
            self.assertEqual((hints[key]['default_kind'], hints[key]['default_text']), ('explicit', value))
        self.assertEqual(hints['verbose']['default_text'], 'False')
        self.assertEqual(hints['enabled']['default_text'], 'True')
        self.assertEqual(hints['auto']['names'], ['--auto', '--no-auto'])
        self.assertTrue(hints['url']['required'])
        self.assertFalse(hints['extras']['required'])
        self.assertTrue(hints['auth']['required'])
        self.assertEqual(len(report['source_sha256']), 64)

    def test_declared_implicit_defaults_match_stdlib_actions(self):
        # These are declaration defaults, not arbitrary post-parse transformations.
        p = argparse.ArgumentParser()
        source = 'import argparse\np=argparse.ArgumentParser()\n'
        for action in ['store', 'store_true', 'store_false', 'store_const', 'append', 'append_const', 'count', 'extend']:
            kwargs = {'action': action}
            if action in ('store_const', 'append_const'):
                kwargs['const'] = 7
            declared = p.add_argument('--' + action, **kwargs)
            source += 'p.add_argument(' + repr('--' + action) + ', ' + ', '.join(k + '=' + repr(v) for k, v in kwargs.items()) + ')\n'
            hint = self.scan(source)['arguments'][-1]
            self.assertEqual(hint['default_kind'], 'implicit')
            self.assertEqual(hint['default_text'], repr(declared.default))

    def test_parser_defaults_order_suppress_and_aliases(self):
        report = self.scan('''from argparse import ArgumentParser as AP, SUPPRESS as S
p=AP(argument_default=42)
p.set_defaults(before=7)
p.add_argument('--before', default=9)
p.add_argument('--inherited')
p.add_argument('--after', default=3)
p.set_defaults(after=False)
other=p
other.add_argument('--silent', help=S, default=S)
p.add_argument('--from-set')
p.set_defaults(from_set='')
''')
        values = {a['dest']: a for a in report['arguments']}
        self.assertEqual((values['before']['default_kind'], values['before']['default_text']), ('explicit', '9'))
        self.assertEqual((values['inherited']['default_kind'], values['inherited']['default_text']), ('parser', '42'))
        self.assertEqual((values['after']['default_kind'], values['after']['default_text']), ('set_defaults', 'False'))
        self.assertEqual(values['silent']['default_kind'], 'suppressed')
        self.assertEqual(values['silent']['help_state'], 'suppressed')
        self.assertEqual(values['from_set']['default_text'], "''")

    def test_functions_groups_branches_and_subcommands_are_labelled(self):
        report = self.scan('''import argparse
def build_parser():
    p=argparse.ArgumentParser()
    group=p.add_argument_group('输出')
    group.add_argument('--out', help='保存路径')
    mx=p.add_mutually_exclusive_group(required=True)
    mx.add_argument('--json', action='store_true')
    if maybe_enabled():
        p.add_argument('--conditional')
    sub=p.add_subparsers()
    child=sub.add_parser('run')
    child.add_argument('--child', default=5)
    return p
''')
        values = {a['dest']: a for a in report['arguments']}
        self.assertEqual(values['out']['group'], '输出')
        self.assertTrue(values['json']['group_required'])
        self.assertIn('scoped_declaration', values['out']['notes'])
        self.assertIn('conditional_declaration', values['conditional']['notes'])
        self.assertIn('/run', values['child']['parser'])
        self.assertTrue(report['partial'])
        self.assertIn('subcommands', [w['code'] for w in report['warnings']])

    def test_unknown_set_defaults_does_not_claim_earlier_default(self):
        report = self.scan('''import argparse
p=argparse.ArgumentParser()
p.add_argument('--limit', default=10)
p.set_defaults(**dynamic_defaults())
p.add_argument('--later', default=7)
''')
        self.assertEqual(report['arguments'][0]['default_kind'], 'dynamic')
        self.assertEqual((report['arguments'][1]['default_kind'], report['arguments'][1]['default_text']), ('explicit', '7'))

    def test_star_flags_literal_kwargs_and_chained_groups(self):
        report = self.scan('''import argparse
FLAGS=('-l', '--limit')
OPTIONS={'help':'最大条数', 'default':12, 'required':False}
p=argparse.ArgumentParser()
p.add_argument(*FLAGS, **OPTIONS)
p.add_argument_group('工作').add_argument('--work', default={1,2})
''')
        self.assertEqual(report['arguments'][0]['default_text'], '12')
        self.assertEqual(report['arguments'][0]['help'], '最大条数')
        self.assertEqual(report['arguments'][1]['group'], '工作')
        self.assertEqual(report['arguments'][1]['default_text'], '{1, 2}')

    def test_dynamic_values_are_not_guessed_or_evaluated(self):
        report = self.scan('''import argparse, os
p=argparse.ArgumentParser()
p.add_argument('--runtime', default=os.getenv('CHALLENGE_SECRET'), help=translate('desc'), choices=get_choices(), type=convert)
p.add_argument('--custom', action=CustomAction)
p.add_argument('--options', **make_options())
p.add_argument(get_name(), default=22)
''')
        self.assertEqual(report['status'], 'partial')
        a = report['arguments'][0]
        self.assertEqual((a['default_kind'], a['help_state'], a['type_name'], a['choices_state']), ('dynamic', 'dynamic', 'dynamic', 'dynamic'))
        self.assertIsNone(report['arguments'][1]['required'])
        self.assertEqual(report['arguments'][1]['default_kind'], 'dynamic')
        self.assertIsNone(report['arguments'][2]['required'])
        self.assertEqual(len(report['arguments']), 3)
        self.assertNotIn('CHALLENGE_SECRET', json.dumps(report))

    def test_reassigned_constants_unknown_receiver_and_sensitive_values(self):
        report = self.scan('''import argparse
LIMIT=4
p=argparse.ArgumentParser()
p.add_argument('--limit', default=LIMIT)
LIMIT=8
p.add_argument('--password', default='example-not-real')
p.add_argument('--token', default='')
p.add_argument('--token-count', default=0)
unrelated.add_argument('--not-argparse')
''')
        hints = {a['dest']: a for a in report['arguments']}
        self.assertEqual(hints['limit']['default_kind'], 'dynamic')
        self.assertEqual(hints['password']['default_kind'], 'redacted')
        self.assertNotIn('example-not-real', json.dumps(report))
        self.assertEqual(hints['token']['default_text'], "''")
        self.assertEqual(hints['token_count']['default_text'], '0')
        self.assertNotIn('not_argparse', hints)

    def test_never_executes_entry_or_project_shadow_modules(self):
        marker = self.root / 'executed'
        for name in ['json.py', 'argparse.py']:
            (self.root / name).write_text(f"open({str(marker)!r}, 'w').write('bad')\nraise RuntimeError('bad')", encoding='utf-8')
        report = self.scan(f'''open({str(marker)!r}, 'w').write('bad')
raise RuntimeError('do not execute')
import argparse
p=argparse.ArgumentParser()
p.add_argument('--limit', default=2)
''')
        self.assertFalse(marker.exists())
        self.assertIn('local_argparse_shadow', [w['code'] for w in report['warnings']])
        result = subprocess.run([sys.executable, '-I', '-S', '-B', '-X', 'utf8', str(Path(scanner.__file__).resolve()), str(self.workspace), str(self.root), 'main.py'], cwd=self.root, check=True, capture_output=True, text=True, encoding='utf-8', timeout=8)
        self.assertEqual(json.loads(result.stdout)['arguments'][0]['default_text'], '2')
        self.assertFalse(marker.exists())

    def test_syntax_size_node_and_argument_limits(self):
        self.assertEqual(self.scan('def bad(')['warnings'][0]['code'], 'syntax_error')
        self.assertEqual(self.scan('#' * (scanner.MAX_FILE_BYTES + 1))['warnings'][0]['code'], 'input_limit')
        self.assertEqual(self.scan('x=1\n' * 18000)['warnings'][0]['code'], 'input_limit')
        report = self.scan('import argparse\np=argparse.ArgumentParser()\n' + ''.join(f"p.add_argument('--a{i}')\n" for i in range(105)))
        self.assertEqual(len(report['arguments']), 100)
        self.assertTrue(report['partial'])

    def test_utf8_source_and_no_detection(self):
        report = self.scan('''# coding: utf-8
from argparse import ArgumentParser
p=ArgumentParser()
p.add_argument('--中文', default='空 格😀', help='<img src=x onerror=alert(1)>')
''')
        self.assertEqual(report['arguments'][0]['default_text'], "'空 格😀'")
        self.assertEqual(self.scan('print("hello")')['status'], 'not_detected')

    def test_path_traversal_and_missing_entry(self):
        (self.workspace / 'outside.py').write_text('SECRET=1', encoding='utf-8')
        for entry in ['../outside.py', str(self.workspace / 'outside.py'), 'missing.py']:
            report = scanner.inspect(str(self.workspace), str(self.root), entry)
            self.assertEqual(report['status'], 'unavailable')
            self.assertEqual(report['arguments'], [])
        self.assertEqual(scanner.inspect(str(self.workspace), str(self.workspace), 'outside.py')['status'], 'unavailable')

    @unittest.skipUnless(os.name == 'posix', 'POSIX no-follow/fifo checks run in isolated Linux fixture')
    def test_symlink_and_fifo_are_not_followed(self):
        (self.workspace / 'outside.py').write_text('import argparse\np=argparse.ArgumentParser()\np.add_argument("--secret")', encoding='utf-8')
        (self.root / 'link.py').symlink_to(self.workspace / 'outside.py')
        (self.root / 'linked').symlink_to(self.workspace, target_is_directory=True)
        os.mkfifo(self.root / 'pipe.py')
        for entry in ['link.py', 'linked/outside.py', 'pipe.py']:
            self.assertEqual(scanner.inspect(str(self.workspace), str(self.root), entry)['status'], 'unavailable')


if __name__ == '__main__':
    unittest.main()
