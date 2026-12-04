import { Store } from 'vuex';
declare const useGitService: (store: Store<RootStoreState>) => Services<Git>;
export default useGitService;
