"""Disposable Linux/Docker Python-env integration. Never mounts production state.
Run from the challenge root with --image crawlablite:dependency-console-candidate-20261020.
All services bind loopback-only; all names and ports are fixture-owned constants.
"""
from pathlib import Path
import argparse, contextlib, hashlib, http.server, io, json, os, secrets, socket, subprocess, sys, threading, time, urllib.error, urllib.request, zipfile

PREFIX='crawlablite-deps-v20-fixture'
MONGO=PREFIX+'-mongo'; MASTER=PREFIX+'-master'; WORKER=PREFIX+'-worker'
DB='crawlablite_python_env_runtime_20'
BASE='http://127.0.0.1:18085'; INDEX_PORT=18086
ROOT=Path(__file__).resolve().parents[1]
AUDIT=ROOT/'artifacts/dependency-console-20261020'
created=[];volumes=[];credentials=[];checks=[]
download_started=threading.Event();download_release=threading.Event();download_release.set()
missing_started=threading.Event();missing_release=threading.Event()

def docker(*args,input=None,check=True):
 p=subprocess.run(['docker',*args],input=input,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=240)
 if check and p.returncode:raise AssertionError('docker '+args[0]+': '+redact(p.stdout[-5000:]))
 return p

def redact(s):
 for v in credentials:
  if v:s=s.replace(v,'[redacted fixture credential]')
 return s

def passed(name,**details):
 item={'check':name,'passed':True,**details};checks.append(item);print('PASS:',name,flush=True)
 (AUDIT/'runtime-checks.json').write_text(json.dumps(checks,ensure_ascii=False,indent=2))

def wait(fn,what,timeout=90):
 end=time.monotonic()+timeout;last=None
 while time.monotonic()<end:
  try:
   value=fn()
   if value:return value
  except (ConnectionError,urllib.error.URLError,TimeoutError,KeyError) as e:last=type(e).__name__
  time.sleep(.5)
 raise AssertionError(what+' timeout ('+str(last)+')')

token=''
def api(method,path,body=None,want=200):
 req=urllib.request.Request(BASE+path,data=None if body is None else json.dumps(body).encode(),headers={'Content-Type':'application/json',**({'Authorization':token} if token else {})},method=method)
 try:
  with urllib.request.urlopen(req,timeout=25) as r:status,raw=r.status,r.read(3*1024*1024)
 except urllib.error.HTTPError as e:status,raw=e.code,e.read(10000)
 if status!=want:raise AssertionError(f'{method} {path}: {status} != {want}: '+redact(raw.decode(errors='replace')[:2000]))
 result=json.loads(raw)
 return result.get('data')

def job(j,want="succeeded"):
 jid=j['_id'];row=wait(lambda:(lambda x:x if x['status'] not in ['queued','running'] else None)(api('GET','/python-environment-jobs/'+jid)), 'environment job',180)
 if row['status']!=want:raise AssertionError('Environment job failed: '+redact(json.dumps(row,ensure_ascii=False)))
 return row

def logs(tid):return json.dumps(api('GET',f'/tasks/{tid}/logs?page=1&size=100'),ensure_ascii=False)
def task(sid,status='finished',**options):
 tids=api('POST','/spiders/'+sid+'/run',{'mode':'random',**options});assert len(tids)==1
 tid=tids[0]
 row=wait(lambda:(lambda x:x if x['status'] not in ['pending','running'] and not x.get('execution_claimed') else None)(api('GET','/tasks/'+tid)), 'task completion',100)
 if row['status']!=status:raise AssertionError('Unexpected task status '+row['status']+' '+redact(logs(tid)))
 (AUDIT/('task-'+tid+'.json')).write_text(json.dumps(row,ensure_ascii=False,indent=2))
 # Log streaming and SDK result ingestion acknowledge asynchronously over gRPC.
 text=wait(lambda:(lambda x:x if x!='null' and x!='[]' else None)(logs(tid)),'task log flush',20)
 (AUDIT/('task-'+tid+'-logs.json')).write_text(redact(text))
 return row,text

def create_spider(name,env=''):
 return api('POST','/spiders',{'name':'fixture-'+name,'cmd':'python -u main.py','mode':'random','priority':5,'col_name':'fixture_pyenv_v19_'+name.replace('-','_'),'python_environment_id':env})
def file(sid,path,content):api('POST',f'/spiders/{sid}/files/save',{'path':path,'data':content})
def scan(sid):
 data=api('GET',f'/spiders/{sid}/python-requirements');assert len(data['files'])==1
 return data['files'][0]
