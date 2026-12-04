import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    data: {
        type: PropType<TableData<TableAnyRowData>>;
        required: false;
        default: () => any[];
    };
    fields: {
        type: PropType<FormTableField[]>;
        required: false;
        default: () => any[];
    };
}, {
    columns: import("vue").ComputedRef<TableColumns<any>>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("clone" | "delete" | "add" | "field-change" | "field-register")[], "clone" | "delete" | "add" | "field-change" | "field-register", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    data: {
        type: PropType<TableData<TableAnyRowData>>;
        required: false;
        default: () => any[];
    };
    fields: {
        type: PropType<FormTableField[]>;
        required: false;
        default: () => any[];
    };
}>> & {
    onAdd?: (...args: any[]) => any;
    onClone?: (...args: any[]) => any;
    onDelete?: (...args: any[]) => any;
    "onField-change"?: (...args: any[]) => any;
    "onField-register"?: (...args: any[]) => any;
}, {
    data: TableData<TableAnyRowData>;
    fields: FormTableField[];
}>;
export default _default;
