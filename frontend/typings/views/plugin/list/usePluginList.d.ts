declare const usePluginList: () => {
    saveBaseUrl: (value: string) => Promise<void>;
    onBaseUrlChange: (value: string) => Promise<void>;
    navActions?: import("vue").Ref<ListActionGroup[]>;
    tableColumns?: import("vue").Ref<TableColumns<any>>;
    tableData: import("vue").Ref<TableData<any>>;
    tableTotal: import("vue").Ref<number>;
    tablePagination: import("vue").Ref<TablePagination>;
    tableListFilter: import("vue").Ref<FilterConditionData[]>;
    tableListSort: import("vue").Ref<SortData[]>;
    actionFunctions: ListLayoutActionFunctions;
    activeDialogKey: import("vue").ComputedRef<DialogKey>;
};
export default usePluginList;
