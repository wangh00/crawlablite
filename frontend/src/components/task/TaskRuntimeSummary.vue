<template>
 <section class="task-runtime-summary" :aria-label="text.peek">
  <header><div class="task-identity"><h2>{{ task.spider?.name || task.spider_name || text.title }}</h2><code :title="text.taskId">{{ task._id }}</code></div><TaskStatus :status="task.status" :error="task.error" :stopping="taskStopping(task)"/></header>
  <div class="runtime-metrics"><div><span>{{ text.runtime }}</span><strong>{{ shortDuration(taskDuration(task,now)) }}</strong></div><div :title="text.resultsHint"><span>{{ text.results }}</span><strong>{{ typeof task.stat?.result_count==='number'?taskNumber(task.stat.result_count):'—' }}</strong></div><div><span>{{ text.node }}</span><strong class="node">{{ nodeName || task.node_name || text.unassigned }}</strong></div></div>
 <div class="summary-progress"><div class="progress-caption">{{ text.phaseProgress }}<span :title="text.phaseHint" tabindex="0">?</span></div><TaskProgress :task="task" :compact="compact"/></div>
  <p v-if="taskStopping(task)" class="summary-note" role="status">{{ text.stopHint }}</p><p v-else-if="task.execution_claimed && !['pending','running'].includes(task.status||'')" class="summary-note">{{ text.claimed }}</p>
  <div v-if="task.error && !(compact && task.status==='cancelled' && task.error==='task cancelled')" class="summary-error"><p>{{ task.error }}</p><router-link v-if="!compact" :to="`/tasks/${task._id}/logs`">{{ text.fullLogs }} ↗</router-link></div>
 </section>
</template>
<script setup lang="ts">
import TaskStatus from './TaskStatus.vue';
import TaskProgress from './TaskProgress.vue';
import { shortDuration, taskDuration, taskNumber, taskStopping } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
import { useTaskClock } from '@/utils/visiblePoll';
withDefaults(defineProps<{
    task: Task;
    nodeName?: string;
    compact?: boolean;
}>(), {compact: false});
const text = useTaskPanelText(), now = useTaskClock();
</script>
<style scoped>
.task-runtime-summary{background:#fff;border:1px solid var(--cl-container-border-color,#e3e6de);border-radius:10px;min-width:0;padding:20px 24px}.task-runtime-summary header{display:flex;align-items:flex-start;justify-content:space-between;gap:16px}.task-identity{min-width:0}.task-identity h2{font-size:18px;font-weight:600;margin:0 0 7px;overflow-wrap:anywhere}.task-identity code{color:var(--cl-info-medium-color,#70766f);font-size:11px;overflow-wrap:anywhere}.runtime-metrics{display:flex;flex-wrap:wrap;gap:22px 54px;margin:22px 0}.runtime-metrics>div{display:flex;flex-direction:column;gap:8px}.runtime-metrics span,.progress-caption{color:var(--cl-info-medium-color,#70766f);font-size:11px}.runtime-metrics strong{font-size:20px;font-weight:500;font-variant-numeric:tabular-nums}.runtime-metrics .node{font-size:14px;padding-top:4px}.summary-progress{border-top:1px solid var(--cl-info-light-color,#e8eae5);padding-top:16px}.progress-caption{display:flex;align-items:center;gap:6px;margin-bottom:12px}.progress-caption span{border:1px solid #b6c1b8;border-radius:50%;width:14px;height:14px;text-align:center;font-size:10px;cursor:help}.summary-error{display:flex;align-items:flex-start;gap:16px;padding:10px 12px;margin-top:16px;border-radius:6px;background:#fcf1ef;color:#a34e47;font-size:12px;line-height:1.6}.summary-error p{flex:1;margin:0;overflow-wrap:anywhere;max-height:90px;overflow:auto}.summary-error a{white-space:nowrap;text-decoration:underline}.summary-note{font-size:12px;line-height:1.7;color:#96713c;margin:16px 0 0}@media(max-width:600px){.task-runtime-summary{padding:16px}.runtime-metrics{gap:18px 28px}.runtime-metrics strong{font-size:18px}}
</style>
