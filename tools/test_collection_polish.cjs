// Exercise the real dialogs and collection page with injected, isolated APIs.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
function load(source,imports={},globals={}){const c={exports:{},setTimeout,clearTimeout,...globals,require(n){if(n==='@/components/dialog/useDialogDismiss')return require('./dialog_test_adapter.cjs');if(n in imports)return imports[n];throw Error('Unexpected import '+n);}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,c);return c.exports;}
const scripts={};
for(const file of ['components/project/CreateEditProjectDialog.vue','components/project/ProjectForm.vue','components/collection/CollectionNode.vue','components/collection/CollectionCanvas.vue','views/collection/CollectionView.vue']){
 const filename='frontend/src/'+file,{descriptor:d,errors}=sfc.parse(read(filename),{filename});assert.deepEqual(errors,[]);
 scripts[file]=sfc.compileScript(d,{id:'collection-polish'}).content;
 assert.deepEqual(sfc.compileTemplate({source:d.template.content,filename,id:'collection-polish'}).errors,[]);
 for(const style of d.styles)assert.deepEqual(sfc.compileStyle({source:style.content,filename,id:'collection-polish',scoped:style.scoped,preprocessLang:style.lang}).errors,[]);
}
const zh=load(read('frontend/src/i18n/lang/zh/modern-ui.ts')).default,en=load(read('frontend/src/i18n/lang/en/modern-ui.ts')).default;
for(const key of Object.keys(zh).filter(k=>k.startsWith('project')))assert.ok(en[key],key);
const t=k=>zh[k.replace('modernUi.','')]||k;
const settle=async()=>{await vue.nextTick();await new Promise(setImmediate);};
const id=n=>n.toString(16).padStart(24,'0');
(async()=>{
 const provided={},calls=[],mounted=[],unmounted=[],listeners=new Map();let finish;
 const project={createEditDialogVisible:vue.ref(true),createEditDialogTabName:vue.ref('single'),activeDialogKey:vue.ref('create'),isSelectiveForm:vue.ref(false),confirmLoading:vue.ref(false),confirmDisabled:vue.ref(false),formRules:{name:'existing rules'},actionFunctions:{onClose:()=>calls.push('close'),onTabChange:v=>{project.createEditDialogTabName.value=v;},onConfirm:()=>{calls.push('confirm');return new Promise(r=>finish=r);}}};
 const document={activeElement:null,addEventListener:(k,f)=>listeners.set(k,f),removeEventListener:k=>listeners.delete(k)};
 const first={getClientRects:()=>[1],focus(){document.activeElement=this;}},last={getClientRects:()=>[1],focus(){document.activeElement=this;}};
 const host={contains:()=>true,querySelector:()=>first,querySelectorAll:()=>[first,last]};
 const dialog=load(scripts['components/project/CreateEditProjectDialog.vue'],{vue:{...vue,provide:(k,v)=>provided[k]=v,onMounted:f=>mounted.push(f),onBeforeUnmount:f=>unmounted.push(f)},vuex:{useStore:()=>({})},'vue-i18n':{useI18n:()=>({t})},'@/components/project/project':{default:()=>project}},{document}).default;
 const scope=vue.effectScope(),api=scope.run(()=>dialog.setup());api.heading.value={closest:()=>host};
 assert.equal(api.title.value,'新建项目');assert.equal(provided['action-functions'],project.actionFunctions);assert.equal(provided['form-rules'],project.formRules);
 api.tabName.value='batch';assert.equal(project.createEditDialogTabName.value,'batch');project.activeDialogKey.value='edit';assert.equal(api.title.value,'编辑项目');project.isSelectiveForm.value=true;assert.equal(api.title.value,'批量编辑项目');
 api.focusForm();assert.equal(document.activeElement,first);mounted[0]();let wraps=0;
 document.activeElement=last;listeners.get('keydown')({key:'Tab',target:{},shiftKey:false,stopImmediatePropagation(){},preventDefault(){wraps++;}});assert.equal(document.activeElement,first);assert.equal(wraps,1);
 const p=api.confirm();assert.equal(api.busy.value,true);await api.confirm();api.closeDialog();api.tabName.value='single';assert.equal(project.createEditDialogTabName.value,'batch');assert.deepEqual(calls,['confirm']);finish();await p;assert.equal(api.busy.value,false);
 project.confirmDisabled.value=true;await api.confirm();assert.equal(calls.length,1);project.confirmDisabled.value=false;
 project.actionFunctions.onConfirm=async()=>{throw Error('isolated disconnect');};await api.confirm();assert.equal(api.submitError.value,true);assert.equal(project.createEditDialogVisible.value,true);assert.equal(api.busy.value,false);
 api.closeDialog();assert.equal(calls.at(-1),'close');unmounted[0]();scope.stop();assert.equal(listeners.size,0);
 console.log('PASS: real project dialog preserves single/batch/edit actions, localized titles, keyboard focus, error retention and immediate duplicate-submit/close/tab guards.');

 // Real shared form action: invalid name must not create; single and batch use their original services.
 let valid=false;const writes=[],state=vue.reactive({form:{name:'Example'},formList:[{name:'First'},{name:'Second'}],activeDialogKey:'create',createEditDialogTabName:'single',isSelectiveForm:false,selectedFormFields:[],readonlyFormFields:[],allList:[],newFormFn:()=>({})});
 const formStore={state:{project:state},getters:{},commit(k,v){if(k.endsWith('/hideDialog'))state.activeDialogKey='';if(k.endsWith('/setConfirmLoading'))state.confirmLoading=v;}};
 Object.defineProperties(formStore.getters,{'project/isBatchForm':{get:()=>state.createEditDialogTabName==='batch'},'project/formListIds':{get:()=>['one','two']}});
 const formRef=vue.ref({validate:async()=>valid});
 const useForm=load(read('frontend/src/components/form/useForm.ts'),{vue:{...vue,provide(){}},'@/components/form/formTable':{default:()=>({})},'@/utils/mongo':{},'@/utils/i18n':{translate:k=>k},'@/admin/umeng':{sendEvent(){}}}).useForm;
 const form=useForm('project',formStore,{getList:async()=>{},create:async data=>{writes.push(['single',data.name]);return{};},createList:async rows=>{writes.push(['batch',rows.map(x=>x.name)]);return{};}},{formRef,formTableFieldRefsMap:vue.ref(new Map())});
 await form.actionFunctions.onConfirm();assert.equal(writes.length,0);valid=true;await form.actionFunctions.onConfirm();assert.deepEqual(writes,[['single','Example']]);
 state.activeDialogKey='create';state.createEditDialogTabName='batch';await form.actionFunctions.onConfirm();assert.deepEqual(writes.at(-1),['batch',['First','Second']]);
 console.log('PASS: actual shared validation rejects invalid single forms and preserves original single/batch project service calls.');
 const projectState={allList:[],activeDialogKey:'create',isSelectiveForm:false};
 const projectModel=load(read('frontend/src/components/project/project.ts'),{vue,'@/utils/array':{isDuplicated:()=>false},'@/components/form/useForm':{default:()=>({})},'@/services/project/projectService':{default:()=>({})},'@/utils/form':{getDefaultFormComponentData:()=>({})},'@/constants/form':{},'@/utils/i18n':{translate:t}}).default({state:{project:projectState}});
 const Validator=require('../frontend/node_modules/async-validator').default;
 for(const value of [undefined,'','   '])await assert.rejects(new Validator({name:projectModel.formRules.name}).validate({name:value}),e=>e.errors[0].message==='请输入项目名称');
 projectState.activeDialogKey='edit';projectState.isSelectiveForm=true;await new Validator({name:[projectModel.formRules.name,{required:false}]}).validate({});
 projectState.isSelectiveForm=false;await assert.rejects(new Validator({name:projectModel.formRules.name}).validate({}));
 console.log('PASS: localized blank/whitespace name validation preserves description-only batch edits with omitted names.');

 const geometry=load(read('frontend/src/utils/collectionGraph.ts')),reader=load(read('frontend/src/services/collectionView.ts'),{'@/utils/collectionGraph':geometry});
 const locale=vue.ref('zh'),text=load(read('frontend/src/utils/collectionViewText.ts'),{vue,'vue-i18n':{useI18n:()=>({locale})}});
 const requests=[],commits=[],dispatches=[],cleanup=[],errors=[];let allow=true,manage=true,fetchGate,failRead=false;
 const crawler={_id:id(200),name:'Crawler',project_id:id(100),cmd:'python -u main.py',can_manage:true};
 const store={state:vue.reactive({layout:{actionVisibleFn:()=>allow},project:{activeDialogKey:''},spider:{activeDialogKey:'',form:{}}}),getters:{},commit(k,v){commits.push([k,v]);if(k==='spider/setForm')this.state.spider.form=v;if(k==='spider/showDialog')this.state.spider.activeDialogKey=v;},dispatch:async k=>dispatches.push(k)};
 const get=async(url,params)=>{requests.push({method:'GET',url});if(url==='/tasks')return{data:[{_id:id(500),spider_id:crawler._id,status:'finished'}],total:1};if(fetchGate)await fetchGate;if(failRead)throw Error('isolated read failure');return{data:crawler};};
 const imports={vue:{...vue,onMounted(){},onBeforeUnmount:f=>cleanup.push(f)},vuex:{useStore:()=>store},'element-plus':{ElMessageBox:{},ElMessage:{error:m=>errors.push(m)}},'@/services/request':{default:()=>({get})},'@/services/collectionView':reader,'@/utils/collectionGraph':geometry,'@/utils/collectionViewText':text,'@/utils/ownership':{canManageResource:()=>manage},'@/utils/visiblePoll':{provideTaskClock(){},useVisiblePoll:()=>({refresh:async()=>{}})}};
 for(const n of ['@/components/icon/UiIcon.vue','@/components/collection/CollectionCanvas.vue','@/components/project/CreateEditProjectDialog.vue','@/components/spider/RunSpiderDialog.vue','@/components/task/TaskRowActions.vue','@/components/task/TaskOperationNotice.vue'])imports[n]={default:{}};
 const page=load(scripts['views/collection/CollectionView.vue'],imports,{localStorage:{getItem:()=>null,setItem(){}}}).default;
 const pageScope=vue.effectScope(),ui=pageScope.run(()=>page.setup({}, {expose(){}}));ui.state.projects=[{_id:id(100),name:'Project'}];ui.state.spiders=[crawler];ui.state.loaded=true;ui.collapsed.value.add(geometry.spiderKey(crawler._id));
 await ui.toggle(geometry.spiderKey(crawler._id));assert.equal(ui.state.tasks[crawler._id].rows[0]._id,id(500));assert.equal(commits.length,0);assert.equal(dispatches.length,0);assert.ok(requests.every(r=>r.method==='GET'));
 assert.equal(text.collectionZh.run,'新建任务');assert.equal(text.collectionZh.expandTasks,'展开已有任务');
 let release;fetchGate=new Promise(r=>release=r);const opening=ui.runSpider(crawler);await ui.runSpider(crawler);assert.equal(requests.filter(x=>x.url===`/spiders/${crawler._id}`).length,1);release();await opening;fetchGate=null;
 assert.equal(ui.openingRun.value,false);assert.equal(store.state.spider.activeDialogKey,'run');assert.equal(store.state.spider.form.cmd,'python -u main.py');assert.deepEqual(dispatches,['node/getAllList']);assert.ok(!dispatches.includes('spider/runById'));
 const count=requests.length;allow=false;await ui.runSpider(crawler);assert.equal(requests.length,count);allow=true;manage=false;await ui.runSpider(crawler);assert.equal(requests.length,count);manage=true;failRead=true;await ui.runSpider(crawler);assert.equal(ui.openingRun.value,false);assert.equal(errors.at(-1),'无法读取爬虫配置，请重试。');
 cleanup.forEach(f=>f());pageScope.stop();await settle();
 console.log('PASS: real graph toggle only reads existing tasks; New task refreshes config and opens run settings, never submits. Duplicate/open-failure/permission guards hold.');
 assert.ok(read('frontend/src/components/collection/CollectionNode.vue').includes("'chevron-down':'chevron-right'"));
 console.log('Collection polish regressions: all passed.');
})().catch(e=>{console.error(e);process.exitCode=1;});