def bind(spider,env):
 body={k:spider[k] for k in ['name','cmd','mode','priority','col_name']};body['python_environment_id']=env
 api('PUT','/spiders/'+spider['_id'],body)
def new_env(node,name):
 j=api('POST','/python-environments',{'name':name,'node_id':node['_id'],'base_python':node['python_runtime']['executable'],'index_url':f'http://127.0.0.1:{INDEX_PORT}/simple','with_sdk':True});job(j)
 e=api('GET','/python-environments/'+j['environment_id']);assert e['status']=='ready'
 assert any(p['name']=='crawlablite-sdk' and p['version']=='0.4.0' for p in e['packages'])
 return e

def start_node(name,master,key):
 role='master' if master else 'worker';meta=PREFIX+'-'+role+'-metadata';workspace=PREFIX+'-'+role+'-workspace';logsvol=PREFIX+'-'+role+'-logs'
 common={'CRAWLABLITE_DOCKER':'N','CRAWLABLITE_NODE_MASTER':'Y' if master else 'N','CRAWLABLITE_NODE_NAME':PREFIX+'-'+role,'CRAWLABLITE_TASK_HANDLER_MAXRUNNERS':'1','CRAWLABLITE_MONGO_HOST':'127.0.0.1','CRAWLABLITE_MONGO_PORT':'37023','CRAWLABLITE_MONGO_DB':DB,'CRAWLABLITE_GRPC_ADDRESS':'127.0.0.1:19666','CRAWLABLITE_GRPC_SERVER_ADDRESS':'127.0.0.1:19666','CRAWLABLITE_GRPC_AUTHKEY':key,'CRAWLABLITE_API_ENDPOINT':BASE,'CRAWLABLITE_SERVER_HOST':'127.0.0.1','CRAWLABLITE_SERVER_PORT':'18085','CRAWLABLITE_STORAGE_INSPECTOR':'/app/tools/inspect_storage.py'}
 args=['run','-d','--name',name,'--network','host','--memory','320m','--pids-limit','256','--init','--log-opt','max-size=2m','--mount',f'type=volume,src={meta},dst=/root/.crawlablite','--mount',f'type=volume,src={workspace},dst=/workspace','--mount',f'type=volume,src={logsvol},dst=/var/log/crawlablite','--tmpfs','/tmp:rw,exec,size=96m']
 for k,v in common.items():args+=['-e',k+'='+v]
 args += [IMAGE,'/bin/bash','/app/bin/docker-init.sh'];docker(*args)
 if name not in created:created.append(name)

