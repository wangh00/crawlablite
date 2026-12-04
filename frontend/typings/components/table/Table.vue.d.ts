import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    data: {
        type: PropType<TableData<TableAnyRowData>>;
        required: true;
        default: () => any[];
    };
    columns: {
        type: PropType<TableColumn<any>[]>;
        required: true;
        default: () => any[];
    };
    selectedColumnKeys: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
    total: {
        type: NumberConstructor;
        default: number;
    };
    page: {
        type: NumberConstructor;
        default: number;
    };
    pageSize: {
        type: NumberConstructor;
        default: number;
    };
    rowKey: {
        type: StringConstructor;
        default: string;
    };
    selectable: {
        type: BooleanConstructor;
        default: boolean;
    };
    visibleButtons: {
        type: PropType<any[]>;
        required: false;
        default: () => any[];
    };
    hideFooter: {
        type: BooleanConstructor;
        default: boolean;
    };
    selectableFunction: {
        type: PropType<TableSelectableFunction<any>>;
        default: () => boolean;
    };
    paginationLayout: {
        type: StringConstructor;
        default: string;
    };
    loading: {
        type: BooleanConstructor;
        default: boolean;
    };
    paginationPosition: {
        type: PropType<any>;
        default: string;
    };
    height: {
        type: (StringConstructor | NumberConstructor)[];
    };
    maxHeight: {
        type: (StringConstructor | NumberConstructor)[];
    };
    embedded: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    tableWrapperRef: import("vue").Ref<any>;
    tableRef: import("vue").Ref<any>;
    tableData: import("vue").ComputedRef<TableData<TableAnyRowData>>;
    internalSelectedColumnKeys: import("vue").Ref<string[]>;
    columnsTransferVisible: import("vue").Ref<boolean>;
    selectedColumns: import("vue").ComputedRef<TableColumn<any>[]>;
    onHeaderChange: (column: TableColumn<any>, sort: SortData, filter: FilterConditionData[]) => void;
    onShowColumnsTransfer: () => void;
    onHideColumnsTransfer: () => void;
    onColumnsChange: (value: string[]) => void;
    onExport: () => void;
    internalSelection: import("vue").Ref<TableAnyRowData[]>;
    onSelectionChange: (value: TableData<TableAnyRowData>) => void;
    onAdd: () => void;
    onEdit: () => Promise<void>;
    onDelete: () => Promise<void>;
    clearSelection: () => void;
    onCurrentChange: (page: number) => void;
    onSizeChange: (size: number) => void;
    TABLE_PAGINATION_POSITION_ALL: string;
    TABLE_PAGINATION_POSITION_BOTTOM: string;
    TABLE_PAGINATION_POSITION_TOP: string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, "edit" | "delete" | "export" | "header-change" | "pagination-change" | "selection-change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    data: {
        type: PropType<TableData<TableAnyRowData>>;
        required: true;
        default: () => any[];
    };
    columns: {
        type: PropType<TableColumn<any>[]>;
        required: true;
        default: () => any[];
    };
    selectedColumnKeys: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
    total: {
        type: NumberConstructor;
        default: number;
    };
    page: {
        type: NumberConstructor;
        default: number;
    };
    pageSize: {
        type: NumberConstructor;
        default: number;
    };
    rowKey: {
        type: StringConstructor;
        default: string;
    };
    selectable: {
        type: BooleanConstructor;
        default: boolean;
    };
    visibleButtons: {
        type: PropType<any[]>;
        required: false;
        default: () => any[];
    };
    hideFooter: {
        type: BooleanConstructor;
        default: boolean;
    };
    selectableFunction: {
        type: PropType<TableSelectableFunction<any>>;
        default: () => boolean;
    };
    paginationLayout: {
        type: StringConstructor;
        default: string;
    };
    loading: {
        type: BooleanConstructor;
        default: boolean;
    };
    paginationPosition: {
        type: PropType<any>;
        default: string;
    };
    height: {
        type: (StringConstructor | NumberConstructor)[];
    };
    maxHeight: {
        type: (StringConstructor | NumberConstructor)[];
    };
    embedded: {
        type: BooleanConstructor;
        default: boolean;
    };
}>>, {
    data: TableData<TableAnyRowData>;
    loading: boolean;
    columns: TableColumn<any>[];
    selectedColumnKeys: string[];
    total: number;
    page: number;
    pageSize: number;
    rowKey: string;
    selectable: boolean;
    visibleButtons: any[];
    hideFooter: boolean;
    selectableFunction: TableSelectableFunction<any>;
    paginationLayout: string;
    paginationPosition: any;
    embedded: boolean;
}>;
export default _default;
