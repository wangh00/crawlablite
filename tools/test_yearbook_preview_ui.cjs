const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const read=p=>fs.readFileSync(path.join(__dirname,'..',p),'utf8');
function load(source,imports={}){const context={exports:{},require:n=>{if(n in imports)return imports[n];throw Error(n)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const words=load(read('frontend/src/views/tools/yearbookText.ts'));let stops=[],requests=[],cancellations=0;
const getters=vue.reactive({'user/me':{_id:'alice'}}),locale=vue.ref('zh');
const axios={CancelToken:{source:()=>({token:{fixture:true},cancel:()=>cancellations++})},isCancel:e=>!!e?.__CANCEL__};
const factory=load(read('frontend/src/views/tools/useYearbookPreview.ts'),{
  vue:{...vue,onBeforeUnmount:f=>stops.push(f)},vuex:{useStore:()=>({getters})},'vue-i18n':{useI18n:()=>({locale})},axios:{default:axios},
  './yearbookText':words,'@/services/request':{default:()=>({get:(...args)=>new Promise((resolve,reject)=>requests.push({args,resolve,reject}))})}
}).default;
const settle=()=>new Promise(setImmediate),files=[{id:0,name:'2024/a.xlsx',size:200},{id:1,name:'2025/b.xlsx',size:300}];
const payload=(over={})=>({file:files[0],sheets:[{id:0,name:'主表',rows:125,columns:55},{id:1,name:'附表',rows:3,columns:3}],sheet:0,page:1,page_size:50,column_page:1,column_page_size:50,total_rows:125,total_columns:55,truncated:false,columns:[{number:1,letter:'A',header:'人数(人)'},{number:2,letter:'B',header:'人数(人)'}],rows:[{number:2,cells:['<img src=x onerror=alert(1)>','0']}],...over});
function create(){stops=[];const scope=vue.effectScope(),job=vue.ref('a'.repeat(32));let u;scope.run(()=>u=factory(job));const end=[...stops];return {u,job,end(){end.forEach(f=>f());scope.stop()}};}
(async()=>{
  let x=create(),u=x.u;assert.equal(requests.length,1);let r=requests.shift();assert.ok(r.args[0].endsWith('/preview'));r.resolve({data:{files}});await settle();
  r=requests.shift();assert.equal(r.args[1].file,0);assert.equal(r.args[1].page_size,50);r.resolve({data:payload()});await settle();
  assert.equal(u.loading.value,false);assert.equal(u.data.value.rows[0].cells[1],'0');assert.equal(u.data.value.columns[0].header,u.data.value.columns[1].header);
  const p=u.selectFile(1);r=requests.shift();assert.equal(r.args[1].file,1);assert.equal(u.data.value,undefined,'never show a previous file under the new selection');
  const p2=u.selectFile(0);let newer=requests.shift();r.resolve({data:payload({file:files[1]})});await p;assert.equal(u.data.value,undefined,'late file response ignored');newer.resolve({data:payload()});await p2;assert.equal(u.currentFile.value.id,0);
  let next=u.selectPage(3);r=requests.shift();assert.equal(r.args[1].page,3);r.resolve({data:payload({page:3})});await next;
  next=u.selectColumns(2);r=requests.shift();assert.equal(r.args[1].column_page,2);r.resolve({data:payload({page:3,column_page:2})});await next;
  next=u.selectSheet(1);r=requests.shift();assert.equal(r.args[1].page,1);assert.equal(r.args[1].column_page,1);r.resolve({data:payload({sheet:1,total_rows:3,total_columns:3})});await next;
  next=u.selectFile(1);requests.shift().reject({response:{status:404}});await next;assert.match(u.error.value,/过期/);assert.equal(u.loading.value,false);
  next=u.retry();r=requests.shift();r.resolve({data:payload({file:files[1]})});await next;assert.equal(u.error.value,'');
  u.search.value='2025';assert.equal(u.filteredFiles.value.length,1);
  next=u.selectFile(0);r=requests.shift();getters['user/me']={_id:'bob'};assert.equal(u.data.value,undefined);assert.equal(u.files.value.length,0,'account change synchronously clears old file names');
  r.resolve({data:payload()});await next;assert.equal(u.data.value,undefined);requests.shift().resolve({data:{files:[]}});await settle();assert.equal(u.listing.value,false);x.end();
  getters['user/me']={_id:'alice'};x=create();u=x.u;r=requests.shift();x.end();r.resolve({data:{files}});await settle();assert.equal(u.files.value.length,0);assert.equal(requests.length,0,'unmounted preview never fetches another file');assert.ok(cancellations>3);
  const parent=sfc.parse(read('frontend/src/views/tools/Yearbook.vue')).descriptor;
  const main=require('../frontend/node_modules/@vue/compiler-dom').baseParse(parent.template.content).children.find(n=>n.tag==='main');
  const elements=main.children.filter(n=>n.tag);assert.ok(elements.findIndex(n=>n.tag==='yearbook-result-preview')>elements.findIndex(n=>n.props?.some(p=>p.name==='class'&&p.value?.content==='yearbook-card')),'preview is a sibling after yearbook-card');
  const source=read('frontend/src/views/tools/YearbookResultPreview.vue');assert.ok(!source.includes('v-html')&&!source.includes('<iframe'));
  const {descriptor,errors}=sfc.parse(source);assert.deepEqual(errors,[]);const script=sfc.compileScript(descriptor,{id:'preview'});assert.deepEqual(sfc.compileTemplate({source:descriptor.template.content,filename:'Preview.vue',id:'preview',compilerOptions:{bindingMetadata:script.bindings}}).errors,[]);
  for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,id:'preview',scoped:true}).errors,[]);
  assert.ok(words.yearbookZh.helpLines.some(s=>s.includes('人数[1](人)')&&s.includes('人数[2](人)')&&s.includes('不修改数据')));
  assert.ok(read('frontend/src/services/request.ts').includes('axios.isCancel(err)'));
  console.log('PASS: real preview composable, file/sheet/row/column navigation, request cancellation and stale guards, retries, owner isolation, unmount, sibling placement, safe text rendering, styles and exact numbering example.');
})().catch(e=>{console.error(e);process.exitCode=1});
