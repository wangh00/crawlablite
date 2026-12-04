<template>
  <section class="schedule-history" :aria-label="text.history">
    <header class="schedule-history-head">
      <div><h2>{{text.history}}</h2><p>{{text.historyHelp}}</p></div>
      <el-button size="small" :loading="loading" @click="refresh">{{text.refresh}}</el-button>
    </header>
    <p v-if="error" class="schedule-history-placeholder" role="alert">{{text.historyError}}</p>
    <template v-else-if="record">
      <div class="schedule-history-next">
        <span>{{text.next}}</span>
        <strong>{{clock?.value||text.nextState[record.next_run.state]||'—'}}</strong>
        <small v-if="clock">
          {{clock.offset}}<template v-if="record.next_run.time_zone&&record.next_run.time_zone!=='Local'"> · {{record.next_run.time_zone}}</template>
          · {{text.platformZone}}
        </small>
      </div>
      <div class="schedule-history-label">
        <span>{{text.localClock}}</span><span>{{text.recent}}</span>
      </div>
      <ul v-if="record.triggers.length" role="list" class="schedule-history-list">
        <li v-for="row in record.triggers" :key="row._id">
          <time :datetime="row.triggered_at" :title="row.triggered_at">{{showDate(row.triggered_at)}}</time>
          <div>
            <el-tag size="small" effect="plain" :type="tags[row.state]">{{text.state[row.state]}}</el-tag>
            <p v-if="row.reason">{{text.reason[row.reason]}}</p>
          </div>
          <div v-if="row.task_ids?.length" class="schedule-history-links" :aria-label="text.task">
            <router-link v-for="(id,index) in row.task_ids" :key="id" :to="'/tasks/'+id">
              {{text.viewTask}}<template v-if="row.task_count>1"> {{index+1}}</template>
            </router-link>
            <router-link v-if="row.task_count>row.task_ids.length" :to="'/schedules/'+scheduleId+'/tasks'">
              {{text.allTasks}} ({{row.task_count}})
            </router-link>
          </div>
        </li>
      </ul>
      <p v-else class="schedule-history-placeholder">{{text.historyEmpty}}</p>
    </template>
    <p v-else class="schedule-history-placeholder" role="status">{{text.historyLoading}}</p>
  </section>
</template>

<script setup lang="ts">
import {computed,onBeforeUnmount,ref,watch} from 'vue';
import {useStore} from 'vuex';
import useRequest from '@/services/request';
import {schedulerClock,useScheduleText,type ScheduleTriggerData} from '@/components/schedule/scheduleText';

const props=defineProps<{scheduleId:string;plan?:Schedule}>();
const store=useStore();
const owner=computed(()=>store.getters['user/me']?._id);
const text=useScheduleText(),{get}=useRequest();
const record=ref<ScheduleTriggerData>();
const clock=computed(()=>schedulerClock(record.value?.next_run.at));
const tags={queued:'success',partial:'warning',not_queued:'danger',unconfirmed:'info'} as const;
const loading=ref(false),error=ref(false);
let generation=0;
let controller:AbortController|undefined;

async function refresh(){
  const revision=++generation;
  controller?.abort();
  record.value=undefined;
  loading.value=false;
  error.value=false;
  if(!props.scheduleId||!owner.value)return;
  controller=new AbortController();
  loading.value=true;
  try{
    const res=await get<ScheduleTriggerData>('/schedules/'+encodeURIComponent(props.scheduleId)+'/triggers',
      undefined,{signal:controller.signal,timeout:12000});
    if(revision!==generation)return;
    if(!res.data?.next_run||!Array.isArray(res.data.triggers))throw new Error('Invalid schedule trigger response');
    record.value=res.data;
  }catch{
    if(revision===generation)error.value=true;
  }finally{
    if(revision===generation)loading.value=false;
  }
}
function showDate(value:string){
  const date=new Date(value);
  return Number.isNaN(date.getTime())?'—':date.toLocaleString();
}
watch([()=>props.scheduleId,()=>props.plan,owner],refresh,{immediate:true});
onBeforeUnmount(()=>{generation++;controller?.abort();});
</script>

<style scoped>
.schedule-history { border:1px solid var(--ui-border,#e2e8f0); border-radius:10px; background:var(--ui-panel,#fff); margin-bottom:20px; }
.schedule-history-head { display:flex; justify-content:space-between; align-items:flex-start; gap:12px; padding:16px 18px; }
.schedule-history-head h2 { margin:0; color:var(--ui-text,#17212f); font-size:16px; font-weight:650; }
.schedule-history-head p,.schedule-history-placeholder { color:var(--ui-secondary,#536274); font-size:13px; line-height:1.6; margin:5px 0 0; }
.schedule-history-next { display:flex; flex-wrap:wrap; align-items:baseline; gap:6px 12px; margin:0 18px 12px; padding:10px 12px; border-radius:6px; background:var(--ui-raised,#f8fafc); font-size:13px; }
.schedule-history-next strong { font-variant-numeric:tabular-nums; }
.schedule-history-next span,.schedule-history-next small,.schedule-history-label { color:var(--ui-secondary,#536274); }
.schedule-history-label { display:flex; justify-content:space-between; gap:10px; flex-wrap:wrap; font-size:12px; padding:5px 18px 10px; }
.schedule-history-list { margin:0; padding:0; list-style:none; }
.schedule-history-list li { display:grid; grid-template-columns:minmax(130px,170px) minmax(0,1fr) minmax(0,auto); gap:12px; border-top:1px solid var(--ui-border,#e2e8f0); padding:12px 18px; font-size:13px; }
.schedule-history-list time { line-height:1.65; font-variant-numeric:tabular-nums; overflow-wrap:anywhere; }
.schedule-history-list p { margin:4px 0 0; color:var(--ui-secondary,#536274); overflow-wrap:anywhere; }
.schedule-history-links { display:flex; flex-wrap:wrap; align-items:baseline; gap:6px 10px; max-width:220px; }
.schedule-history-links a { color:var(--ui-text,#17212f); text-decoration:underline; }
.schedule-history-placeholder { padding:8px 18px 16px; }
@media(max-width:640px){.schedule-history-list li{grid-template-columns:minmax(0,1fr);gap:5px}.schedule-history-head,.schedule-history-label,.schedule-history-list li{padding-inline:12px}.schedule-history-next{margin-inline:12px}}
</style>
