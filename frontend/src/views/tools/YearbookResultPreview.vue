<template>
  <section class="yearbook-preview" :aria-label="text.title">
    <header class="preview-heading"><h2>{{text.title}}</h2><span class="preview-readonly">{{text.readonly}}</span><span v-if="files.length" class="preview-file-count">{{files.length}} {{text.files}}</span></header>
    <div class="preview-layout">
      <aside class="preview-files" :aria-label="text.fileList">
        <div v-if="files.length>5" class="preview-search"><el-input v-model="search" :placeholder="text.search" clearable :aria-label="text.search"/></div>
        <p v-if="listing&&!files.length" class="preview-placeholder" role="status">{{text.loading}}</p>
        <nav v-else-if="files.length" class="preview-file-list" :aria-label="text.fileList">
          <button v-for="file in filteredFiles" :key="file.id" type="button" :class="{'is-selected':file.id===selectedFile}" :aria-current="file.id===selectedFile?'true':undefined" :title="file.name" @click="selectFile(file.id)">
            <ui-icon name="spreadsheet" :size="19"/><span><strong>{{basename(file.name)}}</strong><small v-if="directory(file.name)">{{directory(file.name)}}</small></span>
          </button>
          <p v-if="!filteredFiles.length" class="preview-placeholder">{{text.noMatches}}</p>
        </nav>
        <p v-else-if="!error" class="preview-placeholder">{{text.empty}}</p>
      </aside>
      <div class="preview-workbook" :aria-busy="loading||listing">
        <div v-if="currentFile" class="preview-workbook-heading"><strong :title="currentFile.name">{{basename(currentFile.name)}}</strong><span v-if="currentSheet">{{currentSheet.rows.toLocaleString()}} {{text.rows}} · {{currentSheet.columns}} {{text.columns}}</span></div>
        <div v-if="sheets.length" class="preview-sheets" role="tablist" :aria-label="text.sheet">
          <button v-for="sheet in sheets" :key="sheet.id" type="button" role="tab" :aria-selected="sheet.id===selectedSheet" @click="selectSheet(sheet.id)">{{sheet.name}}</button>
        </div>
        <div v-if="error" class="preview-message" role="alert"><p>{{error}}</p><el-button @click="retry">{{text.retry}}</el-button></div>
        <div v-else-if="loading||listing&&!data" class="preview-message" role="status"><span class="preview-spinner" aria-hidden="true"/>{{text.loading}}</div>
        <template v-else-if="data">
          <div class="preview-grid" tabindex="0" :aria-label="text.table">
            <table :aria-label="text.table">
              <thead>
                <tr class="preview-letters"><th class="preview-row-number" aria-label="#"/><th v-for="column in data.columns" :key="column.number" scope="col">{{column.letter}}</th></tr>
                <tr class="preview-headers"><th class="preview-row-number" scope="row">1</th><th v-for="column in data.columns" :key="column.number" :title="column.header" scope="col"><span>{{column.header}}</span></th></tr>
              </thead>
              <tbody><tr v-for="row in data.rows" :key="row.number"><th class="preview-row-number" scope="row">{{row.number}}</th><td v-for="(cell,index) in row.cells" :key="index" :title="cell"><span>{{cell}}</span></td></tr></tbody>
            </table>
            <p v-if="!data.rows.length" class="preview-placeholder">{{text.noRows}}</p>
          </div>
          <footer class="preview-pagination">
            <div v-if="data.total_columns>data.column_page_size" class="preview-column-pages"><el-button :aria-label="text.previousColumns" :disabled="columnPage===1" @click="selectColumns(columnPage-1)"><ui-icon name="chevron-right" class="previous" :size="14"/></el-button><span>{{text.columnRange}} {{data.columns[0]?.letter}}–{{data.columns[data.columns.length-1]?.letter}}</span><el-button :aria-label="text.nextColumns" :disabled="columnPage*data.column_page_size>=data.total_columns" @click="selectColumns(columnPage+1)"><ui-icon name="chevron-right" :size="14"/></el-button></div>
            <el-pagination v-if="data.total_rows>data.page_size" :current-page="page" :page-size="data.page_size" :total="data.total_rows" :pager-count="5" layout="prev, pager, next" @current-change="selectPage"/>
          </footer>
          <p v-if="data.truncated" class="preview-truncated" role="note">{{text.truncated}}</p>
        </template>
        <div v-else class="preview-message">{{text.empty}}</div>
      </div>
    </div>
  </section>
</template>
<script setup lang="ts">
import {toRef} from 'vue';
import UiIcon from '@/components/icon/UiIcon.vue';
import useYearbookPreview from './useYearbookPreview';
const props=defineProps<{jobId:string}>();
const {text,files,sheets,data,selectedFile,selectedSheet,page,columnPage,search,listing,loading,error,filteredFiles,currentFile,currentSheet,
  selectFile,selectSheet,selectPage,selectColumns,retry,basename,directory}=useYearbookPreview(toRef(props,'jobId'));
