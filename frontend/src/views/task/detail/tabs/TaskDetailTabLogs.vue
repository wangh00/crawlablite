<template>
  <Teleport to="body" :disabled="!expanded">
    <section ref="reader" class="task-detail-tab-logs" :class="{'is-expanded':expanded}" :role="expanded?'dialog':'region'" :aria-modal="expanded?'true':undefined" :aria-label="t('modernUi.taskLogTitle')">
      <div class="log-toolbar">
        <div class="log-filters">
          <el-select v-model="level" size="small" class="level-filter" :disabled="rawView" :aria-label="t('modernUi.taskLogLevel')">
            <el-option value="ALL" :label="t('modernUi.taskLogAllLevels')"/>
            <el-option v-for="item in taskLogLevels" :key="item" :value="item" :label="item==='OTHER'?t('modernUi.taskLogOther'):item"/>
          </el-select>
          <el-input v-model="keyword" size="small" class="keyword-filter" :disabled="rawView" clearable :maxlength="200" :placeholder="t('modernUi.taskLogSearchPage')" :aria-label="t('modernUi.taskLogSearchPage')"/>
        </div>
        <div class="log-tools">
          <el-button size="small" class="log-latest" :class="{'is-following':live && state.logFollow}" :loading="state.logLoading && !live" :title="live?t(state.logFollow?'modernUi.taskLogPauseFollow':'modernUi.taskLogResumeFollow'):t('modernUi.taskLogLatest')" :aria-pressed="live?state.logFollow:undefined" @click="toggleFollow">
            <span v-if="live" class="follow-dot" :class="{paused:!state.logFollow}" aria-hidden="true"/>
            {{ live?t(state.logFollow?'modernUi.taskLogFollowing':'modernUi.taskLogResumeFollow'):t('modernUi.taskLogLatest') }}
          </el-button>
          <button type="button" class="log-icon-button" data-expand :title="t(expanded?'modernUi.taskLogExitExpand':'modernUi.taskLogExpand')" :aria-label="t(expanded?'modernUi.taskLogExitExpand':'modernUi.taskLogExpand')" :aria-pressed="expanded" @click="expanded=!expanded">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path v-if="expanded" d="M4 9h5V4m11 5h-5V4M4 15h5v5m11-5h-5v5"/><path v-else d="M9 4H4v5m11-5h5v5M4 15v5h5m11-5v5h-5"/></svg>
          </button>
          <details ref="options" class="log-options" :open="optionsOpen" @toggle="onOptionsToggle">
            <summary class="log-icon-button" :title="t('modernUi.taskLogOptions')" :aria-label="t('modernUi.taskLogOptions')"><svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="5" cy="12" r="1.7"/><circle cx="12" cy="12" r="1.7"/><circle cx="19" cy="12" r="1.7"/></svg></summary>
            <div class="log-options-panel">
              <button type="button" class="log-download" :disabled="downloading" @click="download">{{ downloading?t('modernUi.taskLogDownloading'):t('modernUi.taskLogDownload') }}</button>
              <label><input v-model="lineWrapping" type="checkbox">{{ t('modernUi.taskLogWrap') }}</label>
              <label><input v-model="rawView" type="checkbox">{{ t('modernUi.taskLogRaw') }}</label>
              <label class="log-page-size">{{ t('modernUi.taskLogPageSize') }}<select :value="size" @change="changePageSize"><option v-for="n in pageSizes" :key="n" :value="n">{{ n }}</option></select></label>
              <div class="log-options-help">
                <p>{{ t('modernUi.taskLogRecognitionHint') }}</p>
                <p v-if="state.logMeta">{{ t('modernUi.taskLogPolicy',{size:formatBytes(state.logMeta.max_task_bytes)}) }}</p>
                <p v-if="state.logMeta?.rotated">{{ t('modernUi.taskLogRotated') }}</p>
                <p v-if="state.logMeta?.lines_clipped">{{ t('modernUi.taskLogClipped') }}</p>
                <p v-if="!rawView && view.clipped">{{ t('modernUi.taskLogViewClipped') }}</p>
                <p v-if="rawView">{{ t('modernUi.taskLogRawPage') }}</p>
              </div>
            </div>
          </details>
        </div>
      </div>
      <div v-if="state.logError || downloadError" class="log-notice error" role="alert"><span>{{ t(downloadError?'modernUi.taskLogDownloadFailed':'modernUi.taskLogReadFailed') }}</span><button type="button" @click="retry">{{ t('modernUi.taskLogRetry') }}</button></div>
      <div v-else-if="state.logMeta?.write_paused" class="log-notice error" role="alert">{{ t(state.logMeta.pause_reason==='quota'?'modernUi.taskLogQuotaPaused':'modernUi.taskLogDiskPaused') }}</div>
      <div class="log-container" :aria-busy="state.logLoading">
        <div ref="log" class="log"/>
        <div v-if="!state.logLoading && !state.logContent && !state.logError" class="log-empty" role="status">{{ t(state.logMeta?.cleared_reason?'modernUi.taskLogCleared':'modernUi.taskLogEmpty') }}</div>
        <div v-else-if="!rawView && entries.length>0 && filtered.length===0" class="log-empty" role="status">{{ t('modernUi.taskLogNoMatches') }}<button type="button" @click="clearFilters">{{ t('modernUi.taskLogClearFilters') }}</button></div>
      </div>
      <footer class="log-footer">
        <div class="log-status" aria-live="polite">
          <span>{{ !rawView && filtering?t('modernUi.taskLogPageCount',{shown:filtered.length,total:entries.length}):t('modernUi.taskLogTotal',{total:state.logTotal.toLocaleString()}) }}</span>
          <span v-if="live && !state.logFollow" class="log-paused">{{ t('modernUi.taskLogFollowPaused') }}</span>
          <button v-if="state.logMeta?.lines_clipped || (!rawView && view.clipped) || state.logMeta?.rotated || state.logMeta?.cleared_reason" type="button" class="log-preview-status" @click="optionsOpen=!optionsOpen">{{ t('modernUi.taskLogWindowInfo') }}</button>
        </div>
        <el-pagination v-if="state.logTotal>size" small :pager-count="5" :current-page="page" :page-size="size" :total="state.logTotal" layout="prev, pager, next" @current-change="onPageChange"/>
      </footer>
    </section>
  </Teleport>
