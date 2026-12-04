import { PropType } from 'vue';
import { TabsPaneContext } from 'element-plus/lib/tokens/tabs.d';
declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    type: {
        type: PropType<CreateEditDialogType>;
        default: string;
    };
    width: {
        type: StringConstructor;
        default: string;
    };
    batchFormData: {
        type: PropType<TableData<TableAnyRowData>>;
        default: () => any[];
    };
    batchFormFields: {
        type: PropType<FormTableField[]>;
        default: () => any[];
    };
    confirmDisabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    confirmLoading: {
        type: BooleanConstructor;
        default: boolean;
    };
    actionFunctions: {
        type: PropType<CreateEditDialogActionFunctions>;
        default: () => {};
    };
    tabName: {
        type: PropType<CreateEditTabName>;
        default: string;
    };
    title: {
        type: StringConstructor;
        default: any;
    };
    noBatch: {
        type: BooleanConstructor;
        default: boolean;
    };
    formRules: {
        type: PropType<FormRuleItem[]>;
        default: () => any[];
    };
}, {
    computedTitle: import("vue").ComputedRef<string>;
    onClose: () => void;
    onConfirm: () => void;
    internalTabName: import("vue").Ref<CreateEditTabName>;
    onTabChange: (tab: TabsPaneContext) => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    type: {
        type: PropType<CreateEditDialogType>;
        default: string;
    };
    width: {
        type: StringConstructor;
        default: string;
    };
    batchFormData: {
        type: PropType<TableData<TableAnyRowData>>;
        default: () => any[];
    };
    batchFormFields: {
        type: PropType<FormTableField[]>;
        default: () => any[];
    };
    confirmDisabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    confirmLoading: {
        type: BooleanConstructor;
        default: boolean;
    };
    actionFunctions: {
        type: PropType<CreateEditDialogActionFunctions>;
        default: () => {};
    };
    tabName: {
        type: PropType<CreateEditTabName>;
        default: string;
    };
    title: {
        type: StringConstructor;
        default: any;
    };
    noBatch: {
        type: BooleanConstructor;
        default: boolean;
    };
    formRules: {
        type: PropType<FormRuleItem[]>;
        default: () => any[];
    };
}>>, {
    title: string;
    type: CreateEditDialogType;
    width: string;
    visible: boolean;
    confirmLoading: boolean;
    batchFormData: TableData<TableAnyRowData>;
    batchFormFields: FormTableField[];
    confirmDisabled: boolean;
    actionFunctions: CreateEditDialogActionFunctions;
    tabName: CreateEditTabName;
    noBatch: boolean;
    formRules: FormRuleItem[];
}>;
export default _default;
