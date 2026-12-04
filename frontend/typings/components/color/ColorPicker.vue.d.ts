import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    modelValue: {
        type: StringConstructor;
    };
    disabled: {
        type: BooleanConstructor;
    };
    predefine: {
        type: PropType<string[]>;
    };
    showAlpha: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    internalValue: import("vue").Ref<string>;
    onChange: (value: string) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("update:model-value" | "change")[], "update:model-value" | "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    modelValue: {
        type: StringConstructor;
    };
    disabled: {
        type: BooleanConstructor;
    };
    predefine: {
        type: PropType<string[]>;
    };
    showAlpha: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    "onUpdate:model-value"?: (...args: any[]) => any;
    onChange?: (...args: any[]) => any;
}, {
    disabled: boolean;
    showAlpha: boolean;
}>;
export default _default;
