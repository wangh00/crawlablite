import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    defaultType: {
        type: PropType<any>;
        default: string;
    };
    target: {
        type: StringConstructor;
    };
}, {
    exportType: import("vue").Ref<any>;
    ExportTypeCsv: string;
    ExportTypeJson: string;
    onExportTypeChange: (value: string) => void;
    t: (path: string, args?: any) => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "export-type-change"[], "export-type-change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    defaultType: {
        type: PropType<any>;
        default: string;
    };
    target: {
        type: StringConstructor;
    };
}>> & {
    "onExport-type-change"?: (...args: any[]) => any;
}, {
    defaultType: any;
}>;
export default _default;
