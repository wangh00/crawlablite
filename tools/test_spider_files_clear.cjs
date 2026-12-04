// Real SFC/store execution, mocked HTTP only. Never clears a user directory.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const js=s=>ts.transpileModule(s,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
const zh=JSON.parse(read('frontend/src/i18n/lang/zh/modern-ui.ts').replace(/^export default /,'').replace(/;\s*$/,'')),en=JSON.parse(read('frontend/src/i18n/lang/en/modern-ui.ts').replace(/^export default /,'').replace(/;\s*$/,''));
for(const key of Object.keys(zh).filter(k=>k.startsWith('clearFiles')))assert.equal(typeof en[key],'string',key);
const requests=[],messages=[],unmounts=[];const t=k=>zh[k.replace('modernUi.','')]||k;
const store=vue.reactive({getters:{'user/me':{_id:'000000000000000000000099',role:'admin'}},state:{}});
const ownership={exports:{}};vm.runInNewContext(js(read('frontend/src/utils/ownership.ts')),ownership);
const http=()=>Object.fromEntries(['get','post','del'].map(method=>[method,(url,body,params,options)=>new Promise((resolve,reject)=>requests.push({method,url,body,options,resolve,reject}))]));
const component='frontend/src/components/spider/SpiderClearFilesButton.vue';
for(const file of [component,'frontend/src/views/spider/detail/SpiderDetail.vue','frontend/src/views/spider/detail/actions/SpiderDetailActionsFiles.vue','frontend/src/views/spider/detail/tabs/SpiderDetailTabFiles.vue']){
 const d=compiler.parse(read(file),{filename:file});assert.deepEqual(d.errors,[]);assert.deepEqual(compiler.compileTemplate({source:d.descriptor.template.content,filename:file,id:'clear-files'}).errors,[]);
}
const d=compiler.parse(read(component),{filename:component}).descriptor;
const context={exports:{},require(name){
 if(name==='vue')return {...vue,onBeforeUnmount:fn=>unmounts.push(fn)};
 if(name==='vuex')return {useStore:()=>store};if(name==='vue-i18n')return {useI18n:()=>({t})};
 if(name==='element-plus')return {ElMessage:{success:x=>messages.push(x)}};
 if(name==='@/services/request')return {default:http};if(name==='@/utils/ownership')return ownership.exports;
 throw Error('Unexpected dependency: '+name);
}};
vm.runInNewContext(js(compiler.compileScript(d,{id:'clear-files'}).content),context);
const id='000000000000000000000001',other='000000000000000000000002',clone=x=>JSON.parse(JSON.stringify(x));
const readyPolicy={can_clear:true,reason:'',confirm_name:'演示项目'};
function setup(extra={}){const props=vue.reactive({spider:{_id:id,name:'unsaved name',created_by:store.getters['user/me']._id},...extra}),events=[];return {props,events,ui:context.exports.default.setup(props,{expose(){},emit(...args){events.push(clone(args))}}),unmount:unmounts.at(-1)}}
async function open(x,policy=readyPolicy){const pending=x.ui.open();assert.equal(requests[0].method,'get');assert.equal(requests[0].url,`/spiders/${id}/files/clear-policy`);requests.shift().resolve({data:clone(policy)});await pending;await vue.nextTick()}
(async()=>{
 let x=setup({spider:{_id:'000000000000000000000000'}});await x.ui.open();assert.equal(requests.length,0);
 x=setup({disabled:true});await x.ui.open();assert.equal(requests.length,0);
 x=setup();await open(x,{...readyPolicy,can_clear:false,reason:'active task'});x.ui.confirmation.value=readyPolicy.confirm_name;await x.ui.submit();assert.equal(requests.length,0);assert.equal(x.ui.ready.value,false);
 x=setup();await open(x);assert.equal(x.ui.policy.value.confirm_name,'演示项目');x.ui.confirmation.value='wrong';await x.ui.submit();assert.equal(requests.length,0);
 x.ui.confirmation.value=readyPolicy.confirm_name;x.props.exportLoading=true;await x.ui.submit();assert.equal(requests.length,0);x.props.exportLoading=false;
 const submitted=x.ui.submit();assert.equal(requests.length,1);assert.equal(requests[0].method,'post');assert.equal(requests[0].url,`/spiders/${id}/files/clear`);assert.deepEqual(clone(requests[0].body),{confirm_name:'演示项目'});assert.equal(requests[0].options.timeout,120000);
 await x.ui.submit();assert.equal(requests.length,1);requests.shift().resolve({status:'ok'});await submitted;await vue.nextTick();assert.equal(x.ui.visible.value,false);assert.equal(x.ui.submitting.value,false);assert.deepEqual(x.events,[['busy-change',true,id],['cleared',id],['busy-change',false,id]]);assert.equal(messages.at(-1),zh.clearFilesSuccess);
 x=setup();await open(x);x.ui.confirmation.value=readyPolicy.confirm_name;const conflict=x.ui.submit();requests.shift().reject({response:{status:409,data:{error:'fixture running task'}}});await conflict;assert.equal(x.ui.error.value,'fixture running task');assert.equal(x.ui.policy.value.can_clear,false);await x.ui.submit();assert.equal(requests.length,0);
 const reload=x.ui.loadPolicy();requests.shift().resolve({data:clone(readyPolicy)});await reload;assert.equal(x.ui.confirmation.value,'');assert.equal(x.ui.error.value,'');
 x.ui.confirmation.value=readyPolicy.confirm_name;const network=x.ui.submit();requests.shift().reject(new Error('offline'));await network;assert.equal(x.ui.error.value,zh.clearFilesUnknown);await x.ui.submit();assert.equal(requests.length,0);
 x=setup();const stale=x.ui.open();x.props.spider={_id:other,name:'other'};await vue.nextTick();requests.shift().resolve({data:clone(readyPolicy)});await stale;assert.equal(x.ui.visible.value,false);assert.equal(x.ui.policy.value.can_clear,false);
 x=setup();await open(x);x.ui.confirmation.value=readyPolicy.confirm_name;const staleClear=x.ui.submit();x.props.spider={_id:other,name:'other'};await vue.nextTick();requests.shift().resolve({status:'ok'});await staleClear;assert.equal(x.events.some(e=>e[0]==='cleared'),false);
 x=setup();await open(x);x.ui.confirmation.value=readyPolicy.confirm_name;const removed=x.ui.submit();x.unmount();requests.shift().resolve({status:'ok'});await removed;assert.equal(x.events.some(e=>e[0]==='cleared'),false);
 store.getters['user/me']={_id:other,role:'normal'};x=setup({spider:{_id:id,created_by:id}});await x.ui.open();assert.equal(requests.length,0);
 const mod={exports:{},require(name){
  if(name==='@/services/request')return {default:http};
  if(name==='@/utils/store')return Object.fromEntries(['getDefaultStoreState','getDefaultStoreActions','getDefaultStoreGetters','getDefaultStoreMutations'].map(k=>[k,()=>({})]));
  if(name==='@/utils/i18n')return {translate:t};if(name.startsWith('@/constants'))return new Proxy({},{get:(o,k)=>k});throw Error('Unexpected store dependency '+name);
 }};vm.runInNewContext(js(read('frontend/src/store/modules/spider.ts')),mod);const m=mod.exports.default,state=m.state;const ctx={state,commit(name,value){m.mutations[name](state,value)}};
 state.activeNavItem={path:'main.py'};state.fileContent='unsaved';state.defaultFilePaths=['main.py'];state.fileNavItems=[{name:'main.py'}];
 const listing=m.actions.listDir(ctx,{id,path:'/'}),content=m.actions.getFile(ctx,{id,path:'main.py'});ctx.commit('resetProjectFiles');assert.equal(state.fileContent,'');assert.equal(state.activeNavItem,undefined);assert.equal(state.fileNavItems.length,0);
 requests.shift().resolve({data:[{name:'deleted.py'}]});requests.shift().resolve({data:'deleted bytes'});await Promise.all([listing,content]);assert.equal(state.fileContent,'');assert.equal(state.fileNavItems.length,0);
 const latest=m.actions.listDir(ctx,{id,path:'/'});requests.shift().resolve({data:[{name:'new.py'}]});await latest;assert.equal(state.fileNavItems[0].name,'new.py');
 assert.match(read('frontend/src/views/spider/detail/SpiderDetail.vue'),/spider-metadata-items/);assert.match(read('frontend/src/components/spider/SpiderCollaboratorsButton.vue'),/align-items:center/);assert.match(read('frontend/src/components/file/FileEditor.vue'),/onUnmounted\([\s\S]*clearContentCache\(\)/);
 const singleDelete=m.actions.deleteFile(ctx,{id,path:'old.py'});assert.equal(requests[0].method,'del');assert.equal(requests[0].url,`/spiders/${id}/files`);requests.shift().resolve({status:'ok'});await singleDelete;
 assert.equal(requests.length,0);console.log('PASS: actual clear SFC/store, typed name and ACL gating, preflight, no auto delete/retry, double-submit, export guard, stale/unmounted responses, editor reset and stale read rejection.');
})().catch(e=>{console.error(e);process.exitCode=1});
