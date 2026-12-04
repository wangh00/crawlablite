<template>
  <main class="yearbook-page">
    <header class="yearbook-heading">
      <div><router-link to="/tools" class="yearbook-back"><ui-icon name="chevron-right" :size="14"/>{{text.back}}</router-link><h1>{{text.title}}</h1></div>
      <el-button :aria-expanded="helpOpen" aria-controls="yearbook-help" @click="helpOpen=!helpOpen"><ui-icon name="help" :size="16"/>{{text.help}}</el-button>
    </header>
    <aside v-if="helpOpen" id="yearbook-help" class="yearbook-help" role="note"><ul><li v-for="line in text.helpLines" :key="line">{{line}}</li></ul></aside>
    <section class="yearbook-card">
      <div v-if="!report" class="yearbook-tabs" role="group" :aria-label="text.title">
        <button type="button" :aria-pressed="mode==='single'" :disabled="locked" @click="setMode('single')">{{text.single}}</button>
        <button type="button" :aria-pressed="mode==='batch'" :disabled="locked" @click="setMode('batch')">{{text.batch}}</button>
      </div>
      <template v-if="!job">
        <div class="yearbook-drop" :class="{'is-locked':posting}" @dragover.prevent @drop.prevent="drop">
          <ui-icon name="spreadsheet" :size="36"/>
          <div class="yearbook-pickers">
            <label class="yearbook-file-button" :class="{'is-disabled':locked}">{{mode==='single'?text.choose:text.batchChoose}}
              <input type="file" :disabled="locked" :multiple="mode==='batch'" :accept="mode==='single'?'.xls,.xlsx':'.xls,.xlsx,.zip,.tar,.gz,.tgz,.bz2,.tbz2,.xz,.txz'" :aria-label="mode==='single'?text.choose:text.batchChoose" @change="onChoose"/>
            </label>
            <label v-if="mode==='batch'" class="yearbook-file-button secondary" :class="{'is-disabled':locked}">{{text.folder}}
              <input type="file" webkitdirectory directory multiple :disabled="locked" :aria-label="text.folder" @change="onChoose"/>
            </label>
          </div>
          <span>{{text.drop}}</span><small>{{mode==='single'?text.singleHint:text.batchHint}}</small>
        </div>
        <div v-if="selected.length" class="yearbook-selection">
          <div class="yearbook-selection-heading"><strong>{{text.selected}} {{selected.length}} {{text.items}} <small>{{bytes(totalBytes)}}</small></strong><button type="button" :disabled="locked" @click="clear">{{text.clear}}</button></div>
          <ul><li v-for="(item,index) in fileList" :key="index"><ui-icon name="file-text" :size="16"/><span :title="item.path">{{item.path}}</span><small>{{bytes(item.file.size)}}</small><button type="button" :disabled="locked" :aria-label="text.remove+' '+item.path" @click="remove(index)"><ui-icon name="x" :size="15"/></button></li></ul>
          <p v-if="selected.length>8">+ {{selected.length-8}} {{text.more}}</p>
          <p v-if="skipped">{{text.ignored}} {{skipped}}</p>
        </div>
        <footer class="yearbook-submit"><el-checkbox v-model="numbered" :disabled="locked">{{text.numbered}}</el-checkbox><el-button type="primary" :disabled="!canStart" :loading="posting" @click="start"><ui-icon name="play" :size="15"/>{{text.start}}</el-button></footer>
      </template>
      <section v-if="job||posting" class="yearbook-progress" :class="{'is-failed':job?.status==='failed','has-report':!!report}" aria-live="polite">
        <div class="yearbook-progress-heading"><strong>{{phaseHeading}}</strong><span v-if="!report">{{percent}}%</span></div>
        <el-progress v-if="!report" :percentage="percent" :show-text="false" :stroke-width="8" :indeterminate="posting?false:isActive(job)&&!job?.progress.total" :status="job?.status==='finished'?'success':job?.status==='failed'?'exception':undefined"/>
        <p v-if="job?.progress.current" class="yearbook-current" :title="job.progress.current">{{job.progress.current}}</p>
        <div v-if="job?.progress.total&&(!report||job.progress.ignored)" class="yearbook-counts">
          <span v-if="!report">{{text.processed}} <b>{{job.progress.completed}} / {{job.progress.total}}</b></span>
          <span v-if="!report">{{text.success}} <b>{{job.progress.success}}</b></span>
          <span v-if="!report">{{text.failure}} <b>{{job.progress.failed}}</b></span>
          <span v-if="job.progress.ignored">{{text.ignored}} <b>{{job.progress.ignored}}</b></span>
        </div>
        <p v-if="job?.error&&!report" role="alert" class="yearbook-error">{{job.error}}</p>
        <p v-if="job?.expires_at&&job.size" class="yearbook-expiry">{{text.expires}} {{new Date(job.expires_at).toLocaleTimeString()}} · {{bytes(job.size)}}</p>
        <div v-if="job" class="yearbook-result-actions">
          <el-button v-if="job.size" type="primary" :loading="downloading" @click="download"><ui-icon name="download" :size="16"/>{{downloading?text.downloading:job.mode==='single'?text.xlsx:job.progress.success?text.zip:text.report}}</el-button>
          <el-button :loading="cancelling" @click="reset">{{isActive(job)?text.cancel:text.reset}}</el-button>
        </div>
      </section>
      <p v-if="error" class="yearbook-error yearbook-request-error" role="alert">{{error}}</p>
      <div v-if="pollError" class="yearbook-poll-error" role="alert"><span>{{text.pollError}}</span><el-button @click="reconnect">{{text.reconnect}}</el-button></div>
    </section>
    <yearbook-file-report v-if="report&&job" :key="'report-'+job.id" :report="report" :text="reportText" :batch="job.mode==='batch'"/>
    <yearbook-result-preview v-if="job?.size&&!isActive(job)&&(!report||report.success>0)" :key="job.id" :job-id="job.id"/>
  </main>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {useI18n} from 'vue-i18n';
