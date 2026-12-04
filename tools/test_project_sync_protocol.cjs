const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm'),crypto=require('node:crypto');
const ts=require('../frontend/node_modules/typescript');
const root=path.join(__dirname,'..'),source=fs.readFileSync(path.join(root,'frontend/src/utils/projectSyncProtocol.ts'),'utf8');
const ctx={exports:{},TextEncoder,TextDecoder,Uint8Array,Uint32Array,DataView,Blob,File,FormData,crypto:crypto.webcrypto,setTimeout};
vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,ctx);
const p=ctx.exports,id='a'.repeat(24),baseURL='http://fixture.invalid/api',hash=b=>crypto.createHash('sha256').update(b).digest('hex');
const manifest=contents=>{const files=Object.entries(contents).map(([path,raw])=>{const b=Buffer.from(raw);return {path,sha256:hash(b),size:b.length,mode:420}}).sort((a,b)=>Buffer.compare(Buffer.from(a.path),Buffer.from(b.path)));return {version:1,spider_id:id,revision:hash(Buffer.from(files.map(f=>`${f.path}\0${f.sha256}\0${f.size}\0${f.mode}\n`).join(''))),files}};
const file=(name,raw)=>{const f=new File([raw],name.split('/').at(-1));Object.defineProperty(f,'webkitRelativePath',{value:'project/'+name,configurable:true});return f};
let passed=0;async function test(name,fn){await fn();passed++;console.log('PASS:',name)}
(async()=>{
 await test('SHA256 without WebCrypto matches padding, binary, 1 MB and 8 MiB vectors',()=>{
   assert.equal(ctx.crypto.subtle!==undefined,true);delete ctx.crypto;
   for(const n of [0,1,55,56,57,63,64,65,1000,1000000,8*1024**2]){const b=crypto.randomBytes(n);assert.equal(p.sourceSHA256(new Uint8Array(b)),hash(b),String(n))}
   assert.equal(p.sourceSHA256(new TextEncoder().encode('abc')),'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad');ctx.crypto=crypto.webcrypto;
 });
 await test('Go-compatible UTF8 revision ordering, astral names and exact numeric text',()=>{
   const m=manifest({'😀.py':'000123','\ue000.py':'9007199254740993','中文-a.py':'\x00\xff'});assert.equal(p.sourceRevision(m.files),m.revision);p.validateSyncManifest(m,id);
 });
 await test('Portable paths and fixed exclusions match the CLI',()=>{
   for(const path of ['../a','/a','C:/a','a\\b','a//b','a/./b','CON.py','aux','bad.','bad ','a\nb','e\u0301.py','.env','data/a','pkg/node_modules/x','a.key'])assert.throws(()=>p.validateSourcePath(path),p.SyncInputError,path);
   for(const path of ['main.py','pkg/中文.py','pkg/data/a','data_loader.py'])p.validateSourcePath(path);
   for(const path of ['.git/config','.env.example','.venv/a','credentials.json','node_modules/a','output/a','pkg/id_ed25519.pub','.crawlablite-sync.lock'])assert.ok(p.excludedSource(path),path);
 });
 await test('Manifest and binding reject hash forgery, wrong crawler/platform and case collisions',()=>{
   const m=manifest({'main.py':'old'});p.validateSyncBinding({version:1,base_url:baseURL,manifest:m},baseURL,id);
   assert.throws(()=>p.validateSyncBinding({version:1,base_url:'http://other.invalid/api',manifest:m},baseURL,id));
   assert.throws(()=>p.validateSyncBinding({version:1,base_url:baseURL,manifest:m},baseURL,'b'.repeat(24)));
   const bad=structuredClone(m);bad.files[0].sha256='f'.repeat(64);assert.throws(()=>p.validateSyncManifest(bad));
   for(const source of [{'A.py':'a','a.py':'b'},{'Pkg/a':'a','pkg/b':'b'},{a:'a','a/b':'b'}])assert.throws(()=>p.validateSyncManifest(manifest(source)));
 });
 await test('Folder strips exactly one root and never reads excluded source bytes',async()=>{
   const m=manifest({'main.py':'old'}),secret=file('.env','never read'),venv=file('.venv/x','never read');secret.arrayBuffer=venv.arrayBuffer=()=>{throw Error('Excluded bytes read')};
   const result=await p.readSyncFolder([file(p.BINDING,JSON.stringify({version:1,base_url:baseURL,manifest:m})),file('main.py','new'),secret,venv],baseURL,id,()=>true);
   assert.equal(result.name,'project');assert.equal(result.excluded,2);assert.equal(result.files.length,1);
   const hashed=await p.hashSyncFolder(result,m,()=>true,()=>{});assert.equal(hashed[0].sha256,hash('new'));
 });
 await test('Rootless files, wrong roots, old CLI pending and oversize files are rejected',async()=>{
   await assert.rejects(p.readSyncFolder([new File(['x'],'a.py')],baseURL,id,()=>true));
   const other=file('a.py','x');Object.defineProperty(other,'webkitRelativePath',{value:'other/a.py',configurable:true});
   await assert.rejects(p.readSyncFolder([file('b.py','b'),other],baseURL,id,()=>true));
 });
 await test('Missing baseline requires explicit adoption in UI; protocol does not fabricate a binding',async()=>{
   const folder=await p.readSyncFolder([file('main.py','new')],baseURL,id,()=>true);assert.equal(folder.binding,undefined);
   await assert.rejects(p.readSyncFolder([file('.crawlablite-sync-pending.json','{}')],baseURL,id,()=>true));
   await assert.rejects(p.readSyncFolder([file('../escape','x')],baseURL,id,()=>true));
   await assert.rejects(p.readSyncFolder([file('huge.bin',new Uint8Array(p.MAX_FILE+1))],baseURL,id,()=>true));
 });
 await test('Default plan preserves absent platform files; explicit deletion is separate',()=>{
   const m=manifest({'main.py':'old','keep.py':'keep'}),local=manifest({'main.py':'new','new.py':'added'}).files;
   const safe=p.planSync(m,local,false),deleting=p.planSync(m,local,true);assert.equal(safe.changes.length,2);assert.equal(safe.missing.length,1);assert.equal(safe.result.files.length,3);
   assert.equal(deleting.changes.length,3);assert.equal(deleting.result.files.length,2);assert.ok(deleting.changes.find(c=>c.path==='keep.py'&&c.after===null));
 });
 await test('Multipart contains exact binary changes only and a stable manifest',async()=>{
   const m=manifest({'main.py':'old'}),raw=new Uint8Array([0,255,128]),folder=await p.readSyncFolder([file('main.py',raw)],baseURL,id,()=>true);
   const files=await p.hashSyncFolder(folder,m,()=>true,()=>{}),meta={version:1,spider_id:id,release_id:'c'.repeat(32),base_revision:m.revision,files,deletes:[]};
   const form=p.syncForm(meta,folder),entries=[...form.entries()];assert.deepEqual(entries.map(x=>x[0]),['manifest','file_0']);assert.deepEqual(new Uint8Array(await entries[1][1].arrayBuffer()),raw);
   assert.equal(JSON.parse(entries[0][1]).files[0].sha256,hash(raw));
 });
 await test('Cancellation between file reads and pending scope validation',async()=>{
   await assert.rejects(p.readSyncFolder([file('a.py','a')],baseURL,id,()=>false));
   const pending={version:1,owner:'alice',spider_id:id,base_url:baseURL,release_id:'d'.repeat(32),kind:'publish',base_revision:'a'.repeat(64),result_revision:'b'.repeat(64)};
   p.validateSyncPending(pending,'alice',id,baseURL);assert.throws(()=>p.validateSyncPending(pending,'bob',id,baseURL));assert.throws(()=>p.validateSyncPending({...pending,token:'never'},'alice',id,baseURL));
 });
 console.log(`PASS: ${passed} browser protocol checks.`);
})().catch(e=>{console.error(e);process.exitCode=1});