def main():
 global token
 AUDIT.mkdir(parents=True,exist_ok=True)
 assert __import__('shutil').disk_usage(ROOT).free>1024**3,'Less than 1GiB safe fixture headroom'
 # Names/ports must be unused: never remove another test or user's resources.
 existing=set(docker('ps','-a','--format','{{.Names}}').stdout.splitlines())
 assert not existing.intersection({MONGO,MASTER,WORKER}), 'Fixture names already in use'
 existing_vols=set(docker('volume','ls','--format','{{.Name}}').stdout.splitlines())
 for role in ['master','worker']:
  for kind in ['metadata','workspace','logs']:
   v=PREFIX+'-'+role+'-'+kind;assert v not in existing_vols;docker('volume','create',v);volumes.append(v)
 for port in [37023,18085,18086,19666]:
  with contextlib.closing(socket.socket()) as s:
   s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',port))
 docker('run','-d','--name',MONGO,'--network','host','--memory','320m','--pids-limit','128','--tmpfs','/data/db:rw,size=256m','--log-opt','max-size=2m','crawlablite-mongo:4.2','mongod','--bind_ip','127.0.0.1','--port','37023','--nojournal','--wiredTigerCacheSizeGB','0.25');created.append(MONGO)
 wait(lambda:docker('exec',MONGO,'mongo','--quiet','--port','37023','--eval','quit(db.adminCommand({ping:1}).ok?0:1)',check=False).returncode==0,'fixture Mongo')
 # Compressed, locally compiled Linux tests; no Go toolchain, PyPI or prod DB.
 for name,pattern,env in [('pythonenv','Test',[]),('controllers','^TestPythonEnvironmentsIntegration$',['-e','CRAWLABLITE_TEST_PYENV_MONGO=mongodb://127.0.0.1:37023'])]:
  binary=AUDIT/(name+'-linux.test.gz');assert binary.is_file()
  loader="import gzip,os; p='/tmp/fixture.test';open(p,'wb').write(gzip.decompress(open('/fixture.gz','rb').read()));os.chmod(p,0o700);os.execv(p,[p,'-test.v','-test.run',"+repr(pattern)+",'-test.timeout','180s'])"
  p=docker('run','--rm','--network','host','--memory','320m','--read-only','--tmpfs','/tmp:rw,exec,size=512m','--mount',f'type=bind,src={binary},dst=/fixture.gz,readonly',*env,IMAGE,'python','-c',loader,check=False)
  (AUDIT/(name+'-linux.log')).write_text(redact(p.stdout))
  assert p.returncode==0,name+' tests failed; see '+str(AUDIT/(name+'-linux.log'))
  passed(name+' real Linux tests')
 # An entirely test-authored pure Python wheel, never an external crawler/package.
 buf=io.BytesIO()
 with zipfile.ZipFile(buf,'w') as z:
  for path,content in {'crawlablite_env_fixture_v20/__init__.py':"VALUE='isolated-v20'\n",'crawlablite_env_fixture_v20-1.0.dist-info/METADATA':'Metadata-Version: 2.1\nName: crawlablite-env-fixture-v20\nVersion: 1.0\n','crawlablite_env_fixture_v20-1.0.dist-info/WHEEL':'Wheel-Version: 1.0\nRoot-Is-Purelib: true\nTag: py3-none-any\n','crawlablite_env_fixture_v20-1.0.dist-info/RECORD':''}.items():z.writestr(path,content)
 class Handler(http.server.BaseHTTPRequestHandler):
  def do_GET(self):
   if 'crawlablite-missing-fixture' in self.path:
    missing_started.set();missing_release.wait(12);self.send_error(404,'Isolated missing package');return
   if self.path.endswith('.whl'):download_started.set();download_release.wait(12)
   data=buf.getvalue() if self.path.endswith('.whl') else b'<a href="/crawlablite_env_fixture_v20-1.0-py3-none-any.whl">fixture</a>'
   self.send_response(200);self.send_header('Content-Type','application/octet-stream' if self.path.endswith('.whl') else 'text/html');self.end_headers();self.wfile.write(data)
  def log_message(self,*_):pass
 index=http.server.ThreadingHTTPServer(('127.0.0.1',INDEX_PORT),Handler);threading.Thread(target=index.serve_forever,daemon=True).start()
 key=secrets.token_hex(32);credentials.append(key)
 start_node(MASTER,True,key)
 wait(lambda:api('GET','/system-info'),'fixture API') # Health currently checks the default gRPC port; this fixture uses a separate port.
 token=api('POST','/login',{'username':'admin','password':'admin'});credentials.append(token)
 start_node(WORKER,False,key)
 def nodes_ready():
  ns=api('GET','/nodes?all=true')
  return ns if len(ns)==2 and all(n.get('python_runtime') and n['active'] and n['enabled'] and n['status']=='on' for n in ns) else None
 ns=wait(nodes_ready,'both node capabilities');mn=next(n for n in ns if n['is_master']);wn=next(n for n in ns if not n['is_master'])
 a=new_env(mn,'fixture-master-A');b=new_env(mn,'fixture-master-B');c=new_env(wn,'fixture-worker-C')
 passed('three real venvs created; offline SDK installed',environments=[a['_id'],b['_id'],c['_id']])
 collector="import sys,json\nimport crawlablite_env_fixture_v20 as f\nfrom crawlablite import save_item\nprint('PYENV_EXEC='+sys.executable,flush=True)\nprint('PYENV_VALUE='+f.VALUE,flush=True)\nsave_item({'fixture':'python-env-v20','executable':sys.executable,'value':f.VALUE})\n"
 spiders=[]
 for env,name in [(a,'master_a'),(c,'worker_c')]:
  s=create_spider(name,env['_id']);spiders.append(s);sid=s['_id'];file(sid,'main.py',collector);file(sid,'requirements.txt','-r requirements-base.txt\n');file(sid,'requirements-base.txt','crawlablite-env-fixture-v20==1.0\n')
  reports=api('GET',f'/spiders/{sid}/python-requirements')['files'];r=next(x for x in reports if x['path']=='requirements.txt');assert r['installable'] and r['entries']==1
  # Frozen digest covers included file; stale request must not enqueue an install.
  file(sid,'requirements-base.txt','crawlablite-env-fixture-v20==1.0\n# changed\n')
  payload={'environment_id':env['_id'],'path':'requirements.txt','digest':r['digest']}
  api('POST',f'/spiders/{sid}/python-requirements/install',payload,want=409)
  r=next(x for x in api('GET',f'/spiders/{sid}/python-requirements')['files'] if x['path']=='requirements.txt');payload['digest']=r['digest']
  download_started.clear();download_release.clear()
  operation=api('POST',f'/spiders/{sid}/python-requirements/install',payload)
  assert download_started.wait(15),'pip never requested fixture wheel'
  live=wait(lambda:(lambda x:x if x['status']=='running' and x.get('phase')=='installing' and 'Collecting' in x.get('logs','') else None)(api('GET','/python-environment-jobs/'+operation['_id'])),'live pip output before completion',8)
  sequence=live['log_sequence']
  heartbeat=wait(lambda:(lambda x:x if x['status']=='running' and x.get('log_sequence',0)>sequence else None)(api('GET','/python-environment-jobs/'+operation['_id'])),'quiet operation heartbeat',6)
  assert heartbeat['log_updated_ts']>=live['log_updated_ts'] and len(heartbeat['logs'].encode())<=65536
  # Re-read is identical and does not enqueue another operation; same last_job_id restores it after navigation.
  assert api('GET','/python-environments/'+env['_id'])['last_job_id']==operation['_id']
  (AUDIT/(name+'-live-progress.json')).write_text(json.dumps({'status':live['status'],'phase':live['phase'],'logs':live['logs'],'sequence':sequence,'next_sequence':heartbeat['log_sequence'],'log_offset':heartbeat['log_offset'],'job_id':operation['_id']},ensure_ascii=False,indent=2))
  download_release.set();completed=job(operation);assert completed['status']=='succeeded' and completed['phase']=='completed' and 'Successfully installed' in completed['logs']
  passed(name+' pip output visible while running, quiet heartbeat, restorable job and final logs')
  t,txt=task(sid);expected='/root/.crawlablite/python-environments/'+env['_id']+'/bin/python'
  assert t['node_id']==env['node_id'] and t['python_environment']['id']==env['_id'] and expected in txt and 'isolated-v20' in txt,redact(txt)
  rows=wait(lambda:api('GET',f"/tasks/{t['_id']}/data?page=1&size=10"),'SDK rows',20);assert len(rows)==1 and rows[0]['executable']==expected
  passed(name+' real scheduling/interpreter/import/SDK result',task_id=t['_id'],node_id=t['node_id'],executable=expected,rows=1)
 # Real task in B cannot import a library installed in A; default remains untouched.
 sb=create_spider('master_b',b['_id']);file(sb['_id'],'main.py',collector);tb,txt=task(sb['_id'],status='error');assert 'ModuleNotFoundError' in txt
 for container in [MASTER,WORKER]:assert docker('exec',container,'python','-I','-c','import crawlablite_env_fixture_v20',check=False).returncode!=0
 passed('A/B isolation and shared default Python untouched')
 # Running task rejects installation, old task snapshot survives rebind, next uses B.
 s=spiders[0];sid=s['_id'];file(sid,'main.py',"import time,sys\nprint('ACTIVE_ENV='+sys.executable,flush=True)\ntime.sleep(45)\n")
 tid=api('POST',f'/spiders/{sid}/run',{'mode':'random'})[0]
 wait(lambda:(lambda t:t if t['status']=='running' else None)(api('GET','/tasks/'+tid)),'active task')
 api('POST',f"/python-environments/{a['_id']}/install",{'packages':'crawlablite-env-fixture-v20==1.0'},want=409)
 bind(s,b['_id']);assert api('GET','/tasks/'+tid)['python_environment']['id']==a['_id']
 api('POST','/tasks/'+tid+'/cancel',{});wait(lambda:(lambda t:t if t['status']=='cancelled' and not t.get('execution_claimed') else None)(api('GET','/tasks/'+tid)),'cancel cleanup')
 file(sid,'main.py',collector);t,txt=task(sid,status='error');assert t['python_environment']['id']==b['_id'] and 'ModuleNotFoundError' in txt
 bind(s,a['_id']);passed('active install blocked; cancel releases lock; snapshots and new bindings respected')
 # Exactly referenced environments are protected from deletion.
 api('POST',f"/python-environments/{a['_id']}/delete",{'confirm_name':a['name']},want=409)
 extra=new_env(mn,'fixture-delete-only')
 job(api('POST',f"/python-environments/{extra['_id']}/install",{'packages':'crawlablite-env-fixture-v20==1.0'}))
 exe='/root/.crawlablite/python-environments/'+extra['_id']+'/bin/python'
 assert 'isolated-v20' in docker('exec',MASTER,exe,'-I','-c','import crawlablite_env_fixture_v20 as f;print(f.VALUE)').stdout
 bad=job(api('POST',f"/python-environments/{extra['_id']}/install",{'packages':'grpcio==0.0.1'}),want='failed')
 assert 'constraint' in bad['logs'].lower() and api('GET','/python-environments/'+extra['_id'])['status']=='error'
 job(api('POST',f"/python-environments/{extra['_id']}/inspect",{}))
 assert api('GET','/python-environments/'+extra['_id'])['status']=='ready'
 passed('specified-library installation and SDK version constraints; failed install inspected and repaired')
 missing_started.clear();missing_release.clear()
 operation=api('POST',f"/python-environments/{extra['_id']}/install",{'packages':'crawlablite-missing-fixture==1.0'})
 assert missing_started.wait(15),'pip did not query missing package index'
 live=wait(lambda:(lambda x:x if x['status']=='running' and x.get('phase')=='installing' and x.get('logs') else None)(api('GET','/python-environment-jobs/'+operation['_id'])),'failed-install live output',8)
 missing_release.set();failed=job(operation,want='failed');assert failed['phase']=='failed' and 'ERROR:' in failed['logs'] and failed['error']
 assert api('GET','/python-environments/'+extra['_id'])['last_job_id']==operation['_id']
 reread=api('GET','/python-environment-jobs/'+operation['_id']);assert reread['logs']==failed['logs'] and reread['status']=='failed'
 (AUDIT/'failed-install-progress.json').write_text(json.dumps({'running_logs':live['logs'],'final_logs':failed['logs'],'error':failed['error'],'job_id':operation['_id']},ensure_ascii=False,indent=2))
 job(api('POST',f"/python-environments/{extra['_id']}/inspect",{}))
 passed('live logs before missing-package failure; final error and same job retained on reread; explicit repair')
 job(api('POST',f"/python-environments/{extra['_id']}/delete",{'confirm_name':extra['name']}));api('GET','/python-environments/'+extra['_id'],want=404)
 assert docker('exec',MASTER,'test','!','-e','/root/.crawlablite/python-environments/'+extra['_id'],check=False).returncode==0
 passed('referenced delete refused; exact unreferenced environment removed')
 # Replace node containers, retaining ONLY test-owned volumes and identities.
 for name in [WORKER,MASTER]:docker('stop','-t','15',name);docker('rm',name)
 start_node(MASTER,True,key);wait(lambda:api('GET','/nodes?all=true'),'recreated Master')
 start_node(WORKER,False,key);ns2=wait(nodes_ready,'recreated node capabilities');assert {n['_id'] for n in ns2}=={n['_id'] for n in ns}
 for s,env in zip(spiders,[a,c]):
  t,txt=task(s['_id']);assert t['python_environment']['id']==env['_id'] and env['_id'] in txt
 passed('Master/Worker recreation retains identities, environments, installed packages and SDK execution')
 index.shutdown()
 passed('all fixtures isolated; no production mounts or collector runs')

