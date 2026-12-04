const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const dir=path.resolve(__dirname,'../frontend/src');
const read=p=>fs.readFileSync(path.join(dir,p),'utf8');
for(const p of ['components/schedule/CreateEditScheduleDialog.vue','components/schedule/ScheduleForm.vue','components/schedule/ScheduleCron.vue',
                 'views/schedule/detail/ScheduleTriggerPanel.vue','views/schedule/detail/tabs/ScheduleDetailTabOverview.vue']){
  const {descriptor,errors}=sfc.parse(read(p),{filename:p});assert.deepEqual(errors,[]);
  const script=sfc.compileScript(descriptor,{id:p});
  assert.deepEqual(sfc.compileTemplate({source:descriptor.template.content,id:p,filename:p,compilerOptions:{bindingMetadata:script.bindings,isTS:true}}).errors,[]);
  for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,id:p,scoped:style.scoped}).errors,[]);
}
function evaluate(name,imports,globals){
  const context={exports:{},...globals,require(name){assert.ok(name in imports,name);return imports[name]}};
  vm.runInNewContext(ts.transpileModule(read('components/schedule/'+name),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);
  return context.exports;
}
const locale=vue.ref('zh');
const copy=evaluate('scheduleText.ts',{vue,'vue-i18n':{useI18n:()=>({locale})}});
const text=copy.useScheduleText();
const zh=text.value;locale.value='en';assert.deepEqual(Object.keys(zh.reason),Object.keys(text.value.reason));
assert.equal(copy.schedulerClock('2026-12-03T09:15:00+08:00').value,'2026-12-03 09:15:00');
assert.equal(copy.schedulerClock('2026-12-03T09:15:00+08:00').offset,'UTC+08:00');
assert.equal(copy.schedulerClock('bad'),undefined);
const reqs=[],timers=new Map();let serial=0,unmount;
const {useSchedulePreview}=evaluate('useSchedulePreview.ts',{
  vue:{...vue,onBeforeUnmount:f=>{unmount=f}},
  '@/services/request':{default:()=>({get:(...args)=>new Promise((resolve,reject)=>reqs.push({args,resolve,reject}))})},
},{AbortController,setTimeout:f=>{timers.set(++serial,f);return serial},clearTimeout:id=>timers.delete(id)});
const scope=vue.effectScope();const expr=vue.ref('');const ui=scope.run(()=>useSchedulePreview(expr));
const tick=()=>{assert.equal(timers.size,1);const [id,fn]=timers.entries().next().value;timers.delete(id);fn();};
const settle=()=>new Promise(setImmediate);
(async()=>{
  assert.equal(ui.state.value,'idle');assert.equal(reqs.length,0);
  expr.value='bad';expr.value='0 * * * *';tick();assert.equal(reqs.length,1,'Cron requests must be debounced');
  const first=reqs.shift();expr.value='0 9 * * *';assert.equal(first.args[2].signal.aborted,true);
  tick();const second=reqs.shift();second.resolve({data:{valid:true,next_run_at:'2026-12-04T09:00:00+08:00'}});
  await settle();first.resolve({data:{valid:false}});await settle();
  assert.equal(ui.state.value,'ready');assert.equal(ui.result.value.valid,true,'late validation must not overwrite the current expression');
  expr.value='';assert.equal(ui.state.value,'idle');assert.equal(ui.result.value,undefined);
  expr.value='bad';unmount();scope.stop();assert.equal(timers.size,0);
  console.log('PASS: schedule SFCs, platform timestamp, bilingual outcome and cancellable Cron previews.');
})().catch(error=>{console.error(error);process.exitCode=1});
