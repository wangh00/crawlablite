// All requests are controlled in memory. No crawler, production DB or runtime is touched.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc'),ssr=require('../frontend/node_modules/@vue/server-renderer');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8'),settle=async()=>{await vue.nextTick();await new Promise(setImmediate);};
function load(source,imports={},globals={}){const context={exports:{},...globals,require(name){if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const utils=load(read('frontend/src/utils/taskProgress.ts')),locale=vue.ref('zh');
const text=load(read('frontend/src/utils/taskPanelText.ts'),{vue,'vue-i18n':{useI18n:()=>({locale})}});
const now=Date.parse('2026-10-28T00:00:00Z'),clone=x=>JSON.parse(JSON.stringify(x));
const task=(total=100)=>({_id:'000000000000000000000001',status:'running',execution_claimed:true,stat:{result_count:999999},progress:{schema_version:1,task_status:'running',reported:true,received_ts:new Date(now-2000).toISOString(),rate_per_second:5,eta_seconds:12,snapshot:{schema_version:1,sequence:3,phase:'detail',phase_label:'采集详情',completed:40,total,unit:'url'}}});
const pass=[];
async function test(name,fn){await fn();pass.push(name);console.log('PASS:',name);}
const cache={};
function component(file){if(cache[file])return cache[file];const {descriptor,errors}=sfc.parse(read(file),{filename:file});assert.deepEqual(errors,[]);const script=sfc.compileScript(descriptor,{id:'task-panel-test'}),template=sfc.compileTemplate({source:descriptor.template.content,filename:file,id:'task-panel-test',compilerOptions:{bindingMetadata:script.bindings}});assert.deepEqual(template.errors,[]);for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,filename:file,id:'task-panel-test',scoped:true}).errors,[]);const imports={vue,'@/utils/taskProgress':utils,'@/utils/taskPanelText':text,'@/utils/visiblePoll':{useTaskClock:()=>vue.ref(now)}};
 if(file.endsWith('TaskMobileList.vue')){imports['./TaskStatus.vue']={default:{render:()=>vue.h('span','status')}};imports['./TaskRowActions.vue']={default:{render:()=>vue.h('button','inspect')}};imports['./TaskProgress.vue']={default:component('frontend/src/components/task/TaskProgress.vue')};imports['./TaskIdentity.vue']={default:component('frontend/src/components/task/TaskIdentity.vue')};}
 if(file.endsWith('TaskProgress.vue')){imports['@/components/progress/OperationProgress.vue']={default:component('frontend/src/components/progress/OperationProgress.vue')};imports['./TaskEtaHint.vue']={default:component('frontend/src/components/task/TaskEtaHint.vue')};}
 const c=load(script.content,imports).default;c.render=load(template.code,{vue}).render;return cache[file]=c;}
