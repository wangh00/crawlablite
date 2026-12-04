declare const _default: import("vue").DefineComponent<{
    metric: {
        type: StringConstructor;
    };
    config: {
        type: import("vue").PropType<EChartsConfig>;
        required: boolean;
    };
    width: {
        type: StringConstructor;
        default: string;
    };
    height: {
        type: StringConstructor;
        default: string;
    };
    theme: {
        type: StringConstructor;
        default: string;
    };
    labelKey: {
        type: StringConstructor;
    };
    valueKey: {
        type: StringConstructor;
        default: string;
    };
    isTimeSeries: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    config: import("vue").ComputedRef<EChartsConfig>;
    title: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    metric: {
        type: StringConstructor;
    };
    config: {
        type: import("vue").PropType<EChartsConfig>;
        required: boolean;
    };
    width: {
        type: StringConstructor;
        default: string;
    };
    height: {
        type: StringConstructor;
        default: string;
    };
    theme: {
        type: StringConstructor;
        default: string;
    };
    labelKey: {
        type: StringConstructor;
    };
    valueKey: {
        type: StringConstructor;
        default: string;
    };
    isTimeSeries: {
        type: BooleanConstructor;
        default: boolean;
    };
}>>, {
    width: string;
    height: string;
    theme: string;
    valueKey: string;
    isTimeSeries: boolean;
}>;
export default _default;
