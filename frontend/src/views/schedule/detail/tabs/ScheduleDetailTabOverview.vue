<template>
  <div class="schedule-detail-overview">
    <template v-if="plan">
      <ScheduleTriggerPanel :key="id" :schedule-id="id" :plan="plan"/>
      <section class="schedule-settings" :aria-label="text.settings">
        <h2>{{text.settings}}</h2>
        <ScheduleForm :key="id" :form="plan" :disabled="!canManage"/>
      </section>
    </template>
  </div>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {useRoute} from 'vue-router';
import {useStore} from 'vuex';
import ScheduleForm from '@/components/schedule/ScheduleForm.vue';
import {useScheduleText} from '@/components/schedule/scheduleText';
import {canManageResource} from '@/utils/ownership';
import ScheduleTriggerPanel from '../ScheduleTriggerPanel.vue';

const route=useRoute(),store=useStore(),text=useScheduleText();
const id=computed(()=>String(route.params.id||''));
const plan=computed<Schedule|undefined>(()=>store.state.schedule.form?._id===id.value?store.state.schedule.form:undefined);
const canManage=computed(()=>canManageResource(store,plan.value,'schedule'));
</script>
<style scoped>
.schedule-detail-overview { max-width:960px; padding:20px; }
.schedule-settings { border:1px solid var(--ui-border,#e2e8f0); border-radius:10px; padding:16px 18px; background:var(--ui-panel,#fff); }
.schedule-settings h2 { margin:0 0 14px; font-size:16px; font-weight:650; }
@media(max-width:620px){.schedule-detail-overview{padding:12px}.schedule-settings{padding:12px}}
</style>
