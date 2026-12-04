// Regression for the unified task workflow. All API/store calls are mocked.
const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const vue = require('../frontend/node_modules/vue');
const ts = require('../frontend/node_modules/typescript');
const compiler = require('../frontend/node_modules/@vue/compiler-sfc');
const read = rel => fs.readFileSync(path.join(__dirname, '..', rel), 'utf8');
function load(source, resolver) {
  const ctx = {exports: {}, require: resolver};
  vm.runInNewContext(ts.transpileModule(source.replace(/import\.meta/g, '({env:{}})'), {compilerOptions: {module: ts.ModuleKind.CommonJS}}).outputText, ctx);
  return ctx.exports;
}

const routes = [], mutations = [],listOptions=[];const activeRoute={path:'/tasks'};
const store = {state:{task:vue.reactive({tableData:[],tableListFilter:[],tablePagination:{page:1,size:10}}),node:{allList:[]},spider:{allList:[]},schedule:{allList:[]}},getters: {'node/allDict': new Map(), 'spider/allDict': new Map(), 'schedule/allDict': new Map()}, commit() {}};
const progress=load(read('frontend/src/utils/taskProgress.ts'),()=>{});
const TaskProgress={name:'TaskProgress'},TaskRowActions={name:'TaskRowActions'},TaskIdentity={name:'TaskIdentity'};
const common = {
 '@/layouts/content/list/list': {default: (ns,store,options) => {listOptions.push(options);return {actionFunctions: {onHeaderChange(){}}}}},
 '@/utils/list': {setupGetAllList() {}},
 '@/utils/task': {getStatusOptions: () => []},
 '@/utils/i18n': {translate: key => key},
 '@/utils/taskPanelText':{useTaskPanelText:()=>vue.ref({phaseProgress:'当前阶段进度',spider:'爬虫'})},
 '@/utils/taskProgress':progress,
 '@/utils/visiblePoll':{provideTaskClock:()=>vue.ref(Date.now()),useVisiblePoll:()=>({refresh:async()=>{}})},
 '@/components/task/TaskProgress.vue':{default:TaskProgress},
 '@/components/task/TaskRowActions.vue':{default:TaskRowActions},
 '@/components/task/TaskIdentity.vue':{default:TaskIdentity},
};
function resolve(name) {
 if (name === 'vue') return {...vue,onBeforeUnmount(){}};
 if (name === 'vuex') return {useStore: () => store};
 if (name === 'vue-router') return {useRoute:()=>activeRoute,useRouter: () => ({push: p => routes.push(p)})};
 if (common[name]) return common[name];
 if (name === '@/constants') return new Proxy({}, {get: (_, key) => key});
 if (name.startsWith('@/components/')) return {default: () => ({priorityOptions: []})};
 throw new Error('Unexpected import: ' + name);
}
const ui = load(read('frontend/src/views/task/list/useTaskList.ts'), resolve).default();
const columns = ui.tableColumns.value,estimate=columns.find(c => c.key === 'estimated_progress');
assert.ok(estimate);assert.equal(estimate.label,'当前阶段进度');assert.notEqual(estimate.defaultHidden,true);assert.equal(estimate.hasSort,undefined);assert.equal(estimate.hasFilter,undefined);
assert.equal(columns.some(c=>c.key==='node_id'),false,'node is metadata beneath crawler, not a standalone selectable column');
const identityColumn=columns.find(c=>c.key==='spider_id');assert.equal(identityColumn.label,'爬虫');
store.getters['node/allDict'].set('node-a',{name:'master'});store.getters['spider/allDict'].set('spider-a',{name:'Fixture spider'});
const identityTask={_id:'000000000000000000000002',spider_id:'spider-a',node_id:'node-a'},identity=identityColumn.value(identityTask);assert.equal(identity.type,TaskIdentity);assert.equal(identity.props.task,identityTask);assert.equal(identity.props.nodeName,'master');assert.equal(identity.props.spiderName,'Fixture spider');identity.props.onInspect(identityTask);assert.equal(vue.toRaw(ui.peek.value),identityTask);
for(const status of ['pending','running','finished','error','cancelled']){
 const row={_id:'000000000000000000000001',status,estimated_progress:'100%',eta_seconds:123};
 const vnode=estimate.value(row);assert.equal(vnode.type,TaskProgress);assert.equal(vnode.props.task,row);assert.equal(vnode.props.compact,true);
 assert.equal(progress.projectTaskProgress(row).reported,false,'old reserved fields must not become real telemetry');
}
const row={_id:'000000000000000000000001',status:'finished'};
const actions=columns.find(c=>c.key==='actions').value(row);assert.equal(actions.type,TaskRowActions);actions.props.onInspect(row);assert.equal(ui.peek.value._id,row._id);
columns.find(c=>c.key==='stat_result_count').value(row).props.onClick();assert.equal(routes.pop(),`/tasks/${row._id}/data`);assert.equal(mutations.length,0);
assert.equal((read('frontend/src/views/task/list/useTaskList.ts').match(/useList<Task>\(/g)||[]).length,1,'one lifecycle owner');
const router = load(read('frontend/src/router/index.ts'), name => {
  if (name === 'vue-router') return {};
  if (name === '@/constants/router') return {ROUTER_ROOT_NAME_ROOT: 'Root'};
  if (name.startsWith('@/router/hooks/')) return {};
  if (name.startsWith('@/router/')) return {default: []};
  throw new Error('Unexpected import: ' + name);
});
assert.equal(router.getDefaultSidebarMenuItems().some(m => m.path === '/run-center'), false);
assert.ok(router.getDefaultSidebarMenuItems().some(m => m.path === '/tasks'));
assert.equal(router.getDefaultRoutes()[0].children.some(r => r.name === 'RunCenter'), false);
for (const rel of ['frontend/src/views/run/RunCenter.vue','core/controllers/entry_v2.go','core/controllers/progress_v2.go','tools/inspect_entry.py','core/task/progress/progress.go']) assert.equal(fs.existsSync(path.join(__dirname,'..',rel)), false);
const logFile = 'frontend/src/views/task/detail/tabs/TaskDetailTabLogs.vue';
const parsed = compiler.parse(read(logFile), {filename: logFile});
assert.equal(parsed.errors.length, 0);
assert.equal(compiler.compileTemplate({source: parsed.descriptor.template.content, filename: logFile, id: 'task-logs'}).errors.length, 0);
console.log('PASS: actual list columns render v1 progress without guessing legacy fields, inspect drawer and result navigation, one list lifecycle, removed center routes and safe log template. No real task created.');

(async()=>{
 store.dispatch=async()=>{};store.commit=(key,value)=>{if(key==='task/setTableListFilter')store.state.task.tableListFilter=value;if(key==='task/setTablePagination')store.state.task.tablePagination=value;};
 for(const [kind,key] of [['spiders','spider_id'],['nodes','node_id'],['schedules','schedule_id']]){
  activeRoute.path=`/${kind}/scope/tasks`;store.state.task.tableListFilter=[{key,op:'eq',value:'scope'},{key:'status',op:'eq',value:'error'}];
  const embedded=load(read('frontend/src/views/task/list/useTaskList.ts'),resolve).default({embedded:true});assert.equal(listOptions.at(-1).preserveListState,false);assert.equal(embedded.hasEditableFilters.value,true);await embedded.clearFilters();assert.equal(store.state.task.tableListFilter.length,1);assert.equal(store.state.task.tableListFilter[0].key,key);assert.equal(embedded.hasEditableFilters.value,false);
 }
 console.log('PASS: clearing embedded filters preserves the crawler/node/schedule scope and does not persist its pagination into the standalone task list.');
})().catch(error=>{console.error(error);process.exitCode=1});
