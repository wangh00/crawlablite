<template>
 <section class="task-detail-page" :class="{'log-reading':activeTabName==='logs'}">
  <TaskOperationNotice/>
  <p v-if="state.detailError" role="alert" class="detail-read-error">{{ state.form._id?text.readFailed:text.firstReadFailed }} <button type="button" @click="store.dispatch('task/getById',activeId)">{{ text.retryRead }}</button></p>
  <TaskRuntimeSummary v-if="state.form._id===activeId" class="detail-summary" :task="state.form" :node-name="nodeName" :compact="activeTabName==='logs'"/>
  <div v-else-if="state.detailLoading" class="task-detail-loading" role="status">{{ text.loading }}</div>
  <cl-detail-layout no-sidebar store-namespace="task" :show-save-button="false" :actions-inline="activeTabName==='logs'">
   <template #actions><cl-task-detail-actions-common :show-delete="activeTabName==='overview'"/><cl-task-detail-actions-data v-if="activeTabName==='data'"/></template>
  </cl-detail-layout>
 </section>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useStore } from 'vuex';
import useTaskDetail from './useTaskDetail';
import TaskRuntimeSummary from '@/components/task/TaskRuntimeSummary.vue';
import TaskOperationNotice from '@/components/task/TaskOperationNotice.vue';
import { useTaskPanelText } from '@/utils/taskPanelText';
const { activeTabName, activeId } = useTaskDetail(true), store = useStore<RootStoreState>(), state = store.state.task, text = useTaskPanelText();
const nodeName = computed(() => store.state.node.allList.find(node => node._id === state.form.node_id)?.name || '');
</script>
<style scoped>
.task-detail-page :deep(.nav-actions),.task-detail-page :deep(.nav-action-group){align-items:center}
.task-detail-page :deep(.nav-action-item){margin-top:0;margin-bottom:0;min-height:34px}
.task-detail-page :deep(.nav-action-item .el-button),.task-detail-page :deep(.task-row-actions>.el-button){height:34px;min-height:34px;margin-left:0}
.task-detail-page :deep(.task-delete-button){gap:7px}
.task-detail-page :deep(.task-row-actions .task-delete-button){--cl-action-ink:#b91c1c;--cl-action-border:#fecaca}
.task-detail-page{display:flex;flex-direction:column;gap:16px;height:100%;min-height:560px;box-sizing:border-box;padding:20px 24px}.task-detail-page>.detail-layout{height:auto;min-height:300px;flex:1;width:100%}.task-detail-page :deep(.detail-layout>.content){display:flex;flex-direction:column;min-width:0}.task-detail-page :deep(.detail-layout .content-container){height:auto!important;flex:1;min-height:200px;overflow:auto}.task-detail-page :deep(.detail-layout .content-container>.route-motion-shell){height:100%}.task-detail-page .task-operation-notice{margin-bottom:0}.detail-read-error{margin:0;font-size:12px;padding:10px 14px;background:#fcf6e9;color:#8c683e;border-radius:7px}.detail-read-error button{border:0;background:none;font:inherit;color:#2f6b50;text-decoration:underline;cursor:pointer}.task-detail-loading{padding:30px;border:1px solid #e3e6de;border-radius:10px;background:#fff;color:#70766f;font-size:13px}.detail-summary{display:grid;grid-template-columns:minmax(220px,1fr) minmax(280px,1.25fr);column-gap:36px}.detail-summary :deep(header){grid-column:1}.detail-summary :deep(.runtime-metrics){grid-column:1;margin:20px 0 0;gap:18px 28px}.detail-summary :deep(.summary-progress){grid-column:2;grid-row:1/span 2;border-top:0;border-left:1px solid #e8eae5;padding:0 0 0 30px}.detail-summary :deep(.summary-error),.detail-summary :deep(.summary-note){grid-column:1/-1}@media(max-width:850px){.task-detail-page{padding:12px;min-height:680px}.detail-summary{display:block}.detail-summary :deep(.summary-progress){border-left:0;border-top:1px solid #e8eae5;padding:16px 0 0;margin-top:20px}.detail-summary :deep(.runtime-metrics){margin:20px 0}.task-detail-page :deep(.detail-layout .nav-actions){flex-wrap:wrap}.task-detail-page>.detail-layout{min-height:400px}}
</style>
<style scoped>
.task-detail-page.log-reading {gap: 12px; min-height: 500px;}
.log-reading .detail-summary {grid-template-columns: minmax(220px, 1fr) auto minmax(180px, 290px); gap: 12px 24px; padding: 16px 20px;}
.log-reading .detail-summary :deep(header) {align-items: center;}
.log-reading .detail-summary :deep(.task-identity h2) {font-size: 16px; margin-bottom: 5px;}
.log-reading .detail-summary :deep(.runtime-metrics) {grid-column: 2; margin: 0; align-items: center; gap: 20px;}
.log-reading .detail-summary :deep(.runtime-metrics > div) {gap: 5px;}
.log-reading .detail-summary :deep(.runtime-metrics strong) {font-size: 16px;}
.log-reading .detail-summary :deep(.runtime-metrics .node) {font-size: 13px; padding-top: 0;}
.log-reading .detail-summary :deep(.summary-progress) {grid-column: 3; grid-row: 1; padding-left: 20px; align-self: stretch;}
.log-reading .detail-summary :deep(.progress-caption) {margin-bottom: 6px;}
.log-reading .detail-summary :deep(.summary-error), .log-reading .detail-summary :deep(.summary-note) {margin-top: 0;}
.log-reading :deep(.content-container) {overflow: hidden !important;}
@media (max-width: 1100px) {
  .log-reading .detail-summary {grid-template-columns: minmax(200px, 1fr) auto; gap: 12px;}
  .log-reading .detail-summary :deep(.summary-progress) {grid-column: 1 / -1; grid-row: auto; border: 0; border-top: 1px solid #e8ecf0; padding: 10px 0 0; margin: 0;}
}
@media (max-width: 850px) {
  .log-reading .detail-summary {display: grid;}
  .log-reading .detail-summary :deep(.runtime-metrics) {gap: 14px;}
  .log-reading :deep(.inline-detail-actions .nav-action-group) {padding: 0 6px;}
}
@media (max-width: 600px) {
  .task-detail-page.log-reading {padding: 10px; min-height: 620px;}
  .log-reading .detail-summary {grid-template-columns: minmax(0, 1fr); padding: 14px;}
  .log-reading .detail-summary :deep(.runtime-metrics) {grid-column: 1; justify-content: space-between;}
  .log-reading .detail-summary :deep(.summary-progress) {grid-column: 1;}
  .log-reading :deep(.inline-detail-actions .task-detail-actions-common) {padding: 0;}
  .log-reading :deep(.nav-tabs) {flex-wrap: wrap; flex-shrink: 0; height: auto;}
  .log-reading :deep(.nav-tabs > .el-menu) {flex: 0 0 100% !important; width: 100% !important;}
  .log-reading :deep(.nav-tabs > .extra) {flex: 1 0 100%; height: auto; min-height: 44px; display: flex; justify-content: flex-end; padding: 6px 0; border-top: 1px solid #edf0f3;}
}
</style>
