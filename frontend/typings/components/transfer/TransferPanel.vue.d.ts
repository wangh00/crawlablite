import { DataItem, Key } from 'element-plus';
declare const _default: import("vue").DefineComponent<{
    title: {
        type: StringConstructor;
        required: false;
        default: string;
    };
    checked: {
        type: ArrayConstructor;
        required: false;
        default: () => any[];
    };
    data: {
        type: ArrayConstructor;
        required: false;
        default: () => any[];
    };
}, {
    searchString: import("vue").Ref<string>;
    isCheckedAll: import("vue").Ref<boolean>;
    isIntermediate: import("vue").Ref<boolean>;
    items: import("vue").ComputedRef<DataItem[]>;
    summary: import("vue").ComputedRef<string>;
    onCheck: (value: Key[]) => void;
    onCheckAll: (value: boolean) => void;
    onDragEnd: (items: DataItem[]) => void;
    Search: import("vue").DefineComponent<{}, {}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<{}>, {}>;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("check" | "drag")[], "check" | "drag", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    title: {
        type: StringConstructor;
        required: false;
        default: string;
    };
    checked: {
        type: ArrayConstructor;
        required: false;
        default: () => any[];
    };
    data: {
        type: ArrayConstructor;
        required: false;
        default: () => any[];
    };
}>> & {
    onCheck?: (...args: any[]) => any;
    onDrag?: (...args: any[]) => any;
}, {
    data: unknown[];
    title: string;
    checked: unknown[];
}>;
export default _default;
