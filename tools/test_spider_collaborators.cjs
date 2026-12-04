// Real Vue SFC + permission helper; HTTP is mocked and no browser token is accessed.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const read=f=>fs.readFileSync(path.join(root,f),'utf8');
const file='frontend/src/components/spider/SpiderCollaboratorsButton.vue',desc=compiler.parse(read(file),{filename:file});
assert.deepEqual(desc.errors,[]);assert.deepEqual(compiler.compileTemplate({source:desc.descriptor.template.content,filename:file,id:'sharing-test'}).errors,[]);
assert.equal(desc.descriptor.template.content.includes('v-html'),false);
const zh=JSON.parse(read('frontend/src/i18n/lang/zh/modern-ui.ts').replace(/^export default /,'').replace(/;\s*$/,'')),en=JSON.parse(read('frontend/src/i18n/lang/en/modern-ui.ts').replace(/^export default /,'').replace(/;\s*$/,''));
for(const key of Object.keys(zh).filter(k=>k.startsWith('sharing')))assert.equal(typeof en[key],'string',key);
const t=k=>zh[k.replace('modernUi.','')]||k;
const requests=[],messages=[],unmount=[];
const context={exports:{},require(name){
 if(name==='vue')return {...vue,onBeforeUnmount:fn=>unmount.push(fn)};
 if(name==='vue-i18n')return {useI18n:()=>({t})};
 if(name==='element-plus')return {ElMessage:{success:s=>messages.push(s)}};
 if(name==='@/services/request')return {default:()=>Object.fromEntries(['get','put'].map(method=>[method,(url,body)=>new Promise((resolve,reject)=>requests.push({method,url,body,resolve,reject}))]))};
 throw Error('Unexpected dependency: '+name);
}};
vm.runInNewContext(ts.transpileModule(compiler.compileScript(desc.descriptor,{id:'sharing-test'}).content,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);
const id='000000000000000000000001',other='000000000000000000000002',member='000000000000000000000003';
const clone=x=>JSON.parse(JSON.stringify(x));
function setup(){const props=vue.reactive({spider:{_id:id,name:'fixture',created_by:other}}),events=[];const ui=context.exports.default.setup(props,{expose(){},emit(...args){events.push(clone(args))}});return {props,events,ui,unmount:unmount.at(-1)}}
const state=(extra={})=>({collaborator_ids:[],members:[],candidates:[{_id:member,username:'fixture member'}],creator:{_id:other,username:'owner'},revision:0,can_edit:true,candidates_truncated:false,...extra});
async function open(x,data=state()){const p=x.ui.open();assert.equal(requests[0].url,`/spiders/${x.props.spider._id}/collaborators`);requests.shift().resolve({data});await p;await vue.nextTick();}
(async()=>{
 let x=setup();x.props.spider._id='000000000000000000000000';await x.ui.open();assert.equal(requests.length,0);
 x=setup();assert.equal(x.ui.count.value,0);assert.equal(requests.length,0);await open(x);
 assert.equal(x.ui.loaded.value,true);assert.equal(x.ui.loading.value,false);assert.equal(x.ui.inputId.value,'sharing-members-'+id);
 x.ui.selected.value=[member];const save=x.ui.save();assert.equal(requests.length,1);assert.equal(requests[0].method,'put');assert.deepEqual(clone(requests[0].body),{collaborator_ids:[member],revision:0});
 await x.ui.save();assert.equal(requests.length,1);requests.shift().resolve({data:state({collaborator_ids:[member],members:[{_id:member,username:'member'}],revision:1})});await save;await vue.nextTick();
 assert.equal(x.ui.visible.value,false);assert.equal(x.ui.submitting.value,false);assert.equal(messages.length,1);assert.deepEqual(x.events.at(-1),['updated',{collaborator_ids:[member],sharing_revision:1}]);
 x=setup();await open(x,state({collaborator_ids:[member],members:[{_id:member,username:'member'}],revision:1}));x.ui.selected.value=[];
 const revoke=x.ui.save();assert.deepEqual(clone(requests[0].body),{collaborator_ids:[],revision:1});requests.shift().resolve({data:state({revision:2})});await revoke;
 x=setup();await open(x);x.ui.selected.value=[member];const conflict=x.ui.save();requests.shift().reject({response:{status:409,data:{error:'conflict'}}});await conflict;
 assert.equal(x.ui.visible.value,true);assert.equal(x.ui.conflicted.value,true);assert.deepEqual(clone(x.ui.selected.value),[member]);assert.match(x.ui.error.value,/重新加载/);await x.ui.save();assert.equal(requests.length,0);
 const reload=x.ui.load();requests.shift().resolve({data:state({revision:1})});await reload;assert.equal(x.ui.conflicted.value,false);assert.deepEqual(clone(x.ui.selected.value),[]);
 x=setup();await open(x,state({can_edit:false,candidates:[],collaborator_ids:[member],members:[{_id:member,username:'member'}]}));await x.ui.save();assert.equal(requests.length,0);assert.equal(x.ui.options.value.length,1);
 x=setup();await open(x);const denied=x.ui.save();requests.shift().reject({response:{status:403,data:{error:'owner only'}}});await denied;assert.equal(x.ui.state.value.can_edit,false);await x.ui.save();assert.equal(requests.length,0);
 x=setup();const failed=x.ui.open();requests.shift().reject(new Error('offline'));await failed;assert.equal(x.ui.loaded.value,false);assert.equal(x.ui.loading.value,false);assert.equal(x.ui.error.value,zh.sharingLoadFailed);
 x=setup();const delayed=x.ui.open();x.props.spider={_id:other,name:'another'};await vue.nextTick();requests.shift().resolve({data:state()});await delayed;assert.equal(x.events.length,0);assert.equal(x.ui.visible.value,false);
 x=setup();const closed=x.ui.open();x.ui.visible.value=false;await vue.nextTick();requests.shift().resolve({data:state()});await closed;assert.equal(x.events.length,0);
 x=setup();const removed=x.ui.open();x.unmount();requests.shift().resolve({data:state()});await removed;assert.equal(x.events.length,0);
 x=setup();await open(x);const staleSave=x.ui.save(),before=x.events.length,beforeMessages=messages.length;x.unmount();requests.shift().resolve({data:state({revision:1})});await staleSave;assert.equal(x.events.length,before);assert.equal(messages.length,beforeMessages);
 const own={exports:{}};vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/ownership.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,own);
 const store={getters:{'user/me':{_id:member,role:'normal'}},state:{spider:{allList:[{_id:id,created_by:other,collaborator_ids:[member]}]}}};
 assert.equal(own.exports.canManageResource(store,store.state.spider.allList[0],'spider'),true);assert.equal(own.exports.canChangeSpiderMembers(store,store.state.spider.allList[0]),false);
 assert.equal(own.exports.canManageResource(store,{spider_id:id},'task'),true);assert.equal(own.exports.canManageResource(store,{spider_id:id},'schedule'),true);
 store.state.spider.allList[0].collaborator_ids=[];assert.equal(own.exports.canManageResource(store,{spider_id:id},'task'),false);
 store.getters['user/me']={_id:other,role:'normal'};assert.equal(own.exports.canChangeSpiderMembers(store,store.state.spider.allList[0]),true);
 console.log('PASS: real collaboration SFC/helper, grant/revoke payload, owner-only editing, conflict+reload, double-submit, failed/stale/unmounted responses, bilingual labels and task/schedule capabilities.');
})().catch(e=>{console.error(e);process.exitCode=1});
