// Failed install recovery against actual SFC setup. No production APIs or pip execution.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=rel=>fs.readFileSync(path.join(process.env.CRAWLABLITE_RETRY_BASELINE||root,rel),'utf8');
const mounted=[],unmounted=[],requests=[],confirmations=[],events=[];let confirm=async()=>{};
const store={getters:vue.reactive({'user/me':{role:'admin'}}),state:{node:{allList:[{_id:'node',name:'Fixture node'}]}}};
function load(source,imports){const ctx={exports:{},setTimeout,clearTimeout,require(n){if(n in imports)return imports[n];throw Error('Unexpected import: '+n)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,ctx);return ctx.exports;}
const helper=load(read('frontend/src/utils/pythonEnvironment.ts'),{vue,'vue-i18n':{useI18n:()=>({locale:vue.ref('zh')})}});
const deps={vue:{...vue,onMounted:f=>mounted.push(f),onBeforeUnmount:f=>unmounted.push(f)},vuex:{useStore:()=>store},'@/utils/pythonEnvironment':helper,'@/services/request':{default:()=>Object.fromEntries(['get','post'].map(method=>[method,(url,body)=>new Promise((resolve,reject)=>requests.push({method,url,body,resolve,reject}))]))},'element-plus':{ElMessageBox:{confirm:async(...args)=>{confirmations.push(args);return confirm()}}},'./PythonEnvironmentJob.vue':{}};
const rel='frontend/src/components/spider/SpiderPythonEnvironment.vue',parsed=sfc.parse(read(rel),{filename:rel});assert.deepEqual(parsed.errors,[]);assert.deepEqual(sfc.compileTemplate({source:parsed.descriptor.template.content,filename:rel,id:'retry-test'}).errors,[]);
const Picker=load(sfc.compileScript(parsed.descriptor,{id:'retry-test'}).content,deps).default;
const eid='000000000000000000000011',sid='000000000000000000000001',oldjid='000000000000000000000021',newjid='000000000000000000000022';
const failed=()=>({_id:eid,name:'Retry fixture',node_id:'node',status:'error',error:'TLS/SSL connection has been closed',last_job_id:oldjid,python_version:'3.11.2',packages:[]});
const file={path:'requirements.txt',digest:'a'.repeat(64),entries:1,installable:true,issues:[]};
const resolve=(r,data)=>r.resolve({data}),settle=async()=>{await vue.nextTick();await new Promise(setImmediate);await vue.nextTick()};
function setup(){const props=vue.reactive({modelValue:eid,spiderId:sid,projectDependencies:true,disabled:false}),scope=vue.effectScope();const ui=scope.run(()=>Picker.setup(props,{expose(){},emit:(...e)=>events.push(e)}));const mount=mounted.at(-1),unmount=unmounted.at(-1);return{ui,props,mount,stop(){unmount();scope.stop()}};}
(async()=>{
 const a=setup(),{ui,props}=a;let p=a.mount(),r=requests.shift();resolve(r,[failed()]);await p;await settle();
 assert.equal(ui.activeJob.value,oldjid,'Reload restores failed job, not a new automatic install');assert.equal(requests.length,0);
 assert.equal(ui.canInstall.value,false,'Explicit scan still required');p=ui.scan();r=requests.shift();assert.equal(r.method,'get');resolve(r,{environment_id:eid,files:[file]});await p;
 // This is the regression: the old implementation requires ready and deadlocks after failure.
 assert.equal(ui.canInstall.value,true,'FAILED INSTALL MUST ALLOW EXPLICIT RETRY WITHOUT INSPECT/NEW ENVIRONMENT');
 for(const status of ['queued','running','new','deleted','unknown',undefined]){ui.selected.value.status=status;assert.equal(ui.canInstall.value,false,status+' must not accept retry')}
 ui.selected.value.status='error';props.disabled=true;assert.equal(ui.canInstall.value,false);props.disabled=false;
 store.getters['user/me'].role='normal';assert.equal(ui.canInstall.value,false);store.getters['user/me'].role='admin';
 ui.chosen.value.installable=false;assert.equal(ui.canInstall.value,false);ui.chosen.value.installable=true;
 ui.report.value.environment_id='other';assert.equal(ui.canInstall.value,false);ui.report.value.environment_id=eid;
 // Cancelled confirmation has no effect. Changing the environment during confirmation cannot install.
 confirm=async()=>{throw Error('cancel')};await ui.install();assert.equal(requests.length,0);
 let release;confirm=()=>new Promise(res=>{release=res});p=ui.install();await settle();await ui.install();assert.equal(requests.length,0);props.modelValue='other';release();await p;assert.equal(requests.length,0);props.modelValue=eid;confirm=async()=>{};
 // One explicit retry, same environment/path/digest, fresh job. No automatic inspect or crawler run.
 p=ui.install();await settle();r=requests.shift();assert.equal(r.method,'post');assert.equal(r.url,`/spiders/${sid}/python-requirements/install`);assert.deepEqual(JSON.parse(JSON.stringify(r.body)),{environment_id:eid,path:file.path,digest:file.digest});await ui.install();assert.equal(requests.length,0);
 resolve(r,{_id:newjid});await settle();r=requests.shift();assert.equal(r.method,'get');resolve(r,[{...failed(),status:'queued',error:'',last_job_id:newjid}]);await p;assert.equal(ui.activeJob.value,newjid);assert.equal(ui.canInstall.value,false);await ui.install();assert.equal(requests.length,0);
 ui.jobChanged({_id:newjid,environment_id:eid,status:'running'});assert.equal(ui.canInstall.value,false);
 p=ui.jobDone();r=requests.shift();resolve(r,[{...failed(),status:'error',last_job_id:newjid}]);await p;await settle();assert.equal(ui.canInstall.value,true,'A second failure also permits explicit retry');assert.equal(requests.length,0);
 p=ui.jobDone();r=requests.shift();resolve(r,[{...failed(),status:'ready',error:'',last_job_id:newjid}]);await p;await settle();assert.equal(ui.selected.value.status,'ready');assert.equal(events.length,0);
 assert.deepEqual(Object.keys(helper.pythonEnvironmentZh),Object.keys(helper.pythonEnvironmentEn));for(const status of ['error','ready'])assert.equal(helper.environmentCanInstall(status),true);assert.ok(helper.pythonEnvironmentZh.retryRequirements.includes('重试'));assert.ok(helper.pythonEnvironmentZh.installRecovery.includes('检查通过'));assert.ok(parsed.descriptor.template.content.includes('text.retryRequirements'));assert.ok(parsed.descriptor.template.content.includes('text.installRecovery'));
 assert.ok(read(rel).includes("selected.status!=='ready'"),'Non-ready environments still show blocked task warning');a.stop();
 // Navigating away and back with a failed environment keeps retry available after explicit scan.
 const b=setup();p=b.mount();r=requests.shift();resolve(r,[failed()]);await p;await settle();assert.equal(b.ui.activeJob.value,oldjid);p=b.ui.scan();r=requests.shift();resolve(r,{environment_id:eid,files:[file]});await p;assert.equal(b.ui.canInstall.value,true);assert.equal(requests.length,0);b.stop();
 console.log('PASS: failed/error -> explicit scan -> confirmed same-target retry -> queued/running blocked -> failure retryable or ready on success; reload restores logs; stale target/admin/readonly/unsafe-file/cancel/duplicate guards; no auto-install, inspect, create or crawler run.');
})().catch(e=>{console.error(e);process.exitCode=1});
