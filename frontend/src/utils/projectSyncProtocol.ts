// Browser-side validation only; the server independently repeats all checks.
// No WebCrypto dependency: the management UI also runs on trusted HTTP LANs.
export const SYNC_VERSION=1,MAX_FILES=2000,MAX_FILE=8*1024**2,MAX_SOURCE=64*1024**2,MAX_BUNDLE=68*1024**2;
export const BINDING='.crawlablite-sync.json';
export type SyncFile={path:string;sha256:string;size:number;mode:number};
export type SyncManifest={version:number;spider_id:string;revision:string;files:SyncFile[]};
export type SyncBinding={version:number;base_url:string;manifest:SyncManifest};
export type SyncReceipt={release_id:string;base_revision:string;result_revision:string;status:string;kind:string;rollback_of?:string;created_at:string;changed_files:number;warning?:string};
export type SyncState={version:number;spider_id:string;ready:boolean;web_upload:boolean;manifest?:SyncManifest;history:SyncReceipt[]};
export type SyncChange={path:string;before:SyncFile|null;after:SyncFile|null};
export type SyncPreview={release_id:string;base_revision:string;result_revision:string;changes:SyncChange[]};
export type SyncDelta={version:number;spider_id:string;release_id:string;base_revision:string;files:SyncFile[];deletes:string[]};
export type FolderSource={name:string;files:Array<{path:string;file:File}>;binding?:SyncBinding;excluded:number};
export type SyncPending={version:1;owner:string;spider_id:string;base_url:string;release_id:string;kind:'publish'|'rollback'|'recover';base_revision:string;result_revision:string};
export class SyncInputError extends Error {constructor(public code:string){super(code);this.name='SyncInputError';}}
function fail(code:string):never{throw new SyncInputError(code)}
const encoder=new TextEncoder(),HEX=/^[a-f0-9]{64}$/,ID=/^[a-f0-9]{24}$/,RELEASE=/^[a-f0-9]{32}$/;
const PARTS=new Set(['.git','.svn','.hg','.venv','venv','node_modules','__pycache__','.cache','.pytest_cache','.mypy_cache','.idea','.vscode','credentials.json']);
const ROOTS=new Set(['data','logs','output','outputs','downloads','results','artifacts','dist','build']);
export function excludedSource(path:string){
  const parts=path.toLowerCase().split('/');
  return ROOTS.has(parts[0])||parts.some(p=>PARTS.has(p)||/^\.crawlablite-|^\.env|^id_rsa|^id_ed25519|\.(pem|key)$/.test(p))||/\.(pyc|pyo|log)$/.test(parts[parts.length-1]);
}
export function validateSourcePath(path:string){
  if(typeof path!=='string'||!path||encoder.encode(path).length>1024||path.normalize('NFC')!==path||new TextDecoder().decode(encoder.encode(path))!==path||path.startsWith('/')||/[\\:<>"|?*]/.test(path)||excludedSource(path))fail('path');
  const parts=path.split('/');if(parts.length>16)fail('path');
  for(const p of parts)if(!p||p==='.'||p==='..'||encoder.encode(p).length>255||/[ .]$|\p{Cc}/u.test(p)||/^(CON|PRN|AUX|NUL|(COM|LPT)[0-9])(?:\.|$)/i.test(p))fail('path');
}
// UTF-8 lexical order (Go) differs from JS UTF-16 order for astral filenames.
export function sourceOrder(a:string,b:string){
  let i=0,j=0;while(i<a.length&&j<b.length){const x=a.codePointAt(i)!,y=b.codePointAt(j)!;if(x!==y)return x-y;i+=x>65535?2:1;j+=y>65535?2:1;}return a.length-i-(b.length-j);
}

// FIPS 180-4 SHA-256; tested against Node crypto, Go, binary and padding vectors.
const K=new Uint32Array([
  0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
  0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
  0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
  0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
  0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
  0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
  0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
  0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2]);
const rotate=(v:number,n:number)=>(v>>>n)|(v<<(32-n));
export function sourceSHA256(bytes:Uint8Array){
  const length=bytes.length,padded=new Uint8Array(Math.ceil((length+9)/64)*64);padded.set(bytes);padded[length]=128;
  const view=new DataView(padded.buffer);view.setUint32(padded.length-8,Math.floor(length/0x20000000));view.setUint32(padded.length-4,(length*8)>>>0);
  const h=new Uint32Array([0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19]),w=new Uint32Array(64);
  for(let start=0;start<padded.length;start+=64){
    for(let i=0;i<16;i++)w[i]=view.getUint32(start+i*4);
    for(let i=16;i<64;i++){const x=w[i-15],y=w[i-2];w[i]=(w[i-16]+(rotate(x,7)^rotate(x,18)^(x>>>3))+w[i-7]+(rotate(y,17)^rotate(y,19)^(y>>>10)))>>>0;}
    let [a,b,c,d,e,f,g,z]=h;
    for(let i=0;i<64;i++){const one=(z+(rotate(e,6)^rotate(e,11)^rotate(e,25))+((e&f)^(~e&g))+K[i]+w[i])>>>0;
      const two=((rotate(a,2)^rotate(a,13)^rotate(a,22))+((a&b)^(a&c)^(b&c)))>>>0;
      z=g;g=f;f=e;e=(d+one)>>>0;d=c;c=b;b=a;a=(one+two)>>>0;}
    for(const [i,v] of [a,b,c,d,e,f,g,z].entries())h[i]=(h[i]+v)>>>0;
  }
  return Array.from(h,v=>v.toString(16).padStart(8,'0')).join('');
}
export function sourceRevision(files:SyncFile[]){
  return sourceSHA256(encoder.encode([...files].sort((a,b)=>sourceOrder(a.path,b.path)).map(f=>`${f.path}\0${f.sha256}\0${f.size}\0${f.mode}\n`).join('')));
}
function exact(value:any,keys:string[]){return value&&typeof value==='object'&&!Array.isArray(value)&&Object.keys(value).sort().join(',')===[...keys].sort().join(',');}
function validFiles(files:SyncFile[]){
  if(!Array.isArray(files)||files.length>MAX_FILES)fail('tooMany');
  let total=0;const names=new Set<string>(),prefixes=new Map<string,string>();
  for(const f of files){
    if(!exact(f,['path','sha256','size','mode']))fail('manifest');validateSourcePath(f.path);
    if(typeof f.sha256!=='string'||!HEX.test(f.sha256)||!Number.isSafeInteger(f.size)||f.size<0||f.size>MAX_FILE||![420,493].includes(f.mode))fail('manifest');
    total+=f.size;if(total>MAX_SOURCE)fail('tooLarge');
    const key=f.path.toLowerCase();if(names.has(key))fail('collision');names.add(key);
    const p=f.path.split('/');for(let n=1;n<=p.length;n++){const prefix=p.slice(0,n).join('/'),k=prefix.toLowerCase();if(prefixes.has(k)&&prefixes.get(k)!==prefix)fail('collision');prefixes.set(k,prefix);}
  }
  for(const p of names){const parts=p.split('/');for(let n=1;n<parts.length;n++)if(names.has(parts.slice(0,n).join('/')))fail('collision');}
}
export function validateSyncManifest(m:any,id?:string):SyncManifest{
  if(!exact(m,['version','spider_id','revision','files'])||m.version!==SYNC_VERSION||typeof m.spider_id!=='string'||!ID.test(m.spider_id)||/^0+$/.test(m.spider_id)||(id&&m.spider_id!==id)||typeof m.revision!=='string'||!HEX.test(m.revision))fail('manifest');
  validFiles(m.files);if(sourceRevision(m.files)!==m.revision)fail('manifest');return m;
}
export function validateSyncBinding(b:any,baseURL:string,id:string):SyncBinding{
  if(!exact(b,['version','base_url','manifest'])||b.version!==SYNC_VERSION||b.base_url!==baseURL)fail('binding');
  validateSyncManifest(b.manifest,id);return b;
}
export function validateSyncState(s:any,id:string):SyncState{
  if(!s||s.version!==1||s.spider_id!==id||typeof s.ready!=='boolean'||!Array.isArray(s.history)||s.history.length>64)fail('response');
  if(s.web_upload!==true)fail('upgrade');
  if(s.ready)validateSyncManifest(s.manifest,id);
  const ids=new Set<string>();for(const r of s.history){
    if(!r||typeof r.release_id!=='string'||!RELEASE.test(r.release_id)||ids.has(r.release_id)||!HEX.test(r.base_revision)||!HEX.test(r.result_revision)||!['prepared','applying','succeeded','reverted','recovery_required'].includes(r.status)||!['publish','rollback'].includes(r.kind)||typeof r.created_at!=='string'||r.created_at.length>64||!Number.isSafeInteger(r.changed_files)||r.changed_files<1||r.changed_files>MAX_FILES)fail('response');
    ids.add(r.release_id);
  }
  return s;
}
export async function readSyncFolder(files:File[],baseURL:string,id:string,valid:()=>boolean):Promise<FolderSource>{
  if(!files.length)fail('empty');let root='',binding:SyncBinding|undefined,skipped=0,total=0;const source:Array<{path:string;file:File}>=[];
  for(const file of files){
    if(!valid())fail('cancelled');const relative=(file as File&{webkitRelativePath?:string}).webkitRelativePath;
    if(!relative||!relative.includes('/'))fail('folder');
    const parts=relative.split('/'),name=parts.shift()!;if(!root)root=name;if(!name||name!==root)fail('folder');const path=parts.join('/');
    if(path===BINDING){
      if(binding||file.size>4*1024**2)fail('binding');
      let value:any;try{value=JSON.parse(await file.text())}catch{fail('binding')}
      if(!valid())fail('cancelled');binding=validateSyncBinding(value,baseURL,id);continue;
    }
    if(path==='.crawlablite-sync-pending.json')fail('oldPending');
    if(excludedSource(path)){skipped++;continue;}validateSourcePath(path);
    if(file.size>MAX_FILE)fail('fileLarge');total+=file.size;if(total>MAX_SOURCE)fail('tooLarge');source.push({path,file});if(source.length>MAX_FILES)fail('tooMany');
  }
  if(!binding&&!source.length)fail('empty');
  // Check duplicate/case/prefix collisions before reading any source bytes.
  validFiles(source.map(f=>({path:f.path,size:f.file.size,mode:420,sha256:'0'.repeat(64)})));
  source.sort((a,b)=>sourceOrder(a.path,b.path));return {name:root,files:source,binding,excluded:skipped};
}
export async function hashSyncFolder(folder:FolderSource,base:SyncManifest,valid:()=>boolean,onProgress:(n:number)=>void){
  const old=new Map(base.files.map(f=>[f.path,f])),files:SyncFile[]=[];
  for(const [i,item] of folder.files.entries()){
    if(!valid())fail('cancelled');let bytes:Uint8Array;try{bytes=new Uint8Array(await item.file.arrayBuffer())}catch{fail('changedFile')};if(!valid())fail('cancelled');if(bytes.length!==item.file.size||bytes.length>MAX_FILE)fail('changedFile');
    files.push({path:item.path,sha256:sourceSHA256(bytes),size:bytes.length,mode:old.get(item.path)?.mode||420});onProgress(i+1);
    if(i%8===7)await new Promise(resolve=>setTimeout(resolve,0));
  }
  validFiles(files);return files;
}
export function planSync(base:SyncManifest,local:SyncFile[],includeDelete:boolean){
  const old=new Map(base.files.map(f=>[f.path,f])),next=new Map(old),seen=new Set(local.map(f=>f.path)),changes:SyncChange[]=[],missing:SyncFile[]=[];
  for(const f of local){const prior=old.get(f.path);if(!prior||prior.sha256!==f.sha256||prior.size!==f.size||prior.mode!==f.mode){changes.push({path:f.path,before:prior||null,after:f});next.set(f.path,f);}}
  for(const f of base.files)if(!seen.has(f.path)){missing.push(f);if(includeDelete){changes.push({path:f.path,before:f,after:null});next.delete(f.path);}}
  const files=[...next.values()].sort((a,b)=>sourceOrder(a.path,b.path));validFiles(files);
  changes.sort((a,b)=>sourceOrder(a.path,b.path));missing.sort((a,b)=>sourceOrder(a.path,b.path));
  return {changes,missing,result:{version:1,spider_id:base.spider_id,revision:sourceRevision(files),files} as SyncManifest};
}
export function syncForm(meta:SyncDelta,folder:FolderSource){
  const refs=new Map(folder.files.map(f=>[f.path,f.file])),form=new FormData();form.append('manifest',JSON.stringify(meta));
  for(const [i,f] of meta.files.entries()){const file=refs.get(f.path);if(!file||file.size!==f.size)fail('changedFile');form.append('file_'+i,file,file.name);}
  return form;
}
export function syncID(){if(!globalThis.crypto?.getRandomValues)fail('random');return Array.from(crypto.getRandomValues(new Uint8Array(16)),v=>v.toString(16).padStart(2,'0')).join('');}
export function validateSyncPending(p:any,owner:string,id:string,baseURL:string):SyncPending{
  if(!exact(p,['version','owner','spider_id','base_url','release_id','kind','base_revision','result_revision'])||p.version!==1||p.owner!==owner||p.spider_id!==id||p.base_url!==baseURL||!RELEASE.test(p.release_id)||!HEX.test(p.base_revision)||!HEX.test(p.result_revision)||!['publish','rollback','recover'].includes(p.kind))fail('pending');return p;
}
