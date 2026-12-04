declare const _default: import("vue").DefineComponent<{}, {
    tableColumns: import("vue").ComputedRef<({
        key: string;
        label: string;
        icon: string[];
        width: string;
        value: (row: any) => import("vue").VNode<import("vue").RendererNode, import("vue").RendererElement, {
            [key: string]: any;
        }>;
        fixed?: undefined;
        buttons?: undefined;
        disableTransfer?: undefined;
    } | {
        key: string;
        label: string;
        icon: string[];
        width: string;
        value: (row: any) => string;
        fixed?: undefined;
        buttons?: undefined;
        disableTransfer?: undefined;
    } | {
        key: string;
        label: string;
        fixed: string;
        width: string;
        buttons: {
            type: string;
            icon: string[];
            tooltip: string;
            onClick: (row: any) => void;
        }[];
        disableTransfer: boolean;
        icon?: undefined;
        value?: undefined;
    })[]>;
    tableData: import("vue").Ref<any[]>;
    tableTotal: import("vue").Ref<number>;
    tablePagination: import("vue").Ref<{
        page: number;
        size: number;
    }>;
    actionFunctions: import("vue").Ref<{
        getList: () => Promise<void>;
    }>;
    dialogVisible: import("vue").Ref<boolean>;
    form: any;
    onDialogClose: () => void;
    onDialogConfirm: () => Promise<void>;
    onFormChange: (value: any) => void;
    t: (path: string, args?: any) => string;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
