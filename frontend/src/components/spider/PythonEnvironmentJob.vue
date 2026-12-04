<template>
  <section v-if="nonzeroId(jobId)" class="python-operation" :aria-label="compact?text.projectLog:text.console">
    <div class="operation-heading">
      <div><strong>{{ compact?text.projectLog:text.console }}</strong><p v-if="!compact">{{ text.consoleHint }}</p></div>
      <span v-if="job && !compact" class="operation-status" :class="job.status" role="status">{{ environmentStatus(job.status,text) }}</span>
    </div>
    <div v-if="job" class="operation-context">
      <span>{{ environmentJobKind(job.kind,text) }}<template v-if="job.requirement_path"> · <code>{{ job.requirement_path }}</code></template><template v-if="job.target_sdk_version"> · <code>{{ job.expected_sdk_version }} → {{ job.target_sdk_version }}</code></template></span>
      <span v-if="targetName && !compact">{{ text.target }}：{{ targetName }}</span>
    </div>
    <p v-if="error" class="operation-error" role="alert">{{ text.connectionLost }} <button type="button" @click="reload">{{ text.retry }}</button></p>
    <p v-if="job?.error" class="operation-error" role="alert">{{ job.error }}</p>
    <div v-if="job" class="operation-progress-area"><OperationProgress :percent="job.status==='succeeded'?100:null" :active="environmentPending(job.status)" :tone="job.status==='failed'?'error':'normal'" :label="stage" :description="text.running"/><div class="operation-phases"><span v-for="phase in phases" :key="phase" :class="{current:job.phase===phase}" :aria-current="job.phase===phase?'step':undefined">{{ environmentPhase(phase,text) }}</span></div></div>
    <div class="console-toolbar">
      <span role="status">{{ stage }}</span>
      <label><input v-model="follow" type="checkbox"/>{{ text.follow }}</label>
    </div>
    <pre ref="consoleElement" class="console-output" tabindex="0" :aria-label="text.logs">{{ output || emptyOutput }}</pre>
    <p v-if="job?.log_truncated" class="tail-note">{{ text.tailHint }}</p>
    <div class="console-footer"><span>{{ reportedAt ? text.lastReport+' · '+reportedAt : text.noReport }}</span><details v-if="compact" class="operation-details"><summary>{{ text.operationDetails }}</summary><p>{{ text.consoleHint }}</p><code :title="text.jobId">{{ jobId }}</code></details><code v-else :title="text.jobId">{{ jobId }}</code></div>
  </section>
</template>
<script lang="ts" setup>
import {computed,ref,watch,nextTick,onBeforeUnmount} from 'vue';
import useRequest from '@/services/request';
import OperationProgress from '@/components/progress/OperationProgress.vue';
import {useVisiblePoll} from '@/utils/visiblePoll';
import {usePythonEnvironmentText,environmentStatus,environmentPending,environmentPhase,environmentJobKind,consoleOutput,nonzeroId,PythonEnvironmentJob} from '@/utils/pythonEnvironment';

