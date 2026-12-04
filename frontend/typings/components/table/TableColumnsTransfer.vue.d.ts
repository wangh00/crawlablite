import { DataItem } from 'element-plus';
declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    columns: {
        type: ArrayConstructor;
        default: () => any[];
    };
    selectedColumnKeys: {
        type: ArrayConstructor;
        default: () => any[];
    };
}, {
    internalSelectedColumnKeys: import("vue").Ref<string[]>;
    computedData: import("vue").ComputedRef<DataItem[]>;
    onClose: () => void;
    onChange: (value: string[]) => void;
    onConfirm: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("confirm" | "close" | "change" | "sort")[], "sort" | "confirm" | "close" | "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    columns: {
        type: ArrayConstructor;
        default: () => any[];
    };
    selectedColumnKeys: {
        type: ArrayConstructor;
        default: () => any[];
    };
}>> & {
    onClose?: (...args: any[]) => any;
    onChange?: (...args: any[]) => any;
    onConfirm?: (...args: any[]) => any;
    onSort?: (...args: any[]) => any;
}, {
    columns: unknown[];
    visible: boolean;
    selectedColumnKeys: unknown[];
}>;
export default _default;
