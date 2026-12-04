import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    fieldKey: {
        type: StringConstructor;
    };
    type: {
        type: PropType<any>;
        default: string;
    };
    value: {
        type: (ObjectConstructor | BooleanConstructor | StringConstructor | NumberConstructor | ArrayConstructor)[];
    };
}, {
    tooltip: import("vue").ComputedRef<string>;
    onClick: () => Promise<void>;
    DATA_FIELD_TYPE_GENERAL: string;
    DATA_FIELD_TYPE_IMAGE: string;
    DATA_FIELD_TYPE_URL: string;
    DATA_FIELD_TYPE_HTML: string;
    DATA_FIELD_TYPE_LONG_TEXT: string;
    cls: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    fieldKey: {
        type: StringConstructor;
    };
    type: {
        type: PropType<any>;
        default: string;
    };
    value: {
        type: (ObjectConstructor | BooleanConstructor | StringConstructor | NumberConstructor | ArrayConstructor)[];
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    type: any;
}>;
export default _default;
