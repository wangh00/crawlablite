declare const _default: import("vue").DefineComponent<{
    path: {
        type: StringConstructor;
        default: string;
    };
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
}, {
    onClick: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    path: {
        type: StringConstructor;
        default: string;
    };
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
}>>, {
    disabled: boolean;
    size: BasicSize;
    clickable: boolean;
    path: string;
    spinning: boolean;
    closable: boolean;
}>;
export default _default;
