import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    plugin: {
        type: PropType<PublicPlugin>;
    };
    active: {
        type: BooleanConstructor;
        default: boolean;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    status: {
        type: StringConstructor;
    };
    installed: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    type: import("vue").ComputedRef<string>;
    icon: import("vue").ComputedRef<Icon>;
    loading: import("vue").ComputedRef<boolean>;
    label: import("vue").ComputedRef<string>;
    disabled: import("vue").ComputedRef<boolean>;
    onClick: () => void;
    onInstall: () => void;
    defaultLogo: string;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("click" | "install")[], "click" | "install", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    plugin: {
        type: PropType<PublicPlugin>;
    };
    active: {
        type: BooleanConstructor;
        default: boolean;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    status: {
        type: StringConstructor;
    };
    installed: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onClick?: (...args: any[]) => any;
    onInstall?: (...args: any[]) => any;
}, {
    clickable: boolean;
    active: boolean;
    installed: boolean;
}>;
export default _default;
