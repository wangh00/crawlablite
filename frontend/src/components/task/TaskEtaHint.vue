<template>
  <span ref="root" class="task-eta-hint" :data-eta-state="state">
    <el-tooltip :visible="visible" trigger="manual" placement="bottom-end" effect="light" :aria-label="description" :popper-style="{maxWidth:'calc(100vw - 32px)',padding:'14px 16px'}">
      <template #default>
        <button type="button" class="eta-trigger" :class="{unavailable:!progress.reported}" :aria-disabled="!progress.reported" :aria-label="progress.reported?text.etaHint:text.etaUnavailable" :aria-expanded="visible" @mouseenter="enterTrigger" @mouseleave="leaveTrigger" @focus="focus" @blur="dismiss" @click.stop="toggle">
          <svg viewBox="0 0 20 20" width="16" height="16" aria-hidden="true" focusable="false"><circle cx="10" cy="10" r="7"/><path d="M10 6v4l2.8 1.8"/></svg>
        </button>
      </template>
      <template #content>
        <div ref="content" class="eta-content" @mouseenter="enterContent" @mouseleave="leaveContent">
          <span class="eta-heading">{{ text.etaHint }}</span>
          <div v-if="state==='ready'" class="eta-value"><span>{{ text.eta }}</span><strong>{{ duration }}</strong></div>
          <p v-else class="eta-reason">{{ reason }}</p>
          <div v-if="progress.rate!==null&&progress.snapshot" class="eta-rate">{{ text.rate }} {{ taskNumber(progress.rate) }} {{ progress.snapshot.unit }}/s</div>
          <p v-if="progress.reported" class="eta-footnote">{{ text.phaseHint }}</p>
        </div>
      </template>
    </el-tooltip>
  </span>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { projectTaskProgress, shortDuration, taskEtaState, taskNumber } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
const props = defineProps<{
    task: Task;
    progress: ReturnType<typeof projectTaskProgress>;
}>();
const text = useTaskPanelText(), state = computed(() => taskEtaState(props.task, props.progress));
const duration = computed(() => shortDuration(props.progress.eta === null ? null : props.progress.eta * 1000));
const reason = computed(() => ({
    unreported: text.value.etaUnreported, waiting: text.value.etaWaiting,
    stopping: text.value.etaStopping, ended: text.value.etaEnded,
    stale: text.value.etaStale, stalled: text.value.etaStalled,
    zeroTotal: text.value.zeroTotal, complete: text.value.finishing,
    unknownTotal: text.value.etaUnknownTotal, sampling: text.value.etaSampling, ready: '',
})[state.value]);
const description = computed(() => state.value === 'ready' ? `${text.value.eta} ${duration.value} · ${text.value.phaseHint}` : reason.value);
const visible = ref(false), root = ref<HTMLElement>(), content = ref<HTMLElement>();
let pinned = false, focused = false, overTrigger = false, overContent = false;
let timer: ReturnType<typeof setTimeout> | undefined;
const clearClose = () => { if (timer !== undefined)
    clearTimeout(timer); timer = undefined; };
const show = () => { clearClose(); visible.value = true; };
const dismiss = () => { clearClose(); pinned = false; focused = false; overTrigger = false; overContent = false; visible.value = false; };
const queueClose = () => {
    clearClose();
    if (!pinned && !focused && !overTrigger && !overContent)
        timer = setTimeout(dismiss, 120);
};
const enterTrigger = () => { overTrigger = true; show(); };
const leaveTrigger = () => { overTrigger = false; queueClose(); };
const enterContent = () => { overContent = true; show(); };
const leaveContent = () => { overContent = false; queueClose(); };
const focus = () => { focused = true; show(); };
// A first click pins the hint even when pointer focus/hover already opened it.
// A second click, outside tap, blur or Escape dismisses it. Grey controls only
// explain why estimates are unavailable; they never fabricate a time.
const toggle = () => { if (pinned)
    dismiss();
else {
    pinned = true;
    show();
} };
const outside = (event: PointerEvent) => {
    const target = event.target as Node | null;
    if (target && !root.value?.contains(target) && !content.value?.contains(target))
        dismiss();
};
const escape = (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
        event.preventDefault();
        event.stopPropagation();
        dismiss();
    }
};
const detach = () => { document.removeEventListener('pointerdown', outside); document.removeEventListener('keydown', escape, true); };
watch(visible, value => {
    if (value) {
        document.addEventListener('pointerdown', outside);
        document.addEventListener('keydown', escape, true);
    }
    else
        detach();
});
onBeforeUnmount(() => { clearClose(); detach(); });
</script>
<style scoped>
.task-eta-hint{display:inline-flex;flex:0 0 26px;align-items:center;justify-content:center}
.eta-trigger{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;padding:4px;border:0;border-radius:5px;background:transparent;color:var(--cl-primary-color,#2f6b50);cursor:help}
.eta-trigger svg{fill:none;stroke:currentColor;stroke-width:1.45;stroke-linecap:round;stroke-linejoin:round}
.eta-trigger:hover,.eta-trigger[aria-expanded=true]{background:#edf3ed}.eta-trigger.unavailable{color:#a7afa8}.eta-trigger.unavailable:hover{background:#f1f3ef}
.eta-trigger:focus-visible{outline:2px solid #6b947e;outline-offset:1px}
.eta-content{width:248px;max-width:calc(100vw - 64px);white-space:normal;line-height:1.6;font-size:12px;color:var(--cl-info-color,#39483e)}
.eta-heading{display:block;font-size:11px;color:var(--cl-info-medium-color,#70766f);margin-bottom:8px}.eta-value{display:flex;justify-content:space-between;align-items:baseline;gap:16px}.eta-value strong{font-size:20px;font-weight:600;color:var(--cl-primary-color,#2f6b50);font-variant-numeric:tabular-nums;white-space:nowrap}
.eta-reason{margin:0;overflow-wrap:anywhere}.eta-rate{margin-top:6px;font-size:11px;color:var(--cl-info-medium-color,#70766f)}.eta-footnote{border-top:1px solid #e7ebe4;margin:10px 0 0;padding-top:9px;font-size:11px;color:var(--cl-info-medium-color,#70766f)}
@media(pointer:coarse){.task-eta-hint{flex-basis:32px}.eta-trigger{width:32px;height:32px}}
</style>
