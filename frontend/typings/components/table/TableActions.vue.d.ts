import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    selection: {
        type: PropType<TableData<TableAnyRowData>>;
        required: false;
        default: () => any[];
    };
    visibleButtons: {
        type: PropType<any[]>;
        required: false;
        default: () => any[];
    };
}, {
    ACTION_ADD: string;
    ACTION_EDIT: string;
    ACTION_DELETE: string;
    TABLE_ACTION_EXPORT: string;
    TABLE_ACTION_CUSTOMIZE_COLUMNS: string;
    onEdit: () => void;
    onDelete: () => Promise<void>;
    onExport: () => void;
    onCustomizeColumns: () => void;
    showButton: (name: string) => boolean;
    target: () => string;
    conditions: () => FilterConditionData[];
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("edit" | "delete" | "export" | "customize-columns")[], "edit" | "delete" | "export" | "customize-columns", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    selection: {
        type: PropType<TableData<TableAnyRowData>>;
        required: false;
        default: () => any[];
    };
    visibleButtons: {
        type: PropType<any[]>;
        required: false;
        default: () => any[];
    };
}>> & {
    onDelete?: (...args: any[]) => any;
    onEdit?: (...args: any[]) => any;
    onExport?: (...args: any[]) => any;
    "onCustomize-columns"?: (...args: any[]) => any;
}, {
    visibleButtons: any[];
    selection: TableData<TableAnyRowData>;
}>;
export default _default;
