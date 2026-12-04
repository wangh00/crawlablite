import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    navActions: {
        type: PropType<ListActionGroup[]>;
        default: () => any[];
    };
    tableColumns: {
        type: PropType<TableColumns<any>>;
        default: () => any[];
    };
    tableData: {
        type: PropType<TableData<TableAnyRowData>>;
        default: () => any[];
    };
    tableTotal: {
        type: NumberConstructor;
        default: number;
    };
    tablePagination: {
        type: PropType<TablePagination>;
        default: () => {
            page: number;
            size: number;
        };
    };
    tableListFilter: {
        type: PropType<FilterConditionData[]>;
        default: () => any[];
    };
    tableListSort: {
        type: PropType<SortData[]>;
        default: () => any[];
    };
    tableActionsPrefix: {
        type: PropType<ListActionButton[]>;
        default: () => any[];
    };
    tableActionsSuffix: {
        type: PropType<ListActionButton[]>;
        default: () => any[];
    };
    tableFilter: {};
    actionFunctions: {
        type: PropType<ListLayoutActionFunctions>;
        default: () => {};
    };
    noActions: {
        type: BooleanConstructor;
        default: boolean;
    };
    selectableFunction: {
        type: PropType<TableSelectableFunction<any>>;
        default: () => boolean;
    };
    visibleButtons: {
        type: PropType<any[]>;
        required: false;
        default: () => any[];
    };
    tablePaginationLayout: {
        type: StringConstructor;
        required: false;
    };
    tableLoading: {
        type: BooleanConstructor;
        required: false;
    };
    tablePaginationPosition: {
        type: PropType<any>;
        required: false;
    };
    embedded: {
        type: BooleanConstructor;
        required: false;
    };
}, {
    tableRef: import("vue").Ref<any>;
    tableColumnsHash: import("vue").ComputedRef<string>;
    onSelect: (value: TableData<TableAnyRowData>) => void;
    onPaginationChange: (value: TablePagination) => void;
    onHeaderChange: (column: TableColumn<any>, sort: SortData, filter: TableHeaderDialogFilterData) => Promise<void>;
    onEdit: (value: TableData<TableAnyRowData>) => void;
    onDelete: (value: TableData<TableAnyRowData>) => void;
    getNavActionButtonDisabled: (btn: ListActionButton) => boolean;
    ACTION_ADD: string;
    ACTION_FILTER_SEARCH: string;
    ACTION_FILTER_SELECT: string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, "select" | "edit" | "delete", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    navActions: {
        type: PropType<ListActionGroup[]>;
        default: () => any[];
    };
    tableColumns: {
        type: PropType<TableColumns<any>>;
        default: () => any[];
    };
    tableData: {
        type: PropType<TableData<TableAnyRowData>>;
        default: () => any[];
    };
    tableTotal: {
        type: NumberConstructor;
        default: number;
    };
    tablePagination: {
        type: PropType<TablePagination>;
        default: () => {
            page: number;
            size: number;
        };
    };
    tableListFilter: {
        type: PropType<FilterConditionData[]>;
        default: () => any[];
    };
    tableListSort: {
        type: PropType<SortData[]>;
        default: () => any[];
    };
    tableActionsPrefix: {
        type: PropType<ListActionButton[]>;
        default: () => any[];
    };
    tableActionsSuffix: {
        type: PropType<ListActionButton[]>;
        default: () => any[];
    };
    tableFilter: {};
    actionFunctions: {
        type: PropType<ListLayoutActionFunctions>;
        default: () => {};
    };
    noActions: {
        type: BooleanConstructor;
        default: boolean;
    };
    selectableFunction: {
        type: PropType<TableSelectableFunction<any>>;
        default: () => boolean;
    };
    visibleButtons: {
        type: PropType<any[]>;
        required: false;
        default: () => any[];
    };
    tablePaginationLayout: {
        type: StringConstructor;
        required: false;
    };
    tableLoading: {
        type: BooleanConstructor;
        required: false;
    };
    tablePaginationPosition: {
        type: PropType<any>;
        required: false;
    };
    embedded: {
        type: BooleanConstructor;
        required: false;
    };
}>>, {
    actionFunctions: ListLayoutActionFunctions;
    tableData: TableData<TableAnyRowData>;
    tableColumns: TableColumns<any>;
    navActions: ListActionGroup[];
    visibleButtons: any[];
    selectableFunction: TableSelectableFunction<any>;
    embedded: boolean;
    tableTotal: number;
    tablePagination: TablePagination;
    tableListFilter: FilterConditionData[];
    tableListSort: SortData[];
    tableActionsPrefix: ListActionButton[];
    tableActionsSuffix: ListActionButton[];
    noActions: boolean;
    tableLoading: boolean;
}>;
export default _default;
