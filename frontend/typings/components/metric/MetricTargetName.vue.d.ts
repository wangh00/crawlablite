import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    name: {
        type: StringConstructor;
    };
    type: {
        type: PropType<MetricTargetType>;
    };
}, {
    computedName: import("vue").ComputedRef<string>;
    onClick: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    name: {
        type: StringConstructor;
    };
    type: {
        type: PropType<MetricTargetType>;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {}>;
export default _default;
