<template>
  <code class="schedule-cron" :title="text.seeHistory">{{cron||'—'}}</code>
</template>
<script setup lang="ts">
import {useScheduleText} from './scheduleText';
defineProps<{cron?:string;size?:BasicSize}>();
const text=useScheduleText();
</script>
<style scoped>
.schedule-cron { display:inline-block; max-width:100%; padding:3px 6px; border:1px solid var(--ui-border,#e2e8f0); border-radius:5px; background:var(--ui-raised,#f8fafc); font-size:12px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; vertical-align:middle; }
</style>
