import dayjs from 'dayjs';
declare const _default: import("vue").DefineComponent<{}, {
    metricDashboardFunc: import("vue").Ref<MetricDashboardDataFunc>;
    metrics: import("vue").Ref<{
        id: string;
        title?: string;
        subtitle?: string;
        data?: any;
        icon?: string | string[];
        tooltip?: string;
        emphasis?: boolean;
        style?: any;
        disabled?: boolean;
        label?: string;
        value?: any;
        children?: any[];
    }[]>;
    metricListDataFunc: import("vue").Ref<MetricListDataFunc>;
    metricListTitleFunc: import("vue").Ref<MetricListTitleFunc>;
    onMetricDashboardRowClick: (row: MetricSnapshot) => void;
    dateRange: import("vue").Ref<{
        key: string;
        value?: RangeItemValueFunc | {
            start: {
                clone: () => dayjs.Dayjs;
                isValid: () => boolean;
                year: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                month: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                date: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                day: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                hour: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                minute: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                second: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                millisecond: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                set: (unit: dayjs.UnitType, value: number) => dayjs.Dayjs;
                get: (unit: dayjs.UnitType) => number;
                add: (value: number, unit?: dayjs.ManipulateType) => dayjs.Dayjs;
                subtract: (value: number, unit?: dayjs.ManipulateType) => dayjs.Dayjs;
                startOf: (unit: dayjs.OpUnitType) => dayjs.Dayjs;
                endOf: (unit: dayjs.OpUnitType) => dayjs.Dayjs;
                format: (template?: string) => string;
                diff: (date?: string | number | Date | dayjs.Dayjs, unit?: "s" | "D" | "M" | "millisecond" | "second" | "minute" | "hour" | "day" | "month" | "year" | "date" | "milliseconds" | "seconds" | "minutes" | "hours" | "days" | "months" | "years" | "dates" | "d" | "y" | "h" | "m" | "ms" | "week" | "weeks" | "w" | "quarter" | "quarters" | "Q", float?: boolean) => number;
                valueOf: () => number;
                unix: () => number;
                daysInMonth: () => number;
                toDate: () => Date;
                toJSON: () => string;
                toISOString: () => string;
                toString: () => string;
                utcOffset: () => number;
                isBefore: (date: string | number | Date | dayjs.Dayjs, unit?: dayjs.OpUnitType) => boolean;
                isSame: (date: string | number | Date | dayjs.Dayjs, unit?: dayjs.OpUnitType) => boolean;
                isAfter: (date: string | number | Date | dayjs.Dayjs, unit?: dayjs.OpUnitType) => boolean;
                locale: {
                    (): string;
                    (preset: string | ILocale, object?: Partial<ILocale>): dayjs.Dayjs;
                };
            };
            end: {
                clone: () => dayjs.Dayjs;
                isValid: () => boolean;
                year: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                month: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                date: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                day: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                hour: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                minute: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                second: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                millisecond: {
                    (): number;
                    (value: number): dayjs.Dayjs;
                };
                set: (unit: dayjs.UnitType, value: number) => dayjs.Dayjs;
                get: (unit: dayjs.UnitType) => number;
                add: (value: number, unit?: dayjs.ManipulateType) => dayjs.Dayjs;
                subtract: (value: number, unit?: dayjs.ManipulateType) => dayjs.Dayjs;
                startOf: (unit: dayjs.OpUnitType) => dayjs.Dayjs;
                endOf: (unit: dayjs.OpUnitType) => dayjs.Dayjs;
                format: (template?: string) => string;
                diff: (date?: string | number | Date | dayjs.Dayjs, unit?: "s" | "D" | "M" | "millisecond" | "second" | "minute" | "hour" | "day" | "month" | "year" | "date" | "milliseconds" | "seconds" | "minutes" | "hours" | "days" | "months" | "years" | "dates" | "d" | "y" | "h" | "m" | "ms" | "week" | "weeks" | "w" | "quarter" | "quarters" | "Q", float?: boolean) => number;
                valueOf: () => number;
                unix: () => number;
                daysInMonth: () => number;
                toDate: () => Date;
                toJSON: () => string;
                toISOString: () => string;
                toString: () => string;
                utcOffset: () => number;
                isBefore: (date: string | number | Date | dayjs.Dayjs, unit?: dayjs.OpUnitType) => boolean;
                isSame: (date: string | number | Date | dayjs.Dayjs, unit?: dayjs.OpUnitType) => boolean;
                isAfter: (date: string | number | Date | dayjs.Dayjs, unit?: dayjs.OpUnitType) => boolean;
                locale: {
                    (): string;
                    (preset: string | ILocale, object?: Partial<ILocale>): dayjs.Dayjs;
                };
            };
        };
    }>;
    onDateRangeChange: (value: RangeItem) => void;
    duration: import("vue").Ref<string>;
    onDurationChange: (value: string) => void;
    metricSnapshots: import("vue").Ref<{
        key?: string;
        name?: string;
        type?: MetricTargetType;
        status?: string;
        metrics?: {
            [key: string]: Metric;
        };
        is_master?: boolean;
    }[]>;
    activeMetricSnapshotKey: import("vue").Ref<string>;
    onMetricSnapshotChange: (value: string) => void;
    activeTabName: import("vue").Ref<string>;
    onTabClick: (tab: {
        paneName: string;
    }) => void;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
