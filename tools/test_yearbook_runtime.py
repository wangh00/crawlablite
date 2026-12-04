"""A published tool must not depend on a developer's environment or Node bundle."""
import importlib.util
import json
from pathlib import Path
import subprocess
import unittest
from unittest.mock import patch

ROOT=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('runtime_builder',ROOT/'scripts/build-runtime-image.py')
builder=importlib.util.module_from_spec(spec);spec.loader.exec_module(builder)


class ToolEnvironmentTests(unittest.TestCase):
    def probe(self,packages):
        expected={'xlrd':'2.0.2','openpyxl':'3.1.5','defusedxml':'0.7.1','et_xmlfile':'2.0.0',
                  'msoffcrypto-tool':'6.1.0','cryptography':'50.0.2','olefile':'0.47','cffi':'2.1.1','pycparser':'3.12'}
        def call(command,**kw):
            self.assertIn('--network',command);self.assertIn('none',command);self.assertIn('--read-only',command)
            if '/opt/crawlablite/tools-venv/bin/python' in command:
                for name in expected:self.assertIn(repr(name),command[-1])
                if packages is None:raise subprocess.CalledProcessError(1,command)
                return json.dumps(expected if packages is True else packages)
            return json.dumps({name:'/usr/bin/'+name for name in ['mount.cifs','nsenter','mount','umount','python3']})
        with patch.object(builder.subprocess,'check_output',side_effect=call):return builder.verify_environment_tools('sha256:fixture')
    def test_complete_environment_passes(self):self.assertEqual(self.probe(True)['yearbook_packages']['openpyxl'],'3.1.5')
    def test_missing_environment_is_not_silently_accepted(self):
        with self.assertRaisesRegex(RuntimeError,'built-in yearbook'):self.probe(None)
    def test_wrong_versions_fail(self):
        with self.assertRaisesRegex(RuntimeError,'versions differ'):self.probe({'openpyxl':'old'})
    def test_vendor_sources_match_recorded_upstream(self):
        import hashlib
        root=ROOT/'tools/yearbook';manifest=json.loads((root/'upstream.json').read_text(encoding='utf-8'))
        for name,h in manifest['unchanged_parser_files'].items():self.assertEqual(hashlib.sha256((root/'yearbook_parser'/name).read_bytes()).hexdigest(),h)
        for name,change in manifest.get('adapted_parser_files',{}).items():
            self.assertEqual(hashlib.sha256((root/'yearbook_parser'/name).read_bytes()).hexdigest(),change['local_sha256'])
            self.assertEqual(len(change['upstream_sha256']),64)
            self.assertNotEqual(change['upstream_sha256'],change['local_sha256'])
        for name,change in manifest.get('local_parser_files',{}).items():
            self.assertEqual(hashlib.sha256((root/'yearbook_parser'/name).read_bytes()).hexdigest(),change['local_sha256'])
            self.assertNotIn('upstream_sha256',change)
        self.assertEqual({p.name for p in (root/'yearbook_parser').glob('*.py')},
                         set(manifest['unchanged_parser_files'])|set(manifest.get('adapted_parser_files',{}))|set(manifest.get('local_parser_files',{})))
        self.assertFalse((root/'yearbook_parser/cli.py').exists())
        source=(root/'memory_io.py').read_text(encoding='utf-8')
        self.assertNotIn('book.save(',source);self.assertNotIn('ARTIFACT_TOOL_MODULES',source)
        docker=(ROOT/'Dockerfile').read_text();self.assertIn('CRAWLABLITE_TOOLS_PYTHON=/opt/crawlablite/tools-venv/bin/python',docker)

    def test_gateway_does_not_spill_uploads_or_downloads_to_disk(self):
        import re
        nginx=(ROOT/'nginx/crawlablite.conf').read_text()
        location=re.search(r'location \^~ /api/tools/yearbook/ \{([^}]+)\}',nginx).group(1)
        for directive in ['proxy_http_version 1.1;', 'proxy_request_buffering off;', 'proxy_buffering off;', 'proxy_max_temp_file_size 0;', 'proxy_pass http://localhost:8000/tools/yearbook/;']:
            self.assertIn(directive,location)
        self.assertRegex(nginx,r'location = /api/tools/yearbook \{\s*proxy_pass http://localhost:8000/tools/yearbook;')
        self.assertIn('return 308 /api/tools/yearbook;',nginx)


if __name__=='__main__':unittest.main(verbosity=2)
