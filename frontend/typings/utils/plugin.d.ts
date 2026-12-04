import { Store } from 'vuex';
import { Router } from 'vue-router';
export declare const initPlugins: (router: Router, store: Store<RootStoreState>) => Promise<void>;
export declare const getPluginBaseUrlOptions: () => SelectOption[];
export declare const getPluginGoproxyOptions: () => SelectOption[];
