import {computed,onBeforeUnmount,ref,watch} from 'vue';
import {useI18n} from 'vue-i18n';
import {useStore} from 'vuex';
import useRequest from '@/services/request';
import {isYearbookActive,yearbookEn,yearbookPercent,yearbookZh,type YearbookJob} from './yearbookText';

export default function useYearbook(){
  const {locale}=useI18n(),store=useStore(),{get,post,del}=useRequest();
  const text=computed(()=>String(locale.value).startsWith('zh')?yearbookZh:yearbookEn);
  const mode=ref<'single'|'batch'>('single'),selected=ref<Array<{file:File;path:string}>>([]),numbered=ref(true);
  const job=ref<YearbookJob>(),posting=ref(false),downloading=ref(false),cancelling=ref(false),restoring=ref(false),uploadPercent=ref(0);
  const error=ref(''),pollError=ref(false),helpOpen=ref(false),skipped=ref(0);
  const owner=computed(()=>store.getters['user/me']?._id||'');
  const busy=computed(()=>posting.value||cancelling.value||isYearbookActive(job.value));
  const locked=computed(()=>busy.value||restoring.value||!!job.value||(pollError.value&&!job.value));
  const percent=computed(()=>posting.value?uploadPercent.value:yearbookPercent(job.value));
  const phase=computed(()=>posting.value?text.value.uploading:job.value?.status==='queued'?text.value.queued:isYearbookActive(job.value)?({scanning:text.value.scanning,parsing:text.value.parsing,packaging:text.value.packaging,finished:text.value.packaging}[job.value?.progress.phase]||text.value.parsing):text.value[job.value?.status||'finished']);
  const totalBytes=computed(()=>selected.value.reduce((sum,item)=>sum+item.file.size,0));
  const fileList=computed(()=>selected.value.slice(0,8));
  const canStart=computed(()=>!locked.value&&!!owner.value&&selected.value.length>0);
  let alive=true,generation=0,requestID='',timer:ReturnType<typeof setTimeout>|undefined;
  const inFlight=new Set<number>();
  const id=()=>Array.from(crypto.getRandomValues(new Uint8Array(16)),v=>v.toString(16).padStart(2,'0')).join('');
  const key=()=>owner.value?'crawlablite.yearbook.request.'+owner.value:'';
  const remember=(value:string)=>{try{if(key())value?sessionStorage.setItem(key(),value):sessionStorage.removeItem(key());}catch{}};
  const remembered=()=>{try{return key()?sessionStorage.getItem(key())||'':'';}catch{return '';}};
  const stop=()=>{if(timer!==undefined)clearTimeout(timer);timer=undefined;};
  const message=(e:any,fallback:string)=>typeof e?.response?.data?.error==='string'?e.response.data.error.slice(0,600):fallback;
  const accept=(value:YearbookJob,g:number)=>{if(!alive||g!==generation)return;job.value=value;mode.value=value.mode;selected.value=[];error.value='';pollError.value=false;schedule(g);};
  function schedule(g:number){stop();if(alive&&g===generation&&isYearbookActive(job.value))timer=setTimeout(()=>poll(g),1500);}
  async function poll(g=generation){
    if(!alive||g!==generation||!job.value||inFlight.has(g))return;inFlight.add(g);stop();
    try{const result=await get<YearbookJob>('/tools/yearbook/jobs/'+job.value.id,undefined,{timeout:15000});accept(result.data,g);}
    catch(e:any){if(alive&&g===generation){if(e?.response?.status===404){remember('');job.value=undefined;error.value=text.value.expired;}else pollError.value=true;}}
    finally{inFlight.delete(g);}
  }
  async function restore(value:string,g:number,expiredMessage=true){
    if(!/^[a-f0-9]{32}$/.test(value))return;
    restoring.value=true;
    try{const result=await get<YearbookJob>('/tools/yearbook/jobs',{request_id:value},{timeout:15000});if(alive&&g===generation){requestID=value;accept(result.data,g);}}
    catch(e:any){if(alive&&g===generation){if(e?.response?.status===404){if(expiredMessage){remember('');error.value=text.value.expired;}}else{requestID=value;pollError.value=true;}}}
    finally{if(alive&&g===generation)restoring.value=false;}
  }
  watch(owner,()=>{generation++;stop();posting.value=false;downloading.value=false;cancelling.value=false;restoring.value=false;job.value=undefined;selected.value=[];skipped.value=0;error.value='';pollError.value=false;requestID='';const saved=remembered();if(saved)void restore(saved,generation);},{immediate:true});
  onBeforeUnmount(()=>{alive=false;generation++;stop();});
  function setMode(value:'single'|'batch'){if(locked.value)return;mode.value=value;selected.value=[];skipped.value=0;requestID='';error.value='';}
  function choose(files:FileList|File[]|null){
    if(locked.value||!files)return;
    const all=Array.from(files).map(file=>({file,path:(file as File&{webkitRelativePath?:string}).webkitRelativePath||file.name}));
    const entries=mode.value==='single'?all:all.filter(item=>/\.(xls|xlsx|zip|tar|tgz|tbz2|txz)$|\.tar\.(gz|bz2|xz)$/i.test(item.path)&&!item.file.name.startsWith('~$'));
    if(!entries.length){error.value=text.value.noMatches;return;}
    const next=mode.value==='single'?entries:[...selected.value,...entries];
    if(mode.value==='single'&&(next.length!==1||!/\.(xls|xlsx)$/i.test(next[0]?.file.name||''))){error.value=text.value.unsupported;return;}
    if(next.length>500){error.value=text.value.tooMany;return;}
    if(next.reduce((sum,item)=>sum+item.file.size,0)>(mode.value==='single'?20:64)*1024**2){error.value=text.value.tooLarge;return;}
    selected.value=next;skipped.value+=all.length-entries.length;requestID='';error.value='';
  }
  function onChoose(event:Event){const input=event.target as HTMLInputElement;choose(input.files);input.value='';}
  function drop(event:DragEvent){choose(event.dataTransfer?.files||null);}
  function remove(index:number){if(locked.value)return;selected.value.splice(index,1);requestID='';error.value='';}
  function clear(){if(locked.value)return;selected.value=[];skipped.value=0;requestID='';error.value='';}
  async function start(){
    if(!canStart.value)return;posting.value=true;error.value='';pollError.value=false;uploadPercent.value=0;
    const g=generation;requestID=requestID||id();remember(requestID);
    const form=new FormData();form.append('manifest',JSON.stringify({mode:mode.value,numbered:numbered.value,request_id:requestID,paths:selected.value.map(item=>item.path)}));
    for(const item of selected.value)form.append('files',item.file,item.file.name);
    // Leave time for the server's two-minute upload deadline to return its 408.
    try{const result=await post<FormData,ResponseWithData<YearbookJob>>('/tools/yearbook/jobs',form,undefined,{timeout:130000,onUploadProgress:(event)=>{if(alive&&g===generation&&event.total)uploadPercent.value=Math.min(100,Math.floor(event.loaded/event.total*100));}});accept(result.data,g);}
    catch(e:any){if(alive&&g===generation){error.value=message(e,text.value.submitError);if(!e?.response?.status||e.response.status>=500)await restore(requestID,g,false);else remember('');}}
    finally{if(alive&&g===generation)posting.value=false;}
  }
  async function reconnect(){if(job.value)await poll();else if(requestID)await restore(requestID,generation);}
  async function reset(){
    if(posting.value||cancelling.value)return;cancelling.value=true;error.value='';const g=generation;
    try{if(job.value){try{await del('/tools/yearbook/jobs/'+job.value.id);}catch(e:any){if(e?.response?.status!==404)throw e;}}
      if(alive&&g===generation){generation++;stop();remember('');job.value=undefined;selected.value=[];skipped.value=0;requestID='';pollError.value=false;cancelling.value=false;downloading.value=false;}}
    catch(e){if(alive&&g===generation)error.value=message(e,text.value.cancelError);}
    finally{if(alive&&g===generation)cancelling.value=false;}
  }
  async function download(){
    if(!job.value?.size||downloading.value)return;downloading.value=true;error.value='';const g=generation,current=job.value;
    try{const blob=await get<never,Blob>('/tools/yearbook/jobs/'+current.id+'/download',undefined,{responseType:'blob',timeout:60000});
      if(!alive||g!==generation)return;
      if(!(blob instanceof Blob)||blob.size<4||blob.size>32*1024**2)throw Error('Invalid result');
      const magic=new Uint8Array(await blob.slice(0,4).arrayBuffer());if(magic[0]!==0x50||magic[1]!==0x4b||magic[2]!==3||magic[3]!==4)throw Error('Invalid result');
      if(!alive||g!==generation)return;
      const url=URL.createObjectURL(blob),link=document.createElement('a');
      try{link.href=url;link.download=current.filename;link.hidden=true;document.body.appendChild(link);link.click();}finally{link.remove();setTimeout(()=>URL.revokeObjectURL(url),1000);}
    }catch(e:any){if(alive&&g===generation){if(e?.response?.status===404){remember('');job.value=undefined;error.value=text.value.expired;}else error.value=text.value.downloadError;}}
    finally{if(alive&&g===generation)downloading.value=false;}
  }
  const bytes=(n:number)=>n<1024?`${n} B`:(n/1024**2>=1?`${(n/1024**2).toFixed(1)} MiB`:`${(n/1024).toFixed(1)} KiB`);
  return {text,mode,selected,numbered,job,posting,downloading,cancelling,restoring,uploadPercent,error,pollError,helpOpen,skipped,busy,locked,percent,phase,totalBytes,fileList,canStart,
    setMode,onChoose,drop,remove,clear,start,reconnect,reset,download,bytes,isActive:isYearbookActive};
}
