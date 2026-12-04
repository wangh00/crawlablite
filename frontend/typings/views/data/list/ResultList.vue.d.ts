import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    id: {
        type: StringConstructor;
        required: true;
    };
    dataSourceId: {
        type: StringConstructor;
        required: false;
    };
    noActions: {
        type: BooleanConstructor;
        default: boolean;
    };
    embedded: {
        type: BooleanConstructor;
        default: boolean;
    };
    visibleButtons: {
        type: PropType<any[]>;
        default: () => string[];
    };
    filter: {
        type: PropType<FilterConditionData[] | (() => FilterConditionData[])>;
        default: () => any[];
    };
    displayAllFields: {
        type: BooleanConstructor;
    };
}, {
    actionFunctions: ListLayoutActionFunctions;
    tableData: import("vue").ComputedRef<TableData<Result>>;
    tableTotal: import("vue").ComputedRef<number>;
    tablePagination: import("vue").ComputedRef<TablePagination>;
    tableColumns: import("vue").ComputedRef<TableColumns<Result>>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    id: {
        type: StringConstructor;
        required: true;
    };
    dataSourceId: {
        type: StringConstructor;
        required: false;
    };
    noActions: {
        type: BooleanConstructor;
        default: boolean;
    };
    embedded: {
        type: BooleanConstructor;
        default: boolean;
    };
    visibleButtons: {
        type: PropType<any[]>;
        default: () => string[];
    };
    filter: {
        type: PropType<FilterConditionData[] | (() => FilterConditionData[])>;
        default: () => any[];
    };
    displayAllFields: {
        type: BooleanConstructor;
    };
}>>, {
    filter: FilterConditionData[] | (() => FilterConditionData[]);
    visibleButtons: any[];
    embedded: boolean;
    noActions: boolean;
    displayAllFields: boolean;
}>;
export default _default;
