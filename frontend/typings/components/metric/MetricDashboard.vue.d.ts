import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    metricDataFunc: {
        type: PropType<MetricDashboardDataFunc>;
    };
}, {
    tableData: import("vue").Ref<{
        key?: string;
        name?: string;
        type?: MetricTargetType;
        status?: string;
        metrics?: {
            [key: string]: Metric;
        };
        is_master?: boolean;
    }[]>;
    tableColumns: import("vue").ComputedRef<TableColumns<MetricSnapshot>>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "row-click"[], "row-click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    metricDataFunc: {
        type: PropType<MetricDashboardDataFunc>;
    };
}>> & {
    "onRow-click"?: (...args: any[]) => any;
}, {}>;
export default _default;
