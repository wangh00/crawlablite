<template>
 <el-drawer :model-value="!!task" :title="text.peek" size="min(560px, 100vw)" append-to-body destroy-on-close @update:model-value="value=>{if(!value)$emit('close')}">
  <div v-if="current" class="task-peek">
   <TaskOperationNotice/><TaskRuntimeSummary :task="current" :node-name="nodeName"/>
   <p v-if="error" class="peek-error" role="alert">{{ text.peekReadFailed }} <button type="button" @click="refresh">{{ text.retryRead }}</button></p>
   <div class="peek-links"><router-link :to="`/tasks/${current._id}/overview`">{{ text.details }} ↗</router-link><router-link :to="`/tasks/${current._id}/logs`">{{ text.fullLogs }} ↗</router-link><TaskRowActions :task="current" detail @changed="refresh"/></div>
   <div class="peek-log-heading"><h3>{{ text.latestLogs }}</h3><span v-if="loading">{{ text.refreshing }}</span></div>
   <pre class="peek-log" tabindex="0">{{ output||text.noLogs }}</pre><p class="peek-hint">{{ text.peekHint }}</p>
  </div>
 </el-drawer>
</template>
<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue';
import { useStore } from 'vuex';
import useRequest from '@/services/request';
import { consoleOutput } from '@/utils/pythonEnvironment';
import { useVisiblePoll } from '@/utils/visiblePoll';
import { taskActive } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
import TaskRuntimeSummary from './TaskRuntimeSummary.vue';
import TaskRowActions from './TaskRowActions.vue';
import TaskOperationNotice from './TaskOperationNotice.vue';
const props = defineProps<{
    task?: Task;
}>();
defineEmits(['close']);
const store = useStore<RootStoreState>(), text = useTaskPanelText(), { get } = useRequest(), current = ref<Task>(), output = ref(''), error = ref(false), loading = ref(false);
let revision = 0, disposed = false;
const nodeName = computed(() => store.state.node.allList.find(node => node._id === current.value?.node_id)?.name || '');
const read = async () => {
    const id = props.task?._id;
    if (!id)
        return;
    const rev = revision;
    loading.value = true;
    try {
        const results = await Promise.allSettled([get(`/tasks/${id}`, { progress: true }, { timeout: 10000 }), get(`/tasks/${id}/logs`, { page: 1, size: 100, tail: 'true' }, { timeout: 10000 })]);
        const [taskResult, logResult] = results;
        if (taskResult.status !== 'fulfilled' || logResult.status !== 'fulfilled')
            throw new Error('Overview read failed');
        const task = taskResult.value, logs = logResult.value;
        if (disposed || revision !== rev || props.task?._id !== id)
            return;
        current.value = task.data;
        output.value = consoleOutput(Array.isArray(logs.data) ? logs.data.join('\n') : '').slice(-12000);
        error.value = false;
    }
    catch {
        if (!disposed && revision === rev)
            error.value = true;
    }
    finally {
        if (!disposed && revision === rev)
            loading.value = false;
    }
};
const { refresh } = useVisiblePoll(read, () => props.task && (taskActive(current.value) || error.value) ? 5000 : false, false);
watch(() => props.task?._id, () => {
    revision++;
    current.value = props.task;
    output.value = '';
    error.value = false;
    loading.value = false;
    if (props.task)
        void refresh();
});
onBeforeUnmount(() => { disposed = true; revision++; });
</script>
<style scoped>
.task-peek{padding:0 20px 24px;overflow:auto;height:100%;box-sizing:border-box}.peek-links{display:flex;align-items:center;flex-wrap:wrap;gap:10px 22px;margin:18px 0;font-size:12px;color:var(--cl-primary-color,#2f6b50)}.peek-links a{text-decoration:underline}.peek-log-heading{display:flex;align-items:center;justify-content:space-between;margin-top:24px}.peek-log-heading h3{font-size:13px;font-weight:500}.peek-log-heading span,.peek-hint{font-size:11px;color:var(--cl-info-medium-color,#70766f);line-height:1.7}.peek-log{font:11px/1.8 Consolas,monospace;color:#d8e4db;background:#22342a;padding:16px;border-radius:7px;max-height:260px;min-height:120px;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere;margin:0}.peek-error{font-size:12px;color:#9b743c;line-height:1.7}.peek-error button{font:inherit;border:0;background:transparent;color:#2f6b50;cursor:pointer;text-decoration:underline}
</style>
