import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    plugin: {
        type: PropType<PublicPlugin>;
    };
    info: {
        type: PropType<PublicPluginInfo>;
    };
    status: {
        type: StringConstructor;
    };
    installed: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    t: {
        (key: string | number): string;
        (key: string | number, plural: number, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, defaultMsg: string, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], plural: number): string;
        (key: string | number, list: unknown[], defaultMsg: string): string;
        (key: string | number, named: Record<string, unknown>, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, named: Record<string, unknown>, plural: number): string;
        (key: string | number, named: Record<string, unknown>, defaultMsg: string): string;
    };
    readme: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "install"[], "install", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    plugin: {
        type: PropType<PublicPlugin>;
    };
    info: {
        type: PropType<PublicPluginInfo>;
    };
    status: {
        type: StringConstructor;
    };
    installed: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onInstall?: (...args: any[]) => any;
}, {
    installed: boolean;
}>;
export default _default;
