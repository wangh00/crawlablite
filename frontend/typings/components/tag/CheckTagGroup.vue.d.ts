import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    modelValue: {
        type: PropType<string[]>;
        default: () => any[];
    };
    options: {
        type: PropType<SelectOption[]>;
        default: () => any[];
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    className: {
        type: StringConstructor;
    };
}, {
    checkedMap: {
        [key: string]: boolean;
    };
    onChange: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("update:model-value" | "change")[], "update:model-value" | "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    modelValue: {
        type: PropType<string[]>;
        default: () => any[];
    };
    options: {
        type: PropType<SelectOption[]>;
        default: () => any[];
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    className: {
        type: StringConstructor;
    };
}>> & {
    "onUpdate:model-value"?: (...args: any[]) => any;
    onChange?: (...args: any[]) => any;
}, {
    disabled: boolean;
    modelValue: string[];
    options: SelectOption[];
}>;
export default _default;
