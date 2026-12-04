// Component setup tests with a mocked HTTP API. No browser, crawler or database.
const assert=require('node:assert/strict');
const fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue');
const compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const ts=require('../frontend/node_modules/typescript');
const file=path.join(__dirname,'../frontend/src/components/spider/StorageScanButton.vue');
const descriptor=compiler.parse(fs.readFileSync(file,'utf8'),{filename:file}).descriptor;
const script=compiler.compileScript(descriptor,{id:'storage-button-test'}).content;
const js=ts.transpileModule(script,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText;
const helperContext={exports:{}};
vm.runInNewContext(ts.transpileModule(fs.readFileSync(path.join(__dirname,'../frontend/src/utils/storage-scan.ts'),'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,helperContext);
const requests=[];
const context={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='@/utils/storage-scan')return helperContext.exports;
 if(name==='./StorageScanPanel.vue')return {};
 if(name==='@/services/request')return {default:()=>({get:(url)=>new Promise((resolve,reject)=>requests.push({url,resolve,reject}))})};
 throw new Error('Unexpected import: '+name);
}};
vm.runInNewContext(js,context);
const ID='000000000000000000000001',OTHER='000000000000000000000002';
function setup(spider){const props=vue.reactive({spider}),events=[];return {props,events,ui:context.exports.default.setup(props,{expose(){},emit(...args){events.push(args)}})}}
(async()=>{
 let t=setup({_id:'000000000000000000000000'});await t.ui.open();assert.equal(requests.length,0);
 t=setup({_id:ID,name:'fixture'});assert.equal(requests.length,0);assert.equal(t.ui.visible.value,false);
 const first=t.ui.open();assert.equal(requests.length,1);assert.equal(requests[0].url,`/spiders/${ID}`);
 assert.equal(t.ui.visible.value,true);assert.equal(t.ui.loading.value,true);
 requests.shift().resolve({data:{storage_scan:{status:'write_detected'},storage_annotation:'auto'}});await first;await vue.nextTick();
 assert.equal(t.ui.badge.value.label,'发现入库相关代码');assert.equal(t.ui.loading.value,false);
 t.ui.updateMetadata({storage_annotation:'self_managed'},OTHER);assert.notEqual(t.ui.currentSpider.value.storage_annotation,'self_managed');
 t.ui.updateMetadata({storage_annotation:'self_managed'},ID);assert.equal(t.ui.badge.value.label,'自带入库（用户确认）');
 t.props.spider.storage_scan={status:'not_detected',stale:true};await vue.nextTick();assert.match(t.ui.badge.value.label,/需复核/);
 let u=setup({_id:ID});const pending=u.ui.open();u.props.spider={_id:OTHER};await vue.nextTick();requests.shift().resolve({data:{storage_scan:{status:'write_detected'}}});await pending;
 assert.equal(u.events.length,0);assert.equal(u.ui.visible.value,false);assert.equal(u.ui.currentSpider.value.storage_scan,undefined);
 u=setup({_id:ID});const closed=u.ui.open();u.ui.visible.value=false;await vue.nextTick();requests.shift().resolve({data:{storage_annotation:'self_managed'}});await closed;
 assert.equal(u.events.length,0);assert.equal(u.ui.loading.value,false);
 u=setup({_id:ID,storage_scan:{status:'dependency_only'}});const failed=u.ui.open();requests.shift().reject(new Error('MOCK read failure'));await failed;
 assert.equal(u.ui.error.value,'MOCK read failure');assert.equal(u.ui.badge.value.label,'检测到数据库依赖');
 assert.equal(requests.length,0);console.log('Storage button: 20 assertions passed (mocked metadata reads only)');
})().catch(e=>{console.error(e);process.exitCode=1});