</template>

<script lang="ts" setup>
import {computed, onMounted, onBeforeUnmount, ref, watch, nextTick} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import {getCodemirrorEditor, initTheme} from '@/utils/codemirror';
import useTaskDetail from '@/views/task/detail/useTaskDetail';
import useRequest from '@/services/request';
import {filterTaskLog, parseTaskLog, taskLogLevels, taskLogView} from '@/utils/taskLog';

const store=useStore(), state=(store.state as RootStoreState).task, {t}=useI18n();
const {activeId:id, logCodeMirrorEditor:cm}=useTaskDetail(), {get}=useRequest();
const reader=ref<HTMLElement>(), log=ref<HTMLDivElement>(), options=ref<HTMLDetailsElement>();
const downloading=ref(false), downloadError=ref(false), expanded=ref(false), optionsOpen=ref(false), lineWrapping=ref(true);
const level=ref('ALL'), keyword=ref(''), rawView=ref(false);
let alive=true, downloadRevision=0, rendering=false, observer:ResizeObserver|undefined, previousFocus:HTMLElement|undefined;
const entries=computed(()=>parseTaskLog(state.logContent||''));
const filtered=computed(()=>filterTaskLog(entries.value,level.value,keyword.value));
const filtering=computed(()=>level.value!=='ALL'||!!keyword.value.trim());
const view=computed(()=>rawView.value?{text:state.logContent||'',levels:[],clipped:false}:taskLogView(filtered.value));
const live=computed(()=>['pending','running'].includes(state.form.status||'')||!!state.form.execution_claimed);
const page=computed(()=>state.logPagination.page), size=computed(()=>state.logPagination.size), pageSizes=[200,500,1000,2000];
const formatBytes=(bytes:number)=>bytes>=1024**2?`${Math.round(bytes/1024**2)} MiB`:`${Math.round(bytes/1024)} KiB`;
const reload=()=>store.dispatch('task/getLogs',id.value);
const latest=async()=>{store.commit('task/enableLogAutoUpdate');await reload();await nextTick();const editor=cm.value;if(editor)editor.scrollTo(null,editor.getScrollInfo().height);};
const toggleFollow=()=>{if(live.value && state.logFollow){store.commit('task/disableLogAutoUpdate');store.commit('task/setLogFollow',false);}else return latest();};
const onPageChange=(page:number)=>{store.commit('task/disableLogAutoUpdate');store.commit('task/setLogFollow',false);store.commit('task/setLogPagination',{page,size:size.value});return reload();};
const onSizeChange=(size:number)=>{store.commit('task/setLogPagination',{page:1,size});return reload();};
const changePageSize=(event:Event)=>onSizeChange(Number((event.target as HTMLSelectElement).value));
const clearFilters=()=>{level.value='ALL';keyword.value='';};
const onOptionsToggle=(event:Event)=>{optionsOpen.value=(event.target as HTMLDetailsElement).open;};
const render=()=>{
  const editor=cm.value;if(!editor)return;rendering=true;
  const scroll=editor.getScrollInfo();
  editor.operation(()=>{editor.setValue(view.value.text);editor.clearHistory();if(!rawView.value)view.value.levels.forEach((item,line)=>editor.addLineClass(line,'text',`log-level-${item.toLowerCase()}`));});
  editor.scrollTo(null,state.logFollow?editor.getScrollInfo().height:scroll.top);
  void nextTick(()=>{rendering=false;});
};
watch(view,render);
watch(lineWrapping,value=>cm.value?.setOption('lineWrapping',value));
const refreshEditor=()=>{
  const editor=cm.value;if(!editor)return;rendering=true;
  editor.refresh?.();if(state.logFollow)editor.scrollTo(null,editor.getScrollInfo().height);
  void nextTick(()=>{rendering=false;});
};
watch(expanded,async value=>{
  if(value)previousFocus=document.activeElement as HTMLElement;
  optionsOpen.value=false;
  await nextTick();if(!alive)return;refreshEditor();
  if(value)reader.value?.querySelector<HTMLButtonElement>('[data-expand]')?.focus();
  else if(previousFocus?.isConnected)previousFocus.focus();
});
const retry=()=>downloadError.value?download():reload();
watch(id,()=>{downloadRevision++;downloading.value=false;downloadError.value=false;level.value='ALL';keyword.value='';rawView.value=false;optionsOpen.value=false;expanded.value=false;});
const download=async()=>{
  if(downloading.value||!id.value)return;
  const target=id.value, rev=++downloadRevision;downloading.value=true;downloadError.value=false;
  try{
    const data=await get<never,Blob>(`/tasks/${target}/logs`,{download:'true'},{responseType:'blob'});
    if(!alive||id.value!==target||rev!==downloadRevision)return;
    const url=URL.createObjectURL(data), a=document.createElement('a');a.href=url;a.download=`task-${target}.log`;a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
  }catch{if(alive&&id.value===target&&rev===downloadRevision)downloadError.value=true;}
  finally{if(alive&&rev===downloadRevision)downloading.value=false;}
};
const onOutside=(event:PointerEvent)=>{if(optionsOpen.value&&!options.value?.contains(event.target as Node))optionsOpen.value=false;};
const onKeyDown=(event:KeyboardEvent)=>{
  if(event.defaultPrevented)return;
  if(event.key==='Escape'){
    if(optionsOpen.value){optionsOpen.value=false;options.value?.querySelector('summary')?.focus();event.preventDefault();}
    else if(expanded.value){expanded.value=false;event.preventDefault();}
  }
  if(event.key!=='Tab'||!expanded.value)return;
  const focusable=Array.from(reader.value?.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled), select:not(:disabled), summary, [tabindex="0"]')||[]).filter(el=>el.getClientRects().length);
  const first=focusable[0],last=focusable[focusable.length-1];
  if(event.shiftKey&&document.activeElement===first){last?.focus();event.preventDefault();}
  else if(!event.shiftKey&&document.activeElement===last){first?.focus();event.preventDefault();}
};
onMounted(async()=>{
  const editor=getCodemirrorEditor(log.value!,{mode:'text',theme:'darcula',readOnly:'nocursor',inputStyle:'contenteditable',lineWrapping:lineWrapping.value});
  store.commit('task/setLogCodeMirrorEditor',editor);
  editor.on('scroll',()=>{if(rendering||!state.logFollow)return;const info=editor.getScrollInfo();if(info.top+info.clientHeight<info.height-32){store.commit('task/disableLogAutoUpdate');store.commit('task/setLogFollow',false);}});
  if(typeof ResizeObserver!=='undefined'){observer=new ResizeObserver(refreshEditor);if(log.value)observer.observe(log.value);}
  document.addEventListener?.('keydown',onKeyDown);document.addEventListener?.('pointerdown',onOutside);
  await initTheme('darcula');if(alive){editor.refresh?.();render();}
});
onBeforeUnmount(()=>{
  alive=false;downloadRevision++;observer?.disconnect();
  document.removeEventListener?.('keydown',onKeyDown);document.removeEventListener?.('pointerdown',onOutside);
  if(expanded.value&&previousFocus?.isConnected)previousFocus.focus();
  store.commit('task/setLogCodeMirrorEditor',undefined);
});
</script>

