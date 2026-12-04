import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    tab: {
        type: PropType<Tab>;
    };
    icon: {
        type: PropType<Icon>;
    };
    showTitle: {
        type: BooleanConstructor;
        default: boolean;
    };
    showClose: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    item: import("vue").ComputedRef<MenuItem>;
    title: import("vue").ComputedRef<string>;
    active: import("vue").ComputedRef<boolean>;
    dragging: import("vue").ComputedRef<boolean>;
    isTabsDragging: import("vue").ComputedRef<boolean>;
    classes: import("vue").ComputedRef<any[]>;
    onClick: () => void;
    onClose: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    tab: {
        type: PropType<Tab>;
    };
    icon: {
        type: PropType<Icon>;
    };
    showTitle: {
        type: BooleanConstructor;
        default: boolean;
    };
    showClose: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    showClose: boolean;
    disabled: boolean;
    showTitle: boolean;
}>;
export default _default;
