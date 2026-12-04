import useList from '@/layouts/content/list/list';
import { useStore } from 'vuex';
import { computed, h, inject, onBeforeUnmount, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { translate as t } from '@/utils/i18n';
import { setupGetAllList } from '@/utils/list';
import { getStatusOptions } from '@/utils/task';
import { provideTaskClock, useVisiblePoll } from '@/utils/visiblePoll';
import { shortDuration, taskDuration, taskActive, taskNumber, taskStopping } from '@/utils/taskProgress';
import { useTaskPanelText } from '@/utils/taskPanelText';
import TaskProgress from '@/components/task/TaskProgress.vue';
import TaskIdentity from '@/components/task/TaskIdentity.vue';
import TaskRowActions from '@/components/task/TaskRowActions.vue';
import TaskStatus from '@/components/task/TaskStatus.vue';
import TaskPriority from '@/components/task/TaskPriority.vue';
import TaskCommand from '@/components/task/TaskCommand.vue';
import Time from '@/components/time/Time.vue';
import Duration from '@/components/time/Duration.vue';
import NavLink from '@/components/nav/NavLink.vue';
import useTask from '@/components/task/task';
import { ACTION_ADD, FILTER_OP_EQUAL, FILTER_OP_IN, FILTER_OP_CONTAINS } from '@/constants';
const useTaskList = (props: TaskListProps = {}) => {
    const refined = inject('crawlablite-refined', false);
    const store = useStore<RootStoreState>(), state = store.state.task, router = useRouter(), text = useTaskPanelText(), now = provideTaskClock(), peek = ref<Task>();
    const route = useRoute();
    const canCreate = computed(() => !store.state.layout?.actionVisibleFn || store.state.layout.actionVisibleFn(route.path, ACTION_ADD));
    const scopeKey = props.embedded ? ({ spiders: 'spider_id', nodes: 'node_id', schedules: 'schedule_id' } as Record<string, string>)[route.path.split('/')[1]] : undefined;
    const hasEditableFilters = computed(() => state.tableListFilter.some(item => item.key !== scopeKey));
    // Exactly one list owner. Preserve filters/page while inspecting a task.
    const base = useList<Task>('task', store, { preserveListState: !props.embedded });
    const { priorityOptions } = useTask(store);
    const inspect = (task: Task) => { peek.value = task; };
    const nodeDict = computed<Map<string, CNode>>(() => store.getters['node/allDict']);
    const spiderDict = computed<Map<string, Spider>>(() => store.getters['spider/allDict']);
    const scheduleDict = computed<Map<string, Schedule>>(() => store.getters['schedule/allDict']);
    const value = (key: string) => state.tableListFilter.find(item => item.key === key)?.value;
    const filterValue = computed(() => ({ node_id: value('node_id'), spider_id: value('spider_id'), schedule_id: value('schedule_id'), priority: value('priority'), search: value('_id') || value('cmd') || '' }));
    const filter = async (key: string, next: any, op = FILTER_OP_EQUAL) => {
        store.commit('task/setTableListFilterByKey', { key, conditions: next === undefined || next === null || next === '' ? [] : [{ key, op, value: next }] });
        if (state.tablePagination.page !== 1)
            store.commit('task/setTablePagination', { ...state.tablePagination, page: 1 });
        await store.dispatch('task/getList');
    };
    const applySearch = async (input: string) => {
        const value = input.trim();
        store.commit('task/resetTableListFilterByKey', 'cmd');
        store.commit('task/resetTableListFilterByKey', '_id');
        await filter(/^[a-f\d]{24}$/i.test(value) ? '_id' : 'cmd', value, /^[a-f\d]{24}$/i.test(value) ? FILTER_OP_EQUAL : FILTER_OP_CONTAINS);
    };
    const clearFilters = async () => { store.commit('task/setTableListFilter', scopeKey ? state.tableListFilter.filter(item => item.key === scopeKey) : []); store.commit('task/setTablePagination', { ...state.tablePagination, page: 1 }); await store.dispatch('task/getList'); };
    const quickStatus = computed(() => {
        const condition = state.tableListFilter.find(item => item.key === 'status');
        if (!condition)
            return 'all';
        if (condition.op === FILTER_OP_IN && Array.isArray(condition.value) && condition.value.length === 2 && condition.value.includes('error') && condition.value.includes('abnormal'))
            return 'issues';
        return typeof condition.value === 'string' ? condition.value : 'custom';
    });
    const statuses = computed(() => [{ key: 'all', label: text.value.all, count: state.panelCounts?.all }, { key: 'running', label: text.value.running, count: state.panelCounts?.running }, { key: 'pending', label: text.value.pending, count: state.panelCounts?.pending }, { key: 'issues', label: text.value.issues, count: state.panelCounts ? state.panelCounts.error + state.panelCounts.abnormal : undefined }, { key: 'finished', label: text.value.finished, count: state.panelCounts?.finished }, { key: 'cancelled', label: text.value.cancelled, count: state.panelCounts?.cancelled }]);
    const chooseStatus = (key: string) => filter('status', key === 'all' ? undefined : key === 'issues' ? ['error', 'abnormal'] : key, key === 'issues' ? FILTER_OP_IN : FILTER_OP_EQUAL);
    const navActions = computed<ListActionGroup[]>(() => [{ name: 'common', children: [{ action: ACTION_ADD, id: 'add-btn', buttonType: 'label', label: t('views.tasks.navActions.new.label'), icon: ['fa', 'plus'], type: 'success', onClick: () => store.commit('task/showDialog', 'create') }] }]);
    const timeColumn = (key: string, field: 'create_ts' | 'start_ts' | 'end_ts', label: string, hidden = false): TableColumn<Task> => ({ key, label, icon: ['fa', 'clock'], width: '155', defaultHidden: hidden, value: (row: Task) => { const value = row.stat?.[field]; return value && !value.startsWith('000') ? h(Time, { time: value }) : '—'; } });
    const tableColumns = computed<TableColumns<Task>>(() => [
        { key: 'spider_id', label: text.value.spider, icon: ['fa', 'spider'], minWidth: refined ? '205' : '175', value: (row: Task) => h(TaskIdentity, { task: row, spiderName: spiderDict.value.get(row.spider_id || '')?.name, nodeName: nodeDict.value.get(row.node_id || '')?.name, onInspect: inspect }) },
        { key: 'status', label: text.value.status, icon: ['fa', 'check-square'], width: '115', value: (row: Task) => h(TaskStatus, { status: row.status, error: row.error, stopping: taskStopping(row) }), hasFilter: true, allowFilterItems: true, filterItems: getStatusOptions() },
        { key: 'estimated_progress', label: text.value.phaseProgress, icon: ['fa', 'hourglass-half'], minWidth: '230', value: (row: Task) => h(TaskProgress, { task: row, compact: true }) },
        { key: 'stat_runtime_duration', label: text.value.runtime, icon: ['fa', 'stopwatch'], width: '110', value: (row: Task) => shortDuration(taskDuration(row, now.value)) },
        { key: 'stat_result_count', label: text.value.results, icon: ['fa', 'table'], width: '110', value: (row: Task) => h('button', { class: 'task-results-link', type: 'button', title: text.value.resultsHint, onClick: () => router.push(`/tasks/${row._id}/data`) }, typeof row.stat?.result_count === 'number' ? taskNumber(row.stat.result_count) : '—') },
        timeColumn('stat_start_ts', 'start_ts', text.value.start),
        { key: 'schedule_id', label: t('views.tasks.table.columns.schedule'), icon: ['fa', 'clock'], width: '150', defaultHidden: true, value: (row: Task) => row.schedule_id ? h(NavLink, { label: scheduleDict.value.get(row.schedule_id)?.name || row.schedule_id.slice(-6), path: `/schedules/${row.schedule_id}` }) : '—' },
        { key: 'priority', label: text.value.priority, icon: ['fa', 'sort-numeric-down'], width: '120', defaultHidden: true, value: (row: Task) => h(TaskPriority, { priority: row.priority }), hasSort: true, hasFilter: true, allowFilterItems: true, filterItems: priorityOptions },
        { key: 'config', label: text.value.command, icon: ['fa', 'terminal'], width: '170', defaultHidden: true, value: (row: Task) => h(TaskCommand, { task: row, spider: spiderDict.value.get(row.spider_id || ''), size: 'small' }) },
        timeColumn('stat_create_ts', 'create_ts', text.value.created, true), timeColumn('stat_end_ts', 'end_ts', text.value.end, true),
        { key: 'stat_wait_duration', label: t('views.tasks.table.columns.stat.wait_duration'), icon: ['fa', 'stopwatch'], width: '130', defaultHidden: true, value: (row: Task) => typeof row.stat?.wait_duration === 'number' ? h(Duration, { duration: row.stat.wait_duration }) : '—' },
        { key: 'stat_total_duration', label: t('views.tasks.table.columns.stat.total_duration'), icon: ['fa', 'stopwatch'], width: '130', defaultHidden: true, value: (row: Task) => typeof row.stat?.total_duration === 'number' ? h(Duration, { duration: row.stat.total_duration }) : '—' },
        { key: 'actions', label: t('components.table.columns.actions'), icon: ['fa', 'tools'], width: refined ? '142' : '190', fixed: 'right', disableTransfer: true, value: (row: Task) => h(TaskRowActions, { task: row, onInspect: inspect }) },
    ]);
    const actionFunctions = { ...base.actionFunctions, onHeaderChange: async (...args: any[]) => {
            if (state.tablePagination.page !== 1)
                store.commit('task/setTablePagination', { ...state.tablePagination, page: 1 });
            await base.actionFunctions.onHeaderChange?.(...args as [
                any,
                any,
                any
            ]);
        } };
    const { refresh } = useVisiblePoll(() => store.dispatch('task/getList'), () => state.tableData.some(taskActive) ? 5000 : 15000, false);
    setupGetAllList(store, ['node', 'project', 'spider', 'schedule']);
    onBeforeUnmount(() => store.commit('task/invalidatePanelReads'));
    return { ...base, canCreate, hasEditableFilters, actionFunctions, navActions, tableColumns, state, text, peek, inspect, filterValue, filter, applySearch, clearFilters, quickStatus, statuses, chooseStatus, refresh, priorityOptions, nodes: computed(() => store.state.node.allList), spiders: computed(() => store.state.spider.allList), schedules: computed(() => store.state.schedule.allList) };
};
export default useTaskList;
