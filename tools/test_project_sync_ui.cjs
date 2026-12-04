const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm'),crypto=require('node:crypto');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.join(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const shared={TextEncoder,TextDecoder,Uint8Array,Uint32Array,DataView,Blob,File,FormData,crypto:crypto.webcrypto,setTimeout,clearTimeout};
function load(source,imports={},globals={}){const ctx={exports:{},...shared,...globals,require(name){if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,ctx);return ctx.exports;}
const protocol=load(read('frontend/src/utils/projectSyncProtocol.ts')),words=load(read('frontend/src/utils/projectSyncText.ts'));
assert.deepEqual(Object.keys(words.projectSyncZh),Object.keys(words.projectSyncEn));assert.deepEqual(Object.keys(words.projectSyncZh.errors),Object.keys(words.projectSyncEn.errors));
const id='a'.repeat(24),otherID='b'.repeat(24),baseURL='http://fixture.invalid/api',storage=new Map(),saved=[],updates=[];
const manifest=contents=>{const files=Object.entries(contents).map(([path,b])=>({path,sha256:protocol.sourceSHA256(new TextEncoder().encode(b)),size:Buffer.byteLength(b),mode:420})).sort((a,b)=>protocol.sourceOrder(a.path,b.path));return {version:1,spider_id:id,revision:protocol.sourceRevision(files),files}};
const before=manifest({'main.py':'old','keep.py':'keep'}),after=manifest({'main.py':'new','keep.py':'keep','pkg/new.py':'added'});
const state=(m=before,history=[],ready=true)=>({version:1,spider_id:id,ready,web_upload:true,...(ready?{manifest:m}:{}),history});
const receipt=(rid,base=before,result=after,status='succeeded',kind='publish')=>({release_id:rid,base_revision:base.revision,result_revision:result.revision,status,kind,created_at:'2026-11-25T08:00:00Z',changed_files:2});
const file=(name,data)=>{const f=new File([data],name.split('/').at(-1));Object.defineProperty(f,'webkitRelativePath',{value:'project/'+name});return f;};
const boundFiles=(binding=before)=>[file(protocol.BINDING,JSON.stringify({version:1,base_url:baseURL,manifest:binding})),file('main.py','new'),file('pkg/new.py','added'),file('.env','never-upload-fixture-secret')];
const selection=files=>({target:{files,value:'selected'}});
const settle=()=>new Promise(setImmediate),flat=value=>JSON.parse(JSON.stringify(value));
const sources=[];
class URLMock extends URL{static createObjectURL(blob){saved.push({blob});return 'blob:fixture'}static revokeObjectURL(){}}
function create({open=false,owner='alice',disabled=false}={}){
 const calls=[],ends=[],locale=vue.ref('zh'),visible=vue.ref(open),props=vue.reactive({spider:{_id:id},disabled});
 const getters=vue.reactive({'user/me':{_id:owner}}),store={getters};
 const mod=load(read('frontend/src/services/useProjectSync.ts'),{
  vue:{...vue,onBeforeUnmount:fn=>ends.push(fn)},'vue-i18n':{useI18n:()=>({locale})},vuex:{useStore:()=>store},
  axios:{default:{CancelToken:{source:()=>{const source={token:{cancelled:false},cancel(){this.token.cancelled=true}};sources.push(source);return source}}}},
  '@/utils/projectSyncProtocol':protocol,'@/utils/projectSyncText':words,'@/utils/request':{getRequestBaseUrl:()=>'/api'},
  '@/services/request':{default:()=>Object.fromEntries(['get','post'].map(method=>[method,(...args)=>new Promise((resolve,reject)=>calls.push({method,args,resolve,reject}))]))}
 },{URL:URLMock,window:{location:{origin:'http://fixture.invalid'}},sessionStorage:{getItem:k=>storage.get(k)||null,setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)},
 document:{body:{appendChild(){}},createElement:()=>({remove(){},click(){saved.at(-1).name=this.download}})}});
 const scope=vue.effectScope();let ui;scope.run(()=>ui=mod.default(props,()=>visible.value,rid=>updates.push(rid)));
 return {ui,calls,locale,visible,props,getters,end(){ends.forEach(fn=>fn());scope.stop()}};
}
function next(x,method,suffix){const req=x.calls.shift();assert.ok(req,'Expected '+method+' '+suffix);assert.equal(req.method,method);assert.ok(req.args[0].endsWith(suffix),req.args[0]);return req;}
async function opened(x,remote=state()){x.visible.value=true;next(x,'get','/local-sync').resolve({data:remote});await settle();assert.equal(x.ui.busy.value,false);}
async function compared(x,remote=state()){
 const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:remote});await settle();const req=next(x,'post','/preview-manifest');
 const meta=flat(req.args[1]),plan=flat(x.ui.plan.value);assert.ok(!(req.args[1] instanceof FormData),'Comparison sends no source bytes');
 req.resolve({data:{release_id:meta.release_id,base_revision:meta.base_revision,result_revision:plan.result.revision,changes:plan.changes}});await promise;assert.equal(x.ui.canPublish.value,true);return {meta,plan};
}
let passed=0;async function test(name,fn){await fn();passed++;console.log('PASS:',name)}
(async()=>{
 await test('Closed dialog is inert; opening reads only the bound crawler state',async()=>{
   const x=create();assert.equal(x.calls.length,0);await opened(x);assert.equal(x.calls.length,0);assert.equal(x.ui.canPublish.value,false);x.end();
 });
 await test('Folder selection excludes secrets, default diff preserves missing files, publish is explicit',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));assert.equal(x.calls.length,0);assert.equal(x.ui.folder.value.excluded,1);
   const {meta,plan}=await compared(x);assert.equal(meta.files.length,2);assert.deepEqual(meta.deletes,[]);assert.equal(plan.missing.length,1);assert.equal(x.ui.counts.value.deleted,0);assert.equal(plan.result.revision,after.revision);
   assert.equal(x.calls.length,0,'Preflight must not publish');x.end();
 });
 await test('Publish sends only changed bytes, deduplicates clicks and advances after a receipt GET',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x);
   const publishing=x.ui.publish();await x.ui.publish();let req=next(x,'post','/publish-files');assert.equal(x.calls.length,0);assert.equal(x.ui.writing.value,true);
   const entries=[...req.args[1].entries()];assert.deepEqual(entries.map(x=>x[0]),['manifest','file_0','file_1']);assert.equal(await entries[1][1].text(),'new');assert.ok(!JSON.stringify([...storage.values()]).includes('never-upload'));
   req.resolve({data:receipt(meta.release_id)});await settle();next(x,'get','/local-sync').resolve({data:state(after,[receipt(meta.release_id)])});await publishing;
   assert.equal(x.ui.pending.value,undefined);assert.equal(x.ui.savedBaseline.value.revision,after.revision);assert.ok(x.ui.notice.value.includes('同步成功'));assert.equal(storage.size,0);
   const prior=saved.length;x.ui.downloadBaseline();assert.equal(saved.length,prior+1);assert.equal(saved.at(-1).name,protocol.BINDING);assert.equal(JSON.parse(await saved.at(-1).blob.text()).manifest.revision,after.revision);x.end();
 });
 await test('Deletion checkbox invalidates old preflight and requires a newly verified delete list',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));await compared(x);x.ui.deleteMissing.value=true;assert.equal(x.ui.canPublish.value,false);
   const {meta}=await compared(x);assert.deepEqual(meta.deletes,['keep.py']);assert.equal(x.ui.counts.value.deleted,1);
   const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:state()});await settle();const late=next(x,'post','/preview-manifest');x.ui.deleteMissing.value=false;
   late.resolve({data:{release_id:'f'.repeat(32)}});await promise;assert.equal(x.ui.canPublish.value,false);assert.equal(x.ui.busy.value,false);x.end();
 });
 await test('Unbound folders require explicit adoption and never infer deletion',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection([file('main.py','new')]));assert.equal(x.ui.canCompare.value,false);await x.ui.compare();assert.equal(x.calls.length,0);
   x.ui.adopt.value=true;x.ui.deleteMissing.value=true;const {meta,plan}=await compared(x);assert.deepEqual(meta.deletes,[]);assert.equal(plan.result.files.length,2);assert.equal(x.ui.counts.value.deleted,0);x.end();
 });
 await test('Stale saved baseline rejects before source upload; wrong platform rejects on selection',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const comparing=x.ui.compare();next(x,'get','/local-sync').resolve({data:state(after)});await comparing;
   assert.equal(x.calls.length,0);assert.ok(x.ui.error.value.includes('版本基线'));assert.equal(x.ui.canPublish.value,false);
   await x.ui.choose(selection([file(protocol.BINDING,JSON.stringify({version:1,base_url:'http://wrong.invalid/api',manifest:before})),file('main.py','new')]));assert.equal(x.ui.folder.value,undefined);assert.ok(x.ui.error.value.includes('当前平台'));x.end();
 });
 await test('Forged preflight response cannot enable publish',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:state()});await settle();const req=next(x,'post','/preview-manifest');req.resolve({data:{release_id:'b'.repeat(32),result_revision:after.revision,changes:[]}});await promise;assert.equal(x.ui.canPublish.value,false);assert.ok(x.ui.error.value.includes('响应'));x.end();
 });
 await test('Refresh invalidates a verified plan if another platform version appears',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));await compared(x);const refreshing=x.ui.refresh();next(x,'get','/local-sync').resolve({data:state(after)});await refreshing;assert.equal(x.ui.canPublish.value,false);assert.ok(x.ui.error.value.includes('版本基线'));x.end();
 });
 await test('Lost publication response is reconciled by reads, never by a second POST',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x);const promise=x.ui.publish();
   next(x,'post','/publish-files').reject(Error('network lost'));await settle();next(x,'get','/local-sync').resolve({data:state(after,[receipt(meta.release_id)])});await promise;
   assert.equal(x.ui.pending.value,undefined);assert.ok(x.ui.notice.value.includes('同步成功'));assert.equal(x.ui.error.value,'');assert.equal(x.calls.length,0);x.end();
 });
 await test('A definitive version conflict is shown as rejection, not an uncertain publication',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));await compared(x);const promise=x.ui.publish();next(x,'post','/publish-files').reject({response:{status:409,data:{error:'平台代码已变化，请重新拉取'}}});
   await settle();next(x,'get','/local-sync').resolve({data:state(after)});await promise;assert.equal(x.ui.pending.value,undefined);assert.equal(storage.size,0);assert.equal(x.ui.notice.value,'');assert.ok(x.ui.error.value.includes('平台代码已变化'));assert.equal(x.ui.canPublish.value,false);x.end();
 });
 await test('Unknown result blocks repeat submit and survives close/reopen',async()=>{
   storage.clear();let x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x);const promise=x.ui.publish();next(x,'post','/publish-files').reject(Error('lost'));await settle();next(x,'get','/local-sync').reject(Error('offline'));await promise;
   assert.ok(x.ui.pending.value);assert.equal(x.ui.canPublish.value,false);await x.ui.publish();assert.equal(x.calls.length,0);x.end();
   x=create();await opened(x,state(after,[receipt(meta.release_id)]));assert.equal(x.ui.pending.value,undefined);assert.equal(storage.size,0);assert.ok(x.ui.notice.value.includes('同步成功'));x.end();
 });
 await test('Owner switch ignores old write response and does not clear the original owner reminder',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x);const count=updates.length,promise=x.ui.publish(),late=next(x,'post','/publish-files');
   x.getters['user/me']={_id:'bob'};const current=next(x,'get','/local-sync');late.resolve({data:receipt(meta.release_id)});await promise;assert.equal(updates.length,count);current.resolve({data:state()});await settle();assert.equal(x.ui.pending.value,undefined);assert.ok([...storage.keys()].some(k=>k.includes('.alice.')));x.end();storage.clear();
 });
 await test('Session-storage failure stops publication before any source upload',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));await compared(x);const set=storage.set;storage.set=()=>{throw Error('quota')};
   try{await x.ui.publish();assert.equal(x.calls.length,0);assert.equal(x.ui.pending.value,undefined);assert.ok(x.ui.error.value.includes('未提交发布'));}finally{storage.set=set;x.end()}
 });
 await test('Crawler switch, dialog close and teardown cancel/ignore stale reads',async()=>{
   const x=create();x.visible.value=true;const late=next(x,'get','/local-sync');x.props.spider={_id:otherID};const current=next(x,'get','/local-sync');late.resolve({data:state()});await settle();assert.equal(x.ui.remote.value,undefined);
   x.visible.value=false;current.resolve({data:{...state(),spider_id:otherID,manifest:{...before,spider_id:otherID}}});await settle();assert.equal(x.ui.remote.value,undefined);assert.ok(sources.some(s=>s.token.cancelled));x.end();
 });
 await test('Rollback is a separate confirmed action, bound to the current result revision',async()=>{
   storage.clear();const x=create(),rid='c'.repeat(32),row=receipt(rid);await opened(x,state(after,[row]));assert.equal(x.ui.canRollback(row),true);x.ui.prepareAction('rollback',row);assert.equal(x.calls.length,0);
   const promise=x.ui.commitAction(),req=next(x,'post','/rollback'),input=req.args[1];assert.equal(input.release_id,rid);assert.equal(input.expected_revision,after.revision);assert.match(input.operation_id,/^[a-f0-9]{32}$/);
   const reverse=receipt(input.operation_id,after,before,'succeeded','rollback');req.resolve({data:reverse});await settle();next(x,'get','/local-sync').resolve({data:state(before,[reverse,row])});await promise;assert.ok(x.ui.notice.value.includes('回滚'));assert.equal(x.ui.savedBaseline.value,undefined);assert.equal(x.ui.canRollback(row),false);x.end();
 });
 await test('An interrupted pending publication can be recovered entirely in the web dialog',async()=>{
   storage.clear();const key=`crawlablite.project-sync.web.${encodeURIComponent(baseURL)}.alice.${id}`,rid='d'.repeat(32);
   storage.set(key,JSON.stringify({version:1,owner:'alice',spider_id:id,base_url:baseURL,release_id:rid,kind:'publish',base_revision:before.revision,result_revision:after.revision}));
   const x=create(),row=receipt(rid,before,after,'applying');await opened(x,state(before,[row],false));assert.ok(x.ui.pending.value);assert.equal(x.ui.canRecover(row),true);
   x.ui.prepareAction('recover',row);const promise=x.ui.commitAction(),req=next(x,'post','/recover');assert.deepEqual(flat(req.args[1]),{release_id:rid});const recovered={...row,status:'reverted'};
   req.resolve({data:recovered});await settle();next(x,'get','/local-sync').resolve({data:state(before,[recovered])});await promise;assert.equal(x.ui.pending.value,undefined);assert.ok(x.ui.notice.value.includes('原文件已恢复'));assert.equal(storage.size,0);x.end();
 });
 await test('Corrupt local reminder requires explicit clearing after an authenticated state read',async()=>{
   storage.clear();const key=`crawlablite.project-sync.web.${encodeURIComponent(baseURL)}.alice.${id}`;storage.set(key,'not-json');const x=create();await opened(x);assert.equal(x.ui.corruptPending.value,true);assert.equal(x.ui.canCompare.value,false);
   x.ui.prepareAction('clear');assert.equal(storage.size,1);await x.ui.commitAction();assert.equal(storage.size,0);assert.equal(x.calls.length,0);x.end();
 });
 await test('Download is authenticated and on demand; HTML and stale responses are never saved as ZIPs',async()=>{
   const x=create();await opened(x);const count=saved.length;let promise=x.ui.download('workspace'),req=next(x,'get','/snapshot');assert.deepEqual(flat(req.args[1]),{format:'workspace',base_url:baseURL});assert.equal(req.args[2].responseType,'blob');
   req.resolve(new Blob(['<html>login</html>']));await promise;assert.equal(saved.length,count);assert.ok(x.ui.error.value);
   promise=x.ui.download('workspace');req=next(x,'get','/snapshot');x.visible.value=false;req.resolve(new Blob(['PK\x03\x04fixture']));await promise;assert.equal(saved.length,count);x.end();
 });
 await test('Permission loss disables context and old backend capabilities fail closed',async()=>{
   const x=create({disabled:true});x.visible.value=true;assert.equal(x.calls.length,0);await x.ui.publish();assert.equal(x.calls.length,0);x.end();
   const old=create();old.visible.value=true;const response=state();delete response.web_upload;next(old,'get','/local-sync').resolve({data:response});await settle();assert.ok(old.ui.error.value.includes('更新平台'));assert.equal(old.ui.canPublish.value,false);old.end();
 });
 await test('Wizard advances only after verified preview; Back invalidates the publication plan',async()=>{
   const x=create();await opened(x);assert.equal(x.ui.step.value,1);assert.equal(x.ui.outcome.value,undefined);await x.ui.choose(selection(boundFiles()));assert.equal(x.ui.step.value,1);
   await compared(x);assert.equal(x.ui.step.value,2);x.ui.backToSelect();assert.equal(x.ui.step.value,1);assert.equal(x.ui.canPublish.value,false);assert.equal(x.ui.preview.value,undefined);assert.ok(x.ui.folder.value);
   await compared(x);assert.equal(x.ui.step.value,2);x.end();
 });
 await test('A failed preview never opens the review step or fabricates an outcome',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:state()});await settle();next(x,'post','/preview-manifest').reject({response:{status:409,data:{error:'fixture conflict'}}});await promise;
   assert.equal(x.ui.step.value,1);assert.equal(x.ui.outcome.value,undefined);assert.equal(x.ui.canPublish.value,false);x.end();
 });
 await test('Unchanged source gets a truthful result without any write or release',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection([file(protocol.BINDING,JSON.stringify({version:1,base_url:baseURL,manifest:before})),file('main.py','old')]));
   const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:state()});await promise;assert.equal(x.calls.length,0);assert.equal(x.ui.step.value,3);assert.equal(x.ui.outcome.value.kind,'unchanged');assert.equal(x.ui.outcome.value.changed_files,0);assert.equal(x.ui.missing.value.length,1);assert.equal(x.ui.savedBaseline.value,undefined);x.end();
 });
 await test('Success screen waits for receipt GET, then reports the verified file count',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x),promise=x.ui.publish();
   assert.equal(x.ui.step.value,2);assert.equal(x.ui.outcome.value,undefined);x.ui.startOver();assert.equal(x.ui.step.value,2);assert.ok(x.ui.pending.value);
   next(x,'post','/publish-files').resolve({data:receipt(meta.release_id)});await settle();assert.equal(x.ui.step.value,2);assert.equal(x.ui.writing.value,true);assert.equal(x.ui.outcome.value,undefined);
   next(x,'get','/local-sync').resolve({data:state(after,[receipt(meta.release_id)])});await promise;assert.equal(x.ui.step.value,3);assert.equal(x.ui.outcome.value.status,'succeeded');assert.equal(x.ui.outcome.value.current,true);assert.equal(x.ui.outcome.value.changed_files,2);assert.equal(x.ui.outcome.value.release_id,meta.release_id);x.end();
 });
 await test('A reverted receipt is a warning result, not a successful publish or baseline',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x),promise=x.ui.publish();next(x,'post','/publish-files').reject(Error('publication failed'));
   await settle();next(x,'get','/local-sync').resolve({data:state(before,[receipt(meta.release_id,before,after,'reverted')])});await promise;
   assert.equal(x.ui.step.value,3);assert.equal(x.ui.outcome.value.status,'reverted');assert.equal(x.ui.outcome.value.current,true);assert.equal(x.ui.savedBaseline.value,undefined);assert.equal(x.ui.canPublish.value,false);assert.equal(storage.size,0);x.end();
 });
 await test('A later remote version removes the stale baseline download from the result',async()=>{
   storage.clear();const x=create();await opened(x);await x.ui.choose(selection(boundFiles()));const {meta}=await compared(x),promise=x.ui.publish();next(x,'post','/publish-files').resolve({data:receipt(meta.release_id)});await settle();next(x,'get','/local-sync').resolve({data:state(after,[receipt(meta.release_id)])});await promise;
   assert.equal(x.ui.outcome.value.current,true);const fresh=manifest({'main.py':'another edit','keep.py':'keep'}),refreshing=x.ui.refresh();next(x,'get','/local-sync').resolve({data:state(fresh,[receipt(meta.release_id)])});await refreshing;
   assert.equal(x.ui.step.value,3);assert.equal(x.ui.outcome.value.current,false);assert.equal(x.ui.savedBaseline.value,undefined);const count=saved.length;x.ui.downloadBaseline();assert.equal(saved.length,count);x.end();
 });
 await test('Start again clears the finished view without changing the platform or weakening checks',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection([file('main.py','old')]));x.ui.adopt.value=true;const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:state()});await promise;
   assert.equal(x.ui.step.value,3);x.ui.startOver();assert.equal(x.ui.step.value,1);assert.equal(x.ui.folder.value,undefined);assert.equal(x.ui.outcome.value,undefined);assert.equal(x.ui.adopt.value,false);assert.equal(x.ui.canCompare.value,false);assert.equal(x.calls.length,0);assert.equal(x.ui.remote.value.manifest.revision,before.revision);x.end();
 });
 await test('Wizard result is scoped to the owner/crawler, not reused when reopening',async()=>{
   const x=create();await opened(x);await x.ui.choose(selection([file('main.py','old')]));x.ui.adopt.value=true;const promise=x.ui.compare();next(x,'get','/local-sync').resolve({data:state()});await promise;assert.equal(x.ui.step.value,3);
   x.visible.value=false;assert.equal(x.ui.step.value,1);assert.equal(x.ui.outcome.value,undefined);await opened(x);assert.equal(x.ui.step.value,1);assert.equal(x.ui.outcome.value,undefined);x.end();
 });
 await test('Real SFC compiles, preserves explicit buttons and has bounded, accessible scrolling',()=>{
   const source=read('frontend/src/components/spider/SpiderLocalSync.vue'),{descriptor}=sfc.parse(source);assert.equal(sfc.compileTemplate({source:descriptor.template.content,filename:'SpiderLocalSync.vue',id:'sync'}).errors.length,0);sfc.compileScript(descriptor,{id:'sync'});
   for(const token of ['webkitdirectory','data-testid="sync-compare"','data-testid="sync-publish"','data-testid="sync-delete"','role="alert"','overflow-y:auto',':before-close="beforeClose"'])assert.ok(source.includes(token),token);
   assert.ok(!source.includes('v-html'));const parent=read('frontend/src/views/spider/detail/actions/SpiderDetailActionsFiles.vue');assert.ok(parent.includes('@updated="onFilesCleared"'));
   for(const token of ['data-testid="sync-step-select"','data-testid="sync-step-review"','data-testid="sync-step-result"','data-testid="sync-back"','data-testid="sync-done"','historyForced','aria-current','stepHeading.value?.focus','scrollTo({top:0})','step===1 || !preview','(pending && !writing) || corruptPending','#subTitle'])assert.ok(source.includes(token),token);
   assert.ok(words.projectSyncZh.bindingHint.includes('命名为 .crawlablite-sync.json'));
   const texts=Object.keys(words.projectSyncZh.errors);assert.ok(texts.length>15);assert.ok(words.projectSyncZh.bindingHint.includes('不能直接写回'));assert.ok(words.projectSyncEn.adoptHint.includes('Earlier platform edits'));
 });
 console.log(`PASS: ${passed} web folder sync checks.`);
})().catch(e=>{console.error(e);process.exitCode=1});
