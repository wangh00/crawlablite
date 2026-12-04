import { PropType, Ref } from 'vue';
declare const _default: import("vue").DefineComponent<{
    data: {
        type: PropType<TableData<TableAnyRowData>>;
        required: true;
        default: () => any[];
    };
    fields: {
        type: PropType<FormTableField[]>;
        required: true;
        default: () => any[];
    };
}, {
    editAll: Ref<boolean>;
    onAdd: (rowIndex: number) => void;
    onClone: (rowIndex: number) => void;
    onDelete: (rowIndex: number) => void;
    onFieldChange: (rowIndex: number, prop: string, value: any) => void;
    onFieldRegister: (rowIndex: number, prop: string, formRef: Ref) => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    data: {
        type: PropType<TableData<TableAnyRowData>>;
        required: true;
        default: () => any[];
    };
    fields: {
        type: PropType<FormTableField[]>;
        required: true;
        default: () => any[];
    };
}>>, {
    data: TableData<TableAnyRowData>;
    fields: FormTableField[];
}>;
export default _default;