import UiIcon from '@/components/icon/UiIcon.vue';
import useYearbook from './useYearbook';
import YearbookFileReport from './YearbookFileReport.vue';
import YearbookResultPreview from './YearbookResultPreview.vue';
import {yearbookReportEn,yearbookReportZh} from './yearbookReportText';
const {text,mode,selected,numbered,job,posting,downloading,cancelling,error,pollError,helpOpen,skipped,locked,percent,phase,totalBytes,fileList,canStart,
  setMode,onChoose,drop,remove,clear,start,reconnect,reset,download,bytes,isActive}=useYearbook();
const {locale}=useI18n();
const reportText=computed(()=>String(locale.value).startsWith('zh')?yearbookReportZh:yearbookReportEn);
const report=computed(()=>{
  const current=job.value;
  return current&&!isActive(current)&&current.status!=='cancelled'&&current.report?.items?.length?current.report:undefined;
});
const phaseHeading=computed(()=>{
  const result=report.value;
  if(!result||!result.review&&!result.failed)return phase.value;
  if(result.success)return reportText.value.partial;
  return result.review&&!result.failed?reportText.value.status.review:reportText.value.noOutput;
});
</script>
<style scoped>
.yearbook-page{max-width:1120px;padding:28px 32px 40px;margin:auto;color:var(--ui-text,#17212f);box-sizing:border-box;min-width:0}.yearbook-heading{display:flex;justify-content:space-between;align-items:center;margin-bottom:24px;gap:16px}.yearbook-heading h1{margin:10px 0 0;font-size:26px;font-weight:650}.yearbook-heading .el-button{display:inline-flex;gap:6px}.yearbook-back{display:inline-flex;align-items:center;gap:5px;text-decoration:none;font-size:12px;color:var(--ui-muted,#718096)}.yearbook-back .ui-icon{transform:rotate(180deg)}.yearbook-help{padding:16px 20px;margin-bottom:20px;background:var(--ui-raised,#f8fafc);border:1px solid var(--ui-border,#e2e8f0);border-radius:8px;color:var(--ui-secondary,#536274);font-size:12px;line-height:1.9}.yearbook-help ul{margin:0;padding-left:18px}.yearbook-help li+li{margin-top:6px}.yearbook-card{border:1px solid var(--ui-border,#e2e8f0);border-radius:10px;background:var(--ui-panel,#fff);padding:24px;min-width:0}.yearbook-tabs{display:flex;gap:6px;border-bottom:1px solid var(--ui-border,#e2e8f0);margin:-4px 0 24px;padding-bottom:16px}.yearbook-tabs button{padding:9px 17px;font:600 13px var(--cl-ui-font,inherit);border:0;border-radius:6px;background:transparent;color:var(--ui-muted,#718096);cursor:pointer}.yearbook-tabs button[aria-pressed=true]{--cl-action-bg:var(--ui-selection,#e9edf1);--cl-action-ink:var(--ui-selection-text,#18181b);background:var(--ui-selection,#e9edf1);color:var(--ui-selection-text,#18181b)}.yearbook-tabs button:disabled{cursor:default}.yearbook-drop{display:flex;align-items:center;flex-direction:column;gap:12px;min-height:210px;padding:32px 20px;border:1px dashed var(--ui-border,#cbd5e1);border-radius:8px;background:var(--ui-raised,#f8fafc);box-sizing:border-box;color:var(--ui-muted,#718096);font-size:12px}.yearbook-drop>.ui-icon{color:var(--ui-accent,#16a34a);margin-bottom:4px}.yearbook-drop small{font-size:11px}.yearbook-pickers{display:flex;justify-content:center;flex-wrap:wrap;gap:10px}.yearbook-file-button{position:relative;display:inline-flex;align-items:center;justify-content:center;min-height:36px;padding:0 15px;overflow:hidden;border:1px solid var(--ui-selection-text,#18181b);border-radius:6px;color:var(--yearbook-file-ink,#fff);background:var(--el-color-primary,#18181b);font-size:12px;font-weight:600;cursor:pointer}.yearbook-file-button.secondary{color:var(--ui-text,#17212f);background:var(--ui-panel,#fff);border-color:var(--ui-border,#e2e8f0)}.yearbook-file-button input{position:absolute;inset:0;opacity:0;cursor:pointer;width:100%;height:100%}.yearbook-file-button:focus-within{outline:2px solid var(--ui-accent,#16a34a);outline-offset:3px}.yearbook-file-button.is-disabled{opacity:.5;cursor:default}.yearbook-selection{margin-top:20px;border:1px solid var(--ui-border,#e2e8f0);border-radius:8px;overflow:hidden}.yearbook-selection-heading{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:12px 14px;background:var(--ui-raised,#f8fafc);font-size:12px}.yearbook-selection-heading strong{font-weight:600}.yearbook-selection-heading small{margin-left:8px;color:var(--ui-muted,#718096);font-weight:400}.yearbook-selection ul{list-style:none;margin:0;padding:0}.yearbook-selection li{display:flex;align-items:center;gap:9px;padding:10px 14px;min-width:0;font-size:12px;border-top:1px solid var(--ui-border,#e2e8f0)}.yearbook-selection li>span{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.yearbook-selection small{color:var(--ui-muted,#718096);white-space:nowrap}.yearbook-selection button{display:flex;align-items:center;justify-content:center;border:0;background:none;color:var(--ui-muted,#718096);cursor:pointer;font-size:12px;padding:3px}.yearbook-selection>p{margin:0;padding:10px 14px;color:var(--ui-muted,#718096);font-size:11px}.yearbook-submit{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:16px;margin-top:24px}.yearbook-submit .el-button,.yearbook-result-actions .el-button{display:inline-flex;align-items:center;gap:6px}.yearbook-progress{padding:24px 0 4px;min-width:0}.yearbook-progress-heading{display:flex;align-items:center;justify-content:space-between;gap:12px;font-size:15px;margin-bottom:16px}.yearbook-progress-heading strong{font-weight:650}.yearbook-progress-heading>span{font-variant-numeric:tabular-nums;font-size:20px;font-weight:650}.yearbook-current{font-size:12px;color:var(--ui-muted,#718096);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;margin:14px 0}.yearbook-counts{display:flex;flex-wrap:wrap;gap:16px 24px;margin:20px 0;color:var(--ui-muted,#718096);font-size:12px}.yearbook-counts b{color:var(--ui-text,#17212f);font-weight:600;margin-left:5px;font-variant-numeric:tabular-nums}.yearbook-result-actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:24px}.yearbook-result-actions .el-button+.el-button{margin-left:0}.yearbook-expiry{font-size:11px;color:var(--ui-muted,#718096);margin:16px 0 0}.yearbook-error{font-size:12px;line-height:1.8;color:var(--el-color-danger,#dc2626);overflow-wrap:anywhere}.yearbook-request-error{margin:20px 0 0}.yearbook-poll-error{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-top:20px;padding:12px;border:1px solid var(--ui-border,#e2e8f0);border-radius:6px;color:var(--ui-secondary,#536274);font-size:12px;line-height:1.8}button:focus-visible{outline:2px solid var(--ui-accent,#16a34a);outline-offset:3px}@media(max-width:600px){.yearbook-page{padding:20px 16px}.yearbook-card{padding:18px 16px}.yearbook-heading h1{font-size:23px}.yearbook-drop{padding:28px 12px}.yearbook-counts{gap:12px}.yearbook-poll-error{align-items:flex-start;flex-direction:column}.yearbook-submit .el-button{width:100%}}
.yearbook-progress.has-report {padding-top:0}
</style>
