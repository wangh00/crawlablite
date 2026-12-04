<template>
 <div v-if="notice" class="task-operation-notice" :class="notice.stage" role="status">
  <span>{{ notice.stage==='uncertain'?text.uncertain:notice.stage==='error'?(notice.error||text.operationFailed):notice.kind==='restart'?text.newTask:notice.kind==='cancel'?text.submitted:text.remove }}</span>
  <router-link v-for="id in notice.newIds||[]" :key="id" :to="`/tasks/${id}`">{{ text.openTask }} · {{ id.slice(-6) }} ↗</router-link>
  <button v-if="notice.stage==='uncertain'" type="button" @click="checked">{{ text.checked }}</button>
  <button v-if="notice.stage!=='uncertain'" type="button" class="dismiss" :aria-label="text.dismiss" @click="store.commit('task/setOperationNotice',undefined)">×</button>
 </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useStore } from 'vuex';
import { useTaskPanelText } from '@/utils/taskPanelText';
const store = useStore<RootStoreState>(), text = useTaskPanelText(), notice = computed(() => store.state.task.operationNotice);
const checked = () => {
    const value = notice.value;
    if (value)
        store.commit('task/setOperation', { id: value.taskId });
    store.commit('task/setOperationNotice', undefined);
};
</script>
<style scoped>
.task-operation-notice{position:relative;display:flex;align-items:center;flex-wrap:wrap;gap:8px 20px;padding:12px 42px 12px 16px;font-size:12px;line-height:1.7;border:1px solid #d9e4da;border-radius:7px;background:#f1f6f1;color:#3f634c;margin-bottom:14px;overflow-wrap:anywhere}.task-operation-notice.uncertain,.task-operation-notice.error{color:#906534;background:#fcf7eb;border-color:#ebdebf}.task-operation-notice a,.task-operation-notice button{color:inherit;text-decoration:underline}.task-operation-notice button{border:0;background:transparent;font:inherit;cursor:pointer;padding:0}.task-operation-notice .dismiss{position:absolute;right:14px;top:8px;font-size:22px;text-decoration:none}.task-operation-notice button:focus-visible{outline:2px solid currentColor;outline-offset:3px}
</style>
