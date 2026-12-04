declare const _default: import("vue").DefineComponent<{}, {
    allTableData: import("vue").ComputedRef<TableData<GitRef>>;
    tableData: import("vue").ComputedRef<TableData<GitRef>>;
    tableColumns: import("vue").ComputedRef<TableColumns<GitLog>>;
    tablePagination: import("vue").Ref<{
        page: number;
        size: number;
    }>;
    onPaginationChange: (pagination: TablePagination) => void;
    gitRefType: import("vue").ComputedRef<string>;
    TABLE_ACTION_CUSTOMIZE_COLUMNS: string;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