</script>
<style scoped>
.yearbook-preview{margin-top:24px;border:1px solid var(--ui-border,#e2e8f0);border-radius:10px;background:var(--ui-panel,#fff);overflow:hidden;min-width:0}.preview-heading{display:flex;align-items:center;gap:12px;padding:18px 22px;border-bottom:1px solid var(--ui-border,#e2e8f0)}.preview-heading h2{margin:0;font-size:16px;font-weight:650}.preview-readonly{padding:3px 7px;border-radius:4px;background:var(--ui-raised,#f8fafc);font-size:11px;color:var(--ui-muted,#718096)}.preview-file-count{margin-left:auto;font-size:12px;color:var(--ui-muted,#718096)}.preview-layout{display:grid;grid-template-columns:224px minmax(0,1fr);min-height:390px}.preview-files{border-right:1px solid var(--ui-border,#e2e8f0);background:var(--ui-raised,#f8fafc);min-width:0}.preview-search{padding:12px}.preview-file-list{max-height:590px;overflow-y:auto;padding:8px}.preview-file-list button{display:flex;align-items:flex-start;gap:9px;width:100%;padding:12px 10px;margin-bottom:4px;border:1px solid transparent;border-radius:6px;text-align:left;font:inherit;color:var(--ui-text,#17212f);background:transparent;cursor:pointer}.preview-file-list button:hover{--cl-action-bg:var(--ui-selection,#e9edf1)}.preview-file-list button.is-selected{--cl-action-bg:var(--ui-selection,#e9edf1);--cl-action-ink:var(--ui-selection-text,#17212f);background:var(--ui-selection,#e9edf1);border-color:var(--ui-border,#e2e8f0)}.preview-file-list .ui-icon{margin-top:1px;color:var(--ui-accent,#16a34a)}.preview-file-list button.is-selected .ui-icon{color:currentColor}.preview-file-list button.is-selected small{color:currentColor;opacity:.75}.preview-file-list button>span{min-width:0;flex:1}.preview-file-list strong{display:block;font-size:12px;font-weight:600;overflow-wrap:anywhere;line-height:1.6}.preview-file-list small{display:block;font-size:10px;line-height:1.6;color:var(--ui-muted,#718096);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.preview-workbook{min-width:0;display:flex;flex-direction:column}.preview-workbook-heading{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:15px 18px;min-height:20px}.preview-workbook-heading strong{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-size:13px;font-weight:600}.preview-workbook-heading>span{font-size:11px;color:var(--ui-muted,#718096);white-space:nowrap}.preview-sheets{display:flex;gap:4px;overflow-x:auto;padding:0 14px;border-bottom:1px solid var(--ui-border,#e2e8f0)}.preview-sheets button{flex-shrink:0;padding:10px 13px;border:0;border-bottom:2px solid transparent;border-radius:0;background:transparent;color:var(--ui-muted,#718096);font-size:12px;cursor:pointer}.preview-sheets button[aria-selected=true]{--cl-action-bg:var(--ui-panel,#fff);--cl-action-ink:var(--ui-accent,#16a34a);color:var(--ui-accent,#16a34a);border-bottom-color:var(--ui-accent,#16a34a);font-weight:600}.preview-grid{max-height:448px;min-height:250px;overflow:auto;overscroll-behavior:contain}.preview-grid table{border-collapse:separate;border-spacing:0;table-layout:fixed;width:max-content;min-width:100%;font-size:12px;font-variant-numeric:tabular-nums}.preview-grid th,.preview-grid td{padding:8px 12px;width:156px;min-width:156px;max-width:156px;box-sizing:border-box;border-right:1px solid var(--ui-border,#e2e8f0);border-bottom:1px solid var(--ui-border,#e2e8f0);text-align:left;vertical-align:middle;color:var(--ui-text,#17212f)}.preview-grid td>span{display:block;overflow:hidden;text-overflow:ellipsis;white-space:pre;max-height:20px;line-height:20px}.preview-grid thead th{position:sticky;z-index:2;background:var(--ui-raised,#f8fafc)}.preview-letters th{top:0;height:28px;padding:5px 12px!important;font-size:10px;font-weight:500;color:var(--ui-muted,#718096);text-align:center}.preview-headers th{top:28px;font-weight:600;height:58px}.preview-headers th>span{display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;line-height:1.6;overflow-wrap:anywhere}.preview-grid .preview-row-number{position:sticky;left:0;z-index:1;width:46px;min-width:46px;max-width:46px;text-align:center;font-size:10px;font-weight:400;background:var(--ui-raised,#f8fafc);color:var(--ui-muted,#718096)}.preview-grid thead .preview-row-number{z-index:3}.preview-grid tbody tr:hover td{background:var(--ui-raised,#f8fafc)}.preview-pagination{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;padding:10px 14px;min-height:12px}.preview-pagination .el-pagination{margin-left:auto}.preview-column-pages{display:flex;align-items:center;gap:8px;font-size:10px;color:var(--ui-muted,#718096)}.preview-column-pages .el-button{padding:5px;height:25px;margin:0}.previous{transform:rotate(180deg)}.preview-truncated{margin:0;padding:0 14px 14px;font-size:11px;color:var(--ui-muted,#718096)}.preview-message{display:flex;flex:1;min-height:250px;flex-direction:column;align-items:center;justify-content:center;padding:24px;gap:14px;text-align:center;font-size:12px;line-height:1.8;color:var(--ui-muted,#718096)}.preview-message p{margin:0;overflow-wrap:anywhere}.preview-placeholder{padding:24px 16px;margin:0;font-size:12px;line-height:1.8;color:var(--ui-muted,#718096)}.preview-spinner{width:20px;height:20px;border:2px solid var(--ui-border,#e2e8f0);border-top-color:var(--ui-accent,#16a34a);border-radius:50%;animation:preview-spin .8s linear infinite}@keyframes preview-spin{to{transform:rotate(360deg)}}button:focus-visible,.preview-grid:focus-visible{outline:2px solid var(--ui-accent,#16a34a);outline-offset:-2px}@media(max-width:700px){.preview-layout{grid-template-columns:1fr}.preview-files{border-right:0;border-bottom:1px solid var(--ui-border,#e2e8f0)}.preview-file-list{max-height:170px}.preview-workbook-heading{align-items:flex-start;flex-direction:column}.preview-heading{padding:16px}.preview-grid{max-height:390px}.preview-pagination{padding:8px}.preview-pagination .el-pagination{padding:0}}@media(prefers-reduced-motion:reduce){.preview-spinner{animation:none}}
</style>