async function render(file,props,showHints=false){const app=vue.createSSRApp({render:()=>vue.h(component(file),props)});app.config.warnHandler=()=>{};app.component('ElTooltip',{inheritAttrs:false,setup:(_,ctx)=>()=>vue.h('span',[ctx.slots.default?.(),showHints?ctx.slots.content?.():null])});app.component('RouterLink',{inheritAttrs:false,props:['to'],setup:(props,ctx)=>()=>vue.h('a',{...ctx.attrs,href:props.to},ctx.slots.default?.())});return ssr.renderToString(app);}
(async()=>{
 await test('v1 truthful progress, total unknown/zero, terminal state and invalid/legacy fallback',()=>{
  const input=task();let v=utils.projectTaskProgress(input,now);assert.equal(v.percent,40);assert.equal(v.rate,5);assert.equal(v.eta,12);assert.equal(input.stat.result_count,999999);
  assert.equal(utils.projectTaskProgress(task(null),now).percent,null);assert.equal(utils.projectTaskProgress(task(null),now).eta,null);
  const zero=task(0);zero.progress.snapshot.completed=0;assert.equal(utils.projectTaskProgress(zero,now).percent,null);
  for(const status of ['finished','error','cancelled','abnormal']){const row=task();row.status=status;row.progress.task_status=status;v=utils.projectTaskProgress(row,now);assert.equal(v.percent,40,'terminal status must not invent 100%');assert.equal(v.eta,null);assert.equal(v.rate,null);}
  const stale=task();v=utils.projectTaskProgress(stale,now+16000);assert.equal(v.stale,true);assert.equal(v.percent,40);assert.equal(v.eta,null);assert.equal(v.rate,null);
  const stalled=task();stalled.progress.stalled=true;assert.equal(utils.projectTaskProgress(stalled,now).eta,null);
  const full=task();full.progress.snapshot.completed=100;assert.equal(utils.projectTaskProgress(full,now).finishing,true);assert.equal(full.status,'running');
  for(const mutate of [r=>delete r.progress,r=>r.progress.schema_version=2,r=>r.progress.task_status='finished',r=>r.progress.snapshot.total=39,r=>r.progress.snapshot.completed=-1,r=>r.progress.snapshot.completed=NaN,r=>r.progress.snapshot.sequence=0,r=>r.progress.snapshot.unit='',r=>r.progress.snapshot.total=undefined,r=>r.progress.received_ts='bad',r=>r.progress.snapshot.failed=41]){const row=task();mutate(row);assert.equal(utils.projectTaskProgress(row,now).reported,false);}
  assert.equal(utils.taskActive({status:'cancelled',execution_claimed:true}),true);assert.equal(utils.taskStopping({status:'cancelled',execution_claimed:true}),true);assert.equal(utils.taskActive({status:'finished'}),false);
  assert.equal(utils.taskDuration({status:'pending'},now),null);assert.equal(utils.taskDuration({status:'error',stat:{start_ts:new Date(now-5000).toISOString(),end_ts:new Date(now).toISOString()}},now),5000);
  assert.equal(utils.taskPercent(99.999),'99.9');assert.equal(utils.taskPercent(100),'100');
  assert.equal(utils.shortDuration(null),'—');assert.equal(utils.shortDuration(0),'0s');assert.equal(utils.shortDuration(3661000),'1h 1m');
 });
 await test('ETA requires verified reports; unknown totals, sampling, delays, stopping and terminal states never fabricate estimates',()=>{
  const state=row=>utils.taskEtaState(row,utils.projectTaskProgress(row,now));
  assert.equal(state(task()),'ready');assert.equal(state({status:'running',estimated_progress:'50%',eta_seconds:12}),'unreported');
  assert.equal(state(task(null)),'unknownTotal');const zero=task(0);zero.progress.snapshot.completed=0;assert.equal(state(zero),'zeroTotal');
  const sampling=task();sampling.progress.rate_per_second=null;assert.equal(state(sampling),'sampling');sampling.progress.rate_per_second=5;sampling.progress.eta_seconds=null;assert.equal(state(sampling),'sampling');
  const stale=task();stale.progress.stale=true;assert.equal(state(stale),'stale');const stalled=task();stalled.progress.stalled=true;assert.equal(state(stalled),'stalled');
  const complete=task();complete.progress.snapshot.completed=100;assert.equal(state(complete),'complete');
  const queued=task();queued.status=queued.progress.task_status='pending';assert.equal(state(queued),'waiting');
  for(const status of ['finished','error','cancelled','abnormal']){const ended=task();ended.execution_claimed=false;ended.status=ended.progress.task_status=status;assert.equal(state(ended),'ended');ended.execution_claimed=true;assert.equal(state(ended),'stopping');}
  const underOneSecond=task();underOneSecond.progress.eta_seconds=0;assert.equal(state(underOneSecond),'ready');
 });
 await test('real progress SFC: ARIA indeterminate, escaped labels, phase-only semantics, bilingual and reduced motion',async()=>{
  let html=await render('frontend/src/components/task/TaskProgress.vue',{task:task(),compact:true});assert.ok(html.includes('aria-valuenow="40"'));assert.ok(html.includes('45')===false);assert.ok(html.includes('40'));assert.ok(!html.includes('999,999'));
  html=await render('frontend/src/components/task/TaskProgress.vue',{task:task(null),compact:true});assert.ok(!html.includes('aria-valuenow'));assert.ok(html.includes('总量未知'));assert.ok(html.includes('progressbar'));
  const untrusted=task();untrusted.progress.snapshot.phase_label='<img src=x onerror=alert(1)>';untrusted.progress.snapshot.message='<script>untrusted</script>';html=await render('frontend/src/components/task/TaskProgress.vue',{task:untrusted});assert.ok(html.includes('&lt;img'));assert.ok(!html.includes('<img'));assert.ok(!html.includes('<script>'));
  html=await render('frontend/src/components/task/TaskProgress.vue',{task:{status:'running'}});assert.ok(html.includes('未上报进度'));assert.ok(!html.includes('progressbar'));assert.ok(!html.includes('aria-valuenow'));
  assert.ok(html.includes('aria-disabled="true"'));assert.ok(html.includes('data-eta-state="unreported"'));
  html=await render('frontend/src/components/task/TaskProgress.vue',{task:task(),compact:true});assert.ok(html.includes('aria-disabled="false"'));assert.ok(html.includes('data-eta-state="ready"'));assert.ok(!html.includes(text.taskPanelZh.eta));assert.ok(!html.includes('12s'),'ETA must not remain as always-visible table text');
  html=await render('frontend/src/components/task/TaskProgress.vue',{task:task(),compact:true},true);assert.ok(html.includes('12s'));assert.ok(html.includes(text.taskPanelZh.phaseHint));
  html=await render('frontend/src/components/task/TaskProgress.vue',{task:task(null),compact:true},true);assert.ok(html.includes(text.taskPanelZh.etaUnknownTotal));assert.ok(!html.includes('12s'));
  assert.deepEqual(Object.keys(text.taskPanelZh),Object.keys(text.taskPanelEn));locale.value='en';html=await render('frontend/src/components/task/TaskProgress.vue',{task:task(null)});assert.ok(html.includes('Total unknown'));locale.value='zh';
  assert.ok(read('frontend/src/components/progress/OperationProgress.vue').includes('prefers-reduced-motion'));
  html=await render('frontend/src/components/task/TaskMobileList.vue',{tasks:[task()],pagination:{page:1,size:10},total:1});assert.ok(html.includes('mobile-task-card'));assert.ok(html.includes('aria-valuenow="40"'));assert.ok(html.includes('999,999'));assert.ok(read('frontend/src/components/task/TaskMobileList.vue').includes('max-width:600px'));
  for(const file of ['TaskMobileList','TaskRowActions','TaskRuntimeSummary','TaskPeekDrawer','TaskOperationNotice']){const p=sfc.parse(read(`frontend/src/components/task/${file}.vue`));assert.deepEqual(p.errors,[]);assert.ok(!p.descriptor.template.content.includes('v-html'));}
  assert.ok(!read('frontend/src/components/task/TaskStatus.vue').includes('v-html'));
 });
 await test('crawler identity merges node and task ID on desktop/mobile, retains navigation and safely escapes long names',async()=>{
  const row={...task(),spider_name:'新闻采集',node_id:'000000000000000000000201',node_name:'worker-1'};
  let html=await render('frontend/src/components/task/TaskIdentity.vue',{task:row,nodeName:'master'});assert.ok(html.includes('新闻采集'));assert.ok(html.includes('master'));assert.ok(!html.includes('worker-1'));assert.ok(html.includes('#000001'));assert.ok(html.includes('href="/nodes/'+row.node_id+'"'));assert.ok(html.includes('执行节点：master'));
  const pending={_id:row._id,status:'pending'};html=await render('frontend/src/components/task/TaskIdentity.vue',{task:pending});assert.ok(html.includes('待分配'));assert.ok(!html.includes('<a '));
  html=await render('frontend/src/components/task/TaskIdentity.vue',{task:{...pending,node_id:row.node_id}});assert.ok(html.includes('#000201'));assert.ok(!html.includes('待分配'));
  const unsafe='<img src=x onerror=alert(1)>';html=await render('frontend/src/components/task/TaskIdentity.vue',{task:row,nodeName:unsafe,spiderName:unsafe});assert.ok(html.includes('&lt;img'));assert.ok(!html.includes('<img'));
  html=await render('frontend/src/components/task/TaskMobileList.vue',{tasks:[row],nodes:[{_id:row.node_id,name:'fixture-node'}],spiders:[],pagination:{page:1,size:10},total:1});assert.ok(html.includes('fixture-node'));assert.ok(html.includes('/nodes/'+row.node_id));assert.ok(!html.includes('worker-1'));
 });
 await test('real hint interactions: hover, moving into hint, focus, touch-style pin/toggle, outside dismissal, Escape and teardown',async()=>{
  const timers=new Map(),listeners=new Map(),cleanup=[];let id=0;
  const document={addEventListener:(key,fn)=>listeners.set(key,fn),removeEventListener:(key,fn)=>{if(listeners.get(key)===fn)listeners.delete(key)}};
  const descriptor=sfc.parse(read('frontend/src/components/task/TaskEtaHint.vue')).descriptor;
  const c=load(sfc.compileScript(descriptor,{id:'eta-interactions'}).content,{vue:{...vue,onBeforeUnmount:fn=>cleanup.push(fn)},'@/utils/taskProgress':utils,'@/utils/taskPanelText':text},{document,setTimeout:fn=>{timers.set(++id,fn);return id},clearTimeout:id=>timers.delete(id)}).default;
  const props=vue.reactive({task:task(),progress:utils.projectTaskProgress(task(),now)}),scope=vue.effectScope(),ui=scope.run(()=>c.setup(props,{expose(){}}));
  const tick=async()=>{assert.equal(timers.size,1);const [id,fn]=timers.entries().next().value;timers.delete(id);fn();await settle();};
  assert.equal(ui.visible.value,false);ui.enterTrigger();await settle();assert.equal(ui.visible.value,true);assert.equal(listeners.size,2);ui.leaveTrigger();assert.equal(timers.size,1);ui.enterContent();assert.equal(timers.size,0);ui.leaveContent();await tick();assert.equal(ui.visible.value,false);assert.equal(listeners.size,0);
  ui.focus();await settle();assert.equal(ui.visible.value,true);ui.toggle();ui.leaveTrigger();assert.equal(timers.size,0,'first click pins a hint that pointer focus already opened');assert.equal(ui.visible.value,true);ui.toggle();await settle();assert.equal(ui.visible.value,false);assert.equal(listeners.size,0);
  ui.focus();await settle();let prevented=0;listeners.get('keydown')({key:'Escape',preventDefault(){prevented++},stopPropagation(){prevented++}});await settle();assert.equal(prevented,2);assert.equal(ui.visible.value,false);
  const inside={},inHint={},outside={};ui.root.value={contains:x=>x===inside};ui.content.value={contains:x=>x===inHint};ui.toggle();await settle();listeners.get('pointerdown')({target:inside});assert.equal(ui.visible.value,true);listeners.get('pointerdown')({target:inHint});assert.equal(ui.visible.value,true);listeners.get('pointerdown')({target:outside});await settle();assert.equal(ui.visible.value,false);
  ui.focus();ui.dismiss();await settle();assert.equal(ui.visible.value,false);
  props.task={status:'running'};props.progress=utils.projectTaskProgress(props.task,now);assert.equal(ui.state.value,'unreported');assert.equal(ui.reason.value,text.taskPanelZh.etaUnreported);ui.toggle();await settle();assert.equal(ui.visible.value,true,'grey hint only explains missing telemetry');assert.equal(ui.duration.value,'—');
  ui.dismiss();await settle();ui.enterTrigger();ui.leaveTrigger();assert.equal(timers.size,1);for(const fn of cleanup)fn();scope.stop();assert.equal(timers.size,0);assert.equal(listeners.size,0);
 });
 await test('latest-only list/detail reads: deduplication, late filter/route/unmount responses, retain data and row identity',async()=>{
  const requests=[],request={};for(const method of ['get','getList','post','del'])request[method]=(...args)=>new Promise((resolve,reject)=>requests.push({method,args,resolve,reject}));
  const module=load(read('frontend/src/store/modules/task.ts'),{'@/utils/store':{getDefaultStoreState:()=>({tableData:[],tableTotal:0,tableListFilter:[],tableListSort:[],tablePagination:{page:1,size:10},form:{}}),getDefaultStoreGetters:()=>({}),getDefaultStoreMutations:()=>({setForm:(s,v)=>s.form=v}),getDefaultStoreActions:()=>({})},'@/services/request':{default:()=>request},'@/constants/tab':{},'@/constants/task':{},'@/utils/i18n':{translate:x=>x},'@/utils/taskProgress':utils}).default;
  const state=vue.reactive(module.state),ctx={state,commit:(key,value)=>module.mutations[key](state,value)},action=(key,...args)=>module.actions[key](ctx,...args);
  let p=action('getList'),p2=action('getList');await settle();assert.equal(requests.length,1);const first=requests.shift();assert.equal(first.args[1].progress,true);assert.equal(first.args[1].summary,true);assert.equal(first.args[2].timeout,10000);first.resolve({data:[task()],total:1});await Promise.all([p,p2]);assert.equal(state.tableData.length,1);assert.equal(state.panelProgressSupported,false);
  const row=state.tableData[0];p=action('getList');await settle();requests.shift().resolve({data:[{...task(),cmd:'new'}],total:1,status_counts:{all:1,pending:0,running:1,finished:0,error:0,cancelled:0,abnormal:0},summary_scope:'filters_without_status',progress_schema_version:1});await p;assert.equal(state.tableData[0],row);assert.equal(state.panelCounts.all,1);
  p=action('getList');await settle();const old=requests.shift();state.tableListFilter=[{key:'status',op:'eq',value:'error'}];p2=action('getList');await settle();requests.shift().resolve({data:[{_id:'new',status:'error'}],total:1});await p2;old.resolve({data:[{_id:'old'}],total:9});await p;assert.equal(state.tableData[0]._id,'new');assert.equal(state.tableTotal,1);
  p=action('getList');await settle();requests.shift().reject(Error('read failed'));await p;assert.equal(state.panelError,true);assert.equal(state.tableData[0]._id,'new');
  p=action('getList');await settle();const late=requests.shift();ctx.commit('invalidatePanelReads');late.resolve({data:[{_id:'after close'}]});await p;assert.equal(state.tableData[0]._id,'new');
  p=action('getById','A');p2=action('getById','A');await settle();assert.equal(requests.length,1);const a=requests.shift();const bPromise=action('getById','B');await settle();requests.shift().resolve({data:{_id:'B',status:'running'}});await bPromise;a.resolve({data:{_id:'A'}});await Promise.all([p,p2]);assert.equal(state.form._id,'B');
  p=action('getById','B');await settle();requests.shift().reject(Error('detail read failed'));await p;assert.equal(state.form._id,'B');assert.equal(state.detailError,true);
  p=action('getById','C');await settle();const c=requests.shift();ctx.commit('invalidateDetailReads');c.resolve({data:{_id:'lateC'}});await p;assert.notEqual(state.form._id,'lateC');
  // POST outcome is handled separately from read errors; no automatic retries.
  const ended={_id:'ended',status:'error'};p=action('operate',{task:ended,kind:'restart'});await settle();assert.equal(requests.length,1);await action('operate',{task:ended,kind:'restart'});assert.equal(requests.length,1);requests.shift().reject({response:{status:503}});await p;assert.equal(state.operations.ended.stage,'uncertain');await action('operate',{task:ended,kind:'restart'});assert.equal(requests.length,0);
  ctx.commit('setOperation',{id:'ended'});p=action('operate',{task:ended,kind:'restart'});await settle();requests.shift().resolve({data:['000000000000000000000999']});await p;assert.equal(state.operationNotice.newIds[0],'000000000000000000000999');assert.equal(state.operations.ended,undefined);
  p=action('operate',{task:ended,kind:'delete'});await settle();requests.shift().reject({response:{status:409,data:{error:'busy'}}});await p;assert.equal(state.operations.ended,undefined);assert.equal(state.operationNotice.stage,'error');
  await action('operate',{task:{_id:'active',status:'cancelled',execution_claimed:true},kind:'restart'});assert.equal(requests.length,0);
  p=action('operate',{task:{_id:'active',status:'cancelled',execution_claimed:true},kind:'cancel'});await settle();assert.equal(requests.length,1,'an unconfirmed process exit still permits an explicit stop request');assert.equal(requests[0].args[0],'/tasks/active/cancel');requests.shift().resolve({data:null});await p;
 });
 await test('one visible serial poll, background pause, target refresh coalescing and unmount cleanup',async()=>{
  const mounted=[],unmounted=[],timers=new Map(),listeners=new Map(),reads=[];let timer=0;
  const document={hidden:false,addEventListener:(key,fn)=>listeners.set(key,fn),removeEventListener:(key)=>listeners.delete(key)};
  const util=load(read('frontend/src/utils/visiblePoll.ts'),{vue:{...vue,onMounted:fn=>mounted.push(fn),onBeforeUnmount:fn=>unmounted.push(fn)}},{document,setTimeout:fn=>{timers.set(++timer,fn);return timer},clearTimeout:id=>timers.delete(id)});
  const poll=util.useVisiblePoll(()=>new Promise(resolve=>reads.push(resolve)),()=>5000);mounted[0]();assert.equal(reads.length,1);void poll.refresh();void poll.refresh();assert.equal(reads.length,1);reads.shift()();await settle();assert.equal(reads.length,1,'one coalesced read');reads.shift()();await settle();assert.equal(timers.size,1);
  document.hidden=true;listeners.get('visibilitychange')();assert.equal(timers.size,0);await poll.refresh();assert.equal(reads.length,0);
  document.hidden=false;listeners.get('visibilitychange')();assert.equal(reads.length,1);unmounted[0]();reads.shift()();await settle();assert.equal(timers.size,0);assert.equal(listeners.size,0);
 });
 console.log(`${pass.length} task-panel groups passed; no live task or server mutations.`);
})().catch(error=>{console.error(error);process.exitCode=1});
