import { PropType } from 'vue';
import { RuleItem } from 'async-validator';
declare const _default: import("vue").DefineComponent<{
    prop: {
        type: StringConstructor;
        required: false;
    };
    label: {
        type: StringConstructor;
        required: false;
    };
    labelTooltip: {
        type: StringConstructor;
        required: false;
    };
    labelWidth: {
        type: StringConstructor;
        required: false;
    };
    size: {
        type: StringConstructor;
        required: false;
    };
    required: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    span: {
        type: NumberConstructor;
        required: false;
        default: number;
    };
    offset: {
        type: NumberConstructor;
        required: false;
        default: number;
    };
    rules: {
        type: PropType<RuleItem | RuleItem[]>;
    };
    notEditable: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    formItem: import("vue").Ref<HTMLDivElement>;
    formContext: FormContext;
    style: import("vue").ComputedRef<Partial<CSSStyleDeclaration>>;
    isSelectiveForm: import("vue").ComputedRef<boolean>;
    internalEditable: import("vue").Ref<boolean>;
    editableTooltip: import("vue").ComputedRef<string>;
    onEditableChange: (value: boolean) => void;
    isRequired: import("vue").ComputedRef<boolean>;
    showRequiredAsterisk: import("vue").ComputedRef<boolean>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    prop: {
        type: StringConstructor;
        required: false;
    };
    label: {
        type: StringConstructor;
        required: false;
    };
    labelTooltip: {
        type: StringConstructor;
        required: false;
    };
    labelWidth: {
        type: StringConstructor;
        required: false;
    };
    size: {
        type: StringConstructor;
        required: false;
    };
    required: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    span: {
        type: NumberConstructor;
        required: false;
        default: number;
    };
    offset: {
        type: NumberConstructor;
        required: false;
        default: number;
    };
    rules: {
        type: PropType<RuleItem | RuleItem[]>;
    };
    notEditable: {
        type: BooleanConstructor;
        default: boolean;
    };
}>>, {
    span: number;
    required: boolean;
    offset: number;
    notEditable: boolean;
}>;
export default _default;
