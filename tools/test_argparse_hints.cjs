// Real SFC logic/templates; isolated HTTP/timers, never a real token or crawler.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),file='frontend/src/components/spider/ArgparseHintsPanel.vue',read=f=>fs.readFileSync(path.join(root,f),'utf8');
const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'argument-hints'}).errors,[]);
assert.ok(!parsed.descriptor.template.content.includes('v-html'));
const requests=[],mounted=[],unmounted=[],timers=new Map(),locale=vue.ref('zh');let nextTimer=0;
const context={exports:{},Error,Set,setTimeout(fn){const id=++nextTimer;timers.set(id,fn);return id},clearTimeout(id){timers.delete(id)},require(name){
 if(name==='vue')return {...vue,onMounted:fn=>mounted.push(fn),onBeforeUnmount:fn=>unmounted.push(fn)};
 if(name==='vue-i18n')return {useI18n:()=>({locale})};
 if(name==='@element-plus/icons')return {};
 if(name==='@/services/request')return {default:()=>({get:(url,params)=>new Promise((resolve,reject)=>requests.push({url,params,method:'get',resolve,reject}))})};
 throw Error('Unexpected dependency: '+name);
}};
vm.runInNewContext(ts.transpileModule(compiler.compileScript(parsed.descriptor,{id:'argument-hints'}).content,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);
const clone=x=>JSON.parse(JSON.stringify(x)),id='000000000000000000000001';
const argument=(extra={})=>({names:['--limit'],dest:'limit',positional:false,required:false,help:'最大条数',help_state:'known',default_kind:'explicit',default_text:'0',type_name:'int',action:'store',nargs_text:'',choices_text:'',choices_state:'none',group:'',group_required:false,parser:'module:p',path:'main.py',line:3,notes:[],...extra});
const report=(extra={})=>({version:1,status:'ok',entry:'main.py',arguments:[argument()],warnings:[],partial:false,source_sha256:'fixture',...extra});
function setup(command='python main.py'){const props=vue.reactive({spiderId:id,command}),events=[];const ui=context.exports.default.setup(props,{expose(){},emit(...args){events.push(args)}});return {ui,props,events,mount:mounted.at(-1),unmount:unmounted.at(-1)}}
async function finish(req,data){req.resolve({data});await new Promise(setImmediate);}
(async()=>{
 let x=setup();const pending=x.mount();assert.equal(x.ui.loading.value,true);assert.equal(requests.length,1);
 let req=requests.shift();assert.equal(req.url,`/spiders/${id}/argument-hints`);assert.deepEqual(clone(req.params),{cmd:'python main.py'});await finish(req,report());await pending;
 assert.equal(x.ui.summary.value,'1 个参数');assert.equal(x.ui.report.value.arguments[0].default_text,'0');assert.equal(x.ui.expanded.value,false);assert.equal(x.ui.hasHints.value,true);assert.equal(x.events.length,0);
 for(const value of ['0','False',"''",'None',"'中文 空格'"])assert.equal(x.ui.defaultValue(argument({default_text:value})),value);
 assert.match(x.ui.defaultValue(argument({default_kind:'dynamic'})),/无法静态确定/);
 assert.match(x.ui.defaultValue(argument({default_kind:'redacted'})),/隐藏/);
 assert.match(x.ui.defaultValue(argument({default_kind:'suppressed'})),/SUPPRESS/);
 assert.match(x.ui.defaultOrigin(argument({default_kind:'implicit'})),/未显式设置/);
 locale.value='en';assert.equal(x.ui.defaultValue(argument({default_kind:'dynamic'})),'Cannot determine statically');assert.equal(Object.keys(x.ui.en).length,Object.keys(x.ui.zh).length);locale.value='zh';
 // Slow scans cannot override a newer command; debounce invalidates immediately.
 const old=x.ui.load();const stale=requests.shift();x.props.command='python other.py';await vue.nextTick();assert.equal(x.ui.report.value,null);assert.equal(timers.size,1);
 await finish(stale,report({entry:'main.py'}));await old;assert.equal(x.ui.report.value,null);
 const timer=timers.values().next().value;timers.clear();const scan=timer();req=requests.shift();assert.equal(req.params.cmd,'python other.py');await finish(req,report({entry:'other.py',arguments:[argument({path:'other.py'})]}));await scan;
 assert.equal(x.ui.report.value.entry,'other.py');
 const fail=x.ui.load();requests.shift().reject(new Error('offline'));await fail;assert.match(x.ui.error.value,/仍可手动/);assert.equal(x.ui.loading.value,false);
 const retry=x.ui.load();await finish(requests.shift(),report({status:'not_detected',arguments:[]}));await retry;assert.match(x.ui.emptyMessage.value,/不代表/);assert.equal(x.ui.hasHints.value,false);assert.match(x.ui.compactMessage.value,/未识别到参数/);
 const unsupported=x.ui.load();await finish(requests.shift(),report({status:'unsupported',arguments:[]}));await unsupported;assert.match(x.ui.emptyMessage.value,/不是可静态定位/);
 const partial=x.ui.load();await finish(requests.shift(),report({status:'partial',partial:true,warnings:[{code:'dynamic_values'}]}));await partial;assert.match(x.ui.warningMessage.value,/不是运行时完整/);
 const broken=x.ui.load();await finish(requests.shift(),{version:2,arguments:[],warnings:[]});await broken;assert.match(x.ui.error.value,/读取失败/);
 const removed=x.ui.load();req=requests.shift();x.unmount();await finish(req,report());await removed;assert.equal(x.ui.report.value,null);assert.equal(x.events.length,0);
 x=setup('');await x.mount();assert.equal(requests.length,0);assert.equal(x.ui.loading.value,false);x.props.command='python main.py';await vue.nextTick();assert.equal(timers.size,1);x.unmount();assert.equal(timers.size,0);
 // The parent exposes no parameter-mutation callback to this read-only panel.
 const dialog=read('frontend/src/components/spider/RunSpiderDialog.vue');const panel=dialog.match(/<argparse-hints-panel[^>]*\/>/)[0];assert.ok(!panel.includes('@'));assert.ok(!panel.includes('options="'));assert.ok(panel.includes(':command="options.cmd'));
 assert.ok(!read(file).includes('defineEmits'));assert.ok(!read(file).includes('runById'));assert.ok(!read(file).includes('v-model'));
 console.log('PASS: argparse hint SFC/template, GET-only, declaration values/falsy defaults, bilingual labels, debounce/stale/unmount, failed/empty/unsupported/partial reports, safe text rendering and no parameter/run mutations.');
})().catch(e=>{console.error(e);process.exitCode=1});
