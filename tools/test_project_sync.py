"""Standalone client safety and uncertain-write tests; never uses a real platform."""
import argparse
import copy
import importlib.util
import io
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import zipfile

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('project_sync_client', ROOT / 'core/projectsync/client.py')
client = importlib.util.module_from_spec(spec)
spec.loader.exec_module(client)
SID = '0123456789abcdef01234567'
RID = 'a' * 32


def manifest(contents):
    files = [{'path': p, 'size': len(b), 'sha256': client.sha(b), 'mode': 0o644} for p, b in sorted(contents.items())]
    return {'version': 1, 'spider_id': SID, 'revision': client.revision(files), 'files': files}


class ClientTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name) / 'work'
        self.root.mkdir()
        self.old = manifest({'main.py': b'old'})
        self.new = manifest({'main.py': b'new'})
        self.b = {'version': 1, 'base_url': 'http://fixture.invalid/api', 'manifest': self.old}
        client.atomic_json(self.root / client.BINDING, self.b)
        (self.root / 'main.py').write_bytes(b'new')
        self.env = patch.dict(os.environ, {'CRAWLABLITE_BASE_URL': self.b['base_url'], 'CRAWLABLITE_TOKEN': 'fixture-secret'})
        self.env.start()
        self.addCleanup(self.env.stop)

    def remote(self, m=None, history=None, ready=True):
        return {'version': 1, 'spider_id': SID, 'ready': ready, 'manifest': m or self.old, 'history': history or []}

    def opts(self, action, **kw):
        return argparse.Namespace(action=action, dir=str(self.root), yes=False, delete=False, **kw)

    def pending(self):
        client.atomic_json(self.root / client.PENDING, {'version': 1, 'base_url': self.b['base_url'],
                          'base_revision': self.old['revision'], 'release_id': RID, 'manifest': self.new})

    def test_paths_and_fixed_exclusions(self):
        for p in ['../x', '/x', 'C:/x', 'a\\b', 'a//b', 'a/./b', 'aux.py', 'con', 'bad.', 'a\nb', '.env', 'data/a', '.venv/a', 'pkg/node_modules/a', 'secret.pem', 'credentials.json', 'e\u0301.py']:
            with self.subTest(path=p), self.assertRaises(RuntimeError):
                client.validate_path(p)
        for p in ['main.py', 'pkg/中文.py', 'data_loader.py']:
            client.validate_path(p)

    def test_manifest_hash_case_and_path_collisions(self):
        client.validate_manifest(self.old)
        bad = copy.deepcopy(self.old)
        bad['files'][0]['sha256'] = 'f' * 64
        with self.assertRaises(RuntimeError):
            client.validate_manifest(bad)
        for contents in [{'A.py': b'a', 'a.py': b'b'}, {'Pkg/a': b'a', 'pkg/b': b'b'}, {'a': b'a', 'a/b': b'b'}]:
            with self.assertRaises(RuntimeError):
                client.validate_manifest(manifest(contents))

    def test_duplicate_json_fields_rejected(self):
        for raw in ['{"version":1,"VERSION":2}', '{"files":[{"path":"a","path":"b"}]}']:
            with self.assertRaises(RuntimeError):
                client.strict_json(raw)

    def test_local_scan_never_includes_metadata_credentials_or_outputs(self):
        for p in ['.env', '.venv/a', 'node_modules/a', 'data/old', 'logs/x.log', 'credentials.json']:
            f = self.root / p
            f.parent.mkdir(parents=True, exist_ok=True)
            f.write_text('fixture-secret', encoding='utf-8')
        m, data = client.scan_local(self.root, self.old)
        self.assertEqual(m, self.new)
        self.assertEqual(data, {'main.py': b'new'})

    def test_wrong_platform_binding_rejected_before_any_request(self):
        with patch.dict(os.environ, {'CRAWLABLITE_BASE_URL': 'http://other.invalid/api'}), patch.object(client.API, 'request') as request:
            with self.assertRaisesRegex(RuntimeError, '平台地址'):
                client.execute(self.opts('push'))
            request.assert_not_called()

    def test_dry_run_never_sends_post(self):
        with patch.object(client.API, 'request', return_value=self.remote()) as request:
            out = client.execute(self.opts('push'))
            self.assertTrue(out['dry_run'])
            self.assertEqual(out['local']['modified'], ['main.py'])
            self.assertEqual(request.call_args.args[0], 'GET')
            self.assertEqual(request.call_count, 1)

    def test_deletions_require_additional_flag(self):
        (self.root / 'main.py').unlink()
        opts = self.opts('push'); opts.yes = True
        with patch.object(client.API, 'request', return_value=self.remote()) as request:
            with self.assertRaisesRegex(RuntimeError, '--delete'):
                client.execute(opts)
            self.assertEqual(request.call_count, 1)

    def test_conflict_aborts_before_upload(self):
        opts = self.opts('push'); opts.yes = True
        with patch.object(client.API, 'request', return_value=self.remote(self.new)) as request:
            with self.assertRaisesRegex(RuntimeError, '平台代码已变化'):
                client.execute(opts)
            self.assertEqual(request.call_count, 1)

    def test_lost_publish_response_keeps_pending_and_does_not_retry(self):
        opts = self.opts('push'); opts.yes = True
        def request(method, path, payload=None, **kwargs):
            if method == 'GET':
                return self.remote()
            m = json.loads(zipfile.ZipFile(io.BytesIO(payload)).read('manifest.json'))
            if path.endswith('/preview'):
                return {'release_id': m['release_id'], 'result_revision': self.new['revision']}
            raise RuntimeError('simulated response loss')
        with patch.object(client.API, 'request', side_effect=request) as call:
            with self.assertRaisesRegex(RuntimeError, 'response loss'):
                client.execute(opts)
            self.assertEqual(call.call_count, 3)
            self.assertTrue((self.root / client.PENDING).exists())
            with self.assertRaisesRegex(RuntimeError, '尚未确认'):
                client.execute(opts)
            self.assertEqual(call.call_count, 4)  # One GET, no second POST.

    def test_status_recovers_lost_response_and_preserves_newer_local_edits(self):
        self.pending()
        (self.root / 'main.py').write_bytes(b'newer unsent local edit')
        receipt = {'release_id': RID, 'status': 'succeeded', 'result_revision': self.new['revision']}
        with patch.object(client.API, 'request', return_value=self.remote(self.new, [receipt])):
            result = client.execute(self.opts('status'))
        self.assertTrue(result['pending']['confirmed'])
        self.assertEqual(client.read_json(self.root / client.BINDING)['manifest'], self.new)
        self.assertEqual((self.root / 'main.py').read_bytes(), b'newer unsent local edit')
        self.assertFalse((self.root / client.PENDING).exists())

    def test_status_handles_exit_after_baseline_write_before_pending_cleanup(self):
        self.pending()
        b = copy.deepcopy(self.b); b['manifest'] = self.new
        client.atomic_json(self.root / client.BINDING, b)
        receipt = {'release_id': RID, 'status': 'succeeded', 'result_revision': self.new['revision']}
        with patch.object(client.API, 'request', return_value=self.remote(self.new, [receipt])):
            self.assertTrue(client.execute(self.opts('status'))['pending']['confirmed'])

    def test_status_does_not_fabricate_success_for_unknown_receipt(self):
        self.pending()
        with patch.object(client.API, 'request', return_value=self.remote(self.new)):
            result = client.execute(self.opts('status'))
        self.assertTrue(result['pending']['unresolved'])
        self.assertTrue((self.root / client.PENDING).exists())
        self.assertEqual(client.read_json(self.root / client.BINDING)['manifest'], self.old)

    def test_status_recognizes_failed_and_interrupted_releases(self):
        for status in ('reverted', 'applying'):
            self.pending()
            receipt = {'release_id': RID, 'status': status}
            with patch.object(client.API, 'request', return_value=self.remote(history=[receipt], ready=False)):
                result = client.execute(self.opts('status'))['pending']
            self.assertFalse(result['confirmed'])
            self.assertEqual(result.get('recovery_required', False), status == 'applying')

    def test_recover_can_resolve_the_same_pending_publish(self):
        self.pending()
        opts=self.opts('recover', release=RID); opts.yes=True
        def request(method, path, payload=None, **kwargs):
            if method=='GET':
                return self.remote(history=[{'release_id':RID,'status':'applying'}],ready=False)
            self.assertTrue(path.endswith('/recover'))
            self.assertEqual(payload,{'release_id':RID})
            return {'release_id':RID,'status':'reverted'}
        with patch.object(client.API,'request',side_effect=request):
            self.assertEqual(client.execute(opts)['receipt']['status'],'reverted')
        self.assertFalse((self.root/client.PENDING).exists())
        self.assertEqual(client.read_json(self.root/client.BINDING)['manifest'],self.old)
        self.assertEqual((self.root/'main.py').read_bytes(),b'new')

    def test_nonempty_pull_does_not_fetch_or_overwrite(self):
        opts = argparse.Namespace(id=SID, dir=str(self.root))
        with patch.object(client.API, 'request') as request:
            with self.assertRaisesRegex(RuntimeError, '不覆盖本地'):
                client.pull(opts)
            request.assert_not_called()
        self.assertEqual((self.root / 'main.py').read_bytes(), b'new')

    def test_hostile_snapshot_cannot_extract_outside_target(self):
        buf = io.BytesIO()
        with zipfile.ZipFile(buf, 'w') as z:
            z.writestr('manifest.json', json.dumps(self.old))
            z.writestr('files/main.py', b'old')
            z.writestr('../outside.py', 'not allowed')
        target = self.root.parent / 'pulled'
        with patch.object(client.API, 'request', return_value=buf.getvalue()):
            with self.assertRaisesRegex(RuntimeError, '清单外'):
                client.pull(argparse.Namespace(id=SID, dir=str(target)))
        self.assertFalse(target.exists())
        self.assertFalse((self.root.parent / 'outside.py').exists())

    def test_bundle_contains_only_modified_files_and_explicit_deletions(self):
        local = manifest({'main.py': b'new', 'pkg/b.py': b'added'})
        raw = client.bundle_bytes(self.b, local, {'main.py': b'new', 'pkg/b.py': b'added'}, RID)
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            self.assertEqual(set(z.namelist()), {'manifest.json', 'files/main.py', 'files/pkg/b.py'})
            self.assertNotIn('fixture-secret', z.read('manifest.json').decode())

    def test_credentials_only_from_environment_and_redirects_forbidden(self):
        with patch.dict(os.environ, {'CRAWLABLITE_TOKEN': ''}):
            with self.assertRaisesRegex(RuntimeError, '当前终端'):
                client.API(self.b['base_url'])
        with self.assertRaisesRegex(RuntimeError, '重定向'):
            client.NoRedirect().redirect_request(None, None, 302, '', {}, 'http://other.invalid')
        for url in ['http://user:password@fixture.invalid/api', 'http://fixture.invalid/api?token=secret', 'file:///tmp/foo']:
            with self.assertRaises(RuntimeError):
                client.base_url(url)

    def test_local_symlinks_rejected(self):
        foreign = self.root.parent / 'foreign'
        foreign.mkdir()
        link = self.root / 'link'
        try:
            link.symlink_to(foreign, target_is_directory=True)
        except OSError:
            # Windows developer mode is not guaranteed; assert the branch using
            # an explicit fixture, not a silently skipped test.
            with patch.object(Path, 'is_symlink', return_value=True):
                with self.assertRaises(RuntimeError):
                    client.source_root(self.root)
        else:
            with self.assertRaises(RuntimeError):
                client.scan_local(self.root, self.old)

    def test_same_directory_operations_use_os_lease(self):
        with client.workspace_lock(self.root):
            with self.assertRaisesRegex(RuntimeError, '已有同步操作'):
                with client.workspace_lock(self.root):
                    self.fail('nested lease acquired')
        # The persistent empty lock file does not act as a stale PID marker.
        with client.workspace_lock(self.root):
            pass
        self.assertTrue(client.excluded(client.LOCK))


if __name__ == '__main__':
    unittest.main(verbosity=2)
