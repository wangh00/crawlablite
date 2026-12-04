import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    model: {
        type: PropType<FormModel>;
        default: () => {};
    };
    inline: {
        type: BooleanConstructor;
        default: boolean;
    };
    labelWidth: {
        type: StringConstructor;
        default: string;
    };
    size: {
        type: StringConstructor;
        default: string;
    };
    grid: {
        type: NumberConstructor;
        default: number;
    };
    rules: {
        type: PropType<FormRules>;
    };
}, {
    formRef: import("vue").Ref<any>;
    validate: () => Promise<any>;
    resetFields: () => any;
    clearValidate: () => any;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, "validate", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    model: {
        type: PropType<FormModel>;
        default: () => {};
    };
    inline: {
        type: BooleanConstructor;
        default: boolean;
    };
    labelWidth: {
        type: StringConstructor;
        default: string;
    };
    size: {
        type: StringConstructor;
        default: string;
    };
    grid: {
        type: NumberConstructor;
        default: number;
    };
    rules: {
        type: PropType<FormRules>;
    };
}>>, {
    size: string;
    grid: number;
    model: {};
    labelWidth: string;
    inline: boolean;
}>;
export default _default;
