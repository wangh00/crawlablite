<template>
 <section class="task-list-page" :class="{embedded,'refined-task-page':refined}">
  <header v-if="!embedded" class="task-page-heading">
   <div><h1>{{ text.title }}</h1></div>
   <div class="task-heading-actions">
    <div class="task-update"><span>{{ state.panelLoading?text.refreshing:state.panelUpdated?text.updated+' '+new Date(state.panelUpdated).toLocaleTimeString():'' }}</span><el-button size="small" :loading="state.panelLoading" @click="refresh"><UiIcon v-if="refined&&!state.panelLoading" name="refresh" :size="15"/>{{ text.refresh }}</el-button></div>
    <el-button v-if="refined&&!noActions&&canCreate" v-auth="ACTION_ADD" class="refined-create-task" type="primary" @click="navActions[0].children[0].onClick"><UiIcon name="plus" :size="16"/>{{ t('views.tasks.navActions.new.label') }}</el-button>
   </div>
  </header>
  <TaskOperationNotice v-if="!peek"/>
  <div class="task-status-filters" role="group" :aria-label="text.status" :title="text.scope"><button v-for="item in statuses" :key="item.key" :class="{active:quickStatus===item.key,issues:item.key==='issues'&&item.count}" :aria-pressed="quickStatus===item.key" type="button" @click="chooseStatus(item.key)">{{ item.label }}<span>{{ item.count===undefined?'—':item.count }}</span></button><span v-if="state.panelSummaryError" class="summary-unavailable">{{ text.summaryMissing }}</span></div>
  <p v-if="state.panelError" role="alert" class="task-read-error">{{ state.panelUpdated?text.readFailed:text.firstReadFailed }} <button type="button" @click="refresh">{{ text.retryRead }}</button></p>
  <cl-list-layout class="task-list" :action-functions="actionFunctions" :nav-actions="refined&&!embedded?[]:navActions" :table-pagination="tablePagination" :table-columns="tableColumns" :table-data="tableData" :table-total="tableTotal" :table-fit="true" :table-loading="state.panelLoading&&!state.panelUpdated" :visible-buttons="['export','customize-columns']" :no-actions="noActions" :embedded="embedded">
   <template #nav-actions-extra><div class="task-search-filters">
    <el-input v-model="searchDraft" class="task-search" :placeholder="text.search" :aria-label="text.search" clearable :maxlength="200" @change="submitSearch" @keyup.enter="submitSearch()" @clear="submitSearch('')"><template v-if="refined" #prefix><UiIcon name="search" :size="15"/></template></el-input>
    <el-select :model-value="filterValue.spider_id" clearable filterable :placeholder="text.spider" :aria-label="text.spider" @change="value=>filter('spider_id',value)"><el-option v-for="spider in spiders" :key="spider._id" :value="spider._id" :label="spider.name"/></el-select>
    <details class="task-extra-filters"><summary>{{ text.more }}<span v-if="filterValue.node_id||filterValue.schedule_id||filterValue.priority!==undefined"> ·</span><UiIcon v-if="refined" name="chevron-down" :size="14"/></summary><div class="extra-fields"><el-select :model-value="filterValue.node_id" clearable :placeholder="text.node" :aria-label="text.node" @change="value=>filter('node_id',value)"><el-option v-for="node in nodes" :key="node._id" :value="node._id" :label="node.name"/></el-select><el-select :model-value="filterValue.schedule_id" clearable :placeholder="t('views.tasks.table.columns.schedule')" @change="value=>filter('schedule_id',value)"><el-option v-for="schedule in schedules" :key="schedule._id" :value="schedule._id" :label="schedule.name"/></el-select><el-select :model-value="filterValue.priority" clearable :placeholder="text.priority" :aria-label="text.priority" @change="value=>filter('priority',value)"><el-option v-for="option in priorityOptions" :key="option.value" :value="option.value" :label="option.label"/></el-select></div></details>
    <button v-if="hasEditableFilters" class="clear-task-filters" type="button" @click="clearFilters">{{ text.clearFilters }}</button>
   </div></template>
   <template #extra><TaskMobileList :tasks="tableData" :nodes="nodes" :spiders="spiders" :pagination="tablePagination" :total="tableTotal" :loading="state.panelLoading&&!state.panelUpdated" @inspect="inspect" @page-change="actionFunctions.setPagination"/><div v-if="!state.panelLoading&&!state.panelError&&!tableData.length" class="task-empty"><strong>{{ text.empty }}</strong><p>{{ text.emptyHint }}</p><button v-if="hasEditableFilters" type="button" @click="clearFilters">{{ text.clearFilters }}</button></div><cl-create-task-dialog/></template>
  </cl-list-layout>
  <TaskPeekDrawer :task="peek" @close="peek=undefined"/>
 </section>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { inject, onBeforeUnmount, ref, watch } from 'vue';
