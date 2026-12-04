<template>
  <cl-fa-icon-button :disabled="disabled || !spider?._id" :icon="['fa','sync-alt']" :tooltip="text.title" type="info" @click="open"/>
  <cl-window-dialog v-model="visible" :title="text.title" width="900px" custom-class="project-sync-dialog"
    :busy="writing" :dirty="step !== 3 && (!!folder || !!action) && !blocked" :before-close="beforeClose">
    <div class="project-sync-content" :aria-busy="busy">
      <div class="project-context"><span>{{text.project}}</span><strong>{{spider?.name || id}}</strong></div>
      <p class="intro">{{text.intro}}</p>
      <p v-if="visible && !enabled" role="alert" class="callout warning">{{text.unavailable}}</p>
      <div v-if="error && outcome?.status!=='reverted'" role="alert" class="callout error" data-testid="sync-error">
        <p>{{error}}</p><el-button v-if="!blocked" :disabled="busy" size="small" @click="refresh">{{text.refresh}}</el-button>
      </div>
      <p v-if="notice && !outcome && !blocked" role="status" class="callout notice" data-testid="sync-notice">{{notice}}</p>
      <div v-if="(pending && !writing) || corruptPending" class="callout warning" role="alert" data-testid="sync-pending">
        <p>{{text.uncertain}}</p><code v-if="pending">{{pending.release_id}}</code>
        <div class="inline-actions"><el-button :disabled="busy" size="small" @click="refresh">{{text.refresh}}</el-button>
          <el-button v-if="remote?.ready" :disabled="busy" size="small" @click="prepareAction('clear')">{{text.clearReminder}}</el-button></div>
      </div>
      <p v-if="remote && !remote.ready" role="alert" class="callout warning">{{text.interrupted}}</p>
      <div v-if="action" ref="actionHeading" tabindex="-1" class="callout warning action-confirm" role="alert" data-testid="sync-action">
        <p>{{action.kind==='rollback'?text.confirmRollback:action.kind==='recover'?text.confirmRecover:text.clearReminderHint}}</p><code v-if="action.row">{{action.row.release_id}}</code>
      </div>

      <template v-if="!blocked">
        <nav class="wizard-steps" :aria-label="text.stepsLabel" data-testid="sync-steps">
          <el-steps :active="step===3 && outcome?.status==='succeeded'?3:step-1" finish-status="success" :process-status="outcome?.status==='reverted'?'error':'process'" align-center>
            <el-step v-for="(label,index) in [text.step1,text.step2,text.step3]" :key="index" :title="label" :aria-current="step===index+1?'step':undefined"/>
          </el-steps>
        </nav>
        <section v-if="step===1" :aria-labelledby="'sync-heading-'+id" class="wizard-panel" data-testid="sync-step-select">
          <h3 :id="'sync-heading-'+id" ref="stepHeading" tabindex="-1">{{text.chooseTitle}}</h3>
          <p class="section-description">{{text.step1Body}}</p>
          <div class="folder-area" :class="{selected:!!folder}">
            <UiIcon name="folder-open" :size="32" class="folder-icon"/>
            <template v-if="folder">
              <strong class="folder-name">{{folder.name}}</strong><span>{{folder.files.length}} {{text.files}}</span>
              <span :class="['binding-tag',folder.binding?'bound':'unbound']">{{folder.binding?text.bound:text.unbound}}</span>
              <span v-if="folder.excluded" class="hint">{{folder.excluded}} {{text.excluded}}</span>
            </template>
            <p v-else class="folder-empty">{{text.noFolder}}</p>
            <label class="folder-picker" :class="{disabled:!canChoose,secondary:!!folder}">
              <input type="file" webkitdirectory multiple :aria-label="folder?text.chooseAgain:text.choose" :disabled="!canChoose" @change="choose" data-testid="sync-folder"/>
              <span>{{folder?text.chooseAgain:text.choose}}</span>
            </label>
          </div>
          <div v-if="folder && !folder.binding" class="callout warning">
            <label class="check"><input type="checkbox" v-model="adopt" :disabled="busy" data-testid="sync-adopt"/><span>{{text.adopt}}</span></label>
            <p class="hint">{{text.adoptHint}}</p>
          </div>
          <p class="hint check-help">{{text.chooseHelp}}</p>
          <div class="download-helper">
            <div><span>{{text.downloadQuestion}}</span><el-button type="text" :disabled="busy || !enabled || !remote?.ready" @click="downloadWorkspace" data-testid="sync-download"><UiIcon name="download" :size="14"/>{{text.download}}</el-button></div>
            <p class="hint" role="status">{{downloaded?text.downloadStarted:text.downloadGuide}}</p>
          </div>
        </section>

        <section v-else-if="step===2 && plan" :aria-labelledby="'sync-heading-'+id" class="wizard-panel" data-testid="sync-step-review">
          <h3 :id="'sync-heading-'+id" ref="stepHeading" tabindex="-1">{{text.reviewTitle}}</h3>
          <div class="review-meta"><span>{{text.direction}}</span><span :class="{verified:!!preview}">{{preview?text.versionChecked:text.recompareHint}}</span></div>
          <div class="diff-counts" data-testid="sync-diff"><span class="added">{{text.added}} <b>{{counts.added}}</b></span><span class="modified">{{text.modified}} <b>{{counts.modified}}</b></span><span class="deleted">{{text.deleted}} <b>{{counts.deleted}}</b></span></div>
          <div v-if="plan.changes.length" class="table-scroll" tabindex="0" :aria-label="text.step2">
            <table><thead><tr><th scope="col">{{text.change}}</th><th scope="col">{{text.path}}</th><th scope="col">{{text.before}}</th><th scope="col">{{text.after}}</th></tr></thead>
              <tbody><tr v-for="row in plan.changes" :key="row.path"><td><span :class="['change-badge',!row.before?'added':!row.after?'deleted':'modified']">{{!row.before?text.added:!row.after?text.deleted:text.modified}}</span></td>
                <td class="source-path"><code>{{row.path}}</code></td><td>{{row.before?bytes(row.before.size):'—'}}</td><td>{{row.after?bytes(row.after.size):'—'}}</td></tr></tbody></table>
          </div>
          <div v-if="folder?.binding && missing.length" class="deletion-choice">
            <p>{{missing.length}} {{deleteMissing?text.missingDelete:text.missing}}</p>
            <label class="check"><input type="checkbox" v-model="deleteMissing" :disabled="busy" data-testid="sync-delete"/><span>{{text.deleteMissing}}</span></label>
            <p v-if="deleteMissing" role="alert" class="deletion-warning">{{text.deletionWarning}}</p>
            <details><summary>{{text.deleted}} · {{missing.length}}</summary><ul class="missing-paths"><li v-for="file in missing" :key="file.path"><code>{{file.path}}</code></li></ul></details>
          </div>
        </section>

        <section v-else-if="step===3 && outcome" :aria-labelledby="'sync-heading-'+id" class="wizard-panel result-panel" data-testid="sync-step-result">
          <el-result :icon="resultIcon">
            <template #title><h3 :id="'sync-heading-'+id" ref="stepHeading" tabindex="-1">{{resultTitle}}</h3></template>
            <template #subTitle>
              <p data-testid="sync-result-summary">{{resultBody}}</p>
              <p v-if="outcome.kind!=='unchanged' && outcome.status==='succeeded'" class="hint">{{text.resultLocalSafe}}</p>
              <code v-if="outcome.release_id" class="release-id">{{text.release}} · {{outcome.release_id.slice(0,12)}}</code>
            </template>
          </el-result>
          <div v-if="!outcome.current" class="callout warning" role="alert"><p>{{text.resultNotCurrent}}</p><el-button :disabled="busy || !remote?.ready" size="small" @click="downloadWorkspace">{{text.downloadLatest}}</el-button></div>
          <details v-else-if="outcome.kind!=='unchanged' && outcome.status==='succeeded'" class="continue-editing" data-testid="sync-continue">
            <summary>{{text.continueEditing}}</summary>
            <template v-if="savedBaseline"><p class="hint">{{text.bindingHint}}</p><div class="inline-actions"><el-button :disabled="busy" size="small" @click="downloadBaseline" data-testid="sync-baseline">{{text.savedBinding}}</el-button><el-button :disabled="busy || !remote?.ready" size="small" @click="downloadWorkspace">{{text.downloadLatest}}</el-button></div></template>
            <template v-else><p class="hint">{{outcome.kind==='rollback'?text.rolledBack:text.recovered}}</p><el-button :disabled="busy || !remote?.ready" size="small" @click="downloadWorkspace">{{text.downloadLatest}}</el-button></template>
          </details>
        </section>
      </template>

      <div v-if="busy" class="operation-progress" role="status" aria-live="polite"><span>{{phaseText}}<template v-if="phase==='hashing'"> {{hashed}} / {{folder?.files.length || 0}}</template></span>
        <el-progress v-if="['previewing','publishing'].includes(phase)" :percentage="progress" :stroke-width="6"/></div>
      <section class="history-section" :aria-label="text.history">
        <div class="section-heading"><el-button v-if="!historyForced" type="text" :aria-expanded="historyExpanded" :aria-controls="'sync-history-'+id" @click="historyExpanded=!historyExpanded" data-testid="sync-history-toggle">{{historyExpanded?text.historyClose:text.historyToggle}}<span v-if="remote?.history.length" class="history-count">{{remote.history.length}}</span></el-button><h3 v-else>{{text.history}}</h3>
          <el-button v-if="showHistory" :disabled="busy || !enabled" size="small" @click="refresh">{{text.refresh}}</el-button></div>
        <div v-if="showHistory" :id="'sync-history-'+id" data-testid="sync-history">
          <p class="hint">{{text.retention}}</p>
          <div v-if="remote?.history.length" class="table-scroll history" tabindex="0" :aria-label="text.history"><table>
            <thead><tr><th scope="col">{{text.date}}</th><th scope="col">{{text.operation}}</th><th scope="col">{{text.status}}</th><th scope="col">{{text.actions}}</th></tr></thead>
            <tbody><tr v-for="row in remote.history" :key="row.release_id"><td><time :datetime="row.created_at">{{date(row.created_at)}}</time><code class="release-id" :title="row.release_id">{{row.release_id.slice(0,12)}}</code></td>
              <td>{{row.kind==='rollback'?text.rollback:publishKind}} · {{row.changed_files}}</td><td>{{statusLabel(row.status)}}</td><td class="history-actions">
                <el-button v-if="row.status==='succeeded'" :disabled="!canRollback(row)" size="small" @click="prepareAction('rollback',row)">{{text.rollback}}</el-button>
                <el-button v-if="['prepared','applying','recovery_required'].includes(row.status)" :disabled="!canRecover(row)" type="warning" size="small" @click="prepareAction('recover',row)">{{text.recover}}</el-button>
              </td></tr></tbody></table></div><p v-else class="hint">{{text.historyEmpty}}</p>
        </div>
      </section>
      <details class="advanced"><summary>{{text.more}}</summary><p class="hint">{{text.limits}}</p><p class="hint">{{text.sourceOnly}}</p><el-button :disabled="busy" size="small" @click="download('client')">{{text.client}}</el-button></details>
    </div>
    <template #footer="{dismiss}">
      <div class="wizard-footer"><p v-if="footerHint" class="footer-hint" role="status">{{footerHint}}</p><div class="footer-actions">
      <template v-if="action"><el-button :disabled="writing" @click="dismiss(close)">{{text.close}}</el-button><el-button :disabled="busy" @click="action=undefined">{{text.cancel}}</el-button><el-button type="warning" :disabled="busy" @click="commitAction">{{text.confirm}}</el-button></template>
      <template v-else-if="step===3 && !blocked"><el-button :disabled="busy" @click="startOver">{{text.startAgain}}</el-button><el-button type="primary" :disabled="writing" @click="dismiss(close)" data-testid="sync-done">{{text.done}}</el-button></template>
      <template v-else><el-button :disabled="writing" @click="dismiss(close)">{{text.close}}</el-button><el-button v-if="step===2 && !blocked" :disabled="busy" @click="backToSelect" data-testid="sync-back">{{text.back}}</el-button>
          <el-button v-if="!blocked && (step===1 || !preview)" type="primary" :disabled="!canCompare" :loading="busy && !writing" @click="compare" data-testid="sync-compare">{{step===1?text.compare:text.recompare}}</el-button>
          <el-button v-else-if="!blocked && step===2" type="primary" :disabled="!canPublish" :loading="writing" @click="publish" data-testid="sync-publish">{{publishLabel}}</el-button>
        </template>
      </div></div>
    </template>
  </cl-window-dialog>
