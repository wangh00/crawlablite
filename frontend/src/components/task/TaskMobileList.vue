<template>
 <div class="task-mobile-list">
  <p v-if="loading" class="mobile-loading" role="status">{{ text.loading }}</p>
  <article v-for="task in tasks" :key="task._id" class="mobile-task-card">
   <header><TaskIdentity :task="task" :spider-name="spiderNames.get(task.spider_id||'')" :node-name="nodeNames.get(task.node_id||'')" @inspect="value=>$emit('inspect',value)"/><TaskStatus :status="task.status" :error="task.error" :stopping="taskStopping(task)"/></header>
   <TaskProgress :task="task" compact/>
   <div class="mobile-metrics"><span>{{ text.runtime }} <strong>{{ shortDuration(taskDuration(task,now)) }}</strong></span><span :title="text.resultsHint">{{ text.results }} <strong>{{ typeof task.stat?.result_count==='number'?taskNumber(task.stat.result_count):'—' }}</strong></span></div>
   <TaskRowActions :task="task" @inspect="value=>$emit('inspect',value)"/>
  </article>
  <el-pagination v-if="total>0" :current-page="pagination.page" :page-size="pagination.size" :total="total" layout="total, prev, pager, next" @current-change="page=>$emit('page-change',{...pagination,page})"/>
 </div>
</template>
<script setup lang="ts">
import TaskStatus from './TaskStatus.vue';
import TaskProgress from './TaskProgress.vue';
import TaskRowActions from './TaskRowActions.vue';
import TaskIdentity from './TaskIdentity.vue';
import { computed } from 'vue';
import { taskStopping, taskDuration, taskNumber, shortDuration } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
import { useTaskClock } from '@/utils/visiblePoll';
const props = defineProps<{
    tasks: Task[];
    pagination: TablePagination;
    total: number;
    loading?: boolean;
    nodes?: CNode[];
    spiders?: Spider[];
}>();
defineEmits(['inspect', 'page-change']);
const text = useTaskPanelText(), now = useTaskClock();
const nodeNames = computed(() => new Map((props.nodes || []).map(node => [node._id, node.name])));
const spiderNames = computed(() => new Map((props.spiders || []).map(spider => [spider._id, spider.name])));
</script>
<style scoped>
.task-mobile-list{display:none}.mobile-task-card{margin-top:12px;border:1px solid var(--cl-container-border-color,#e3e6de);border-radius:9px;padding:16px;background:#fff;min-width:0}.mobile-task-card header{display:flex;justify-content:space-between;align-items:flex-start;gap:12px;margin-bottom:18px}.mobile-task-card header>div{min-width:0;display:flex;flex-direction:column;gap:6px}.task-name{max-width:100%;text-align:left;overflow-wrap:anywhere;padding:0;border:0;background:none;color:var(--cl-primary-color,#2f6b50);font:inherit;font-size:13px;font-weight:500;line-height:1.5;cursor:pointer}.mobile-task-card code{color:#8a958b;font:10px Consolas,monospace}.mobile-metrics{display:flex;flex-wrap:wrap;gap:8px 22px;font-size:11px;color:var(--cl-info-medium-color,#70766f);margin:16px 0 10px}.mobile-metrics strong{font-weight:500;color:var(--cl-info-color);margin-left:4px;font-variant-numeric:tabular-nums}.mobile-task-card :deep(.task-row-actions){padding-top:9px;border-top:1px solid #edf0e9}.mobile-loading{font-size:12px;color:#70766f;padding:18px;text-align:center}.task-mobile-list :deep(.el-pagination){display:flex;flex-wrap:wrap;justify-content:center;margin-top:18px;gap:5px}.task-name:focus-visible{outline:2px solid #6b947e;outline-offset:3px}@media(max-width:600px){.task-mobile-list{display:block}}
</style>
