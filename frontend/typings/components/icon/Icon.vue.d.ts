import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    icon: {
        type: PropType<Icon>;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    size: {
        type: PropType<string>;
        default: string;
    };
}, {
    isFaIcon: import("vue").ComputedRef<boolean>;
    fontSize: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    icon: {
        type: PropType<Icon>;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    size: {
        type: PropType<string>;
        default: string;
    };
}>>, {
    size: string;
    spinning: boolean;
}>;
export default _default;
