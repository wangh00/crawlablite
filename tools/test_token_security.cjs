const fs=require('fs'),path=require('path'),vm=require('vm'),assert=require('assert').strict;
const base=path.resolve(__dirname,'../frontend/node_modules'),vue=require(path.join(base,'vue')),ts=require(path.join(base,'typescript')),sfc=require(path.join(base,'@vue/compiler-sfc'));
const read=p=>fs.readFileSync(path.resolve(__dirname,'..',p),'utf8'),clone=x=>JSON.parse(JSON.stringify(x));
const dictionary={exports:{}};vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/tokenText.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,dictionary);
const text=dictionary.exports;
assert.deepEqual(Object.keys(text.tokenZh),Object.keys(text.tokenEn));
const reqs=[],unmounts=[],copies=[],messages=[],locale=vue.ref('zh');

const fakeStore={getters:{'user/me':{role:'admin'}},state:{layout:{}},dispatch:async()=>{}};
let rejectListPost=false,rejectListDelete=false,cancelConfirm=false;const confirmCalls=[],deleteCalls=[],listRefreshes=[];const listWarnings=[];fakeStore.dispatch=async (...args)=>listRefreshes.push(args);const listCtx={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='vuex')return {useStore:()=>fakeStore};
 if(name==='vue-i18n')return {useI18n:()=>({locale})};
 if(name==='@/layouts/content/list/list')return {default:(ns,store,opts)=>opts};
 if(name==='@/constants/table')return {TABLE_COLUMN_NAME_ACTIONS:'actions'};
 if(name==='@/constants')return {ACTION_ADD:'add',ACTION_DELETE:'delete',ACTION_FILTER:'filter',ACTION_FILTER_SEARCH:'search',FILTER_OP_CONTAINS:'contains'};
 if(name==='element-plus')return {ElMessage:{success:()=>{},warning:msg=>listWarnings.push(msg)},ElMessageBox:{confirm:async(...args)=>{confirmCalls.push(args);if(cancelConfirm)throw Error('cancel')}}};
 if(name==='@/utils/list')return {onListFilterChangeByKey:()=>()=>{}};
 if(name==='@/utils/tokenText')return text;
 if(name==='@/services/request')return {default:()=>({post:async()=>{if(rejectListPost)throw Error('unconfirmed');return {}},del:async(...args)=>{deleteCalls.push(args);if(rejectListDelete)throw Error('unconfirmed');return {data:{deleted:1}}}})};
 throw Error('Unexpected list dependency '+name);
}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/views/token/list/useTokenList.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,listCtx);
const listUI=listCtx.exports.default();
const cellDesc=sfc.parse(read('frontend/src/components/table/TableCell.vue'));
const cellCtx={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='vuex')return {useStore:()=>fakeStore};
 if(name==='vue-router')return {useRoute:()=>({path:'/tokens'})};
 if(name==='@/utils/ownership')return {canManageResource:()=>true,isMutatingAction:()=>true};
 if(name==='@/components/button/FaIconButton.vue')return {default:{name:'IconButton'}};
 throw Error('Unexpected cell dependency '+name);
}};
vm.runInNewContext(ts.transpileModule(cellDesc.descriptor.script.content,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,cellCtx);
const row={_id:'0123456789abcdef01234567',kind:'api',expires_at:'2099-01-01'};
const actionColumn=listUI.tableColumns.value.find(c=>c.key==='actions');
assert.equal(typeof actionColumn.buttons(row)[0].disabled,'function');
const cell=cellCtx.exports.default.setup({column:actionColumn,row,rowIndex:0})();
assert.equal(cell.children.length,2);assert.equal(cell.children[0].props.disabled,false);assert.equal(cell.children[1].props.disabled,false);

function compile(file){
 const desc=sfc.parse(read(file));const ctx={exports:{},console,Error,Date,require(name){
  if(name==='vue')return {...vue,onBeforeUnmount:fn=>unmounts.push(fn)};
  if(name==='vue-i18n')return {useI18n:()=>({locale})};
  if(name==='element-plus')return {ElMessage:{success:msg=>messages.push(msg)}};
  if(name==='vue-clipboard3')return {default:()=>({toClipboard:async value=>copies.push(value)})};
  if(name==='@/utils/tokenText')return text;
  if(name==='@/components/dialog/useDialogDismiss')return require('./dialog_test_adapter.cjs');
  if(name==='@/services/request')return {default:()=>Object.fromEntries(['get','post'].map(method=>[method,(url,body)=>new Promise((resolve,reject)=>reqs.push({method,url,body:clone(body??null),resolve,reject}))]))};
  throw Error('Unexpected dependency '+name);
 }};
 const script=sfc.compileScript(desc.descriptor,{id:'token-security',inlineTemplate:false});
 vm.runInNewContext(ts.transpileModule(script.content,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,ctx);
 const template=sfc.compileTemplate({source:desc.descriptor.template.content,filename:file,id:'token-security',compilerOptions:{bindingMetadata:script.bindings,expressionPlugins:['typescript']}});
 assert.equal(template.errors.length,0,JSON.stringify(template.errors));
 return ctx.exports.default;
}
const component=compile('frontend/src/components/token/TokenCreateDialog.vue');
const template=read('frontend/src/components/token/TokenCreateDialog.vue');
assert.ok(template.includes('@keydown.enter.stop.prevent'));assert.ok(template.includes('custom-class="token-create-dialog"'));assert.ok(template.includes('autocomplete="off"'));assert.match(template, /<cl-window-dialog\b/);assert.ok(template.includes(':close-on-click-modal="!rawToken"'));assert.ok(!template.includes('localStorage'));
const list=read('frontend/src/views/token/list/TokenList.vue');assert.ok(list.includes(':table-fit="true"'));assert.ok(list.includes("['customize-columns']"));
const SID='0123456789abcdef01234567';
function setup(admin=true){
 const props=vue.reactive({modelValue:false,isAdmin:admin}),events=[];
 const ui=component.setup(props,{expose(){},emit:(event,...data)=>{events.push([event,...data]);if(event==='update:modelValue')props.modelValue=data[0]}});
 return {ui,props,events,unmount:unmounts.at(-1)};
}
async function open(x){x.props.modelValue=true;await vue.nextTick();}
(async()=>{
 rejectListPost=true;await listUI.revoke(row);assert.equal(listWarnings.length,1);assert.equal(listUI.revoking.value,'');
 const historical={...row,kind:'legacy',revoked_at:'2026-10-20T00:00:00Z'};
 assert.equal(actionColumn.buttons(historical).length,1);assert.equal(actionColumn.buttons(historical)[0].icon[1],'trash');
 cancelConfirm=true;await listUI.deleteToken(historical);assert.equal(deleteCalls.length,0);assert.equal(listUI.deleting.value,'');cancelConfirm=false;
 await listUI.deleteToken(historical);assert.equal(deleteCalls.length,1);assert.equal(deleteCalls[0][0],'/tokens/'+row._id);assert.ok(confirmCalls.at(-1)[0].includes(text.tokenZh.legacyDelete));assert.equal(listRefreshes.length,1);
 rejectListDelete=true;await listUI.deleteToken(row);assert.equal(deleteCalls.length,2);assert.equal(listWarnings.at(-1),text.tokenZh.deleteError);assert.equal(listRefreshes.length,1);assert.equal(listUI.deleting.value,'');
 listUI.revoking.value='busy';await listUI.deleteToken(row);assert.equal(deleteCalls.length,2);listUI.revoking.value='';
 let x=setup();await open(x);assert.equal(x.ui.scope.value,'run');assert.equal(x.ui.days.value,30);assert.equal(x.ui.canCreate.value,false);
 x.ui.name.value='助手';assert.equal(x.ui.canCreate.value,true);
 const promise=x.ui.create();assert.equal(reqs.length,1);assert.equal(x.ui.busy.value,true);await x.ui.create();assert.equal(reqs.length,1);
 let r=reqs.shift();assert.equal(r.url,'/tokens');assert.deepEqual(r.body,{name:'助手',scope:'run',ttl_days:30,spider_ids:[]});
 let closed=0;x.ui.beforeClose(()=>closed++);assert.equal(closed,0);x.ui.close();assert.equal(x.props.modelValue,true);
 r.resolve({data:{token:'FIXTURE_ONLY_NOT_A_REAL_TOKEN',record:{scope:'run',expires_at:'2099-01-01T00:00:00Z'},shown_once:true}});await promise;
 assert.equal(x.events.filter(e=>e[0]==='created').length,1);assert.equal(copies.length,0);await x.ui.copy();assert.deepEqual(copies,['FIXTURE_ONLY_NOT_A_REAL_TOKEN']);
 x.ui.visible.value=true;x.ui.close();await vue.nextTick();assert.equal(x.ui.rawToken.value,'');assert.equal(x.ui.createdRecord.value,undefined);assert.equal(x.ui.visible.value,false);
 await open(x);assert.equal(x.ui.name.value,'');assert.equal(x.ui.days.value,30);x.ui.name.value='限制';
 x.ui.restricted.value=true;await vue.nextTick();assert.equal(reqs.length,1);assert.equal(x.ui.canCreate.value,false);
 r=reqs.shift();assert.equal(r.method,'get');assert.equal(r.url,'/spiders');r.resolve({data:[{_id:SID,name:'爬虫A'}],total:1});await new Promise(setImmediate);
 assert.equal(x.ui.canCreate.value,false);x.ui.selectedIds.value=[SID];assert.equal(x.ui.canCreate.value,true);
 x.ui.scope.value='full';await vue.nextTick();assert.equal(x.ui.restricted.value,false);assert.equal(x.ui.canCreate.value,false);
 x.ui.acknowledged.value=true;assert.equal(x.ui.canCreate.value,true);x.props.isAdmin=false;assert.equal(x.ui.canCreate.value,false);
 locale.value='en';assert.equal(x.ui.text.value.create,'New token');locale.value='zh';x.ui.close();await vue.nextTick();
 x=setup();await open(x);x.ui.name.value='失败';const failed=x.ui.create();reqs.shift().reject(Error('Unknown write result'));await failed;assert.equal(x.ui.rawToken.value,'');assert.ok(x.ui.error.value);assert.equal(x.events.filter(e=>e[0]==='created').length,0);
 x=setup();await open(x);x.ui.name.value='迟到';const late=x.ui.create();r=reqs.shift();x.unmount();r.resolve({data:{token:'LATE_FIXTURE',shown_once:true}});await late;assert.equal(x.ui.rawToken.value,'');assert.equal(x.events.length,0);
 x=setup();await open(x);x.ui.restricted.value=true;await vue.nextTick();r=reqs.shift();x.props.modelValue=false;await vue.nextTick();r.resolve({data:[{_id:SID,name:'迟到'}]});await new Promise(setImmediate);assert.equal(x.ui.spiders.value.length,0);
 assert.equal(text.accessStatus({revoked_at:'2026-01-01',expires_at:'2099-01-01'}),'revoked');
 assert.equal(text.accessStatus({expires_at:'2020-01-01'}),'expired');
 assert.equal(text.accessStatus({kind:'legacy',expires_at:'2099-01-01'}),'legacy');
 assert.equal(text.accessStatus({kind:'api',expires_at:'2099-01-01'}),'active');
 console.log('PASS token SFC: one-time secret, no implicit clipboard/storage, close/unmount clearing, single submit, busy close guard, default run/30d, scoped selection, admin risk acknowledgement, late responses, bilingual template and fitted table');
})().catch(e=>{console.error(e);process.exit(1)});
