type NodeStoreModule = BaseModule<NodeStoreState, NodeStoreGetters, NodeStoreMutations, NodeStoreActions>;

interface NodeStoreState extends BaseStoreState<CNode> {
  showOfflineNodes: boolean;
  nodeViewActive: boolean;
  nodeListSequence: number;
}

type NodeStoreGetters = BaseStoreGetters<CNode>;

interface NodeStoreMutations extends BaseStoreMutations<CNode> {
  startNodeView: StoreMutation<NodeStoreState, void>;
  endNodeView: StoreMutation<NodeStoreState, void>;
  invalidateNodeList: StoreMutation<NodeStoreState, void>;
  setShowOfflineNodes: StoreMutation<NodeStoreState, boolean>;
  setNodeStatus: StoreMutation<NodeStoreState, string>;
  setAllNodeSelectOptions: StoreMutation<BaseStoreState<CNode>, SelectOption[]>;
  setAllNodeTags: StoreMutation<BaseStoreState<CNode>, string[]>;
}

type NodeStoreActions = BaseStoreActions<CNode>;