<style scoped>
.task-detail-tab-logs{height:100%;min-height:360px;min-width:0;display:flex;flex-direction:column;box-sizing:border-box;background:#fff;color:#344054}
.log-toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 0;flex-shrink:0}
.log-filters,.log-tools{display:flex;align-items:center;gap:8px;min-width:0}.log-filters{flex:1}.level-filter{width:136px;flex-shrink:0}.keyword-filter{width:260px;max-width:100%}
.log-tools :deep(.el-button+.el-button){margin-left:0}.log-latest{font-weight:500}.log-latest :deep(>span){display:inline-flex;align-items:center;gap:7px}.follow-dot{width:6px;height:6px;border-radius:50%;background:#16a34a;display:inline-block}.follow-dot.paused{background:#9ca3af}
.log-icon-button{display:inline-flex;align-items:center;justify-content:center;flex-shrink:0;width:32px;height:32px;border:1px solid #e5e7eb;border-radius:6px;background:#fff;color:#52525b;cursor:pointer;font:600 18px/1 var(--cl-ui-font)}
.log-icon-button:hover{color:#18181b;background:#f4f4f5;border-color:#d4d4d8}.log-icon-button:focus-visible,.log-options-panel input:focus-visible,.log-options-panel button:focus-visible,.log-options-panel select:focus-visible{outline:2px solid #71717a;outline-offset:2px}
.log-options{position:relative}.log-options summary{list-style:none}.log-options summary::-webkit-details-marker{display:none}
.log-options-panel{position:absolute;right:0;top:calc(100% + 8px);z-index:10;width:290px;max-width:calc(100vw - 40px);padding:14px;border:1px solid #e4e4e7;border-radius:9px;background:white;box-shadow:0 8px 30px #18181b1f;font-size:13px;line-height:1.7}
.log-options-panel{max-height:35vh;overflow-y:auto;overscroll-behavior:contain}.is-expanded .log-options-panel{max-height:calc(100vh - 150px)}
.log-options-panel>label{display:flex;align-items:center;gap:8px;min-height:34px;font-weight:400;cursor:pointer}.log-options-panel input{accent-color:#18181b}.log-options-panel .log-page-size{justify-content:space-between}.log-page-size select{height:30px;padding:0 6px;border:1px solid #e4e4e7;border-radius:5px;background:#fff;color:#344054;font:inherit}
.log-download{width:100%;margin:0 0 8px;padding:8px 10px;border:1px solid #e4e4e7;border-radius:6px;background:#fafafa;color:#18181b;font:500 13px var(--cl-ui-font);cursor:pointer}.log-download:disabled{opacity:.5;cursor:wait}.log-download:hover:not(:disabled){background:#f4f4f5}
.log-options-help{border-top:1px solid #e5e7eb;padding-top:10px;margin-top:10px;color:#667085;font-size:12px}.log-options-help p{margin:0 0 8px}.log-options-help p:last-child{margin:0}
.log-notice{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:9px 12px;margin-bottom:10px;border:1px solid #fed7aa;border-radius:6px;background:#fff7ed;color:#9a3412;font-size:12px;line-height:1.6;flex-shrink:0}.log-notice button,.log-empty button{font:inherit;color:inherit;cursor:pointer;background:none;border:0;text-decoration:underline}
.log-container{flex:1;min-height:240px;min-width:0;position:relative;overflow:hidden;border:1px solid #272b35;border-radius:8px;background:#171a21}.log{position:absolute;inset:0}
.log :deep(.CodeMirror){height:100%;background:#171a21;color:#d5dbe5;font:400 14px/1.8 'Cascadia Mono','SFMono-Regular',Consolas,'Liberation Mono','Microsoft YaHei UI',monospace;font-variant-ligatures:none}
.log :deep(.CodeMirror-lines){padding:12px 0}.log :deep(.CodeMirror pre.CodeMirror-line),.log :deep(.CodeMirror pre.CodeMirror-line-like){padding:0 14px}
.log :deep(.CodeMirror .log-level-trace),.log :deep(.CodeMirror .log-level-debug){color:#a7b0bf}.log :deep(.CodeMirror .log-level-info){color:#d5dbe5}.log :deep(.CodeMirror .log-level-success){color:#98d7ac}.log :deep(.CodeMirror .log-level-warning){color:#f5d287}.log :deep(.CodeMirror .log-level-error){color:#ffaaaa}.log :deep(.CodeMirror .log-level-critical){color:#ffb3cf;background:#492c37}.log :deep(.CodeMirror .log-level-other){color:#c5ccd8}
.log-empty{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:12px;padding:24px;text-align:center;color:#b2bccb;font-size:13px;line-height:1.8;pointer-events:none}.log-empty button{pointer-events:auto}
.log-footer{min-height:42px;display:flex;align-items:center;justify-content:space-between;gap:12px;padding:6px 0;flex-shrink:0}.log-status{display:flex;align-items:center;flex-wrap:wrap;gap:6px 12px;color:#667085;font-size:12px;line-height:1.6;font-variant-numeric:tabular-nums}.log-paused{color:#9a6a29}.log-preview-status{padding:0;background:none;border:0;color:#667085;text-decoration:underline;text-underline-offset:3px;font:inherit;cursor:pointer}.log-footer :deep(.el-pagination){padding:0}
.task-detail-tab-logs.is-expanded{position:fixed;inset:16px;height:auto;min-height:0;z-index:2500;padding:0 18px 4px;border:1px solid #e4e4e7;border-radius:12px;box-shadow:0 0 0 100vmax #18181b80,0 20px 60px #0003}.is-expanded .log-toolbar{padding:14px 0}
@media(max-width:700px){.log-toolbar{flex-wrap:wrap;gap:8px}.log-filters{flex-basis:100%}.keyword-filter{flex:1;width:auto}.log-tools{margin-left:auto}.log-footer{align-items:flex-start;flex-wrap:wrap;gap:4px}.log-footer :deep(.el-pagination){margin-left:auto}.task-detail-tab-logs.is-expanded{inset:8px;padding:0 10px 4px}.log :deep(.CodeMirror){font-size:13px}}
</style>
