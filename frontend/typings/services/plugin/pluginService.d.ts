import { Store } from 'vuex';
declare type Plugin = CPlugin;
declare const usePluginService: (store: Store<RootStoreState>) => Services<Plugin>;
export default usePluginService;
