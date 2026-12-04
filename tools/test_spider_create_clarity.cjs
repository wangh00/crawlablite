// Real helpers/SFCs only. No server requests, SDK writes or actual crawlers.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const pinyin=require('../frontend/node_modules/pinyin');
function load(source,imports={}){const context={exports:{},require(name){if(name==='@/components/dialog/useDialogDismiss'||name==='./useDialogDismiss')return require('./dialog_test_adapter.cjs');if(name in imports)return imports[name];throw Error('Unexpected import: '+name);}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const mongo=load(read('frontend/src/utils/mongo.ts'));
const imports={vue,pinyin:{default:pinyin,STYLE_NORMAL:pinyin.STYLE_NORMAL},'@/utils/mongo':mongo};
const helpers=load(read('frontend/src/utils/spiderCreate.ts'),imports);
for(const name of ['',undefined,'中文采集','A / B $ ?','😀','a'.repeat(500)]){const value=helpers.suggestedResultName(name);assert.match(value,/^results_[a-z0-9_]+$/);assert.ok(value.length<=63);}
const form=vue.ref({name:'新闻采集',cmd:'python -u main.py',param:'--limit 7',priority:5,mode:'random',node_ids:['a'],node_tags:['x']}),enabled=vue.ref(true),scope=vue.effectScope();
const ui=scope.run(()=>helpers.useSpiderCreateDraft(form,enabled));
const fixed=()=>JSON.stringify({cmd:form.value.cmd,param:form.value.param,priority:form.value.priority,mode:form.value.mode,node_ids:form.value.node_ids,node_tags:form.value.node_tags});
const original=fixed();assert.equal(ui.collectionInput.value,'');assert.equal(form.value.col_name,'results_xin_wen_cai_ji');
form.value.name='新闻采集新版';assert.equal(form.value.col_name,'results_xin_wen_cai_ji_xin_ban');
ui.onCollectionInput('results_news_custom');form.value.name='再次改名';assert.equal(form.value.col_name,'results_news_custom');assert.equal(fixed(),original);
ui.onCollectionSelect({_id:'meta-id',value:'existing_rows'});assert.equal(form.value.col_id,'meta-id');form.value.name='new name';assert.equal(form.value.col_name,'existing_rows');assert.equal(form.value.col_id,'meta-id');
ui.onCollectionInput('');assert.equal(form.value.col_name,helpers.suggestedResultName(form.value.name));assert.equal(form.value.col_id,undefined);
ui.onCollectionInput(' custom_rows ');assert.equal(form.value.col_name,'custom_rows');ui.useGeneratedName();assert.equal(ui.collectionInput.value,'');assert.equal(form.value.col_name,helpers.suggestedResultName(form.value.name));
enabled.value=false;form.value={name:'Closed draft'};const inactive=JSON.stringify(form.value);ui.onCollectionInput('late');ui.onCollectionSelect({_id:'late',value:'late'});ui.useGeneratedName();assert.equal(JSON.stringify(form.value),inactive);
enabled.value=true;assert.equal(ui.collectionInput.value,'');assert.equal(form.value.col_name,'results_closed_draft');
form.value={name:'Saved draft',col_name:'manual_saved'};form.value.name='Renamed draft';assert.equal(form.value.col_name,'manual_saved');scope.stop();form.value.name='Stopped';assert.equal(form.value.col_name,'manual_saved');
for(const file of ['CreateEditSpiderDialog','SpiderCreateForm','SpiderForm','RunSpiderDialog','RunPresetPanel','ArgparseHintsPanel','ResultStorageNotice']){
 const rel='frontend/src/components/spider/'+file+'.vue',parsed=compiler.parse(read(rel),{filename:rel});assert.deepEqual(parsed.errors,[]);assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:rel,id:'create-clarity'}).errors,[]);if(parsed.descriptor.scriptSetup)compiler.compileScript(parsed.descriptor,{id:'create-clarity'});
}
const create=read('frontend/src/components/spider/SpiderCreateForm.vue');
assert.ok(!create.includes('v-html'));assert.ok(!create.includes('prop="col_name"'));assert.ok(create.includes('generatedName'));assert.ok(create.includes('@submit.prevent'));
const ids=[...create.matchAll(/\bid="([^"]+)"/g)].map(m=>m[1]);assert.equal(new Set(ids).size,ids.length,'Duplicate form ids');
const dialog=compiler.parse(read('frontend/src/components/spider/CreateEditSpiderDialog.vue')).descriptor.script.content;
let release,calls=0,closes=0,fail=false;const errors=[];
const state={activeDialogKey:vue.ref('create'),createEditDialogTabName:vue.ref('single'),actionFunctions:{async onConfirm(){calls++;if(fail)throw Error('private upstream detail');await new Promise(r=>release=r);},onClose(){closes++;}}};
const component=load(dialog,{vue,vuex:{useStore:()=>({})},'vue-i18n':{useI18n:()=>({t:k=>k})},'element-plus':{ElMessage:{error:m=>errors.push(m)}},'@/components/spider/spider':{default:()=>state},'@/utils/spiderCreate':helpers,'./SpiderCreateForm.vue':{}}).default;
(async()=>{
 const snapshot=value=>JSON.stringify(helpers.editableSpiderCreateDraft(value));
 assert.equal(snapshot({mode:'random'}),snapshot({mode:'random',col_name:'results_crawler'}));
 assert.notEqual(snapshot({}),snapshot({col_name:'custom_result'}));
 assert.notEqual(snapshot({}),snapshot({col_name:'results_crawler',col_id:'000000000000000000000001'}));
 const batchScript=compiler.parse(read('frontend/src/components/dialog/CreateEditDialog.vue')).descriptor.script.content;
 const batch=load(batchScript,{vue:{...vue,provide(){}},'vue-i18n':{useI18n:()=>({t:k=>k})},'./CreateDialogContentBatch.vue':{},'./Dialog.vue':{},'@/utils/func':{emptyArrayFunc:()=>[],emptyObjectFunc:()=>({})},'@/admin/umeng':{sendEvent(){}}}).default;
 assert.equal(batch.setup({tabName:'batch',actionFunctions:{},formRules:[]},{}).internalTabName.value,'batch');
 const x=component.setup();assert.equal(x.singleCreate.value,true);state.createEditDialogTabName.value='batch';assert.equal(x.singleCreate.value,false);state.createEditDialogTabName.value='single';
 const pending=x.confirmCreate();assert.equal(x.creating.value,true);await x.confirmCreate();x.dismissCreate();assert.equal(calls,1);assert.equal(closes,0);release();await pending;x.dismissCreate();assert.equal(closes,1);
 fail=true;await x.confirmCreate();assert.equal(x.creating.value,false);assert.deepEqual(errors,['modernUi.createFailed']);
 // Existing crawler targets and manual overrides also remain safe in the legacy editor.
 const legacyForm=vue.ref({_id:'000000000000000000000001',name:'Before',col_name:'keep_this'}),legacy=compiler.parse(read('frontend/src/components/spider/SpiderForm.vue')).descriptor.script.content;
 load(legacy,{...imports,vuex:{useStore:()=>({})},'vue-i18n':{useI18n:()=>({t:k=>k})},'@/components/spider/spider':{default:()=>({form:legacyForm})},'@/components/node/node':{default:()=>({})},'@/components/project/project':{default:()=>({})},'@/components/task/task':{default:()=>({})},'@/views/spider/detail/useSpiderDetail':{default:()=>({activeId:vue.ref('')})},'@/constants/task':{}}).default.setup();
 legacyForm.value.name='After';await vue.nextTick();assert.equal(legacyForm.value.col_name,'keep_this');
 const run=read('frontend/src/components/spider/RunSpiderDialog.vue');assert.ok(run.indexOf('<result-storage-notice')>run.indexOf('id="run-advanced-options"'));assert.ok(run.includes('run-optional-tool'));assert.ok(run.includes('embedded'));assert.ok(run.includes("t('modernUi.startRun')"));
 for(const p of ['frontend/src/components/spider/ResultStorageNotice.vue','frontend/src/i18n/lang/zh/modern-ui.ts'])assert.ok(!read(p).includes('平台 SDK 预设目标'));
 const result=read('frontend/src/views/data/list/CursorResultList.vue');assert.ok(result.includes('<details v-if="canDelete || policy?.can_clear || policy?.can_drop"'));assert.ok(result.includes('result-readonly-note'));
 console.log('PASS: real create naming/optional draft and SFCs; safe automatic names, manual/selected target survives renames, blank restores default, no inactive/late writes, unique ids, default run fields unchanged, batch route retained, validation hook and guarded create, plain storage labels, secondary run tools/result maintenance.');
})().catch(e=>{console.error(e);process.exitCode=1;});
