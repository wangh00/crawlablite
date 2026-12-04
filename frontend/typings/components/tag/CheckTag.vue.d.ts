declare const _default: import("vue").DefineComponent<{
    label: {
        type: StringConstructor;
    };
    tooltip: {
        type: StringConstructor;
    };
    type: {
        type: import("vue").PropType<BasicType>;
    };
    color: {
        type: import("vue").PropType<string>;
    };
    backgroundColor: {
        type: import("vue").PropType<string>;
    };
    borderColor: {
        type: import("vue").PropType<string>;
    };
    icon: {
        type: import("vue").PropType<string | string[]>;
    };
    size: {
        type: import("vue").PropType<BasicSize>;
        default: string;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    width: {
        type: StringConstructor;
    };
    effect: {
        type: import("vue").PropType<BasicEffect>;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    closable: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    tag: {
        type: import("vue").PropType<Tag>;
    };
    className: {
        type: StringConstructor;
    };
    modelValue: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    isHover: import("vue").Ref<boolean>;
    computedType: import("vue").ComputedRef<BasicType>;
    computedIcon: import("vue").ComputedRef<Icon>;
    computedEffect: import("vue").ComputedRef<BasicEffect>;
    computedClickable: import("vue").ComputedRef<boolean>;
    onClick: () => void;
    onMouseEnter: () => void;
    onMouseLeave: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("update:model-value" | "change")[], "update:model-value" | "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    label: {
        type: StringConstructor;
    };
    tooltip: {
        type: StringConstructor;
    };
    type: {
        type: import("vue").PropType<BasicType>;
    };
    color: {
        type: import("vue").PropType<string>;
    };
    backgroundColor: {
        type: import("vue").PropType<string>;
    };
    borderColor: {
        type: import("vue").PropType<string>;
    };
    icon: {
        type: import("vue").PropType<string | string[]>;
    };
    size: {
        type: import("vue").PropType<BasicSize>;
        default: string;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    width: {
        type: StringConstructor;
    };
    effect: {
        type: import("vue").PropType<BasicEffect>;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    closable: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    tag: {
        type: import("vue").PropType<Tag>;
    };
    className: {
        type: StringConstructor;
    };
    modelValue: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    "onUpdate:model-value"?: (...args: any[]) => any;
    onChange?: (...args: any[]) => any;
}, {
    disabled: boolean;
    size: BasicSize;
    clickable: boolean;
    modelValue: boolean;
    spinning: boolean;
    closable: boolean;
}>;
export default _default;
