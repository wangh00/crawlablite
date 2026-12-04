import {computed,onBeforeUnmount,ref,shallowRef,watch} from 'vue';
import {useI18n} from 'vue-i18n';
import {useStore} from 'vuex';
import axios from 'axios';
import useRequest from '@/services/request';
import {getRequestBaseUrl} from '@/utils/request';
import {projectSyncEn,projectSyncZh} from '@/utils/projectSyncText';
import {BINDING,MAX_BUNDLE,SyncInputError,hashSyncFolder,planSync,readSyncFolder,syncForm,syncID,
  validateSyncPending,validateSyncState,type FolderSource,type SyncDelta,type SyncManifest,type SyncPending,
  type SyncPreview,type SyncReceipt,type SyncState} from '@/utils/projectSyncProtocol';

type SyncOutcome={kind:'publish'|'rollback'|'recover'|'unchanged';status:'succeeded'|'reverted';changed_files:number;result_revision:string;current:boolean;release_id?:string};

export default function useProjectSync(props:{spider:Spider;disabled?:boolean},visible:()=>boolean,updated:(id:string)=>void){
  const {locale}=useI18n(),store=useStore(),{get,post}=useRequest();
  const text=computed(()=>String(locale.value).startsWith('en')?projectSyncEn:projectSyncZh);
  const id=computed(()=>props.spider?._id||''),owner=computed(()=>store.getters['user/me']?._id||'');
  const baseURL=new URL(getRequestBaseUrl(),window.location.origin).href.replace(/\/$/,'');
  const remote=shallowRef<SyncState>(),folder=shallowRef<FolderSource>(),base=shallowRef<SyncManifest>(),local=shallowRef<SyncManifest['files']>();
  const preview=shallowRef<SyncPreview>(),meta=shallowRef<SyncDelta>(),proposed=shallowRef<SyncManifest>(),pending=shallowRef<SyncPending>();
  const savedBaseline=shallowRef<SyncManifest>(),action=shallowRef<{kind:'rollback'|'recover'|'clear';row?:SyncReceipt}>();
  const phase=ref(''),error=ref(''),notice=ref(''),adopt=ref(false),deleteMissing=ref(false),progress=ref(0),hashed=ref(0),corruptPending=ref(false),hasState=ref(false);
  const step=ref<1|2|3>(1),outcome=shallowRef<SyncOutcome>();
  const enabled=computed(()=>visible()&&!props.disabled&&!!owner.value&&/^[a-f0-9]{24}$/.test(id.value));
  const busy=computed(()=>!!phase.value),writing=computed(()=>['publishing','rollingBack','recovering'].includes(phase.value));
  const planned=computed(()=>{try{return {data:base.value&&local.value?planSync(base.value,local.value,!!folder.value?.binding&&deleteMissing.value):undefined}}catch(e){return {error:e}}});
  const plan=computed(()=>planned.value.data);
  const canCompare=computed(()=>!!(enabled.value&&!busy.value&&!pending.value&&!corruptPending.value&&remote.value?.ready&&folder.value&&(folder.value.binding||adopt.value)));
  const canPublish=computed(()=>canCompare.value&&!action.value&&!!preview.value&&!!meta.value&&remote.value?.manifest?.revision===meta.value.base_revision&&!!plan.value?.changes.length);
  const missing=computed(()=>plan.value?.missing||[]),counts=computed(()=>{const rows=plan.value?.changes||[];return {added:rows.filter(x=>!x.before).length,modified:rows.filter(x=>x.before&&x.after).length,deleted:rows.filter(x=>!x.after).length}});
  let alive=true,generation=0,selection=0,comparing=false;
  const requests=new Set<ReturnType<typeof axios.CancelToken.source>>();
  const valid=(g:number)=>alive&&enabled.value&&g===generation;
  const endpoint=()=>'/spiders/'+id.value+'/local-sync';
  const storageKey=()=>`crawlablite.project-sync.web.${encodeURIComponent(baseURL)}.${owner.value}.${id.value}`;
  const message=(e:any,fallback:string)=>e instanceof SyncInputError?(text.value.errors as Record<string,string>)[e.code]||fallback:
    typeof e?.response?.data?.error==='string'?e.response.data.error.slice(0,600):fallback;
  function forgetPreview(){preview.value=undefined;meta.value=undefined;proposed.value=undefined;}
  function stop(){for(const source of requests)source.cancel('Project context changed');requests.clear();}
  async function readState(g=generation){
    const source=axios.CancelToken.source();requests.add(source);
    try{const res=await get<SyncState>(endpoint(),undefined,{timeout:30000,cancelToken:source.token});if(!valid(g))return;
      remote.value=validateSyncState(res?.data,id.value);hasState.value=true;
      if(outcome.value&&(!remote.value.ready||remote.value.manifest?.revision!==outcome.value.result_revision)){
        outcome.value={...outcome.value,current:false};savedBaseline.value=undefined;
      }
      if(meta.value&&remote.value.ready&&remote.value.manifest?.revision!==meta.value.base_revision){forgetPreview();error.value=text.value.errors.conflict;}
      reconcile();return remote.value;
    }finally{requests.delete(source)}
  }
  function savePending(p:SyncPending){
    try{const raw=JSON.stringify(p);sessionStorage.setItem(storageKey(),raw);if(sessionStorage.getItem(storageKey())!==raw)throw Error('Storage failed');}
    catch{throw new SyncInputError('storage')}
    pending.value=p;
  }
  function removePending(){try{sessionStorage.removeItem(storageKey());}catch{throw new SyncInputError('storage')};pending.value=undefined;corruptPending.value=false;}
  function reconcile(){
    const p=pending.value,s=remote.value;if(!p||!s)return;
    const row=s.history.find(r=>r.release_id===p.release_id);
    const success=row&&(p.kind==='recover'?row.status==='reverted':row.status==='succeeded'&&row.result_revision===p.result_revision);
    if(success){
      error.value='';
      removePending();forgetPreview();local.value=undefined;base.value=undefined;adopt.value=false;deleteMissing.value=false;action.value=undefined;
      savedBaseline.value=s.ready&&s.manifest?.revision===p.result_revision?s.manifest:undefined;
      outcome.value={kind:p.kind,status:'succeeded',changed_files:row.changed_files,result_revision:p.result_revision,current:!!savedBaseline.value,release_id:row.release_id};step.value=3;
      notice.value=savedBaseline.value?(p.kind==='publish'?text.value.success:p.kind==='rollback'?text.value.rolledBack:text.value.recovered):text.value.laterVersion;
      if(p.kind!=='publish')savedBaseline.value=undefined;
      updated(id.value);return;
    }
    if(row?.status==='reverted'&&p.kind!=='recover'){
      removePending();forgetPreview();savedBaseline.value=undefined;error.value=text.value.reverted;notice.value='';
      outcome.value={kind:p.kind,status:'reverted',changed_files:row.changed_files,result_revision:p.base_revision,current:!!(s.ready&&s.manifest?.revision===p.base_revision),release_id:row.release_id};step.value=3;return;
    }
    if(!row&&s.ready&&s.manifest?.revision===p.base_revision){removePending();forgetPreview();notice.value=text.value.notRecorded;return;}
    notice.value=row&&['prepared','applying','recovery_required'].includes(row.status)?text.value.interrupted:text.value.uncertain;
  }
  async function refresh(){
    if(!enabled.value||busy.value)return;const g=generation;phase.value='loading';error.value='';action.value=undefined;
    try{await readState(g)}catch(e){if(valid(g))error.value=message(e,text.value.errors.load)}finally{if(valid(g))phase.value=''}
  }
  function reset(){
    generation++;selection++;comparing=false;stop();remote.value=undefined;folder.value=undefined;base.value=undefined;local.value=undefined;forgetPreview();
    savedBaseline.value=undefined;outcome.value=undefined;step.value=1;action.value=undefined;pending.value=undefined;corruptPending.value=false;hasState.value=false;phase.value='';error.value='';notice.value='';adopt.value=false;deleteMissing.value=false;progress.value=0;hashed.value=0;
    if(!enabled.value)return;
    try{const raw=sessionStorage.getItem(storageKey());if(raw)pending.value=validateSyncPending(JSON.parse(raw),owner.value,id.value,baseURL);}
    catch(e){corruptPending.value=true;error.value=message(e,text.value.errors.pending);}
    void refresh();
  }
  watch(()=>[visible(),id.value,owner.value,props.disabled],reset,{immediate:true,flush:'sync'});
  watch([adopt,deleteMissing],()=>{forgetPreview();error.value='';action.value=undefined;if(comparing){selection++;stop();phase.value='';comparing=false;}},{flush:'sync'});
  onBeforeUnmount(()=>{alive=false;generation++;selection++;stop();});
  async function choose(event:Event){
    const input=event.target as HTMLInputElement,files=Array.from(input.files||[]);input.value='';
    if(!enabled.value||busy.value||pending.value||corruptPending.value)return;
    const g=generation,selected=++selection,current=()=>valid(g)&&selected===selection;
    forgetPreview();action.value=undefined;folder.value=undefined;base.value=undefined;local.value=undefined;savedBaseline.value=undefined;outcome.value=undefined;step.value=1;adopt.value=false;deleteMissing.value=false;notice.value='';error.value='';hashed.value=0;phase.value='reading';
    try{const result=await readSyncFolder(files,baseURL,id.value,current);if(current())folder.value=result;}
    catch(e){if(current())error.value=message(e,text.value.errors.failed)}finally{if(current())phase.value=''}
  }
  async function compare(){
    if(!canCompare.value)return;const g=generation,selected=selection,current=()=>valid(g)&&selection===selected;
    forgetPreview();error.value='';notice.value='';action.value=undefined;phase.value='loading';hashed.value=0;progress.value=0;comparing=true;
    try{
      const state=await readState(g);if(!current()||!state?.ready||!folder.value)return;
      const baseline=folder.value.binding?.manifest||state.manifest!;
      if(baseline.revision!==state.manifest?.revision)throw new SyncInputError('conflict');
      base.value=baseline;phase.value='hashing';local.value=await hashSyncFolder(folder.value,baseline,current,n=>{if(current())hashed.value=n});
      if(!current())return;
      const delta=plan.value;if(!delta)throw planned.value.error||new SyncInputError('select');if(!delta.changes.length){
        notice.value=text.value.unchanged;outcome.value={kind:'unchanged',status:'succeeded',changed_files:0,result_revision:baseline.revision,current:true};step.value=3;return;
      }
      const input:SyncDelta={version:1,spider_id:id.value,release_id:syncID(),base_revision:baseline.revision,
        files:delta.changes.flatMap(c=>c.after?[c.after]:[]),deletes:delta.changes.filter(c=>!c.after).map(c=>c.path)};
      phase.value='previewing';const source=axios.CancelToken.source();requests.add(source);
      try{
        const res=await post<SyncDelta,ResponseWithData<SyncPreview>>(endpoint()+'/preview-manifest',input,undefined,{timeout:150000,cancelToken:source.token,onUploadProgress:e=>{if(current()&&e.total)progress.value=Math.min(100,Math.floor(e.loaded/e.total*100))}});
        if(!current())return;
        const value=res?.data;
        const equal=(a:any,b:any)=>a===null&&b===null||!!a&&!!b&&a.path===b.path&&a.sha256===b.sha256&&a.size===b.size&&a.mode===b.mode;
        if(!value||value.release_id!==input.release_id||value.base_revision!==input.base_revision||value.result_revision!==delta.result.revision||!Array.isArray(value.changes)||value.changes.length!==delta.changes.length||!value.changes.every((c,i)=>c.path===delta.changes[i].path&&equal(c.before,delta.changes[i].before)&&equal(c.after,delta.changes[i].after)))throw new SyncInputError('response');
        meta.value=input;proposed.value=delta.result;preview.value=value;step.value=2;
      }finally{requests.delete(source)}
    }catch(e){if(current()){forgetPreview();error.value=message(e,text.value.errors.failed)}}finally{if(current()){phase.value='';comparing=false}}
  }
  async function write(p:SyncPending,url:string,payload:FormData|object,working:string){
    const g=generation;phase.value=working;error.value='';notice.value='';progress.value=0;const source=axios.CancelToken.source();requests.add(source);
    try{
      savePending(p);
      const res=await post<any,ResponseWithData<SyncReceipt>>(endpoint()+url,payload,undefined,{timeout:150000,cancelToken:source.token,onUploadProgress:e=>{if(valid(g)&&e.total)progress.value=Math.min(100,Math.floor(e.loaded/e.total*100))}});
      if(!valid(g))return;
      if(res?.data?.release_id!==p.release_id||!(p.kind==='recover'?res.data.status==='reverted':res.data.status==='succeeded'&&res.data.result_revision===p.result_revision))throw new SyncInputError('response');
      // A separate authenticated GET proves the current revision and reconciles
      // both normal acknowledgement and a lost response. Never repeat the POST.
      await readState(g);
    }catch(e){
      if(valid(g)){
        error.value=message(e,text.value.errors.failed);
        const rejectedStatus=(e as {response?:{status?:number}}|undefined)?.response?.status;
        if(pending.value){notice.value=text.value.uncertain;try{
          await readState(g);
          // A definitive 4xx plus a receipt read proving this ID was not
          // admitted is a rejection, not an unknown publication. Never retry.
          if(pending.value&&typeof rejectedStatus==='number'&&rejectedStatus>=400&&rejectedStatus<500&&remote.value?.ready&&!remote.value.history.some(r=>r.release_id===p.release_id)){
            removePending();forgetPreview();if(!folder.value?.binding)adopt.value=false;notice.value='';error.value=message(e,text.value.errors.failed);
          }else if(!pending.value&&savedBaseline.value)error.value='';
        }catch{/* User can explicitly refresh without resubmitting. */}}
      }
    }finally{requests.delete(source);if(valid(g))phase.value=''}
  }
  async function publish(){
    if(!canPublish.value||!meta.value||!proposed.value||!folder.value)return;
    const input=meta.value,result=proposed.value;
    const p:SyncPending={version:1,owner:owner.value,spider_id:id.value,base_url:baseURL,release_id:input.release_id,kind:'publish',base_revision:input.base_revision,result_revision:result.revision};
    let form:FormData;try{form=syncForm(input,folder.value)}catch(e){error.value=message(e,text.value.errors.failed);return;}
    await write(p,'/publish-files',form,'publishing');
  }
  function backToSelect(){
    if(!enabled.value||busy.value||pending.value||corruptPending.value||step.value!==2)return;
    forgetPreview();step.value=1;error.value='';notice.value='';
  }
  function startOver(){
    if(!enabled.value||busy.value||pending.value||corruptPending.value)return;
    forgetPreview();folder.value=undefined;base.value=undefined;local.value=undefined;outcome.value=undefined;savedBaseline.value=undefined;
    action.value=undefined;adopt.value=false;deleteMissing.value=false;step.value=1;error.value='';notice.value='';hashed.value=0;progress.value=0;
  }
  function canRollback(row:SyncReceipt){return !!(enabled.value&&!busy.value&&!pending.value&&!corruptPending.value&&remote.value?.ready&&row.status==='succeeded'&&remote.value.manifest?.revision===row.result_revision);}
  function canRecover(row:SyncReceipt){return enabled.value&&!busy.value&&!corruptPending.value&&['prepared','applying','recovery_required'].includes(row.status)&&(!pending.value||pending.value.release_id===row.release_id);}
  function prepareAction(kind:'rollback'|'recover'|'clear',row?:SyncReceipt){
    if(kind==='rollback'&&(!row||!canRollback(row))||kind==='recover'&&(!row||!canRecover(row))||kind==='clear'&&(!enabled.value||busy.value||!hasState.value||!remote.value?.ready))return;
    action.value={kind,row};
  }
  async function commitAction(){
    const current=action.value;if(!current||!enabled.value||busy.value)return;
    if(current.kind==='clear'){try{removePending();action.value=undefined;forgetPreview();notice.value=text.value.notRecorded;}catch(e){error.value=message(e,text.value.errors.pending)};return;}
    const row=current.row!;
    if(current.kind==='rollback'?!canRollback(row):!canRecover(row))return;
    const recovering=current.kind==='recover',release=recovering?row.release_id:syncID(),expected=remote.value?.manifest?.revision||row.result_revision;
    const p:SyncPending={version:1,owner:owner.value,spider_id:id.value,base_url:baseURL,release_id:release,kind:current.kind,base_revision:expected,result_revision:row.base_revision};
    await write(p,'/'+current.kind,recovering?{release_id:row.release_id}:{release_id:row.release_id,expected_revision:expected,operation_id:release},recovering?'recovering':'rollingBack');
  }
  function saveBlob(blob:Blob,name:string){
    const url=URL.createObjectURL(blob),link=document.createElement('a');
    try{link.href=url;link.download=name;link.hidden=true;document.body.appendChild(link);link.click();}finally{link.remove();setTimeout(()=>URL.revokeObjectURL(url),1000)}
  }
  async function download(kind:'workspace'|'client'){
    if(!enabled.value||busy.value||kind==='workspace'&&!remote.value?.ready)return;
    const g=generation;phase.value=kind==='workspace'?'downloadingWorkspace':'downloadingClient';error.value='';const source=axios.CancelToken.source();requests.add(source);
    try{
      const blob=await get<never,Blob>(kind==='workspace'?endpoint()+'/snapshot':'/integrations/project-sync-client',kind==='workspace'?{format:'workspace',base_url:baseURL}:undefined,{responseType:'blob',timeout:150000,cancelToken:source.token});
      if(!valid(g))return;
      if(!(blob instanceof Blob)||blob.size<4||blob.size>(kind==='workspace'?MAX_BUNDLE:128*1024))throw new SyncInputError('download');
      if(kind==='workspace'){const magic=new Uint8Array(await blob.slice(0,4).arrayBuffer());if(magic[0]!==80||magic[1]!==75||magic[2]!==3||magic[3]!==4)throw new SyncInputError('download');}
      else if(!(await blob.slice(0,100).text()).startsWith('# Crawlablite local project sync client v1'))throw new SyncInputError('download');
      if(valid(g)){saveBlob(blob,kind==='workspace'?`crawler-${id.value}.zip`:'crawlablite_sync.py');return true;}
    }catch(e){if(valid(g))error.value=message(e,text.value.errors.download)}finally{requests.delete(source);if(valid(g))phase.value=''}
  }
  function downloadBaseline(){if(!enabled.value||busy.value||!savedBaseline.value)return;saveBlob(new Blob([JSON.stringify({version:1,base_url:baseURL,manifest:savedBaseline.value},null,2)],{type:'application/json'}),BINDING);}
  const bytes=(n:number)=>n<1024?`${n} B`:n<1024**2?`${(n/1024).toFixed(1)} KiB`:`${(n/1024**2).toFixed(1)} MiB`;
  return {text,id,owner,baseURL,remote,folder,base,local,preview,meta,pending,corruptPending,savedBaseline,action,phase,error,notice,adopt,deleteMissing,progress,hashed,busy,writing,enabled,plan,missing,counts,canCompare,canPublish,step,outcome,
    refresh,choose,compare,publish,download,downloadBaseline,canRollback,canRecover,prepareAction,commitAction,backToSelect,startOver,bytes};
}
