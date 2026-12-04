import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    percentage: {
        type: NumberConstructor;
    };
    type: {
        type: PropType<MetricProgressType>;
    };
    strokeWidth: {
        type: NumberConstructor;
    };
    textInside: {
        type: BooleanConstructor;
    };
    intermediate: {
        type: BooleanConstructor;
    };
    duration: {
        type: NumberConstructor;
    };
    width: {
        type: NumberConstructor;
    };
    showText: {
        type: BooleanConstructor;
    };
    strokeLinecap: {
        type: PropType<MetricProgressStrokeLinecap>;
    };
    format: {
        type: PropType<MetricProgressFormat>;
    };
    label: {
        type: PropType<string | MetricProgressLabel>;
        default: () => {};
    };
    labelIcon: {
        type: PropType<Icon>;
    };
    detailMetrics: {
        type: PropType<Metric[]>;
        default: () => any[];
    };
    status: {
        type: PropType<MetricProgressStatus>;
    };
}, {
    t: {
        (key: string | number): string;
        (key: string | number, plural: number, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, defaultMsg: string, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], plural: number): string;
        (key: string | number, list: unknown[], defaultMsg: string): string;
        (key: string | number, named: Record<string, unknown>, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, named: Record<string, unknown>, plural: number): string;
        (key: string | number, named: Record<string, unknown>, defaultMsg: string): string;
    };
    computedStatus: import("vue").ComputedRef<MetricProgressStatusData>;
    color: import("vue").ComputedRef<string>;
    computedLabel: import("vue").ComputedRef<MetricProgressLabel>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    percentage: {
        type: NumberConstructor;
    };
    type: {
        type: PropType<MetricProgressType>;
    };
    strokeWidth: {
        type: NumberConstructor;
    };
    textInside: {
        type: BooleanConstructor;
    };
    intermediate: {
        type: BooleanConstructor;
    };
    duration: {
        type: NumberConstructor;
    };
    width: {
        type: NumberConstructor;
    };
    showText: {
        type: BooleanConstructor;
    };
    strokeLinecap: {
        type: PropType<MetricProgressStrokeLinecap>;
    };
    format: {
        type: PropType<MetricProgressFormat>;
    };
    label: {
        type: PropType<string | MetricProgressLabel>;
        default: () => {};
    };
    labelIcon: {
        type: PropType<Icon>;
    };
    detailMetrics: {
        type: PropType<Metric[]>;
        default: () => any[];
    };
    status: {
        type: PropType<MetricProgressStatus>;
    };
}>>, {
    label: {};
    textInside: boolean;
    intermediate: boolean;
    showText: boolean;
    detailMetrics: Metric[];
}>;
export default _default;
