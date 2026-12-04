import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    metricSnapshots: {
        type: PropType<MetricSnapshot[]>;
        default: () => any[];
    };
    activeMetricSnapshotKey: {
        type: StringConstructor;
    };
    metrics: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    metricDataFunc: {
        type: PropType<MetricListDataFunc>;
        default: () => void;
    };
    metricTitleFunc: {
        type: PropType<MetricListTitleFunc>;
        default: (metric: NavItem) => string;
    };
    dateRange: {
        type: PropType<RangeItem>;
        default: () => RangeItem;
    };
    duration: {
        type: StringConstructor;
        default: string;
    };
    durationOptions: {
        type: PropType<SelectOption[]>;
        default: () => {
            label: string;
            value: string;
        }[];
    };
    defaultCheckedAll: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    navSidebarRef: import("vue").Ref<any>;
    normalizedMetrics: import("vue").ComputedRef<NavItem<any>[]>;
    chartConfigMap: import("vue").Ref<{
        [key: string]: EChartsConfig;
    }>;
    checkedNormalizedMetrics: import("vue").ComputedRef<NavItem<any>[]>;
    getChartConfig: (metric: NavItem) => EChartsConfig | undefined;
    updateAllChartData: () => Promise<void>;
    onCheck: (item: NavItem, checked: boolean, items: NavItem[]) => void;
    onDateRangeChange: (value: RangeItem) => void;
    onDurationChange: (value: string) => void;
    checkedKeys: import("vue").Ref<string[]>;
    activeMetricSnapshot: import("vue").ComputedRef<MetricSnapshot>;
    onMetricSnapshotChange: (value: string) => void;
    t: (path: string, args?: any) => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("date-range-change" | "duration-change" | "metric-snapshot-change" | "back")[], "date-range-change" | "duration-change" | "metric-snapshot-change" | "back", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    metricSnapshots: {
        type: PropType<MetricSnapshot[]>;
        default: () => any[];
    };
    activeMetricSnapshotKey: {
        type: StringConstructor;
    };
    metrics: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    metricDataFunc: {
        type: PropType<MetricListDataFunc>;
        default: () => void;
    };
    metricTitleFunc: {
        type: PropType<MetricListTitleFunc>;
        default: (metric: NavItem) => string;
    };
    dateRange: {
        type: PropType<RangeItem>;
        default: () => RangeItem;
    };
    duration: {
        type: StringConstructor;
        default: string;
    };
    durationOptions: {
        type: PropType<SelectOption[]>;
        default: () => {
            label: string;
            value: string;
        }[];
    };
    defaultCheckedAll: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    "onDate-range-change"?: (...args: any[]) => any;
    "onDuration-change"?: (...args: any[]) => any;
    "onMetric-snapshot-change"?: (...args: any[]) => any;
    onBack?: (...args: any[]) => any;
}, {
    duration: string;
    metricDataFunc: MetricListDataFunc;
    metrics: NavItem<any>[];
    metricSnapshots: MetricSnapshot[];
    metricTitleFunc: MetricListTitleFunc;
    dateRange: RangeItem;
    durationOptions: SelectOption[];
    defaultCheckedAll: boolean;
}>;
export default _default;
