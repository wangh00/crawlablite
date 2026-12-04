<template>
 <div class="task-progress" :class="{compact}">
  <template v-if="progress.reported && snapshot">
   <div class="phase-line"><span class="phase-name">{{ snapshot.phase_label || snapshot.phase }}</span><strong v-if="progress.percent!==null">{{ taskPercent(progress.percent) }}<small>%</small></strong><span v-else class="muted">{{ snapshot.total===0?text.zeroTotal:text.unknownTotal }}</span></div>
   <div class="progress-track-row"><OperationProgress :percent="progress.percent" :active="task.status==='running'&&!progress.stale" :tone="task.status==='error'?'error':progress.stale||task.status==='cancelled'?'muted':'normal'" :label="text.phaseProgress+' · '+(snapshot.phase_label||snapshot.phase)" :description="text.progressUnknown"/><TaskEtaHint :task="task" :progress="progress"/></div>
   <div class="progress-meta"><span>{{ taskNumber(snapshot.completed) }}<template v-if="snapshot.total!==null"> / {{ taskNumber(snapshot.total) }}</template> {{ snapshot.unit }}</span><span v-if="progress.stale" class="warning">{{ text.stale }}</span><span v-else-if="progress.stalled" class="warning">{{ text.stalled }}</span></div>
   <template v-if="!compact"><p v-if="snapshot.message" class="progress-message">{{ snapshot.message }}</p><div class="progress-details"><span>{{ text.lastProgress }} {{ taskDate(task.progress?.received_ts||'') }}</span><span v-if="snapshot.failed">{{ text.failed }} {{ taskNumber(snapshot.failed) }}</span><span v-if="snapshot.skipped">{{ text.skipped }} {{ taskNumber(snapshot.skipped) }}</span><span v-if="progress.finishing">{{ text.finishing }}</span></div></template>
  </template>
  <div v-else class="not-reported"><div class="not-reported-line"><span>{{ task.status==='pending'?text.waiting:text.unreported }}</span><TaskEtaHint :task="task" :progress="progress"/></div><small v-if="!compact">{{ text.unreportedHint }}</small></div>
 </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import OperationProgress from '@/components/progress/OperationProgress.vue';
import TaskEtaHint from './TaskEtaHint.vue';
import { projectTaskProgress, taskPercent, taskNumber, taskDate } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
import { useTaskClock } from '@/utils/visiblePoll';
const props = withDefaults(defineProps<{
    task: Task;
    compact?: boolean;
}>(), { compact: false }), text = useTaskPanelText(), now = useTaskClock();
const progress = computed(() => projectTaskProgress(props.task, now.value)), snapshot = computed(() => progress.value.snapshot);
</script>
<style scoped>
.task-progress{min-width:0;font-size:12px;line-height:1.5}.phase-line{display:flex;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:9px}.phase-name{overflow:hidden;white-space:nowrap;text-overflow:ellipsis;color:var(--cl-info-color,#2f3b32)}.phase-line strong{font-size:22px;line-height:1;font-weight:600;font-variant-numeric:tabular-nums;white-space:nowrap}.phase-line strong small{font-size:12px;font-weight:400;margin-left:2px}.progress-meta{display:flex;flex-wrap:wrap;justify-content:space-between;gap:3px 12px;margin-top:7px;font-size:11px;color:var(--cl-info-medium-color,#70766f);font-variant-numeric:tabular-nums}.progress-meta .warning{color:var(--cl-warning-color,#9b743c)}.progress-details{display:flex;flex-wrap:wrap;gap:6px 20px;color:var(--cl-info-medium-color,#70766f);font-size:11px;margin-top:12px}.progress-message{margin:10px 0 0;overflow-wrap:anywhere;color:#4b5f51}.compact .phase-line{margin-bottom:6px;gap:8px}.compact .phase-line strong{font-size:14px}.compact .phase-line strong small{font-size:10px}.compact .progress-meta{font-size:10px;line-height:1.4}.compact .operation-progress{height:4px}.not-reported{display:flex;flex-direction:column;gap:8px;color:var(--cl-info-medium-color,#70766f);font-size:12px}.not-reported small{font-size:11px;line-height:1.7}.muted{color:var(--cl-info-medium-color,#70766f);font-size:10px}
.progress-track-row{display:flex;align-items:center;gap:6px;min-width:0;height:22px;margin:-4px 0}
.progress-track-row .operation-progress{flex:1;min-width:0}
.not-reported-line{display:flex;align-items:center;justify-content:space-between;gap:10px}
.compact .phase-line{padding-right:32px}
.compact .progress-meta{padding-right:32px;margin-top:4px}
@media(pointer:coarse){.progress-track-row{height:30px}.compact .phase-line,.compact .progress-meta{padding-right:38px}}
</style>
