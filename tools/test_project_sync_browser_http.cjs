// Executed by an isolated Go httptest fixture: the actual Vue composable sends
// browser-native FormData to the real controller/store. No production access.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm'),crypto=require('node:crypto');
const root=path.join(__dirname,'..'),ts=require('../frontend/node_modules/typescript'),vue=require('../frontend/node_modules/vue');
const baseURL=process.env.CRAWLABLITE_TEST_WEB_BASE,token=process.env.CRAWLABLITE_TEST_WEB_TOKEN,id='0123456789abcdef01234567';
assert.ok(/^http:\/\/127\.0\.0\.1:\d+\/api$/.test(baseURL),'Only a local test fixture is accepted');assert.equal(token,'manage-fixture');
const globals={TextEncoder,TextDecoder,Uint8Array,Uint32Array,DataView,File,Blob,FormData,crypto:{getRandomValues:v=>crypto.webcrypto.getRandomValues(v)},setTimeout,clearTimeout};
function load(source,imports={},more={}){const ctx={exports:{},...globals,...more,require:n=>{if(n in imports)return imports[n];throw Error('Unexpected module '+n)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,ctx);return ctx.exports;}
const read=p=>fs.readFileSync(path.join(root,p),'utf8'),protocol=load(read('frontend/src/utils/projectSyncProtocol.ts')),words=load(read('frontend/src/utils/projectSyncText.ts'));
const calls=[],storage=new Map(),downloads=[],endings=[],updated=[];
class URLMock extends URL{static createObjectURL(blob){downloads.push(blob);return 'blob:fixture'}static revokeObjectURL(){}}
async function request(method,url,data,params,opts){
 if(url.endsWith('/preview-manifest'))assert.ok(!(data instanceof FormData),'Preflight must not upload source bytes');
 const target=new URL(baseURL+url);if(params)for(const [k,v] of Object.entries(params))target.searchParams.set(k,v);
 calls.push({method,path:url});const response=await fetch(target,{method,headers:{Authorization:token,...(data&&!(data instanceof FormData)?{'Content-Type':'application/json'}:{})},body:data?(data instanceof FormData?data:JSON.stringify(data)):undefined});
 const result=opts?.responseType==='blob'?await response.blob():await response.json();if(!response.ok){const err=Error('Fixture API error');err.response={status:response.status,data:result};throw err}return result;
}
const visible=vue.ref(false),props=vue.reactive({spider:{_id:id},disabled:false}),store={getters:vue.reactive({'user/me':{_id:'fixture-owner'}})};
const service=load(read('frontend/src/services/useProjectSync.ts'),{
 vue:{...vue,onBeforeUnmount:f=>endings.push(f)},'vue-i18n':{useI18n:()=>({locale:vue.ref('zh')})},vuex:{useStore:()=>store},
 axios:{default:{CancelToken:{source:()=>({token:{},cancel(){}})}}},'@/utils/projectSyncProtocol':protocol,'@/utils/projectSyncText':words,
 '@/utils/request':{getRequestBaseUrl:()=>baseURL},'@/services/request':{default:()=>({get:(url,params,opts)=>request('GET',url,undefined,params,opts),post:(url,data,params,opts)=>request('POST',url,data,params,opts)})}
},{URL:URLMock,window:{location:{origin:new URL(baseURL).origin}},sessionStorage:{getItem:k=>storage.get(k)||null,setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)},document:{body:{appendChild(){}},createElement:()=>({remove(){},click(){}})}});
const scope=vue.effectScope();let ui;scope.run(()=>ui=service.default(props,()=>visible.value,v=>updated.push(v)));
const file=(p,raw)=>{const f=new File([raw],p.split('/').at(-1));Object.defineProperty(f,'webkitRelativePath',{value:'fixture/'+p});return f};
const selected=(m,main='browser-fix 中文\n')=>({target:{files:[file(protocol.BINDING,JSON.stringify({version:1,base_url:baseURL,manifest:m})),file('main.py',main),file('pkg/binary.bin',new Uint8Array([0,255,128])),file('.env','must-not-upload')],value:'selected'}});
(async()=>{
 visible.value=true;for(let n=0;n<500&&!ui.remote.value;n++)await new Promise(r=>setTimeout(r,5));assert.ok(ui.remote.value,ui.error.value);const initial=ui.remote.value.manifest;
 await ui.download('workspace');assert.equal(downloads.length,1,ui.error.value);assert.equal((await downloads[0].arrayBuffer()).byteLength>4,true);
 await ui.choose(selected(initial));assert.ok(ui.folder.value.binding);await ui.compare();assert.equal(ui.canPublish.value,true,ui.error.value);assert.equal(ui.meta.value.files.length,2);assert.equal(ui.meta.value.deletes.length,0);
 const beforePublish=calls.filter(c=>c.path.endsWith('/publish-files')).length;assert.equal(beforePublish,0);
 await ui.publish();assert.equal(ui.pending.value,undefined,ui.error.value);assert.ok(ui.savedBaseline.value);assert.equal(updated.length,1);assert.equal(storage.size,0);
 let current=ui.remote.value.manifest;assert.ok(current.files.some(f=>f.path==='keep.py'));assert.ok(current.files.some(f=>f.path==='pkg/binary.bin'));
 await ui.choose(selected(current));ui.deleteMissing.value=true;await ui.compare();assert.equal(ui.meta.value.files.length,0);assert.deepEqual(Array.from(ui.meta.value.deletes),['keep.py']);await ui.publish();assert.equal(ui.pending.value,undefined,ui.error.value);
 const deleted=ui.remote.value.history[0];assert.ok(!ui.remote.value.manifest.files.some(f=>f.path==='keep.py'));ui.prepareAction('rollback',deleted);await ui.commitAction();assert.ok(ui.notice.value.includes('回滚'),ui.error.value);assert.ok(ui.remote.value.manifest.files.some(f=>f.path==='keep.py'));
 const posts=calls.filter(c=>c.method==='POST').length;await ui.choose(selected(initial));await ui.compare();assert.ok(ui.error.value.includes('版本基线'));assert.equal(calls.filter(c=>c.method==='POST').length,posts);
 await ui.choose({target:{files:[file('main.py','browser-unbound-safe\n')],value:'selected'}});assert.equal(ui.canCompare.value,false);ui.adopt.value=true;await ui.compare();assert.equal(ui.meta.value.deletes.length,0);await ui.publish();assert.equal(ui.pending.value,undefined,ui.error.value);assert.ok(ui.remote.value.manifest.files.some(f=>f.path==='keep.py'));
 endings.forEach(f=>f());scope.stop();console.log('PASS: actual Vue folder workflow -> authenticated multipart HTTP -> Go publication, deletion, rollback, stale-baseline rejection and unbound add/update.');
})().catch(e=>{console.error(e);process.exitCode=1});
