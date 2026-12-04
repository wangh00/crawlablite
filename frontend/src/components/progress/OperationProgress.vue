<template>
 <div class="operation-progress" :class="[tone,{indeterminate:active&&value===null}]" role="progressbar" :aria-label="label" :aria-valuemin="0" :aria-valuemax="100" :aria-valuenow="value===null?undefined:value" :aria-valuetext="value===null?description:undefined">
  <span v-if="value!==null" class="fill" :style="{width:value+'%'}"/><span v-else-if="active" class="pulse"/>
 </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
const props = withDefaults(defineProps<{
    percent?: number | null;
    active?: boolean;
    tone?: string;
    label: string;
    description?: string;
}>(), { percent: null, active: false, tone: 'normal' });
const value = computed(() => typeof props.percent === 'number' && Number.isFinite(props.percent) ? Math.max(0, Math.min(100, props.percent)) : null);
</script>
<style scoped>
.operation-progress{height:6px;overflow:hidden;border-radius:6px;background:var(--cl-info-light-color,#e8eae5);position:relative;width:100%}.fill{display:block;height:100%;border-radius:inherit;background:var(--cl-primary-color,#2f6b50);transition:width .2s ease}.error .fill{background:var(--cl-danger-color,#b2544f)}.muted .fill{background:#9ba69e}.pulse{display:block;height:100%;width:32%;background:#9bb7a6;border-radius:inherit;animation:progress-pulse 1.8s ease-in-out infinite}@keyframes progress-pulse{from{transform:translateX(-100%)}to{transform:translateX(420%)}}@media(prefers-reduced-motion:reduce){.pulse{animation:none;width:100%;opacity:.45}.fill{transition:none}}
</style>
