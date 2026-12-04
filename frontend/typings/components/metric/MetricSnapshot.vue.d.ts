import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    snapshot: {
        type: PropType<MetricSnapshot>;
        default: () => {};
    };
}, {
    format: import("vue").ComputedRef<(percentage: number | null) => string>;
    getChildMetrics: (key: string) => SelectOption[];
    status: {
        readonly [x: string]: {
            readonly [x: string]: ((percentage: number) => MetricProgressStatusData) | {
                readonly color?: string;
                readonly icon?: string | readonly string[];
                readonly label?: string;
            };
        };
    };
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    snapshot: {
        type: PropType<MetricSnapshot>;
        default: () => {};
    };
}>>, {
    snapshot: {};
}>;
export default _default;