const props=defineProps<{jobId?:string;targetName?:string;compact?:boolean;endpoint?:string}>(),emit=defineEmits(['done','change']);
const text=usePythonEnvironmentText(),{get}=useRequest();
const job=ref<PythonEnvironmentJob>(),error=ref(''),follow=ref(true),consoleElement=ref<HTMLElement>();
let revision=0,disposed=false,emitted='';
const phases=computed(()=>job.value?.kind==='delete'?['starting','deleting']:job.value?.kind==='inspect'?['starting','checking','inventory']:job.value?.kind==='upgrade-sdk'?['starting','preflighting','installing','checking','inventory']:props.endpoint?.includes('node')?['starting','installing','checking','publishing']:job.value?.kind==='create'?['starting','creating','installing','checking','inventory']:['starting','installing','checking','inventory']);
const output=computed(()=>consoleOutput(job.value?.logs));
const emptyOutput=computed(()=>!job.value?text.value.reading:job.value.status==='queued'?text.value.queuedHint:text.value.logsPending);
const stage=computed(()=>!job.value?text.value.reading:job.value.status==='queued'?text.value.queued:environmentPending(job.value.status)?environmentPhase(job.value.phase,text.value):environmentStatus(job.value.status,text.value));
const reportedAt=computed(()=>{const raw=job.value?.log_updated_ts;if(!raw)return '';const date=new Date(raw);return Number.isNaN(date.getTime())||date.getUTCFullYear()<2000?'':date.toLocaleString();});
const scrollToEnd=async()=>{await nextTick();if(!disposed&&follow.value&&consoleElement.value)consoleElement.value.scrollTop=consoleElement.value.scrollHeight;};
watch(output,scrollToEnd);watch(follow,value=>{if(value)scrollToEnd();});
const load=async(id:string,rev:number)=>{
  try{
    const response=await get(`${props.endpoint||'/python-environment-jobs'}/${id}`,undefined,{timeout:10000});
    if(disposed||rev!==revision)return;
    job.value=response.data;error.value='';emit('change',job.value);
    if(!environmentPending(job.value?.status)&&job.value&&emitted!==id){emitted=id;emit('done',job.value);}
  }catch{if(!disposed&&rev===revision)error.value=text.value.loadFailed;}
};
const {refresh}=useVisiblePoll(async()=>{if(nonzeroId(props.jobId))await load(props.jobId!,revision);},()=>environmentPending(job.value?.status)&&!error.value?2000:false,false);
const reload=()=>{revision++;void refresh();};
watch([()=>props.jobId,()=>props.endpoint],()=>{job.value=undefined;error.value='';follow.value=true;emitted='';reload();},{immediate:true});
onBeforeUnmount(()=>{disposed=true;revision++;});
</script>
<style scoped>
.operation-progress-area{padding:0 16px 14px}.operation-phases{display:flex;flex-wrap:wrap;gap:6px 16px;margin-top:10px;color:#89958b;font-size:10px}.operation-phases .current{color:#326c52;font-weight:600}

.python-operation{border:1px solid #dbe4de;border-radius:9px;margin-top:18px;overflow:hidden;font-size:12px;min-width:0;background:#fff}.operation-heading{display:flex;justify-content:space-between;align-items:flex-start;gap:12px;padding:15px 16px 8px}.operation-heading strong{font-size:13px;font-weight:600;color:#344e3e}.operation-heading p{font-size:11px;color:#7b897f;line-height:1.7;margin:5px 0 0}.operation-status{font-size:11px;color:#47755c;background:#edf5ef;border-radius:4px;padding:3px 8px;white-space:nowrap}.operation-status.failed{color:#a45148;background:#faf0ec}.operation-status.queued{color:#937438;background:#faf5e9}.operation-context{display:flex;flex-wrap:wrap;gap:6px 22px;padding:0 16px 12px;color:#6f8075;font-size:11px;overflow-wrap:anywhere}.operation-error{color:#a45148;margin:0;padding:8px 16px;line-height:1.8;overflow-wrap:anywhere}.operation-error button{border:0;background:transparent;color:#326c52;font:inherit;text-decoration:underline;cursor:pointer;padding:0 4px}.console-toolbar{display:flex;justify-content:space-between;gap:12px;background:#263a30;color:#ceddd2;padding:8px 14px;font-size:11px}.console-toolbar label{display:flex;align-items:center;gap:5px;white-space:nowrap;cursor:pointer}.console-toolbar input{accent-color:#83ad91;margin:0}.console-output{box-sizing:border-box;max-height:320px;min-height:150px;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere;tab-size:4;font:12px/1.8 Consolas,'Microsoft YaHei',monospace;background:#1e2d25;color:#dce8df;padding:14px 16px;margin:0}.console-output:focus-visible{outline:2px solid #83ad91;outline-offset:-2px}.console-footer{display:flex;justify-content:space-between;flex-wrap:wrap;gap:6px 16px;color:#89958b;font-size:10px;padding:9px 14px;overflow-wrap:anywhere}.console-footer code{font-size:10px}.tail-note{margin:0;background:#faf6ea;color:#8a7042;padding:8px 14px;font-size:11px;line-height:1.7}.python-operation button:focus-visible{outline:2px solid #688774;outline-offset:2px}
@media(max-width:520px){.operation-heading{padding:12px}.operation-context{padding:0 12px 10px}.console-output{font-size:11px;padding:12px;max-height:300px}.console-toolbar{padding:8px 12px}.console-footer{padding:9px 12px}}
.operation-details summary{cursor:pointer;color:#5e7d68}.operation-details[open]{flex-basis:100%}.operation-details p{margin:7px 0;line-height:1.7}.operation-details summary:focus-visible{outline:2px solid #688774;outline-offset:3px}
</style>
