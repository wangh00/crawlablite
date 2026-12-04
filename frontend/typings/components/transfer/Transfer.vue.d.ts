import { PropType } from 'vue';
import { DataItem, Key } from 'element-plus';
declare const _default: import("vue").DefineComponent<{
    value: {
        type: PropType<Key[]>;
        required: false;
        default: () => any[];
    };
    data: {
        type: PropType<DataItem[]>;
        required: false;
        default: () => any[];
    };
    titles: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
    buttonTexts: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
    buttonTooltips: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
}, {
    leftChecked: import("vue").Ref<Key[]>;
    leftData: import("vue").ComputedRef<DataItem[]>;
    leftDisabled: import("vue").ComputedRef<boolean>;
    leftTooltip: import("vue").ComputedRef<string>;
    onLeftCheck: (value: Key[]) => void;
    onLeftMove: () => void;
    onLeftDrag: (items: DataItem[]) => void;
    rightChecked: import("vue").Ref<Key[]>;
    rightData: import("vue").ComputedRef<DataItem[]>;
    rightDisabled: import("vue").ComputedRef<boolean>;
    rightTooltip: import("vue").ComputedRef<string>;
    onRightCheck: (value: Key[]) => void;
    onRightMove: () => void;
    onRightDrag: (items: DataItem[]) => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    value: {
        type: PropType<Key[]>;
        required: false;
        default: () => any[];
    };
    data: {
        type: PropType<DataItem[]>;
        required: false;
        default: () => any[];
    };
    titles: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
    buttonTexts: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
    buttonTooltips: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    data: DataItem[];
    value: Key[];
    titles: string[];
    buttonTexts: string[];
    buttonTooltips: string[];
}>;
export default _default;
