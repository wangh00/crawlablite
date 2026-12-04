<template>
 <div class="task-row-actions">
  <el-tooltip v-if="!detail && allowed('view')" :content="text.view" :show-after="180">
   <button type="button" class="task-action-button view-btn" :aria-label="text.view" @click="$emit('inspect',task)"><font-awesome-icon :icon="['fa','search']" aria-hidden="true"/></button>
  </el-tooltip>
  <el-tooltip v-if="!detail && allowed('viewLogs')" :content="text.logs" :show-after="180">
   <router-link class="task-action-button view-logs-btn" :aria-label="text.logs" :to="`/tasks/${task._id}/logs`"><font-awesome-icon :icon="['fa','file-alt']" aria-hidden="true"/></router-link>
  </el-tooltip>
  <el-button v-if="detail&&allowed('cancel',true)&&taskActive(task)" size="small" type="danger" plain :loading="operation?.stage==='submitting'" :disabled="busy" @click="operate('cancel')">{{ ['pending','running'].includes(task.status||'')?text.stop:text.stopAgain }}</el-button>
  <el-button v-else-if="detail&&allowed('restart',true)&&!taskActive(task)" size="small" type="primary" :loading="operation?.stage==='submitting'" :disabled="busy" @click="operate('restart')">{{ text.restart }}</el-button>
  <el-button v-if="detail&&showDelete&&allowed('delete',true)&&!taskActive(task)" class="task-delete-button" size="small" type="danger" plain :disabled="busy" @click="operate('delete')"><font-awesome-icon :icon="['fa','trash-alt']" aria-hidden="true"/>{{ text.remove }}</el-button>
  <span v-if="operation?.stage==='submitting'" class="busy" role="status">{{ text.submitting }}</span>
  <button v-else-if="operation?.stage==='uncertain'" type="button" class="submission-check" @click="store.commit('task/setOperationNotice',{...operation,taskId:task._id})">{{ text.checkSubmission }}</button>
  <el-dropdown v-if="hasMore" trigger="click" @command="operate">
   <button type="button" class="task-action-button more" :disabled="busy" :title="text.more" :aria-label="text.more+' · '+task._id" aria-haspopup="menu"><font-awesome-icon :icon="['fa','ellipsis-h']" aria-hidden="true"/></button>
   <template #dropdown><el-dropdown-menu>
    <el-dropdown-item v-if="allowed('viewData')" command="data">{{ text.data }}</el-dropdown-item>
    <el-dropdown-item v-if="!detail&&allowed('restart',true)" :disabled="taskActive(task)||busy" command="restart">{{ text.restart }}</el-dropdown-item>
    <el-dropdown-item v-if="!detail&&allowed('cancel',true)&&taskActive(task)" :disabled="busy" command="cancel">{{ ['pending','running'].includes(task.status||'')?text.stop:text.stopAgain }}</el-dropdown-item>
    <el-dropdown-item v-if="allowed('delete',true)&&!taskActive(task)" :disabled="busy" command="delete" class="task-danger">{{ text.remove }}</el-dropdown-item>
   </el-dropdown-menu></template>
  </el-dropdown>
 </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { useStore } from 'vuex';
import { useRoute, useRouter } from 'vue-router';
import { ElMessageBox } from 'element-plus';
import { canManageResource } from '@/utils/ownership';
import { taskActive, taskStopping } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
const props = withDefaults(defineProps<{
    task: Task;
    detail?: boolean;
    showDelete?: boolean;
    permissionPath?: string;
    refreshList?: boolean;
}>(), { detail: false, showDelete: false, refreshList: true });
const emit = defineEmits(['inspect', 'changed']);
const store = useStore<RootStoreState>(), route = useRoute(), router = useRouter(), text = useTaskPanelText(), confirming = ref(false);
const operation = computed(() => store.state.task.operations[props.task._id || '']), busy = computed(() => confirming.value || !!operation.value);
const allowed = (action: string, mutation = false) => (!store.state.layout.actionVisibleFn || store.state.layout.actionVisibleFn(props.permissionPath || route.path, action as any)) && (!mutation || canManageResource(store, props.task, 'task'));
// Detail pages already have Logs/Data tabs and an explicit overview-only delete.
// Keep the list menu, but never render an empty or redundant detail dropdown.
const hasMore = computed(() => !props.detail && (allowed('viewData') || allowed('restart', true) || allowed('cancel', true) && taskActive(props.task) || allowed('delete', true) && !taskActive(props.task)));
const operate = async (kind: string) => {
    const task = props.task;
    if (!task._id)
        return;
    if (kind === 'logs' || kind === 'data') {
        if (allowed(kind === 'logs' ? 'viewLogs' : 'viewData'))
            router.push(`/tasks/${task._id}/${kind}`);
        return;
    }
    if (busy.value || !allowed(kind, true) || kind !== 'cancel' && taskActive(task) || kind === 'cancel' && !taskActive(task))
        return;
    confirming.value = true;
    try {
        await ElMessageBox.confirm(kind === 'restart' ? text.value.restartConfirm : kind === 'cancel' ? text.value.stopConfirm : text.value.removeConfirm, kind === 'restart' ? text.value.restart : kind === 'cancel' ? text.value.stop : text.value.remove, { type: 'warning', confirmButtonText: text.value.confirm, cancelButtonText: text.value.cancel, confirmButtonClass: kind === 'delete' ? 'el-button--danger' : '' });
    }
    catch {
        return;
    }
    finally {
        confirming.value = false;
    }
    // The store-level guard also covers other mounted operation entry points.
    const response = await store.dispatch('task/operate', { task, kind });
    if (!response)
        return;
    emit('changed', kind);
    if (kind === 'delete' && route.params.id === task._id) {
        await router.push('/tasks');
        return;
    }
    if (props.refreshList) await store.dispatch('task/getList');
    if (store.state.task.detailTarget === task._id)
        await store.dispatch('task/getById', task._id);
};
</script>
<style scoped>
.task-row-actions{display:flex;align-items:center;flex-wrap:wrap;gap:6px;white-space:nowrap;font-size:12px}
.task-row-actions .task-action-button{display:inline-flex;align-items:center;justify-content:center;flex-shrink:0;box-sizing:border-box;width:32px;height:32px;padding:7px;border:1px solid #d5ded1;border-radius:7px;background:#fff;color:#697267;font:inherit;line-height:1;text-decoration:none;cursor:pointer}
.task-row-actions .task-action-button:not(:disabled):hover{background:#f0f3eb;border-color:#b5c5ad;color:#344733}
.task-row-actions .task-action-button:not(:disabled):active{background:#e5ecdf;border-color:#8fa785}
.task-row-actions .task-action-button:disabled{cursor:not-allowed;opacity:.5}
.submission-check{font:inherit;cursor:pointer;border:0;background:transparent;color:var(--cl-primary-color,#2f6b50);padding:6px 0;min-height:30px}
.task-row-actions button:focus-visible,.task-row-actions a:focus-visible{outline:2px solid #6b947e;outline-offset:3px}
.busy,.stopping{font-size:11px;color:var(--cl-warning-color,#9b743c)}
.task-danger{color:var(--cl-danger-color,#b2544f)}
</style>
