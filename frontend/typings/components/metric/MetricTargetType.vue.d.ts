import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    type: {
        type: PropType<MetricTargetType>;
        default: string;
    };
    isMaster: {
        type: BooleanConstructor;
    };
}, {
    label: import("vue").ComputedRef<string>;
    icon: import("vue").ComputedRef<Icon>;
    tagType: import("vue").ComputedRef<BasicType>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    type: {
        type: PropType<MetricTargetType>;
        default: string;
    };
    isMaster: {
        type: BooleanConstructor;
    };
}>>, {
    type: MetricTargetType;
    isMaster: boolean;
}>;
export default _default;
