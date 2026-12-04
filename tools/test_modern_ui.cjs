// Regression tests use real component scripts/helpers, but never a network or browser token.
const assert=require('node:assert/strict'), fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const ts=require('../frontend/node_modules/typescript'),vue=require('../frontend/node_modules/vue'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
function load(source,imports={}){
 const context={exports:{},Error,require(name){if(name==='@/components/dialog/useDialogDismiss')return require('./dialog_test_adapter.cjs');if(name in imports)return imports[name];throw Error('Unexpected dependency: '+name)}};
 vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);return context.exports;
}
for(const file of ['frontend/src/views/spider/list/SpiderList.vue','frontend/src/components/spider/RunSpiderDialog.vue','frontend/src/layouts/NormalLayout.vue','frontend/src/layouts/components/Header.vue','frontend/src/components/button/Button.vue']){
 const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
 const compiled=compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'modern-ui'});assert.deepEqual(compiled.errors,[],file);
}
const zh=load(read('frontend/src/i18n/lang/zh/modern-ui.ts')).default,en=load(read('frontend/src/i18n/lang/en/modern-ui.ts')).default;
assert.deepEqual(Object.keys(zh),Object.keys(en));
const t=(key,vars={})=>{const s=key.startsWith('modernUi.')?zh[key.slice(9)]||key:key;return Object.entries(vars).reduce((v,[k,x])=>v.replace('{'+k+'}',String(x)),s)};
const script=compiler.parse(read('frontend/src/components/spider/RunSpiderDialog.vue')).descriptor.script.content;
const store={state:{spider:vue.reactive({activeDialogKey:undefined}),ds:{allList:[]},dataCollection:{allList:[]}},commits:[],calls:[],commit(key){this.commits.push(key)},async dispatch(key,data){this.calls.push({key,data:JSON.parse(JSON.stringify(data??null))});}};
const form=vue.ref({_id:'000000000000000000000001',name:'<img src=x onerror=alert(1)>',cmd:'python -u main.py',param:'--limit 5',priority:7,mode:'random',node_ids:['node-a'],node_tags:[],col_name:'items',data_source_id:'000000000000000000000000'});
const events=[],errors=[],before=[];
const component=load(script,{
 vue:{...vue,onBeforeMount:fn=>before.push(fn)},vuex:{useStore:()=>store},'vue-i18n':{useI18n:()=>({t})},
 '@/components/spider/spider':{default:()=>({form,modeOptions:vue.ref([])})},'@/components/node/node':{default:()=>({allListSelectOptions:vue.ref([]),allTags:vue.ref([])})},
 '@/components/task/task':{default:()=>({priorityOptions:vue.ref([])})},'@/constants/task':{TASK_MODE_RANDOM:'random',TASK_MODE_SELECTED_NODE_TAGS:'selected-node-tags',TASK_MODE_SELECTED_NODES:'selected-nodes'},
 'element-plus':{ElMessage:{success:async s=>events.push(s),error:s=>errors.push(s)}},'@/admin/umeng':{sendEvent(){}},'./RunPresetPanel.vue':{},'./ArgparseHintsPanel.vue':{},'./ResultStorageNotice.vue':{},
 '@/utils/runResults':load(read('frontend/src/utils/runResults.ts')),
 '@/utils/mongo':load(read('frontend/src/utils/mongo.ts')),'@element-plus/icons':{},
}).default;
(async()=>{
 const x=component.setup();before.forEach(fn=>fn());
 assert.deepEqual(JSON.parse(JSON.stringify(x.options.value)),{mode:'random',cmd:'python -u main.py',param:'--limit 5',priority:7,use_args:false,args:[],timeout_seconds:0,node_ids:['node-a'],node_tags:[]});
 assert.equal(x.resultTarget.value,'默认 MongoDB / items');
 x.formRef.value={validate:()=>Promise.reject({cmd:[{message:'required'}]})};await x.onConfirm();assert.equal(store.calls.length,0);assert.equal(x.submitting.value,false);
 x.patchParameters({use_args:true,args:['--title','中文 空格','','😀'],timeout_seconds:900});
 x.formRef.value={validate:async()=>true};
 let release;store.dispatch=async(key,data)=>{store.calls.push({key,data:JSON.parse(JSON.stringify(data??null))});if(key==='spider/runById')await new Promise(r=>release=r);};
 const pending=x.onConfirm();await new Promise(setImmediate);assert.equal(x.submitting.value,true);const commitsBeforeClose=store.commits.length;x.onClose();assert.equal(store.commits.length,commitsBeforeClose,'busy dialog must not close');await x.onConfirm();assert.equal(store.calls.filter(c=>c.key==='spider/runById').length,1);release();await pending;
 const run=store.calls.find(c=>c.key==='spider/runById');assert.equal(run.data.id,form.value._id);assert.deepEqual(run.data.options.args,['--title','中文 空格','','😀']);assert.equal(run.data.options.timeout_seconds,900);assert.equal(run.data.options.use_args,true);assert.equal(x.submitting.value,false);assert.ok(store.commits.includes('spider/hideDialog'));assert.equal(events[0],'components.spider.message.success.scheduleTask');
 x.onClose();assert.equal(store.commits.at(-1),'spider/hideDialog');
 // Existing real frontend permission helper still rejects member operations on another owner's crawler.
 const own=load(read('frontend/src/utils/ownership.ts'));const member={getters:{'user/me':{_id:'alpha',role:'member'}},state:{spider:{allList:[]}}};
 assert.equal(own.canManageResource(member,{created_by:'alpha'},'spider'),true);assert.equal(own.canManageResource(member,{created_by:'beta'},'spider'),false);assert.equal(own.isMutatingAction('run'),true);assert.equal(own.isMutatingAction('view'),false);
 const list=read('frontend/src/views/spider/list/useSpiderList.ts');for(const name of ['run-btn','view-btn','upload-files-btn','view-data-btn','delete-btn'])assert.ok(list.includes("className: '"+name+"'"));assert.ok(list.includes('onClick: deleteByIdConfirm'));assert.ok(list.includes('StorageScanButton'));
 for(const p of ['frontend/src/main.ts','frontend/src/package/create-app.ts','frontend/src/views/spider/list/SpiderList.vue','frontend/src/components/spider/RunSpiderDialog.vue','frontend/src/styles/modern.scss'])for(const forbidden of ['createPreviewFixture','RunPreviewDialog','target_label','原版对照','preview-user','现代风格预览'])assert.equal(read(p).includes(forbidden),false,p+': '+forbidden);
 assert.equal(compiler.parse(read('frontend/src/components/spider/RunSpiderDialog.vue')).descriptor.template.content.includes('v-html'),false);
 console.log('PASS: real modern UI templates, bilingual labels, unchanged defaults/runById payload, argv/timeout, validation, double-submit guard, real actions/ownership, result destination, and no mock/old-style switch in production entry.');
})().catch(e=>{console.error(e);process.exitCode=1});