if __name__=='__main__':
 ap=argparse.ArgumentParser();ap.add_argument('--image',required=True,choices=['crawlablite:dependency-console-candidate-20261020']);IMAGE=ap.parse_args().image
 success=False
 try:
  main();success=True
 except Exception as e:
  (AUDIT/'runtime-failure.txt').write_text(redact(str(e)));raise
 finally:
  for name in created:
   p=docker('logs','--tail','160',name,check=False);(AUDIT/(name+'.log')).write_text(redact(p.stdout));docker('rm','-f',name,check=False)
  for name in reversed(volumes):docker('volume','rm',name,check=False)
  remaining=set(docker('ps','-a','--format','{{.Names}}').stdout.splitlines())&set(created)
  left=set(docker('volume','ls','--format','{{.Name}}').stdout.splitlines())&set(volumes)
  (AUDIT/'fixture-cleanup.json').write_text(json.dumps({'remaining_containers':sorted(remaining),'remaining_volumes':sorted(left)}))
  (AUDIT/'runtime-result.json').write_text(json.dumps({'passed':success and not remaining and not left,'image':IMAGE,'image_id':docker('image','inspect','--format','{{.Id}}',IMAGE).stdout.strip(),'checks':len(checks),'fixture_cleanup':not remaining and not left},indent=2))
  assert not remaining and not left
