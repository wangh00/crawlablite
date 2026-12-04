declare const _default: import("vue").DefineComponent<{
    noActions: {
        type: BooleanConstructor;
        required: false;
    };
    embedded: {
        type: BooleanConstructor;
        required: false;
    };
}, {
    navActions: import("vue").Ref<ListActionGroup[]>;
    tableColumns: import("vue").Ref<TableColumns<any>>;
    tableData: import("vue").Ref<TableData<any>>;
    tableTotal: import("vue").Ref<number>;
    tablePagination: import("vue").Ref<TablePagination>;
    tableListFilter: import("vue").Ref<FilterConditionData[]>;
    tableListSort: import("vue").Ref<SortData[]>;
    actionFunctions: ListLayoutActionFunctions;
    tableActionsPrefix: import("vue").ComputedRef<ListActionButton[]>;
    activeDialogKey: import("vue").ComputedRef<DialogKey>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    noActions: {
        type: BooleanConstructor;
        required: false;
    };
    embedded: {
        type: BooleanConstructor;
        required: false;
    };
}>>, {
    embedded: boolean;
    noActions: boolean;
}>;
export default _default;