</template>

<script setup lang="ts">
import {computed,nextTick,ref,watch} from 'vue';
import UiIcon from '@/components/icon/UiIcon.vue';
import useProjectSync from '@/services/useProjectSync';
const props=defineProps<{spider:Spider;disabled?:boolean}>();
const emit=defineEmits<{(event:'updated',id:string):void}>();
const visible=ref(false),historyExpanded=ref(false),downloaded=ref(false),stepHeading=ref<HTMLElement>(),actionHeading=ref<HTMLElement>();
const {text,id,owner,remote,folder,pending,corruptPending,savedBaseline,action,phase,error,notice,adopt,deleteMissing,progress,hashed,busy,writing,enabled,plan,preview,missing,counts,canCompare,canPublish,step,outcome,
  refresh,choose,compare,publish,download,downloadBaseline,canRollback,canRecover,prepareAction,commitAction,backToSelect,startOver,bytes}=useProjectSync(props,()=>visible.value,value=>emit('updated',value));
const english=computed(()=>text.value.title==='Local project sync');
const publishKind=computed(()=>english.value?'Publish':'发布');
const historyForced=computed(()=>(!!pending.value&&!writing.value)||corruptPending.value||remote.value?.ready===false);
const showHistory=computed(()=>historyForced.value||historyExpanded.value);
const blocked=computed(()=>!enabled.value||historyForced.value);
const canChoose=computed(()=>enabled.value&&!busy.value&&!historyForced.value&&!!remote.value?.ready);
const publishLabel=computed(()=>text.value.publishCount.replace('{count}',String(plan.value?.changes.length||0)));
const phaseText=computed(()=>({loading:text.value.loading,reading:text.value.reading,hashing:text.value.hashing,previewing:text.value.previewing,publishing:text.value.publishing,rollingBack:text.value.rollingBack,recovering:text.value.recovering,downloadingWorkspace:text.value.downloadProgress,downloadingClient:text.value.clientProgress}[phase.value]||''));
const footerHint=computed(()=>!visible.value?'':blocked.value?text.value.stepsBlocked:step.value===2?text.value.reviewSafety:step.value===1&&!folder.value?text.value.chooseRequired:step.value===1&&!folder.value?.binding&&!adopt.value?text.value.adoptRequired:'');
const resultIcon=computed((): 'warning'|'info'|'success'=>outcome.value?.status==='reverted'||outcome.value?.current===false?'warning':outcome.value?.kind==='unchanged'?'info':'success');
const resultTitle=computed(()=>outcome.value?.status==='reverted'?text.value.resultReverted:outcome.value?.kind==='unchanged'?text.value.resultUnchanged:outcome.value?.kind==='rollback'?text.value.resultRollback:outcome.value?.kind==='recover'?text.value.resultRecovery:text.value.resultSuccess);
const resultBody=computed(()=>outcome.value?.status==='reverted'?text.value.resultRevertedBody:outcome.value?.kind==='unchanged'?text.value.resultUnchangedBody:outcome.value?.kind==='rollback'?text.value.resultRollbackBody:outcome.value?.kind==='recover'?text.value.resultRecoveryBody:text.value.resultSummary.replace('{count}',String(outcome.value?.changed_files||0)));
watch(()=>[visible.value,id.value,owner.value],()=>{historyExpanded.value=false;downloaded.value=false;},{flush:'sync'});
watch(()=>[step.value,outcome.value?.release_id,outcome.value?.kind,outcome.value?.status],async()=>{await nextTick();if(visible.value){stepHeading.value?.closest('.el-dialog__body')?.scrollTo({top:0});stepHeading.value?.focus({preventScroll:true});}},{flush:'post'});
watch(action,async value=>{if(value){await nextTick();actionHeading.value?.focus();}},{flush:'post'});
async function downloadWorkspace(){if(await download('workspace'))downloaded.value=true;}
function statusLabel(value:string){return english.value?value:({prepared:'待恢复',applying:'待恢复',succeeded:'成功',reverted:'已恢复',recovery_required:'待恢复'}[value]||value)}
function date(value:string){const time=new Date(value);return Number.isNaN(time.getTime())?value:time.toLocaleString();}
function open(){if(!props.disabled&&/^[a-f0-9]{24}$/.test(props.spider?._id||''))visible.value=true;}
function close(){if(!writing.value)visible.value=false;}
function beforeClose(done:()=>void){if(!writing.value)done();}
</script>

