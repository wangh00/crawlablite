import {onBeforeUnmount,ref,watch,type Ref} from 'vue';
import useRequest from '@/services/request';
import type {ScheduleCronPreview} from './scheduleText';

export function useSchedulePreview(expression:Ref<string>){
  const {get}=useRequest();
  const result=ref<ScheduleCronPreview>();
  const state=ref<'idle'|'pending'|'ready'|'error'>('idle');
  let version=0;
  let timer:ReturnType<typeof setTimeout>|undefined;
  let controller:AbortController|undefined;
  function stop(){
    if(timer!==undefined)clearTimeout(timer);
    controller?.abort();
  }
  watch(expression,input=>{
    const revision=++version;
    stop();
    result.value=undefined;
    if(!input){state.value='idle';return;}
    state.value='pending';
    timer=setTimeout(async()=>{
      controller=new AbortController();
      try{
        const reply=await get<ScheduleCronPreview>('/schedules/cron-preview',{cron:input},{signal:controller.signal,timeout:10000});
        if(revision!==version)return;
        result.value=reply.data;
        state.value='ready';
      }catch{
        if(revision===version)state.value='error';
      }
    },250);
  },{immediate:true,flush:'sync'});
  onBeforeUnmount(()=>{version++;stop();});
  return {result,state};
}
