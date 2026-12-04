declare const _default: import("vue").DefineComponent<{}, {
    tablePagination: import("vue").Ref<{
        page: number;
        size: number;
    }>;
    onPaginationChange: (pagination: TablePagination) => void;
    allTableData: import("vue").ComputedRef<TableData<GitRef>>;
    tableData: import("vue").ComputedRef<TableData<GitLog>>;
    tableColumns: import("vue").ComputedRef<TableColumns<GitLog>>;
    TABLE_ACTION_CUSTOMIZE_COLUMNS: string;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
