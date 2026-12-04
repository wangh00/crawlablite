import { PropType } from 'vue';
export declare const lineChartProps: {
    config: {
        type: PropType<EChartsConfig>;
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
};
declare const _default: import("vue").DefineComponent<{
    config: {
        type: PropType<EChartsConfig>;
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
    style: import("vue").ComputedRef<Partial<CSSStyleDeclaration>>;
    elRef: import("vue").Ref<HTMLDivElement>;
    render: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    config: {
        type: PropType<EChartsConfig>;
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