import { ACTION_ADD } from '@/constants/action';
import UiIcon from '@/components/icon/UiIcon.vue';
import useTaskList from './useTaskList';
import TaskPeekDrawer from '@/components/task/TaskPeekDrawer.vue';
import TaskOperationNotice from '@/components/task/TaskOperationNotice.vue';
import TaskMobileList from '@/components/task/TaskMobileList.vue';
const props = withDefaults(defineProps<{
    noActions?: boolean;
    embedded?: boolean;
}>(), { noActions: false, embedded: false });
const { t } = useI18n();
const refined = inject('crawlablite-refined', false);
const { inspect, canCreate, hasEditableFilters, actionFunctions, navActions, tablePagination, tableColumns, tableData, tableTotal, tableListFilter, state, text, peek, filterValue, filter, applySearch, clearFilters, quickStatus, statuses, chooseStatus, refresh, priorityOptions, nodes, spiders, schedules } = useTaskList(props);
// Keep editable text locally until change/Enter; a one-way modelValue resets
// Element Plus input before blur, so the original search could not be edited.
const searchDraft = ref(filterValue.value.search || '');
let searchTimer: ReturnType<typeof setTimeout> | undefined;
const cancelSearch = () => {if (searchTimer !== undefined) clearTimeout(searchTimer); searchTimer = undefined;};
const submitSearch = (value = searchDraft.value) => {
 cancelSearch();
 if (value.trim() !== filterValue.value.search) void applySearch(value);
};
watch(() => filterValue.value.search, value => {searchDraft.value = value || '';});
watch(searchDraft, () => {
 cancelSearch();
 if (refined && searchDraft.value.trim() !== filterValue.value.search) searchTimer = setTimeout(() => submitSearch(), 300);
});
onBeforeUnmount(cancelSearch);
</script>
<style scoped>
.task-list-page{min-width:0;padding:24px 28px}.task-list-page.embedded{padding:0}.task-page-heading{display:flex;align-items:center;justify-content:space-between;gap:18px;margin-bottom:24px}.task-page-heading h1{font-size:23px;font-weight:600;margin:0;color:var(--cl-info-color)}.task-page-heading p{font-size:12px;color:var(--cl-info-medium-color);margin:8px 0 0}.task-update{display:flex;align-items:center;gap:14px;white-space:nowrap}.task-update>span{font-size:11px;color:var(--cl-info-medium-color)}.task-status-filters{display:flex;flex-wrap:wrap;align-items:center;gap:6px;margin-bottom:18px}.task-status-filters button{font:inherit;font-size:12px;border:1px solid transparent;border-radius:7px;padding:8px 12px;min-height:36px;background:transparent;color:var(--cl-info-medium-color,#70766f);cursor:pointer;display:flex;gap:12px;align-items:center}.task-status-filters button.active{border-color:#d5dfd5;background:#fff;color:var(--cl-primary-color)}.task-status-filters button span{font-size:11px;min-width:17px;text-align:center;font-variant-numeric:tabular-nums;padding:1px 4px;border-radius:4px;background:#e9ede7;color:#596c5c}.task-status-filters button.issues span{background:#f7eae4;color:#a45449}.task-status-filters button:focus-visible,.clear-task-filters:focus-visible,.task-extra-filters summary:focus-visible{outline:2px solid #6b947e;outline-offset:2px}.summary-unavailable{font-size:11px;color:#947643;margin-left:auto}.task-search-filters{display:flex;align-items:center;flex:1;flex-wrap:wrap;gap:10px}.task-search-filters .task-search{width:280px;max-width:100%}.task-search-filters>.el-select{width:180px}.task-extra-filters{font-size:12px;color:#6d796d}.task-extra-filters summary{cursor:pointer;list-style:none;padding:8px 4px}.task-extra-filters summary::after{content:' ⌄';padding-left:6px}.extra-fields{display:flex;gap:8px;flex-wrap:wrap;padding:6px 0}.extra-fields .el-select{width:150px}.clear-task-filters{color:#637d68;border:0;background:none;font:inherit;font-size:11px;cursor:pointer;white-space:nowrap}.task-read-error{display:flex;align-items:center;gap:14px;font-size:12px;background:#fcf6e9;border:1px solid #ebe0c5;padding:10px 14px;border-radius:7px;color:#8c683e;margin:0 0 14px}.task-read-error button,.task-empty button{font:inherit;color:var(--cl-primary-color);border:0;background:none;text-decoration:underline;cursor:pointer}.task-empty{text-align:center;background:#fff;padding:24px;font-size:12px;color:#70766f}.task-empty strong{font-weight:500;color:#4b5a4c}.task-list :deep(.nav-actions){gap:12px}.task-list :deep(.el-table .el-table__cell){padding:13px 0}.task-list :deep(.task-name-cell){display:flex;flex-direction:column;align-items:flex-start;gap:5px;line-height:1.4;min-width:0}.task-list :deep(.task-name-cell code){font:10px Consolas,monospace;color:#8a958b}.task-list :deep(.task-inspect-name){display:block;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;border:0;background:transparent;padding:0;font:inherit;font-size:12px;color:var(--cl-primary-color);cursor:pointer}.task-list :deep(.task-results-link){color:var(--cl-primary-color);border:0;background:none;padding:5px 0;font:inherit;font-size:12px;font-variant-numeric:tabular-nums;cursor:pointer}.task-list :deep(button:focus-visible){outline:2px solid #6b947e;outline-offset:2px;border-radius:3px}.task-list :deep(.table-footer){min-height:60px}.task-list :deep(.time){font-size:11px}.task-list :deep(.table .el-table__body-wrapper){scrollbar-width:thin}@media(max-width:750px){.task-list-page{padding:16px 12px}.task-page-heading{align-items:flex-start;margin-bottom:18px}.task-update>span{display:none}.task-page-heading h1{font-size:20px}.task-page-heading p{font-size:11px}.task-status-filters{gap:2px}.task-status-filters button{padding:7px 9px;gap:7px;font-size:11px}.task-search-filters{width:100%}.task-search-filters .task-search{width:100%}.task-search-filters>.el-select{flex:1;min-width:150px}.task-list :deep(.nav-actions){padding:12px}.task-list :deep(.table-footer){padding:10px;gap:8px}}
@media(max-width:600px){.task-list :deep(.content>.table){display:none}.task-list :deep(.nav-actions){flex-direction:column;align-items:stretch}.task-list :deep(.nav-actions>.nav-action-group){align-self:flex-start;margin:0}.task-search-filters{flex:none;gap:10px}.task-extra-filters summary{padding:8px}}
</style>

<style scoped>
/* Restore task-table boundaries without changing the native resize hit area. */
.task-list :deep(.el-table.el-table--border th.el-table__cell:not(.gutter)) {
 border-right:1px solid #c7d2c4;
}
.task-list :deep(.el-table.el-table--border td.el-table__cell:not(:last-child)) {
 border-right:1px solid #e1e7dd;
}
.task-list :deep(.el-table.el-table--border th.el-table__cell:not(.gutter):not(.el-table-column--selection):not(.actions)::after) {
 content:'';
 position:absolute;
 right:2px;
 top:50%;
 width:2px;
 height:20px;
 border-radius:2px;
 background:#9eaf98;
 transform:translateY(-50%);
 pointer-events:none;
}
.task-list :deep(.el-table.el-table--border th.el-table__cell:hover::after) {
 background:#52784a;
}
.task-list :deep(.el-table__column-resize-proxy) {
 border-left:2px solid #52784a;
 box-shadow:0 0 0 1px #52784a22;
 pointer-events:none;
}
</style>
