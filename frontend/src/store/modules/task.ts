import { getDefaultStoreActions, getDefaultStoreGetters, getDefaultStoreMutations, getDefaultStoreState } from '@/utils/store';
import useRequest from '@/services/request';
import { TAB_NAME_DATA, TAB_NAME_LOGS, TAB_NAME_OVERVIEW } from '@/constants/tab';
import { Editor } from 'codemirror';
import { TASK_MODE_RANDOM } from '@/constants/task';
import { translate } from '@/utils/i18n';
import { taskActive } from '@/utils/taskProgress';
// i18n
const t = translate;
const { post, get, getList, del, } = useRequest();
let listRevision = 0, detailRevision = 0;
let pendingList: {
    key: string;
    revision: number;
    promise: Promise<any>;
} | undefined;
let pendingDetail: {
    key: string;
    revision: number;
    promise: Promise<any>;
} | undefined;
const listKey = (state: TaskStoreState) => JSON.stringify([state.tablePagination, state.tableListFilter, state.tableListSort]);
let logRevision = 0;
let pendingLogRead: {
    key: string;
    revision: number;
    promise: Promise<any>;
} | undefined;
const state = {
    ...getDefaultStoreState<Task>('task'),
    newFormFn: () => {
        return {
            mode: TASK_MODE_RANDOM,
            priority: 5,
        };
    },
    tabs: [
        { id: TAB_NAME_OVERVIEW, title: t('common.tabs.overview') },
        { id: TAB_NAME_LOGS, title: t('common.tabs.logs') },
        { id: TAB_NAME_DATA, title: t('common.tabs.data') },
    ],
    panelLoading: false, panelError: false, panelUpdated: 0, panelCounts: undefined, panelSummaryError: false, panelProgressSupported: false,
    detailTarget: '', detailLoading: false, detailError: false, detailUpdated: 0,
    operations: {}, operationNotice: undefined,
    logContent: '',
    logTaskId: '', logFollow: true, logMeta: undefined, logError: false, logLoading: false,
    logPagination: {
        page: 1,
        size: 1000,
    },
    logTotal: 0,
    logAutoUpdate: false,
    logCodeMirrorEditor: undefined,
    dataDisplayAllFields: false,
} as TaskStoreState;
const getters = {
    ...getDefaultStoreGetters<Task>(),
} as TaskStoreGetters;
const mutations = {
    ...getDefaultStoreMutations<Task>(),
    invalidatePanelReads: (state: TaskStoreState) => { listRevision++; pendingList = undefined; state.panelLoading = false; },
    invalidateDetailReads: (state: TaskStoreState) => { detailRevision++; pendingDetail = undefined; state.detailLoading = false; state.detailTarget = ''; },
    setPanelRead: (state: TaskStoreState, value: Partial<TaskStoreState>) => { Object.assign(state, value); },
    mergePanelRows: (state: TaskStoreState, res: any) => {
        const existing = new Map(state.tableData.map(row => [row._id, row]));
        state.tableData = (Array.isArray(res.data) ? res.data : []).map((row: Task) => {
            const current = existing.get(row._id);
            if (!current)
                return row;
            for (const key of Object.keys(current))
                if (!(key in row))
                    delete current[key];
            Object.assign(current, row);
            return current;
        });
        state.tableTotal = res.total || 0;
        const keys = ['all', 'pending', 'running', 'finished', 'error', 'cancelled', 'abnormal'];
        const valid = res.summary_scope === 'filters_without_status' && res.status_counts && keys.every(key => Number.isSafeInteger(res.status_counts[key]) && res.status_counts[key] >= 0);
        state.panelCounts = valid ? res.status_counts : undefined;
        state.panelSummaryError = !!res.summary_error;
        state.panelProgressSupported = res.progress_schema_version === 1;
    },
    setOperation: (state: TaskStoreState, { id, value }: any) => {
        if (value)
            state.operations[id] = value;
        else
            delete state.operations[id];
    },
    setOperationNotice: (state: TaskStoreState, value: any) => { state.operationNotice = value; },
    resetLogView: (state: TaskStoreState) => { logRevision++; pendingLogRead = undefined; state.logTaskId = ''; state.logContent = ''; state.logTotal = 0; state.logMeta = undefined; state.logError = false; state.logLoading = false; state.logFollow = true; state.logPagination = { page: 1, size: 1000 }; },
    setLogTarget: (state: TaskStoreState, id: string) => {
        if (state.logTaskId !== id) {
            logRevision++;
            pendingLogRead = undefined;
            state.logTaskId = id;
            state.logLoading = false;
            state.logFollow = true;
            state.logPagination = { page: 1, size: state.logPagination.size || 1000 };
            state.logContent = '';
            state.logTotal = 0;
            state.logMeta = undefined;
            state.logError = false;
        }
    },
    setLogFollow: (state: TaskStoreState, follow: boolean) => {
        if (state.logFollow !== follow) {
            logRevision++;
            pendingLogRead = undefined;
            state.logLoading = false;
        }
        state.logFollow = follow;
    },
    setLogLoading: (state: TaskStoreState, value: boolean) => { state.logLoading = value; },
    setLogError: (state: TaskStoreState, value: boolean) => { state.logError = value; },
    setLogResult: (state: TaskStoreState, res: any) => {
        state.logContent = Array.isArray(res.data) ? res.data.join('\n') : '';
        state.logTotal = res.total || 0;
        state.logMeta = res.log_meta;
        state.logError = false;
        if (res.page && res.size)
            state.logPagination = { page: res.page, size: res.size };
    },
    setLogContent: (state: TaskStoreState, content: string) => {
        state.logContent = content;
    },
    resetLogContent: (state: TaskStoreState) => {
        state.logContent = '';
    },
    setLogPagination: (state: TaskStoreState, pagination: TablePagination) => {
        logRevision++;
        pendingLogRead = undefined;
        state.logLoading = false;
        state.logPagination = pagination;
    },
    resetLogPagination: (state: TaskStoreState) => {
        state.logPagination = { page: 1, size: 1000 };
    },
    setLogTotal: (state: TaskStoreState, total: number) => {
        state.logTotal = total;
    },
    resetLogTotal: (state: TaskStoreState) => {
        state.logTotal = 0;
    },
    enableLogAutoUpdate: (state: TaskStoreState) => {
        if (!state.logFollow) {
            logRevision++;
            pendingLogRead = undefined;
            state.logLoading = false;
        }
        state.logFollow = true;
        state.logAutoUpdate = true;
    },
    disableLogAutoUpdate: (state: TaskStoreState) => {
        state.logAutoUpdate = false;
    },
    setLogCodeMirrorEditor: (state: TaskStoreState, cm: Editor) => {
        state.logCodeMirrorEditor = cm;
    },
    setDataDisplayAllFields: (state: TaskStoreState, displayAllFields: boolean) => {
        state.dataDisplayAllFields = displayAllFields;
    }
} as TaskStoreMutations;
const actions = {
    ...getDefaultStoreActions<Task>('/tasks'),
    getList: async ({ state, commit }: StoreActionContext<TaskStoreState>) => {
        const key = listKey(state);
        if (pendingList?.key === key && pendingList.revision === listRevision)
            return pendingList.promise;
        const revision = ++listRevision;
        const payload = { ...state.tablePagination, conditions: JSON.stringify(state.tableListFilter), sort: JSON.stringify(state.tableListSort), stats: true, progress: true, summary: true };
        commit('setPanelRead', { panelLoading: true });
        const promise = Promise.resolve().then(async () => {
            try {
                const res = await getList('/tasks', payload, { timeout: 10000 });
                if (revision === listRevision && key === listKey(state)) {
                    commit('mergePanelRows', res);
                    commit('setPanelRead', { panelError: false, panelUpdated: Date.now() });
                }
                return res;
            }
            catch {
                if (revision === listRevision && key === listKey(state))
                    commit('setPanelRead', { panelError: true });
                return undefined;
            }
            finally {
                if (revision === listRevision) {
                    commit('setPanelRead', { panelLoading: false });
                    pendingList = undefined;
                }
            }
        });
        pendingList = { key, revision, promise };
        return promise;
    },
    getById: async ({ state, commit }: StoreActionContext<TaskStoreState>, id: string) => {
        if (!id)
            return;
        if (pendingDetail?.key === id && pendingDetail.revision === detailRevision)
            return pendingDetail.promise;
        const revision = ++detailRevision;
        if (state.detailTarget !== id)
            commit('setForm', {});
        commit('setPanelRead', { detailTarget: id, detailLoading: true });
        const promise = Promise.resolve().then(async () => {
            try {
                const res = await get(`/tasks/${id}`, { progress: true }, { timeout: 10000 });
                if (revision === detailRevision && state.detailTarget === id) {
                    commit('setForm', res.data);
                    commit('setPanelRead', { detailError: false, detailUpdated: Date.now() });
                }
                return res;
            }
            catch {
                if (revision === detailRevision && state.detailTarget === id)
                    commit('setPanelRead', { detailError: true });
                return undefined;
            }
            finally {
                if (revision === detailRevision) {
                    commit('setPanelRead', { detailLoading: false });
                    pendingDetail = undefined;
                }
            }
        });
        pendingDetail = { key: id, revision, promise };
        return promise;
    },
    create: async (_: StoreActionContext<TaskStoreState>, form: Task) => await post('/tasks/run', form),
    operate: async ({ state, commit }: StoreActionContext<TaskStoreState>, { task, kind }: {
        task: Task;
        kind: 'restart' | 'cancel' | 'delete';
    }) => {
        const id = task._id;
        if (!id || state.operations[id])
            return;
        if (kind !== 'cancel' && taskActive(task))
            return;
        if (kind === 'cancel' && !taskActive(task))
            return;
        commit('setOperation', { id, value: { kind, stage: 'submitting' } });
        try {
            const res: any = kind === 'delete' ? await del(`/tasks/${id}`, undefined, undefined, { timeout: 20000 }) : await post(`/tasks/${id}/${kind}`, undefined, undefined, { timeout: 20000 });
            const ids = kind === 'restart' && Array.isArray(res?.data) ? res.data.map((item: any) => typeof item === 'string' ? item : item?._id).filter((item: any) => typeof item === 'string' && /^[a-f0-9]{24}$/i.test(item)) : [];
            commit('setOperationNotice', { kind, stage: 'success', taskId: id, newIds: ids });
            commit('setOperation', { id });
            return res;
        }
        catch (error: any) {
            const status = error?.response?.status, uncertain = !status || status >= 500;
            commit('setOperation', { id, value: uncertain ? { kind, stage: 'uncertain' } : undefined });
            commit('setOperationNotice', { kind, stage: uncertain ? 'uncertain' : 'error', taskId: id, error: String(error?.response?.data?.error || '').slice(0, 500) });
            return undefined;
        }
    },
    getLogs: async ({ state, commit }: StoreActionContext<TaskStoreState>, id: string) => {
        if (!id)
            return;
        commit('setLogTarget', id);
        const { page, size } = state.logPagination, follow = state.logFollow, key = JSON.stringify([id, page, size, follow]);
        if (pendingLogRead?.key === key && pendingLogRead.revision === logRevision)
            return pendingLogRead.promise;
        const revision = ++logRevision;
        commit('setLogLoading', true);
        const promise = Promise.resolve().then(async () => {
            try {
                const res: any = await getList(`/tasks/${id}/logs`, { page, size, tail: follow ? 'true' : undefined } as any, { timeout: 10000 });
                if (revision === logRevision && state.logTaskId === id)
                    commit('setLogResult', res);
                return res;
            }
            catch {
                if (revision === logRevision && state.logTaskId === id)
                    commit('setLogError', true);
                return undefined;
            }
            finally {
                if (revision === logRevision) {
                    commit('setLogLoading', false);
                    pendingLogRead = undefined;
                }
            }
        });
        pendingLogRead = { key, revision, promise };
        return promise;
    },
} as TaskStoreActions;
export default {
    namespaced: true,
    state,
    getters,
    mutations,
    actions,
} as TaskStoreModule;
