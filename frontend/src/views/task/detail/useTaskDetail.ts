import { useStore } from 'vuex';
import useDetail from '@/layouts/content/detail/useDetail';
import { setupGetAllList } from '@/utils/list';
import { computed, onBeforeUnmount, watch } from 'vue';
import { Editor } from 'codemirror';
import { taskActive } from '@/utils/taskProgress';
import { provideTaskClock, useVisiblePoll } from '@/utils/visiblePoll';
// Nested tabs only consume shared state. One owner reads while visible; an
// acknowledged cancellation is still polled until the execution claim is gone.
const useTaskDetail = (manageLifecycle = false) => {
    const store = useStore<RootStoreState>(), state = store.state.task, detail = useDetail('task');
    const { activeId, activeTabName } = detail;
    const logCodeMirrorEditor = computed<Editor | undefined>(() => state.logCodeMirrorEditor);
    if (manageLifecycle) {
        provideTaskClock();
        const read = async () => {
            const id = activeId.value;
            if (!id)
                return;
            await store.dispatch('task/getById', id);
            if (activeId.value !== id)
                return;
            if (activeTabName.value === 'logs' && state.logFollow)
                await store.dispatch('task/getLogs', id);
        };
        const { refresh } = useVisiblePoll(read, () => taskActive(state.form) || state.detailError ? 5000 : false);
        watch(activeId, () => { store.commit('task/invalidateDetailReads'); store.commit('task/resetLogView'); void refresh(); });
        watch(activeTabName, () => {
            if (activeTabName.value === 'logs' && activeId.value)
                void store.dispatch('task/getLogs', activeId.value);
        });
        onBeforeUnmount(() => { store.commit('task/invalidateDetailReads'); store.commit('task/resetLogView'); store.commit('task/disableLogAutoUpdate'); });
        setupGetAllList(store, ['node', 'spider']);
    }
    return { ...detail, logCodeMirrorEditor };
};
export default useTaskDetail;
