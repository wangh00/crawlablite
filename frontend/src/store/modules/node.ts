import {
  getDefaultStoreActions,
  getDefaultStoreGetters,
  getDefaultStoreMutations,
  getDefaultStoreState
} from '@/utils/store';
import {TAB_NAME_OVERVIEW, TAB_NAME_TASKS} from '@/constants/tab';
import useRequest from '@/services/request';
import {nodeListConditions} from '@/utils/nodeVisibility';

const state = {
  ...getDefaultStoreState<CNode>('node'),
  showOfflineNodes: false,
  nodeViewActive: false,
  nodeListSequence: 0,
  newFormFn: () => {
    return {
      tags: [],
      max_runners: 8,
      enabled: true,
    };
  },
  tabs: [
    {id: TAB_NAME_OVERVIEW, title: 'common.tabs.overview'},
    {id: TAB_NAME_TASKS, title: 'common.tabs.tasks'},
  ],
} as NodeStoreState;

const getters = {
  ...getDefaultStoreGetters<CNode>(),
} as NodeStoreGetters;

const mutations = {
  ...getDefaultStoreMutations<CNode>(),
  startNodeView: (state: NodeStoreState) => {
    state.nodeViewActive = true;
    state.showOfflineNodes = false;
    state.nodeListSequence++;
    state.tableData = [];
    state.tableTotal = 0;
    state.tablePagination.page = 1;
    state.tableListFilter = state.tableListFilter.filter(c => c.key !== 'status');
  },
  endNodeView: (state: NodeStoreState) => {
    state.nodeViewActive = false;
    state.nodeListSequence++;
  },
  setNodeStatus: (state: NodeStoreState, value: string) => {
    state.nodeListSequence++;
    state.tablePagination.page = 1;
    state.tableListFilter = state.tableListFilter.filter(c => c.key !== 'status');
    if (value) state.tableListFilter.push({key: 'status', op: 'eq', value});
  },
  invalidateNodeList: (state: NodeStoreState) => {
    state.nodeListSequence++;
  },
  setShowOfflineNodes: (state: NodeStoreState, value: boolean) => {
    state.showOfflineNodes = value;
    state.nodeListSequence++;
    state.tableData = [];
    state.tableTotal = 0;
    state.tablePagination.page = 1;
    if (!value) state.tableListFilter = state.tableListFilter.filter(c => c.key !== 'status');
  },
} as NodeStoreMutations;

let activeNodeRequest: {
  signature: string;
  sequence: number;
  promise: Promise<ResponseWithListData<CNode>>;
} | undefined;

const actions = {
  ...getDefaultStoreActions<CNode>('/nodes'),
  getList: async ({state, commit}: StoreActionContext<NodeStoreState>) => {
    if (!state.nodeViewActive) return;
    const params = {
      ...state.tablePagination,
      conditions: JSON.stringify(nodeListConditions(state.tableListFilter, state.showOfflineNodes)),
      sort: JSON.stringify(state.tableListSort),
    };
    const signature = JSON.stringify(params);
    // Reuse an identical pending poll, otherwise a slow (>5s) response could
    // always be invalidated by the next refresh before anything is rendered.
    if (activeNodeRequest?.signature === signature && activeNodeRequest.sequence === state.nodeListSequence) {
      return activeNodeRequest.promise;
    }
    commit('invalidateNodeList');
    const sequence = state.nodeListSequence;
    const request = {
      signature,
      sequence,
      promise: useRequest().getList<CNode>('/nodes', params).then(res => {
        if (state.nodeViewActive && sequence === state.nodeListSequence) {
          commit('setTableData', {data: res.data || [], total: res.total});
        }
        return res;
      }),
    };
    activeNodeRequest = request;
    try {
      return await request.promise;
    } finally {
      if (activeNodeRequest === request) activeNodeRequest = undefined;
    }
  },
} as NodeStoreActions;

export default {
  namespaced: true,
  state,
  getters,
  mutations,
  actions,
} as NodeStoreModule;