<style scoped lang="scss">
:global(.el-dialog.project-sync-dialog){width:min(900px,calc(100vw - 24px))!important;max-height:calc(100vh - 32px);max-height:calc(100dvh - 32px);margin:16px auto!important;display:flex;flex-direction:column;overflow:hidden;border-radius:12px}
:global(.project-sync-dialog .el-dialog__body){min-height:0;overflow-y:auto;padding:20px 24px;font-size:14px;line-height:1.6}
:global(.project-sync-dialog .el-dialog__header),:global(.project-sync-dialog .el-dialog__footer){flex-shrink:0}
:global(.project-sync-dialog .el-dialog__footer){border-top:1px solid #e2e8db;padding:14px 24px;background:#fbfcf9}
.project-sync-content{min-width:0;color:var(--el-text-color-primary,#272a27)}.project-context{display:flex;gap:10px;align-items:baseline;font-size:13px;min-width:0}.project-context>span{color:#657064;white-space:nowrap}.project-context strong{font-weight:600;overflow-wrap:anywhere}.intro{margin:6px 0 22px;color:#657064;font-size:13px}.wizard-steps{margin:0 0 24px}:deep(.el-step__title){font-size:14px;line-height:30px}:deep(.el-step__head.is-process),:deep(.el-step__title.is-process){color:var(--el-color-primary,#2f6b50);border-color:var(--el-color-primary,#2f6b50)}
.wizard-panel{margin-bottom:22px}h3{margin:0;font-size:17px;line-height:1.5;font-weight:600}h3:focus{outline:none}.section-description{font-size:13px;color:#657064;margin:6px 0 16px}.folder-area{display:flex;flex-direction:column;align-items:center;gap:9px;padding:22px 18px;border:1px solid #d9e2d9;border-radius:8px;background:#f8faf7;text-align:center}.folder-icon{color:#5e8168}.folder-empty{font-size:14px;margin:0 0 3px;color:#586456}.folder-name{font-size:16px;overflow-wrap:anywhere;max-width:100%}.folder-area .hint{margin:0}.folder-picker{position:relative;display:inline-flex;justify-content:center;align-items:center;max-width:100%;min-height:38px;box-sizing:border-box;padding:7px 18px;border:1px solid #2f6b50;border-radius:7px;background:var(--el-color-primary,#2f6b50);color:white;font-size:14px;cursor:pointer;overflow:hidden}.folder-picker.secondary{background:white;color:#2f6b50;border-color:#bccfbe}.folder-picker input{position:absolute;inset:0;opacity:0;width:100%;cursor:pointer}.folder-picker:focus-within{outline:2px solid #327355;outline-offset:3px}.folder-picker.disabled{opacity:.5;cursor:not-allowed}.check-help{margin:11px 0 17px!important}.download-helper{border-top:1px solid #e6eae2;padding-top:12px;font-size:13px}.download-helper>div{display:flex;align-items:center;gap:6px;flex-wrap:wrap}.download-helper .el-button{padding:4px 0;min-height:26px;font-size:13px}.download-helper .ui-icon{margin-right:5px}.download-helper .hint{margin:2px 0 0}.hint{font-size:13px;color:#657064;margin:8px 0;line-height:1.65}.binding-tag,.change-badge{font-size:12px;padding:3px 8px;border-radius:4px}.bound,.added{color:#25633a;background:#eaf5e8}.unbound,.modified{color:#7c580e;background:#fff4d9}.deleted{color:#9c3e35;background:#ffefec}
.callout{padding:12px 14px;border:1px solid;border-radius:7px;margin:12px 0;overflow-wrap:anywhere;font-size:13px}.callout p{margin:0 0 8px}.notice{color:#285538;background:#f0f7ed;border-color:#c9dec3}.warning{color:#75521a;background:#fff9e9;border-color:#e7d4a0}.error{color:#963b37;background:#fff3f1;border-color:#e8c4c0}.inline-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-top:10px}.inline-actions .el-button{margin-left:0}.check{display:flex;align-items:flex-start;gap:8px;cursor:pointer}.check input{margin-top:4px;flex-shrink:0;accent-color:#2f6b50}.review-meta{display:flex;justify-content:space-between;gap:8px;flex-wrap:wrap;margin:8px 0 16px;color:#657064;font-size:13px}.verified{color:#2f6b50}.diff-counts{display:flex;gap:10px;flex-wrap:wrap;margin:0 0 15px}.diff-counts>span{padding:7px 14px;border-radius:6px}.diff-counts b{margin-left:14px;font-size:17px}.table-scroll{max-height:260px;overflow:auto;border:1px solid #e0e7dc;border-radius:6px}.table-scroll:focus-visible,button:focus-visible,summary:focus-visible{outline:2px solid #327355;outline-offset:2px}table{width:100%;border-collapse:collapse;font-size:13px;text-align:left}th{position:sticky;top:0;background:#f4f7f0;z-index:1;white-space:nowrap;font-weight:600}th,td{padding:9px 10px;border-bottom:1px solid #e7ece2;vertical-align:top}td:not(.source-path){white-space:nowrap}.source-path{min-width:130px;overflow-wrap:anywhere;word-break:break-word}code{font-family:Consolas,monospace;font-size:12px}.deletion-choice{font-size:13px;margin:14px 0;padding:12px 14px;background:#fafbf8;border-radius:6px;border:1px solid #e2e8dc}.deletion-choice>p{margin:0 0 8px}.deletion-choice details{margin-top:8px}.deletion-warning{color:#9c3e35;margin-top:8px!important}.missing-paths{max-height:130px;overflow:auto;padding-left:20px;overflow-wrap:anywhere}.review-safety{display:flex;align-items:flex-start;gap:7px;margin:16px 0 0;color:#586456;font-size:13px}.review-safety .ui-icon{margin-top:3px}.operation-progress{font-size:13px;color:#476c4b;margin:14px 0}.operation-progress .el-progress{margin-top:8px}
.result-panel :deep(.el-result){padding:14px 0 20px}.result-panel :deep(.el-result__icon svg){width:48px;height:48px}.result-panel :deep(.el-result__title){margin-top:12px}.result-panel :deep(.el-result__subtitle){margin-top:8px;max-width:100%}.result-panel :deep(.el-result__subtitle p){margin:0 0 7px;line-height:1.65;font-size:14px}.result-panel :deep(.el-result__subtitle .hint){font-size:13px}.continue-editing{padding:13px 15px;border-radius:7px;border:1px solid #dde5d8;background:#fafbf8}.continue-editing summary{font-weight:500}.release-id{display:block;color:#687b67;overflow-wrap:anywhere}.result-panel .release-id{margin-top:10px}.history-section{border-top:1px solid #e2e8db;padding:10px 0}.section-heading{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}.section-heading h3{font-size:14px}.history-section .section-heading>.el-button--text{font-size:13px;padding:6px 0;min-height:28px;color:#536a55}.history-count{font-size:12px;margin-left:7px;color:#657064}.history{max-height:230px}.history-actions{min-width:70px}.advanced{font-size:13px;color:#657064}.advanced summary,details summary{cursor:pointer;font-size:13px}.advanced{padding:3px 0}.advanced .el-button{margin-top:4px}.action-confirm code{display:block;margin-top:6px}.wizard-footer{display:flex;align-items:center;justify-content:space-between;gap:14px;flex-wrap:wrap;text-align:left}.footer-hint{font-size:12px;line-height:1.5;color:#657064;margin:0;flex:1;min-width:120px}.footer-actions{display:flex;gap:8px;align-items:center;justify-content:flex-end;flex-wrap:wrap;margin-left:auto}.footer-actions .el-button{margin-left:0;min-height:36px;font-size:13px}
@media(max-width:520px){:global(.project-sync-dialog .el-dialog__body){padding:16px}:global(.project-sync-dialog .el-dialog__footer){padding:12px 16px}.intro{margin-bottom:16px}.wizard-steps{margin-bottom:18px}:deep(.el-step__title){font-size:12px}.folder-area{padding:18px 10px}.folder-picker{font-size:13px;padding:7px 12px}.diff-counts{gap:6px}.diff-counts>span{padding:6px 10px}.diff-counts b{margin-left:10px}th,td{padding:8px}.source-path{min-width:110px}.footer-hint{flex-basis:100%}.footer-actions{width:100%}.review-meta{gap:6px}.project-context{font-size:12px}}
:deep(.el-step__title.is-wait){color:#70786d}.footer-actions :deep(.el-button.is-disabled){background:#edf0eb;border-color:#dfe5dc;color:#7b8276;cursor:not-allowed}
</style>
