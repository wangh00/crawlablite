import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    column: {
        type: PropType<TableColumn<any>>;
        required: true;
    };
    index: {
        type: NumberConstructor;
        required: false;
    };
}, {
    dialogVisible: import("vue").Ref<boolean>;
    actionStatusMap: {
        filter: {
            active: boolean;
            focused: boolean;
        };
        sort: {
            active: boolean;
            focused: boolean;
        };
    };
    actions: import("vue").ComputedRef<TableColumnButton[]>;
    sortData: import("vue").Ref<SortData>;
    filterData: import("vue").Ref<TableHeaderDialogFilterData>;
    onDialogCancel: () => void;
    onDialogClear: () => void;
    onDialogApply: (value: TableHeaderDialogValue) => void;
    hasDialog: import("vue").ComputedRef<boolean>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    column: {
        type: PropType<TableColumn<any>>;
        required: true;
    };
    index: {
        type: NumberConstructor;
        required: false;
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {}>;
export default _default;
