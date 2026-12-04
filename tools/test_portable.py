import importlib.util
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]

class PortableTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory(prefix='crawlablite-portable-test-')
        self.root=Path(self.temp.name);(self.root/'scripts').mkdir()
        for name in ['prepare-data.sh','generate-workers.sh','generate-timezone.sh','pack-portable.sh']:
            shutil.copyfile(ROOT/'scripts'/name,self.root/'scripts'/name)
        bin=self.root/'bin';bin.mkdir()
        (bin/'docker').write_text('#!/bin/sh\ncase "$1 $2" in\n "volume inspect") exit "${FAKE_LEGACY:-1}";;\n "ps -q") printf "%s" "${FAKE_RUNNING:-}";;\n *) exit 0;;\nesac\n')
        (bin/'docker').chmod(0o700)
        self.env=dict(os.environ,PATH=str(bin)+os.pathsep+os.environ['PATH'])
    def tearDown(self):self.temp.cleanup()
    def bash(self,name,*args,**env):
        return subprocess.run(['bash',str(self.root/'scripts'/name),*args],env=self.env|env,text=True,capture_output=True)
    @unittest.skipUnless(os.name=='posix','Bash lifecycle tests run on Linux')
    def test_fresh_and_legacy_guard(self):
        r=self.bash('prepare-data.sh',FAKE_LEGACY='0');self.assertNotEqual(r.returncode,0);self.assertFalse((self.root/'data').exists())
        r=self.bash('prepare-data.sh');self.assertEqual(r.returncode,0,r.stderr);self.assertTrue((self.root/'data/mongo-config').is_dir())
    @unittest.skipUnless(os.name=='posix','Linux')
    def test_missing_env_never_regenerates(self):
        (self.root/'data').mkdir();(self.root/'data/private').write_text('fixture')
        r=self.bash('prepare-data.sh');self.assertNotEqual(r.returncode,0);self.assertIn('original .env',r.stderr)
    def portable_fixture(self):
        (self.root/'.env').write_text('TEST=fixture\n');(self.root/'.crawlablite-portable').write_text('layout=1\nresult_sink_key_required=1\n')
        for n in ['mongo','metadata']:(self.root/'data'/n).mkdir(parents=True)
        (self.root/'data/mongo/WiredTiger').touch();(self.root/'data/metadata/config.json').write_text('{}')
    @unittest.skipUnless(os.name=='posix','Linux')
    def test_missing_key_and_partial_folder_guard(self):
        self.portable_fixture();r=self.bash('prepare-data.sh');self.assertNotEqual(r.returncode,0);self.assertIn('result-sink.key',r.stderr)
        (self.root/'data/metadata/result-sink.key').write_bytes(b'x'*32)
        self.assertEqual(self.bash('prepare-data.sh').returncode,0)
        (self.root/'data/mongo/WiredTiger').unlink()
        self.assertNotEqual(self.bash('prepare-data.sh').returncode,0)
    @unittest.skipUnless(os.name=='posix','Linux')
    def test_two_workers_have_independent_persistent_dirs(self):
        r=self.bash('generate-workers.sh','2');self.assertEqual(r.returncode,0,r.stderr)
        generated=(self.root/'docker-compose.workers.generated.yml').read_text()
        for i in (1,2):
            self.assertIn(f'source: ./data/workers/worker-{i}/metadata',generated)
            self.assertTrue((self.root/f'data/workers/worker-{i}/metadata').is_dir())
        self.assertEqual(self.bash('generate-workers.sh','0').returncode,0)
        self.assertEqual((self.root/'docker-compose.workers.generated.yml').read_text(),'services: {}\n')
        self.assertTrue((self.root/'data/workers/worker-2/metadata').exists())
    @unittest.skipUnless(os.name=='posix','Linux')
    def test_worker_limits_and_pack_running_refusal(self):
        for count in ('-1','65','08','x'):
            self.assertNotEqual(self.bash('generate-workers.sh',count).returncode,0)
        self.portable_fixture()
        r=self.bash('pack-portable.sh',str(self.root.parent/'should-not-create.tgz'),FAKE_RUNNING='fake-id')
        self.assertNotEqual(r.returncode,0);self.assertIn('Stop this project',r.stderr)
    def test_compose_contains_no_named_business_volumes(self):
        source=(ROOT/'docker-compose.yml').read_text()
        self.assertNotIn('\nvolumes:\n',source)
        for path in ('mongo','mongo-config','metadata','files','workspace','logs'):
            self.assertIn('source: ./data/'+path,source)
        self.assertIn('create_host_path: false',source)
        self.assertNotIn('\n  worker:\n',source)
    def test_private_state_excluded_from_build_and_git(self):
        for filename in ('.dockerignore','.gitignore'):
            text=(ROOT/filename).read_text()
            for name in ('data/','images/','.crawlablite-portable'):
                self.assertIn(name,text)
    @unittest.skipUnless(os.name=='posix','fcntl tests run in Linux')
    def test_node_directory_lock_survives_exec(self):
        env=self.env|{'CRAWLABLITE_STATE_LOCK_DIR':str(self.root/'identity')}
        command=[sys.executable,str(ROOT/'tools/state_lock.py'),sys.executable,'-u','-c',"import time; print('READY',flush=True); time.sleep(30)"]
        child=subprocess.Popen(command,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
        try:
            self.assertEqual(child.stdout.readline().strip(),'READY')
            r=subprocess.run(command,env=env,capture_output=True,text=True,timeout=5)
            self.assertNotEqual(r.returncode,0);self.assertIn('already in use',r.stderr)
        finally:
            child.terminate();child.communicate(timeout=5)
        r=subprocess.run(command[:-1]+['pass'],env=env,capture_output=True,text=True,timeout=5)
        self.assertEqual(r.returncode,0,r.stderr)
    @unittest.skipUnless(os.name=='posix','Linux startup')
    def test_start_imports_old_tag_and_generates_distinct_secrets(self):
        shutil.copyfile(ROOT/'start.sh',self.root/'start.sh')
        shutil.copyfile(ROOT/'.env.example',self.root/'.env.example')
        (self.root/'VERSION').write_text('0.2.2\n')
        (self.root/'images').mkdir();(self.root/'images/crawlablite-images.tar').touch()
        (self.root/'bin/docker').write_text("""#!/bin/sh
case "$1 $2" in
 'volume inspect') exit 1;;
 'image inspect')
   if [ "$3" = '--format' ]; then
     if [ -f .fake-imported ]; then echo 0.2.2; else echo 0.2.1; fi
   fi;;
 'image load') touch .fake-imported;;
 'compose -f')
   case " $* " in *' up '*) touch data/mongo/WiredTiger; printf '{}' > data/metadata/config.json;; esac;;
esac
exit 0
""")
        r=subprocess.run(['bash',str(self.root/'start.sh'),'2'],env=self.env,text=True,capture_output=True)
        self.assertEqual(r.returncode,0,r.stderr)
        self.assertTrue((self.root/'.fake-imported').exists())
        values=dict(line.split('=',1) for line in (self.root/'.env').read_text().splitlines() if '=' in line and not line.startswith('#'))
        secrets=[values[k] for k in ('CRAWLABLITE_GRPC_KEY','CRAWLABLITE_MONGO_ADMIN_PASSWORD','CRAWLABLITE_MONGO_PASSWORD')]
        self.assertEqual(len(set(secrets)),3)
        self.assertTrue(all(len(x)==64 for x in secrets))
    def test_tree_content_comparison(self):
        spec=importlib.util.spec_from_file_location('verify_tree',ROOT/'tools/verify_tree.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
        a=self.root/'a';b=self.root/'b';a.mkdir();b.mkdir();(a/'x').write_text('fixture');shutil.copy2(a/'x',b/'x')
        self.assertEqual(m.manifest(a),m.manifest(b));(b/'x').write_text('different');self.assertNotEqual(m.manifest(a),m.manifest(b))

if __name__=='__main__':unittest.main(verbosity=2)
