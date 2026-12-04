// Browsing is public to signed-in UI members; control and payloads are not.
const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=n=>fs.readFileSync(path.join(root,n),'utf8');
function load(n,imports={}){const c={exports:{},setTimeout,clearTimeout,require:x=>{if(x in imports)return imports[x];throw Error('Unexpected import '+x);}};vm.runInNewContext(ts.transpileModule(read(n),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,c);return c.exports;}
const ownership=load('frontend/src/utils/ownership.ts'),graph=load('frontend/src/utils/collectionGraph.ts'),reader=load('frontend/src/services/collectionView.ts',{'@/utils/collectionGraph':graph});
const id=n=>n.toString(16).padStart(24,'0');let me={_id:id(2),role:'normal'};
const calls=[],store={state:{spider:{tablePagination:{page:3,size:10}}},getters:{get 'user/me'(){return me;},'project/allDict':new Map()},commit(n,p){calls.push({n,p});if(n==='spider/setManagementScope')store.state.spider.managementScope=p;if(n==='spider/setTablePagination')store.state.spider.tablePagination=p;},async dispatch(n){calls.push({n});}};
const own={_id:id(101),name:'我的爬虫',created_by:id(2),can_manage:true,cmd:'python main.py'},shared={...own,_id:id(102),name:'共同管理',created_by:id(1),collaborator_ids:[id(2)]},other={...own,_id:id(103),name:'其他爬虫',created_by:id(3),can_manage:false};
const imports={vue,'vue-router':{useRouter:()=>({push(){throw Error('No unexpected navigation');}})},vuex:{useStore:()=>store},'@/utils/ownership':ownership,'@/layouts/content/list/list':{default:(ns,s,opts)=>({actionFunctions:{deleteByIdConfirm(){}},...opts})},'@/components/project/project':{default:()=>({allListSelectOptions:vue.ref([])})},'@/utils/list':{setupListComponent:(ns,s,p)=>{assert.ok(!p.includes('dataCollection'));},onListFilterChangeByKey:()=>()=>{}},'@/utils/i18n':{translate:x=>x},'@/admin/umeng':{sendEvent(){}},'@/utils/runResults':load('frontend/src/utils/runResults.ts')};
const missingVue={};for(const line of read('frontend/src/views/spider/list/useSpiderList.ts').matchAll(/from '([^']+\.vue)'/g))imports[line[1]]={default:missingVue};
imports['@/constants/table']={TABLE_COLUMN_NAME_ACTIONS:'actions'};imports['@/constants']=new Proxy({},{get:(o,k)=>String(k)});
const list=load('frontend/src/views/spider/list/useSpiderList.ts',imports).default(),cols=list.tableColumns.value;
for(const row of [own,shared]){assert.ok(list.canManage(row));assert.equal(cols.find(c=>c.key==='actions').buttons(row).length,5);}
assert.equal(list.canManage(other),false);assert.equal(cols.find(c=>c.key==='actions').buttons(other).length,0);
const title=cols.find(c=>c.key==='name').value(other).children[0].children;
assert.equal(title[0].type,'span');assert.equal(title[0].props.role,'img');assert.equal(title[0].props['aria-label'],'modernUi.spiderUnmanaged');assert.equal(title[0].props.class.includes('is-manageable'),false);
assert.equal(title[1].type,'span');assert.equal(title[2],null);assert.equal(title[3].type,missingVue,'read-only roster is still present');
for(const row of [own,shared]){const dot=cols.find(c=>c.key==='name').value(row).children[0].children[0];assert.equal(dot.props.class.includes('is-manageable'),true);assert.equal(dot.props['aria-label'],'modernUi.spiderManaged');}
assert.equal(cols.find(c=>c.key==='results').value(other).type,'span');
const entry=cols.find(c=>c.key==='cmd');assert.equal(entry.value(other).type,'code');assert.equal(entry.value(other).children,other.cmd);
const escaped=entry.value({...other,cmd:'<img src=x onerror=alert(1)>'});assert.equal(escaped.props.innerHTML,undefined);assert.equal(escaped.children,'<img src=x onerror=alert(1)>');
const before=JSON.stringify(other);assert.equal(ownership.canChangeSpiderMembers(store,other),false);assert.equal(JSON.stringify(other),before);
(async()=>{
 await list.changeManagementScope('managed');assert.equal(store.state.spider.tablePagination.page,1);assert.equal(store.state.spider.managementScope,'managed');assert.ok(calls.some(c=>c.n==='spider/getList'));
 await list.changeManagementScope('unmanaged');assert.equal(store.state.spider.managementScope,'unmanaged');await list.changeManagementScope('all');assert.equal(store.state.spider.managementScope,undefined);
 me={_id:id(9),role:'admin'};assert.equal(list.canManage(other),true);me={_id:id(2),role:'normal'};
 // Legitimate nil Go slices are empty, but malformed nonempty responses fail.
 const state=vue.reactive(reader.createCollectionState()),r=new reader.CollectionReader(async()=>({data:null,total:0}),state);await r.refresh();assert.equal(state.loaded,true);assert.equal(state.error,false);assert.equal(state.spiders.length,0);
 const bad=vue.reactive(reader.createCollectionState());await new reader.CollectionReader(async()=>({data:null,total:2}),bad).refresh();assert.equal(bad.error,true);assert.equal(bad.loaded,false);
 // Never request tasks for a catalog-only spider, including background polls.
 const locked=vue.reactive(reader.createCollectionState());locked.spiders=[other];let requests=0;const r2=new reader.CollectionReader(async()=>{requests++;return{data:[],total:0}},locked);await r2.readTasks(other._id);await r2.refreshTasks([other._id],true);assert.equal(requests,0);assert.equal(Object.keys(locked.tasks).length,0);
 // Revocation drops cached tasks and rejects a previously admitted late read.
 const live=vue.reactive(reader.createCollectionState());live.spiders=[{...own}];let finish;const pending=new Promise(resolve=>finish=resolve);const r3=new reader.CollectionReader(async url=>url==='/tasks'?pending:{data:url==='/spiders'?[{...own,can_manage:false}]:[],total:url==='/spiders'?1:0},live);
 const task=r3.readTasks(own._id);await r3.refresh();assert.equal(live.tasks[own._id],undefined);finish({data:[{_id:id(300),spider_id:own._id}],total:1});await task;assert.equal(live.tasks[own._id],undefined);
 const g=graph.buildCollectionGraph([], [other], {[other._id]:{rows:[{_id:id(300),spider_id:other._id}],total:1,loaded:true}},new Set(),{},'独立爬虫','项目');assert.equal(g.nodes.filter(n=>n.task).length,0);assert.equal(g.nodes.find(n=>n.spider).expanded,false);
 for(const file of ['views/spider/list/SpiderList.vue','components/collection/CollectionNode.vue','views/collection/CollectionView.vue']){const name='frontend/src/'+file,{descriptor:d,errors}=sfc.parse(read(name),{filename:name});assert.deepEqual(errors,[]);assert.deepEqual(sfc.compileTemplate({source:d.template.content,filename:name,id:'member-catalog'}).errors,[]);}
 assert.ok(!read('frontend/src/views/collection/CollectionView.vue').includes("['node','ds','dataCollection']"));assert.match(read('frontend/src/views/spider/list/SpiderList.vue'),/:selectable-function="canManage"/);
 const page=read('frontend/src/views/spider/list/SpiderList.vue');assert.match(page,/<el-select id="spider-management-scope"/);assert.ok(!page.includes('<select '));assert.match(page,/@change="changeManagementScope"/);assert.match(page,/:model-value="managementScope"/);
 console.log('PASS: member catalog ownership, empty actions/links, visible roster, server filter/reset, nil lists, forbidden task-read avoidance and revocation races.');
})().catch(e=>{console.error(e);process.exitCode=1;});
