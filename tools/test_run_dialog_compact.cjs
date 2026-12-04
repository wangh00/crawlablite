// Real preset SFC/helpers; isolated HTTP, no browser token, database or crawler execution.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=f=>fs.readFileSync(path.join(root,f),'utf8'),clone=x=>JSON.parse(JSON.stringify(x));
function compile(file){const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'compact-run'}).errors,[]);assert.ok(!parsed.descriptor.template.content.includes('v-html'));return parsed}
const presetFile='frontend/src/components/spider/RunPresetPanel.vue',desc=compile(presetFile);
const dialog=compile('frontend/src/components/spider/RunSpiderDialog.vue'),hints=compile('frontend/src/components/spider/ArgparseHintsPanel.vue');
const helpers={exports:{}};vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/runPreset.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,helpers);
const requests=[],mounted=[],unmounted=[],messages=[],confirmations=[],locale=vue.ref('zh');let confirm=true;
const context={exports:{},Error,require(name){
 if(name==='vue')return {...vue,onMounted:fn=>mounted.push(fn),onBeforeUnmount:fn=>unmounted.push(fn)};
 if(name==='vue-i18n')return {useI18n:()=>({locale})};
 if(name==='element-plus')return {ElMessage:{success:s=>messages.push(s)},ElMessageBox:{confirm:async(...args)=>{confirmations.push(args);if(!confirm)throw Error('cancelled')}}};
 if(name==='@/services/request')return {default:()=>Object.fromEntries(['get','put'].map(method=>[method,(url,body)=>new Promise((resolve,reject)=>requests.push({method,url,body,resolve,reject}))]))};
 if(name==='@/utils/runPreset')return helpers.exports;
 throw Error('Unexpected dependency: '+name);
}};
vm.runInNewContext(ts.transpileModule(compiler.compileScript(desc.descriptor,{id:'compact-preset'}).content,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);
const id='000000000000000000000001';
const base=()=>({cmd:'python -u custom.py',param:'--manual 9',use_args:false,args:[],timeout_seconds:120,mode:'selected-nodes',node_ids:['node-a'],node_tags:['tag-a'],priority:7,result_target:'untouched'});
const textPreset={id:'text',name:'普通采集',param:'--limit 50',use_args:false,args:[],timeout_seconds:900};
const argvPreset={id:'argv',name:'中文参数',param:'',use_args:true,args:['--title','中文 空格','','😀'],timeout_seconds:60};
const state=(extra={})=>({revision:1,presets:clone([textPreset,argvPreset]),...extra});
function setup(){const props=vue.reactive({spiderId:id,options:base(),defaultParam:'--saved 5'}),events=[];const ui=context.exports.default.setup(props,{expose(){},emit(name,patch){events.push({name,patch:clone(patch)});Object.assign(props.options,clone(patch))}});return {props,events,ui,mount:mounted.at(-1),unmount:unmounted.at(-1)}}
async function load(x,data=state()){const p=x.mount();const r=requests.shift();assert.equal(r.method,'get');assert.equal(r.url,`/spiders/${id}/run-presets`);r.resolve({data});await p;}
function unchangedRouting(x){for(const key of ['cmd','mode','node_ids','node_tags','priority','result_target'])assert.deepEqual(clone(x.props.options[key]),base()[key],key)}
(async()=>{
 let x=setup(),original=clone(x.props.options);await load(x);assert.deepEqual(clone(x.props.options),original);assert.equal(x.events.length,0);assert.equal(x.ui.managerOpen.value,false);
 assert.equal(x.ui.selectId.value,'run-preset-'+id);assert.equal(x.ui.managerId.value,'run-preset-manager-'+id);
 x.ui.selectedId.value='text';x.ui.applySelected();assert.deepEqual(x.events.at(-1).patch,{param:'--limit 50',use_args:false,args:[],timeout_seconds:900});unchangedRouting(x);
 x.ui.selectedId.value='argv';x.ui.applySelected();assert.deepEqual(clone(x.props.options.args),argvPreset.args);assert.equal(x.props.options.param,'');unchangedRouting(x);
 x.props.options.args[1]='用户修改';assert.equal(x.ui.state.value.presets[1].args[1],'中文 空格');const before=x.events.length;x.ui.selectedId.value='';x.ui.applySelected();assert.equal(x.events.length,before);
 x.ui.restore();assert.equal(x.props.options.param,'--saved 5');assert.equal(x.props.options.use_args,false);assert.deepEqual(clone(x.props.options.args),[]);assert.equal(x.props.options.timeout_seconds,0);unchangedRouting(x);
 let focused=0;x.ui.nameInput.value={focus(){focused++}};await x.ui.openSave();assert.equal(x.ui.managerOpen.value,true);assert.equal(focused,1);
 locale.value='en';assert.equal(x.ui.text.value.use,'Choose a set');assert.deepEqual(Object.keys(x.ui.zh),Object.keys(x.ui.en));locale.value='zh';
 x.props.options.param='--title "中文 空格"';x.props.options.timeout_seconds=300;x.ui.name.value=' 新预设 ';
 const saving=x.ui.save(false);assert.equal(requests.length,1);assert.equal(x.ui.busy.value,true);await x.ui.save(false);assert.equal(requests.length,1);
 let r=requests.shift();assert.equal(r.method,'put');assert.deepEqual(Object.keys(r.body).sort(),['presets','revision']);assert.equal(r.body.revision,1);
 const added=clone(r.body.presets.at(-1));assert.deepEqual(added,{id:'',name:'新预设',param:'--title "中文 空格"',use_args:false,args:[],timeout_seconds:300});
 r.resolve({data:state({revision:2,presets:[...state().presets,{...added,id:'new-id'}]})});await saving;assert.equal(x.ui.selectedId.value,'new-id');assert.equal(messages.length,1);unchangedRouting(x);
 x.ui.name.value='已改名';x.props.options.param='--limit 60';const update=x.ui.save(true);r=requests.shift();assert.equal(r.body.revision,2);assert.equal(r.body.presets.length,3);assert.equal(r.body.presets.at(-1).id,'new-id');assert.equal(r.body.presets.at(-1).param,'--limit 60');r.resolve({data:state({revision:3,presets:clone(r.body.presets)})});await update;
 // Conflict reload changes metadata only; the manually edited run options remain intact.
 original=clone(x.props.options);const conflict=x.ui.save(true);requests.shift().reject({response:{status:409}});await new Promise(setImmediate);r=requests.shift();assert.equal(r.method,'get');r.resolve({data:state({revision:4})});await conflict;assert.match(x.ui.error.value,/运行参数仍保留/);assert.deepEqual(clone(x.props.options),original);
 // Delete is only a preset PUT, with confirmation; neither tasks nor current parameters are deleted.
 x.ui.selectedId.value='text';confirm=false;await x.ui.remove();assert.equal(requests.length,0);confirm=true;
 const removing=x.ui.remove();await new Promise(setImmediate);r=requests.shift();assert.equal(r.method,'put');assert.equal(r.body.revision,4);assert.equal(r.body.presets.some(p=>p.id==='text'),false);r.resolve({data:state({revision:5,presets:clone(r.body.presets)})});await removing;assert.deepEqual(clone(x.props.options),original);assert.equal(x.ui.selectedId.value,'');assert.match(confirmations.at(-1)[0],/不删除爬虫、任务或数据/);
 x=setup();const failed=x.mount();requests.shift().reject(Error('offline'));await failed;assert.equal(x.ui.ready.value,false);assert.match(x.ui.error.value,/仍可手动运行/);assert.deepEqual(clone(x.props.options),base());await x.ui.save(false);assert.equal(requests.length,0);
 x=setup();const removed=x.mount();r=requests.shift();x.unmount();r.resolve({data:state()});await removed;assert.equal(x.ui.ready.value,false);assert.equal(x.events.length,0);
 x=setup();await load(x);x.ui.name.value='late';const late=x.ui.save(false);r=requests.shift();const count=messages.length;x.unmount();r.resolve({data:state()});await late;assert.equal(messages.length,count);
 // A preset-name Enter key must not submit the enclosing run form.
 const input=desc.descriptor.template.content.match(/<input[^>]*ref="nameInput"[^>]*>/)[0];assert.ok(input.includes('@keydown.enter.stop.prevent'));
 assert.ok(!dialog.descriptor.template.content.includes('preset-fold'));
 const section=dialog.descriptor.template.content.match(/<section class="run-parameters"[\s\S]*?<\/section>/)[0];
 for(const token of ['currentParameters','id="run-param"','run-preset-panel','argparse-hints-panel'])assert.ok(section.includes(token));
 assert.ok(section.indexOf('run-preset-panel')>section.indexOf('id="run-param"'));assert.ok(section.indexOf('argparse-hints-panel')>section.indexOf('run-preset-panel'));
 assert.ok(hints.descriptor.template.content.includes('v-if="hasHints && expanded"'));assert.ok(hints.descriptor.template.content.includes('hints-compact-state'));
 assert.ok(!desc.descriptor.template.content.includes('preset-header'));
 console.log('PASS: compact real SFCs, integrated presets/help, unchanged routing/run options, text/argv restore, GET without autofill, save/update revision+double-submit, conflict without overwriting edits, delete confirmation, failed/stale/unmount, bilingual labels and preset-name Enter guard.');
})().catch(e=>{console.error(e);process.exitCode=1});
