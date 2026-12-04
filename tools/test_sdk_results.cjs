const assert=require('node:assert/strict');
const fs=require('node:fs'), path=require('node:path'), vm=require('node:vm');
const ts=require('../frontend/node_modules/typescript');
const compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..');
const read=p=>fs.readFileSync(path.join(root,p),'utf8');
for(const file of ['frontend/src/views/data/list/ResultList.vue','frontend/src/views/task/detail/tabs/TaskDetailTabData.vue','frontend/src/views/spider/detail/tabs/SpiderDetailTabData.vue','frontend/src/views/task/detail/actions/TaskDetailActionsData.vue','frontend/src/views/spider/detail/actions/SpiderDetailActionsData.vue','frontend/src/views/spider/detail/actions/SpiderDetailActionsDataSource.vue']){
 const parsed=compiler.parse(read(file),{filename:file});assert.equal(parsed.errors.length,0);
 assert.equal(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'sdk-results'}).errors.length,0);
}
for(const [entity,scope] of [['task','task'],['spider','spider']]){
 const source=read(`frontend/src/views/${entity}/detail/tabs/${entity==='task'?'Task':'Spider'}DetailTabData.vue`);
 assert.ok(source.includes(':id="form?._id"'));assert.ok(source.includes(`scope="${scope}"`));assert.ok(!source.includes('col_id'));
}
const resultUtils={exports:{}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/result.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,resultUtils);
const hasMetadata=resultUtils.exports.hasBoundResultMetadata;
const metaId='112233445566778899aabbcc';
assert.equal(hasMetadata(undefined,{col_id:'000000000000000000000000'}),false);
assert.equal(hasMetadata({_id:metaId,name:'results'},undefined),false);
assert.equal(hasMetadata({_id:metaId,name:'other'},{col_id:metaId,col_name:'results'}),false);
assert.equal(hasMetadata({_id:metaId,name:'results'},{col_id:'000000000000000000000000',col_name:'results'}),false);
assert.equal(hasMetadata({_id:metaId,name:'results'},{col_id:metaId,col_name:'results'}),true);
for(const title of ['Task','Spider']) {
 const entity=title.toLowerCase();
 const source=read(`frontend/src/views/${entity}/detail/actions/${title}DetailActionsData.vue`);
 assert.ok(source.includes('if (!hasCollection.value) return;'));
 assert.ok(source.includes('if (hasCollection.value && !dataCollectionState.form?.fields?.length'));
 assert.ok(source.includes('v-if="hasCollection"'));
}
const sinkLabel=read('frontend/src/views/spider/detail/actions/SpiderDetailActionsDataSource.vue');
assert.ok(sinkLabel.includes('默认 MongoDB'));
assert.ok(sinkLabel.includes('修改保存位置') && sinkLabel.includes('/data-source/${selected.value}')); 
const requests=[];const commits=[];let deferred;
const context={exports:{},require(name){
 if(name==='@/utils/store')return {getDefaultStoreActions:()=>({}),getDefaultStoreGetters:()=>({}),getDefaultStoreMutations:()=>({}),getDefaultStoreState:()=>({})};
 if(name==='@/utils/pagination')return {getDefaultPagination:()=>({page:1,size:10})};
 if(name==='@/utils/result')return {getFieldsFromData:()=>[]};
 if(name==='@/services/request')return {default:()=>({getList:async(url,params)=>{requests.push(url);if(params.delay)return await new Promise(resolve=>deferred=resolve);return {data:[{title:url}],total:1};}})};
 throw new Error(name);
}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/store/modules/dataCollection.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);
const store=context.exports.default;const action=store.actions.getResultData;
(async()=>{
 const ctx={commit:(...args)=>commits.push(args)};
 for(const [scope,url] of [['task','/tasks/id/data'],['spider','/spiders/id/data'],[undefined,'/results/id']]){
  await action(ctx,{id:'id',scope,params:{page:1,size:10}});assert.equal(requests.at(-1),url);assert.equal(commits.at(-1)[1].total,1);
 }
 const before=commits.length;
 const stale=action(ctx,{id:'old',scope:'task',params:{delay:true}});
 await action(ctx,{id:'new',scope:'task',params:{}});
 deferred({data:[{title:'old'}],total:1});await stale;
 assert.equal(commits.length,before+1);assert.equal(commits.at(-1)[1].data[0].title,'/tasks/new/data');
 const pending=action(ctx,{id:'unmounted',scope:'task',params:{delay:true}});
 store.mutations.resetResultTableData(store.state);deferred({data:[{title:'stale'}],total:1});await pending;
 assert.equal(commits.length,before+1);
 console.log('SDK result UI: 6 templates, default-sink label, bound-metadata guards, task/spider endpoints, pagination and stale-response isolation passed');
})().catch(e=>{console.error(e);process.exitCode=1});
