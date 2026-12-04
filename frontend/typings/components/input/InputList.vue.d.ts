import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    modelValue: {
        type: PropType<string[]>;
        default: () => string[];
    };
    placeholder: {
        type: StringConstructor;
        default: string;
    };
    size: {
        type: PropType<BasicType>;
    };
    actionSize: {
        type: PropType<BasicType>;
        default: string;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    internalModelValue: import("vue").Ref<string[]>;
    getOnChangeFn: (index: number) => (value: string) => void;
    onAdd: (index: number) => void;
    onDelete: (index: number) => void;
    t: (path: string, args?: any) => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "update:model-value"[], "update:model-value", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    modelValue: {
        type: PropType<string[]>;
        default: () => string[];
    };
    placeholder: {
        type: StringConstructor;
        default: string;
    };
    size: {
        type: PropType<BasicType>;
    };
    actionSize: {
        type: PropType<BasicType>;
        default: string;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    "onUpdate:model-value"?: (...args: any[]) => any;
}, {
    disabled: boolean;
    modelValue: string[];
    placeholder: string;
    actionSize: BasicType;
}>;
export default _default;
