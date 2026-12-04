import { App } from 'vue';
export declare const getDefaultCreateAppOptions: () => CreateAppOptions;
export declare const normalizeOptions: (options: CreateAppOptions) => CreateAppOptions;
declare const _createApp: (options?: CreateAppOptions) => Promise<App>;
export default _createApp;
