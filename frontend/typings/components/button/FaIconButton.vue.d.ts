import { PropType } from 'vue';
export declare const faIconButtonProps: {
    tooltip: {
        type: StringConstructor;
        required: boolean;
        default: string;
    };
    type: {
        type: PropType<BasicType>;
        required: boolean;
        default: string;
    };
    size: {
        type: PropType<BasicSize>;
        required: boolean;
        default: string;
    };
    round: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    circle: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    plain: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    isIcon: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    noMargin: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    loading: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    className: {
        type: StringConstructor;
        required: boolean;
        default: string;
    };
    id: {
        type: StringConstructor;
        required: boolean;
    };
    icon: {
        type: PropType<Icon>;
        required: boolean;
    };
    badgeIcon: {
        type: PropType<Icon>;
        required: boolean;
    };
    spin: {
        type: BooleanConstructor;
        required: boolean;
    };
};
declare const _default: import("vue").DefineComponent<{
    tooltip: {
        type: StringConstructor;
        required: boolean;
        default: string;
    };
    type: {
        type: PropType<BasicType>;
        required: boolean;
        default: string;
    };
    size: {
        type: PropType<BasicSize>;
        required: boolean;
        default: string;
    };
    round: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    circle: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    plain: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    isIcon: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    noMargin: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    loading: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    className: {
        type: StringConstructor;
        required: boolean;
        default: string;
    };
    id: {
        type: StringConstructor;
        required: boolean;
    };
    icon: {
        type: PropType<Icon>;
        required: boolean;
    };
    badgeIcon: {
        type: PropType<Icon>;
        required: boolean;
    };
    spin: {
        type: BooleanConstructor;
        required: boolean;
    };
}, {
    cls: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    tooltip: {
        type: StringConstructor;
        required: boolean;
        default: string;
    };
    type: {
        type: PropType<BasicType>;
        required: boolean;
        default: string;
    };
    size: {
        type: PropType<BasicSize>;
        required: boolean;
        default: string;
    };
    round: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    circle: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    plain: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    isIcon: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    noMargin: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    loading: {
        type: BooleanConstructor;
        required: boolean;
        default: boolean;
    };
    className: {
        type: StringConstructor;
        required: boolean;
        default: string;
    };
    id: {
        type: StringConstructor;
        required: boolean;
    };
    icon: {
        type: PropType<Icon>;
        required: boolean;
    };
    badgeIcon: {
        type: PropType<Icon>;
        required: boolean;
    };
    spin: {
        type: BooleanConstructor;
        required: boolean;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    type: BasicType;
    disabled: boolean;
    plain: boolean;
    tooltip: string;
    size: BasicSize;
    round: boolean;
    circle: boolean;
    isIcon: boolean;
    noMargin: boolean;
    loading: boolean;
    className: string;
    spin: boolean;
}>;
export default _default;
