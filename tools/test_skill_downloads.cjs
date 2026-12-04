// Exercise the real download composable without a server, credentials or disk downloads.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const requests=[],saved=[],revoked=[],timers=[];let unmounts=[],failClick=false;
const elements=[];
const document={body:{appendChild:e=>{elements.push(e);}},createElement:()=>({remove(){assert.equal(elements.splice(elements.indexOf(this),1)[0],this)},click(){if(failClick)throw Error('blocked');saved.push({name:this.download,url:this.href})}})};
const URLShim=class extends URL{};URLShim.createObjectURL=blob=>{assert.ok(blob instanceof Blob);return 'blob:fixture-'+requests.length+'-'+saved.length};URLShim.revokeObjectURL=url=>revoked.push(url);
function load(source,imports={},globals={}){const context={exports:{},...globals,require(name){if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const vueHooks={...vue,onBeforeUnmount:fn=>unmounts.push(fn)};
const service=load(read('frontend/src/services/skill.ts'),{vue:vueHooks,'@/services/request':{default:()=>({get:(...args)=>new Promise((resolve,reject)=>requests.push({args,resolve,reject}))})}},
  {Blob,Uint8Array,URL:URLShim,document,setTimeout:fn=>timers.push(fn)});
const fixture=()=>new Blob([new Uint8Array([0x50,0x4b,3,4]),'fixture ZIP payload']);
function setup(name='crawlablite-adapt',active=()=>true){unmounts=[];const scope=vue.effectScope();let ui;scope.run(()=>ui=service.useSkillDownload(name,active));const teardown=[...unmounts];return {ui,unmount:()=>{for(const fn of teardown)fn();scope.stop()}};}
const settle=()=>new Promise(setImmediate);
(async()=>{
  const adapt=setup(),control=setup('crawlablite-control');
  assert.equal(requests.length,0,'setup must not download or contact any API');
  const first=adapt.ui.download();assert.equal(adapt.ui.busy.value,true);await adapt.ui.download();assert.equal(requests.length,1);
  const second=control.ui.download();assert.equal(requests.length,2,'separate cards may download independently');
  for(const [i,name] of ['crawlablite-adapt','crawlablite-control'].entries())assert.deepEqual(JSON.parse(JSON.stringify(requests[i].args)),['/integrations/skill',{name},{responseType:'blob',timeout:30000}]);
  requests[0].resolve(fixture());requests[1].resolve(fixture());await Promise.all([first,second]);
  assert.deepEqual(saved.map(s=>s.name).sort(),['crawlablite-adapt.zip','crawlablite-control.zip']);
  assert.equal(elements.length,0);assert.equal(adapt.ui.busy.value,false);assert.equal(control.ui.failed.value,false);
  for(const fn of timers.splice(0))fn();assert.equal(revoked.length,2);

  let count=requests.length,p=adapt.ui.download();requests[count].reject(Error('401 or network'));await p;
  assert.equal(adapt.ui.failed.value,true);assert.equal(adapt.ui.busy.value,false);
  count=requests.length;p=adapt.ui.download();assert.equal(adapt.ui.failed.value,false);requests[count].resolve(fixture());await p;assert.equal(saved.length,3);
  for(const invalid of [new Blob([]),new Blob(['<html>login</html>']),new Blob(['{"error":"denied"}']),new Blob([new Uint8Array(2*1024*1024+1)]),undefined,{data:fixture()}]){
    count=requests.length;p=adapt.ui.download();requests[count].resolve(invalid);await p;
    assert.equal(adapt.ui.failed.value,true);assert.equal(saved.length,3,'errors or login responses must never be saved as ZIP files');
  }
  failClick=true;count=requests.length;p=adapt.ui.download();requests[count].resolve(fixture());await p;failClick=false;
  assert.equal(elements.length,0);assert.equal(adapt.ui.failed.value,true);for(const fn of timers.splice(0))fn();assert.equal(revoked.length,4,'every created object URL is released, including failed clicks');

  const visible=vue.ref(true),dialog=setup('crawlablite-control',()=>visible.value);
  count=requests.length;p=dialog.ui.download();visible.value=false;visible.value=true;requests[count].resolve(fixture());await p;
  assert.equal(saved.length,3,'closed/reopened dialogs must ignore a late earlier response');
  visible.value=false;await dialog.ui.download();assert.equal(requests.length,count+1,'closed dialogs cannot start requests');
  visible.value=true;count=requests.length;p=dialog.ui.download();dialog.unmount();requests[count].resolve(fixture());await p;assert.equal(saved.length,3);
  const gone=setup();gone.unmount();count=requests.length;await gone.ui.download();assert.equal(requests.length,count);
  adapt.unmount();control.unmount();
  console.log('PASS: authenticated on-demand binary GET, independent busy/error states, duplicate-click guard, bounded ZIP validation, retry, close/unmount protection and URL cleanup.');

  // Both the guide and the existing token dialog must use the same downloader.
  const tokenSource=read('frontend/src/components/token/TokenSkillHelp.vue');
  const {descriptor,errors}=sfc.parse(tokenSource);assert.deepEqual(errors,[]);
  const script=sfc.compileScript(descriptor,{id:'skill-help-test'});
  const template=sfc.compileTemplate({source:descriptor.template.content,filename:'TokenSkillHelp.vue',id:'skill-help-test',compilerOptions:{bindingMetadata:script.bindings}});assert.deepEqual(template.errors,[]);
  for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,id:'skill-help-test',scoped:style.scoped,preprocessLang:style.lang}).errors,[]);
  const text=load(read('frontend/src/utils/tokenText.ts'));let captured;
  const component=load(script.content,{vue:vueHooks,'vue-i18n':{useI18n:()=>({locale:vue.ref('zh')})},'@/utils/request':{getRequestBaseUrl:()=>'/api'},'@/utils/tokenText':text,
    '@/services/skill':{useSkillDownload:(...args)=>{captured=args;return {busy:vue.ref(false),failed:vue.ref(false),download:()=>{}}}}},{URL,window:{location:{origin:'http://127.0.0.1:8080'}}}).default;
  const props=vue.reactive({modelValue:true});const ui=component.setup(props,{expose(){},emit(){}});
  assert.equal(captured[0],'crawlablite-control');assert.equal(captured[1](),true);props.modelValue=false;assert.equal(captured[1](),false);
  assert.equal(ui.baseURL,'http://127.0.0.1:8080/api');assert.ok(ui.environmentExample.value.includes('Read-Host'));ui.os.value='unix';assert.ok(ui.environmentExample.value.includes('read -rs'));
  assert.ok(read('frontend/src/views/guide/UsageGuide.vue').includes("useSkillDownload('crawlablite-adapt')"));
  const themes=read('frontend/src/styles/themes.scss');
  assert.match(themes,/\.token-skill-dialog \.skill-help pre \{background: var\(--ui-raised\)/);
  assert.match(themes,/\.guide-notes details \{border-color: var\(--ui-border\)/);
  console.log('PASS: token connection help keeps safe environment setup and uses the shared downloader; no credentials in package URLs.');
  await settle();
})().catch(error=>{console.error(error);process.exitCode=1});
