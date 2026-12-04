"""Linux startup tests use a private project, no Docker daemon/host time changes."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]

class TimezoneImageTests(unittest.TestCase):
    def test_localtime_is_detached_before_bind_mount_without_fixed_timezone(self):
        text=(ROOT/'Dockerfile').read_text()
        self.assertIn('cp -L /etc/localtime /tmp/crawlablite-localtime',text)
        self.assertIn('rm /etc/localtime && mv /tmp/crawlablite-localtime /etc/localtime',text)
        self.assertNotIn('TZ=Asia/Shanghai',text)

@unittest.skipUnless(os.name == 'posix', 'Linux Bash startup')
class HostTimezoneTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='crawlablite-timezone-')
        self.root = Path(self.tmp.name)
        (self.root/'scripts').mkdir()
        shutil.copyfile(ROOT/'scripts/generate-timezone.sh', self.root/'scripts/generate-timezone.sh')
        self.env = dict(os.environ)
        self.env.pop('CRAWLABLITE_HOST_TIMEZONE', None)
    def tearDown(self): self.tmp.cleanup()
    def run_script(self, *args, **env):
        return subprocess.run(['bash', str(self.root/'scripts/generate-timezone.sh'), *args], env=self.env|env, text=True, capture_output=True)
    def contents(self): return (self.root/'docker-compose.timezone.generated.yml').read_text()
    def test_master_and_each_worker_only_mount_localtime_readonly(self):
        r=self.run_script('master','2');self.assertEqual(r.returncode,0,r.stderr)
        text=self.contents()
        for name in ['master','worker-1','worker-2']: self.assertIn('  '+name+':\n',text)
        self.assertEqual(text.count('read_only: true'),3)
        self.assertEqual(text.count('create_host_path: false'),3)
        self.assertNotIn('mongo:',text);self.assertNotIn('TZ:',text);self.assertNotIn('/etc/timezone',text)
        self.assertEqual((self.root/'docker-compose.timezone.generated.yml').stat().st_mode & 0o777,0o600)
    def test_zero_workers_and_remote_worker_regenerate_not_append(self):
        self.assertEqual(self.run_script('master','2').returncode,0)
        self.assertEqual(self.run_script('master','0').returncode,0);self.assertNotIn('worker-',self.contents())
        self.assertEqual(self.run_script('worker').returncode,0);self.assertIn('  worker:\n',self.contents());self.assertNotIn('master:',self.contents())
    def test_optout_never_keeps_stale_mounts(self):
        self.assertEqual(self.run_script('master','1').returncode,0)
        self.assertEqual(self.run_script('master','1',CRAWLABLITE_HOST_TIMEZONE='0').returncode,0)
        self.assertEqual(self.contents(),'services: {}\n')
    def test_other_os_does_not_mount_linux_timezone(self):
        bin=self.root/'bin';bin.mkdir();p=bin/'uname';p.write_text('#!/bin/sh\necho Darwin\n');p.chmod(0o700)
        self.assertEqual(self.run_script('master','1',PATH=str(bin)+os.pathsep+self.env['PATH']).returncode,0)
        self.assertEqual(self.contents(),'services: {}\n')
    def test_invalid_arguments_fail_before_writing(self):
        for role,count in [('bad','0'),('master','-1'),('master','65'),('master','08'),('worker','x')]:
            self.assertNotEqual(self.run_script(role,count).returncode,0)
        self.assertFalse((self.root/'docker-compose.timezone.generated.yml').exists())
        self.assertNotEqual(self.run_script('master','0',CRAWLABLITE_HOST_TIMEZONE='x').returncode,0)

if __name__ == '__main__': unittest.main(verbosity=2)
