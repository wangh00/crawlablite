import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    duration: {
        type: NumberConstructor;
        required: false;
    };
    isTag: {
        type: BooleanConstructor;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    tooltip: {
        type: StringConstructor;
    };
    icon: {
        type: PropType<Icon>;
        default: () => string[];
    };
    type: {
        type: PropType<BasicType>;
        default: string;
    };
}, {
    label: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    duration: {
        type: NumberConstructor;
        required: false;
    };
    isTag: {
        type: BooleanConstructor;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    tooltip: {
        type: StringConstructor;
    };
    icon: {
        type: PropType<Icon>;
        default: () => string[];
    };
    type: {
        type: PropType<BasicType>;
        default: string;
    };
}>>, {
    icon: Icon;
    type: BasicType;
    size: BasicSize;
    isTag: boolean;
}>;
export default _default;
