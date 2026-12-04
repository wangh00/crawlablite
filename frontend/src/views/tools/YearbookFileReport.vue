<template>
  <section class="file-report" :aria-label="text.title">
    <header class="file-report-header">
      <h2>{{ text.title }}</h2>
      <p v-if="report.review||report.failed">{{ text.noExport }}</p>
    </header>
    <div v-if="batch" class="file-report-filters" role="group" :aria-label="text.filters">
      <button v-for="status in filters" :key="status" type="button"
              :aria-pressed="filter===status" @click="selectStatus(status)">
        {{ text.status[status] }} <b>{{ counts[status] }}</b>
      </button>
    </div>
    <p v-if="report.truncated" class="file-report-note" role="note">{{ text.truncated }}</p>
    <ul v-if="visible.length" class="file-report-list" role="list">
      <li v-for="{item,index} in visible" :key="index">
        <div class="file-report-row">
          <strong>{{ item.source||text.unnamed }}</strong>
          <el-tag size="small" effect="plain" :type="tag[item.status]">{{ text.status[item.status] }}</el-tag>
        </div>
        <p v-if="item.status==='success'">{{ text.exported }}</p>
        <template v-else>
          <p v-if="item.message">{{ item.message }}</p>
          <p v-if="item.locations?.length" class="file-report-locations">
            <b>{{ text.location }}:</b>
            <code v-for="(loc,i) in item.locations" :key="i">{{ loc.sheet }}{{ loc.cell?'!'+loc.cell:'' }}</code>
          </p>
          <p><b>{{ text.nextStep }}:</b> {{ suggestion(item.code) }}</p>
        </template>
      </li>
    </ul>
    <p v-else class="file-report-note" role="status">{{ text.empty }}</p>
    <footer v-if="pageCount>1" class="file-report-pages">
      <el-button size="small" :disabled="page===1" @click="page--">{{ text.previous }}</el-button>
      <span role="status">{{ page }} / {{ pageCount }}</span>
      <el-button size="small" :disabled="page>=pageCount" @click="page++">{{ text.next }}</el-button>
    </footer>
  </section>
</template>

<script setup lang="ts">
import {computed,ref} from 'vue';
import type {YearbookFileStatus,YearbookReport} from './yearbookText';
import type {YearbookReportText} from './yearbookReportText';

const props=defineProps<{report:YearbookReport;text:YearbookReportText;batch:boolean}>();
const order=['review','failed','success'] as const;
const filters=['all',...order] as const;
const tag={success:'success',review:'warning',failed:'danger'} as const;
const filter=ref<'all'|YearbookFileStatus>('all');
const page=ref(1),pageSize=10;
const counts=computed(()=>{
  const {review,failed,success}=props.report;
  return {review,failed,success,all:review+failed+success};
});
const sorted=computed(()=>props.report.items.map((item,index)=>({item,index})).sort((a,b)=>
  order.indexOf(a.item.status)-order.indexOf(b.item.status)));
const matches=computed(()=>filter.value==='all'?sorted.value:sorted.value.filter(({item})=>item.status===filter.value));
const pageCount=computed(()=>Math.max(1,Math.ceil(matches.value.length/pageSize)));
const visible=computed(()=>matches.value.slice((page.value-1)*pageSize,page.value*pageSize));

function selectStatus(status:typeof filters[number]){
  filter.value=status;
  page.value=1;
}
function suggestion(code?:string){
  return code&&Object.prototype.hasOwnProperty.call(props.text.hints,code)?props.text.hints[code]:props.text.fallback;
}
</script>

<style scoped>
.file-report {
  margin-top: 24px;
  border: 1px solid var(--ui-border,#e2e8f0);
  border-radius: 10px;
  background: var(--ui-panel,#fff);
}
.file-report-header { padding: 18px 22px 0; }
.file-report-header h2 { font-size: 16px; font-weight: 650; margin: 0; }
.file-report-header p, .file-report-note { color: var(--ui-secondary,#536274); font-size: 13px; line-height: 1.6; }
.file-report-header p { margin: 6px 0 0; }
.file-report-header + .file-report-list { margin-top: 14px; }
.file-report-filters { display: flex; flex-wrap: wrap; gap: 6px; padding: 14px 22px; }
.file-report-filters button {
  min-height: 34px;
  padding: 5px 10px;
  border: 1px solid var(--ui-border,#e2e8f0);
  border-radius: 6px;
  color: var(--ui-text,#17212f);
  background: transparent;
  cursor: pointer;
}
.file-report-filters button[aria-pressed="true"] {
  --cl-action-bg: var(--ui-selection,#e9edf1);
  --cl-action-ink: var(--ui-selection-text,#18181b);
  background: var(--ui-selection,#e9edf1);
  color: var(--ui-selection-text,#18181b);
}
.file-report-filters button:focus-visible { outline: 2px solid var(--ui-text,#17212f); outline-offset: 2px; }
.file-report-filters b { margin-inline-start: 4px; font-variant-numeric: tabular-nums; }
.file-report-note { margin: 0; padding: 8px 22px 14px; }
.file-report-list { list-style: none; padding: 0; margin: 0; }
.file-report-list li { border-top: 1px solid var(--ui-border,#e2e8f0); padding: 13px 22px; }
.file-report-row { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; font-size: 14px; }
.file-report-row strong { min-width: 0; overflow-wrap: anywhere; }
.file-report-row .el-tag { flex: none; --el-tag-text-color: var(--ui-text,#17212f); }
.file-report-list p { margin: 5px 0 0; color: var(--ui-secondary,#536274); font-size: 13px; line-height: 1.65; overflow-wrap: anywhere; }
.file-report-locations { display: flex; align-items: baseline; flex-wrap: wrap; gap: 4px 8px; }
.file-report-locations code { background: var(--ui-raised,#f8fafc); padding: 0 4px; border-radius: 4px; }
.file-report-pages { display: flex; justify-content: flex-end; align-items: center; gap: 8px; padding: 10px 22px; border-top: 1px solid var(--ui-border,#e2e8f0); font-size: 12px; }
@media(max-width:600px) {
  .file-report-header, .file-report-filters, .file-report-note, .file-report-list li, .file-report-pages { padding-inline: 14px; }
}
</style>
