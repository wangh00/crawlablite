const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const read=p=>fs.readFileSync(path.join(__dirname,'..',p),'utf8');
function load(source,imports={},globals={}){const context={exports:{},...globals,require(name){if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const words=load(read('frontend/src/views/tools/yearbookText.ts'));
const locale=vue.ref('zh');assert.deepEqual(Object.keys(words.yearbookZh),Object.keys(words.yearbookEn));
let unmounts=[],sequence=0;const timers=new Map(),requests=[],storage=new Map(),saved=[],revoked=[];
const getters=vue.reactive({'user/me':{_id:'alice'}}),store={getters};
const globals={File,Blob,FormData,Uint8Array,crypto:require('node:crypto').webcrypto,
  setTimeout:(f,ms)=>{timers.set(++sequence,{f,ms});return sequence},clearTimeout:id=>timers.delete(id),
  sessionStorage:{getItem:k=>storage.get(k)||null,setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)},
  URL:{createObjectURL:()=> 'blob:fixture',revokeObjectURL:url=>revoked.push(url)},
  document:{body:{appendChild(){}},createElement:()=>({remove(){},click(){saved.push(this.download)}})},
};
const uiModule=load(read('frontend/src/views/tools/useYearbook.ts'),{vue:{...vue,onBeforeUnmount:f=>unmounts.push(f)},vuex:{useStore:()=>store},'vue-i18n':{useI18n:()=>({locale})},'./yearbookText':words,'@/services/request':{default:()=>Object.fromEntries(['get','post','del'].map(method=>[method,(...args)=>new Promise((resolve,reject)=>requests.push({method,args,resolve,reject}))]))}},globals);
const create=()=>{unmounts=[];let ui;const scope=vue.effectScope();scope.run(()=>ui=uiModule.default());const ends=[...unmounts];return {ui,end(){ends.forEach(f=>f());scope.stop()}}};
const settle=()=>new Promise(setImmediate);
function file(name,data='fixture',relative=''){const f=new File([data],name);if(relative)Object.defineProperty(f,'webkitRelativePath',{value:relative});return f;}
const view=(status='queued',over={})=>({id:'a'.repeat(32),request_id:'b'.repeat(32),mode:'single',status,filename:'output.xlsx',size:0,progress:{phase:status==='queued'?'queued':'parsing',total:2,completed:0,current:'',success:0,failed:0,ignored:0},...over});
async function tickTimer(ms){const found=[...timers].find(([,t])=>t.ms===ms);assert.ok(found,'Expected timer '+ms);timers.delete(found[0]);found[1].f();await settle();}
(async()=>{
  let x=create(),u=x.ui;assert.equal(requests.length,0,'mount does not create jobs or fetch unrelated resources');
  u.onChoose({target:{files:[file('fake.csv')],value:'x'}});assert.ok(u.error.value);assert.equal(u.selected.value.length,0);
  u.setMode('batch');u.onChoose({target:{files:[file('a.xlsx','x','根目录/a.xlsx'),file('.env','do-not-upload','根目录/.env'),file('说明.txt','private','根目录/说明.txt')],value:'x'}});
  assert.equal(u.selected.value.length,1);assert.equal(u.skipped.value,2);assert.equal(u.canStart.value,true);
  const first=u.start();assert.equal(u.posting.value,true);await u.start();assert.equal(requests.length,1,'duplicate clicks do not resubmit');
  let r=requests.shift();assert.equal(r.method,'post');assert.equal(r.args[0],'/tools/yearbook/jobs');
  const entries=[...r.args[1].entries()],manifest=JSON.parse(entries[0][1]);assert.deepEqual(manifest.paths,['根目录/a.xlsx']);assert.equal(manifest.mode,'batch');assert.equal(entries[1][0],'files');assert.equal(entries.length,2,'non-Excel folder files never enter the request');
  r.args[3].onUploadProgress({loaded:20,total:100});assert.equal(u.percent.value,20);
  r.resolve({data:view('queued',{mode:'batch',request_id:manifest.request_id})});await first;assert.equal(u.busy.value,true);assert.equal(u.selected.value.length,0);
  u.setMode('single');assert.equal(u.mode.value,'batch','mode cannot change under an active job');
  await tickTimer(1500);r=requests.shift();assert.equal(r.method,'get');r.resolve({data:view('running',{mode:'batch',progress:{phase:'parsing',total:2,completed:1,success:1,failed:0,ignored:2,current:'folder/file.xlsx'}})});await settle();assert.equal(u.percent.value,50);
  await tickTimer(1500);requests.shift().reject(Error('network'));await settle();assert.equal(u.pollError.value,true);assert.equal([...timers.values()].filter(t=>t.ms===1500).length,0,'polling stops rather than spamming errors');
  const reconnect=u.reconnect();requests.shift().resolve({data:view('partial',{mode:'batch',filename:'年鉴解析结果.zip',size:20,progress:{phase:'finished',total:2,completed:2,success:1,failed:1,ignored:2,current:''}})});await reconnect;assert.equal(u.percent.value,100);assert.equal(u.pollError.value,false);
  const download=u.download();r=requests.shift();assert.equal(r.args[2].responseType,'blob');r.resolve(new Blob([new Uint8Array([80,75,3,4]),'result']));await download;assert.deepEqual(saved,['年鉴解析结果.zip']);await tickTimer(1000);assert.deepEqual(revoked,['blob:fixture']);
  const invalid=u.download();requests.shift().resolve(new Blob(['<html>login</html>']));await invalid;assert.ok(u.error.value);assert.equal(saved.length,1);
  const reset=u.reset();r=requests.shift();assert.equal(r.method,'del');r.resolve({});await reset;assert.equal(u.job.value,undefined);assert.equal(storage.size,0);x.end();

  x=create();u=x.ui;u.onChoose({target:{files:[file('bad.xlsx')],value:'x'}});let p=u.start();r=requests.shift();r.reject({response:{status:415,data:{error:'格式不支持'}}});await p;
  assert.equal(u.error.value,'格式不支持');assert.equal(requests.length,0,'definite validation failures must not become expired-job errors');x.end();

  x=create();u=x.ui;u.onChoose({target:{files:[file('slow.xlsx')],value:'x'}});p=u.start();r=requests.shift();
  assert.ok(r.args[3].timeout>120000,'client must allow the server upload deadline to return an actionable 408');
  r.reject({response:{status:408,data:{error:'上传超时；未创建解析任务'}}});await p;
  assert.equal(u.error.value,'上传超时；未创建解析任务');assert.equal(u.posting.value,false);assert.equal(u.canStart.value,true);
  assert.equal(u.selected.value.length,1);assert.equal(requests.length,0,'an upload timeout must not start read-only recovery or another job');x.end();

  x=create();u=x.ui;u.onChoose({target:{files:[file('good.xlsx')],value:'x'}});p=u.start();r=requests.shift();const submitted=JSON.parse([...r.args[1].entries()][0][1]);r.reject(Error('lost response'));await settle();r=requests.shift();assert.equal(r.method,'get');assert.equal(r.args[1].request_id,submitted.request_id);r.resolve({data:view('queued',{request_id:submitted.request_id})});await p;
  assert.ok(u.job.value);assert.equal(u.error.value,'','read-only recovery confirms the existing request');assert.equal(u.canStart.value,false);x.end();timers.clear();storage.clear();

  storage.set('crawlablite.yearbook.request.alice','d'.repeat(32));x=create();u=x.ui;assert.equal(u.locked.value,true,'restoration must block a new upload');r=requests.shift();r.resolve({data:view('running')});await settle();
  await tickTimer(1500);r=requests.shift();getters['user/me']={_id:'bob'};await vue.nextTick();r.resolve({data:view('finished',{size:42})});await settle();assert.equal(u.job.value,undefined,'late responses must not cross accounts');x.end();timers.clear();storage.clear();getters['user/me']={_id:'alice'};

  x=create();u=x.ui;u.onChoose({target:{files:[file('good.xlsx')],value:'x'}});p=u.start();r=requests.shift();
  getters['user/me']={_id:'bob'};await vue.nextTick();assert.equal(u.posting.value,false);assert.equal(u.locked.value,false,'an old account upload must not lock the new account');
  r.resolve({data:view('queued')});await p;assert.equal(u.job.value,undefined);x.end();timers.clear();storage.clear();getters['user/me']={_id:'alice'};

  storage.set('crawlablite.yearbook.request.alice','e'.repeat(32));x=create();u=x.ui;assert.equal(u.restoring.value,true);r=requests.shift();
  getters['user/me']={_id:'bob'};await vue.nextTick();assert.equal(u.restoring.value,false);assert.equal(u.locked.value,false,'stale recovery must not lock the new account');
  r.resolve({data:view('queued')});await settle();assert.equal(u.job.value,undefined);x.end();timers.clear();storage.clear();getters['user/me']={_id:'alice'};

  x=create();u=x.ui;u.onChoose({target:{files:[file('good.xlsx')],value:'x'}});p=u.start();r=requests.shift();x.end();r.resolve({data:view('queued')});await p;assert.equal(u.job.value,undefined);assert.equal(timers.size,0,'unmounted pages do not resume polling');
  locale.value='en';assert.equal(u.text.value.title,'Yearbook parser');locale.value='zh';
  console.log('PASS: file/folder filtering, binary form upload, upload/parse progress, single-submit guard, result ZIP download, retry recovery, cancellation, owner isolation and teardown.');

  for(const filename of ['frontend/src/views/tools/Tools.vue','frontend/src/views/tools/Yearbook.vue']){
    const {descriptor,errors}=sfc.parse(read(filename));assert.deepEqual(errors,[]);const script=sfc.compileScript(descriptor,{id:filename});
    const template=sfc.compileTemplate({source:descriptor.template.content,filename,id:filename,compilerOptions:{bindingMetadata:script.bindings}});assert.deepEqual(template.errors,[]);
    for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,id:filename,scoped:style.scoped,preprocessLang:style.lang}).errors,[]);
  }
  const router=read('frontend/src/router/index.ts');assert.ok(router.includes('...tools,')&&router.includes("path: '/tools'"));
  const routes=load(read('frontend/src/router/tools.ts'),{'vue-router':{}}).default;assert.deepEqual(Array.from(routes,r=>r.path),['tools','tools/yearbook']);
  assert.ok(!read('frontend/src/router/hooks/auth.ts').split('export const initRouterAuth')[0].includes('/tools'));
  assert.ok(read('frontend/src/utils/refinedNavigation.ts').includes("'/tools':'wrench'"));
  assert.ok(read('frontend/src/views/tools/Yearbook.vue').includes('webkitdirectory'));
  assert.equal(words.yearbookPercent(view('running',{progress:{total:2,completed:1}})),50);assert.equal(words.yearbookPercent(view('running',{progress:{total:0,completed:5}})),0);
  console.log('PASS: authenticated tools routes, visible sidebar entry, real SFC/styles and bilingual contracts compile.');
})().catch(error=>{console.error(error);process.exitCode=1});
