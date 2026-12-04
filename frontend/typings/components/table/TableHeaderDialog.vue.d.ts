import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    column: {
        type: PropType<TableColumn<any>>;
        required: true;
    };
    actionStatusMap: {
        type: PropType<TableHeaderActionStatusMap>;
        required: true;
    };
    sort: {
        type: PropType<SortData>;
        required: false;
    };
    filter: {
        type: PropType<TableHeaderDialogFilterData>;
        required: false;
    };
}, {
    internalSort: import("vue").Ref<SortData>;
    searchString: import("vue").ComputedRef<string>;
    conditions: import("vue").ComputedRef<FilterConditionData[]>;
    isApplyDisabled: import("vue").ComputedRef<boolean>;
    onClickOutside: () => void;
    onCancel: () => void;
    onClear: () => void;
    onApply: () => void;
    onSortChange: (value: string) => void;
    onFilterChange: (value: TableHeaderDialogFilterData) => void;
    onFilterEnter: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("cancel" | "click" | "clear" | "apply")[], "cancel" | "click" | "clear" | "apply", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    column: {
        type: PropType<TableColumn<any>>;
        required: true;
    };
    actionStatusMap: {
        type: PropType<TableHeaderActionStatusMap>;
        required: true;
    };
    sort: {
        type: PropType<SortData>;
        required: false;
    };
    filter: {
        type: PropType<TableHeaderDialogFilterData>;
        required: false;
    };
}>> & {
    onClick?: (...args: any[]) => any;
    onCancel?: (...args: any[]) => any;
    onClear?: (...args: any[]) => any;
    onApply?: (...args: any[]) => any;
}, {
    visible: boolean;
}>;
export default _default;
