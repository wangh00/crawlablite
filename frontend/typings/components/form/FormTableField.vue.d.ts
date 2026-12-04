import { PropType, Ref } from 'vue';
declare const _default: import("vue").DefineComponent<{
    form: {
        type: PropType<any>;
        required: true;
    };
    formRules: {
        type: PropType<FormRuleItem[]>;
        required: false;
    };
    prop: {
        type: StringConstructor;
        required: true;
    };
    fieldType: {
        type: PropType<any>;
        required: true;
    };
    options: {
        type: PropType<SelectOption[]>;
        default: () => any[];
    };
    required: {
        type: BooleanConstructor;
        default: boolean;
    };
    placeholder: {
        type: StringConstructor;
        default: string;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    onChange: {
        type: PropType<(value: any) => void>;
        default: () => void;
    };
    onRegister: {
        type: PropType<(formRef: Ref) => void>;
        default: () => void;
    };
}, {
    FORM_FIELD_TYPE_INPUT: string;
    FORM_FIELD_TYPE_INPUT_PASSWORD: string;
    FORM_FIELD_TYPE_INPUT_TEXTAREA: string;
    FORM_FIELD_TYPE_INPUT_WITH_BUTTON: string;
    FORM_FIELD_TYPE_SELECT: string;
    FORM_FIELD_TYPE_TAG_INPUT: string;
    FORM_FIELD_TYPE_TAG_SELECT: string;
    FORM_FIELD_TYPE_CHECK_TAG_GROUP: string;
    FORM_FIELD_TYPE_SWITCH: string;
    formRef: Ref<any>;
    formItemRef: Ref<any>;
    internalValue: Ref<any>;
    onInputChange: (value: any) => void;
    isRequired: import("vue").ComputedRef<boolean>;
    isErrorMessageVisible: import("vue").ComputedRef<boolean>;
    computedFormRules: import("vue").ComputedRef<FormRuleItem[]>;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    form: {
        type: PropType<any>;
        required: true;
    };
    formRules: {
        type: PropType<FormRuleItem[]>;
        required: false;
    };
    prop: {
        type: StringConstructor;
        required: true;
    };
    fieldType: {
        type: PropType<any>;
        required: true;
    };
    options: {
        type: PropType<SelectOption[]>;
        default: () => any[];
    };
    required: {
        type: BooleanConstructor;
        default: boolean;
    };
    placeholder: {
        type: StringConstructor;
        default: string;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    onChange: {
        type: PropType<(value: any) => void>;
        default: () => void;
    };
    onRegister: {
        type: PropType<(formRef: Ref) => void>;
        default: () => void;
    };
}>>, {
    required: boolean;
    disabled: boolean;
    onChange: (value: any) => void;
    options: SelectOption[];
    placeholder: string;
    onRegister: (formRef: Ref) => void;
}>;
export default _default;
