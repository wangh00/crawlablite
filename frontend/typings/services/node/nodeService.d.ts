import { Store } from 'vuex';
declare type Node = CNode;
declare const useNodeService: (store: Store<RootStoreState>) => Services<Node>;
export default useNodeService;
