import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    lang: {
        type: StringConstructor;
        required: true;
    };
    pathFunc: {
        type: PropType<(name: string) => string>;
        required: true;
    };
    icon: {
        type: PropType<string[]>;
        required: true;
    };
}, {
    tableColumns: import("vue").ComputedRef<TableColumns<EnvDepsDependency>>;
    tableData: import("vue").Ref<{
        [x: string]: any;
        node_id?: string;
        type?: string;
        name?: string;
        version?: string;
        latest_version?: string;
        description?: string;
        result?: {
            name?: string;
            node_ids?: string[];
            versions?: string[];
            latest_version?: string;
            count?: number;
            upgradable?: boolean;
            downgradable?: boolean;
            installable?: boolean;
        };
        _id?: string;
        tags?: {
            [x: string]: any;
            name?: string;
            color?: string;
            col?: string;
            _id?: string;
            tags?: any[];
        }[];
    }[]>;
    tableTotal: import("vue").Ref<number>;
    tablePagination: import("vue").Ref<{
        page: number;
        size: number;
    }>;
    tableActionsPrefix: import("vue").Ref<{
        buttonType: string;
        label: string;
        tooltip: string;
        icon: string[];
        type: string;
        disabled: () => boolean;
        onClick: () => void;
    }[]>;
    actionFunctions: import("vue").Ref<{
        getList: () => Promise<void>;
        setPagination: (pagination: TablePagination) => void;
    }>;
    dialogVisible: import("vue").Ref<{
        [key: string]: boolean;
    }>;
    searchQuery: import("vue").Ref<any>;
    form: import("vue").Ref<{
        type: string;
        enabled: boolean;
    }>;
    viewMode: import("vue").Ref<string>;
    installed: import("vue").ComputedRef<boolean>;
    loading: import("vue").Ref<boolean>;
    updateInstalledLoading: import("vue").Ref<boolean>;
    allNodeListSelectOptions: import("vue").ComputedRef<any>;
    allNodes: import("vue").ComputedRef<CNode[]>;
    onDialogOpen: (key: string) => void;
    onDialogClose: (key: string) => void;
    onSearch: () => Promise<void>;
    onSearchClear: () => Promise<void>;
    onUpdate: () => Promise<void>;
    onInstalledChange: () => Promise<void>;
    onFilterChange: () => Promise<void>;
    onSelect: (rows: TableData<EnvDepsDependency>) => void;
    installForm: import("vue").Ref<{
        names: string[];
        mode?: string;
        upgrade?: boolean;
        node_ids?: string[];
        use_config?: boolean;
        spider_id?: string;
    }>;
    uninstallForm: import("vue").Ref<{
        mode?: string;
        names?: string[];
        nodes?: {
            [x: string]: any;
            name?: string;
            ip?: string;
            mac?: string;
            hostname?: string;
            description?: string;
            key?: string;
            is_master?: boolean;
            status?: string;
            enabled?: boolean;
            active?: boolean;
            available_runners?: number;
            max_runners?: number;
            _id?: string;
            tags?: {
                [x: string]: any;
                name?: string;
                color?: string;
                col?: string;
                _id?: string;
                tags?: any[];
            }[];
        }[];
        node_ids?: string[];
    }>;
    onInstall: ({ mode, upgrade, nodeIds }: {
        mode: string;
        upgrade: boolean;
        nodeIds: string[];
    }) => Promise<void>;
    onUninstall: ({ mode, nodeIds }: {
        mode: string;
        nodeIds: string[];
    }) => Promise<void>;
    setting: import("vue").Ref<{}>;
    getSetting: () => Promise<void>;
    updateTooltip: import("vue").ComputedRef<string>;
    runningTaskList: import("vue").Ref<{
        [x: string]: any;
        status?: string;
        error?: string;
        setting_id?: string;
        type?: string;
        node_id?: string;
        action?: string;
        dep_names?: string[];
        upgrade?: boolean;
        update_ts?: string;
        _id?: string;
        tags?: {
            [x: string]: any;
            name?: string;
            color?: string;
            col?: string;
            _id?: string;
            tags?: any[];
        }[];
    }[]>;
    runningTaskTotal: import("vue").Ref<number>;
    getRunningTaskList: () => Promise<void>;
    Search: import("vue").DefineComponent<{}, {}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<{}>, {}>;
    t: (path: string, args?: any) => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    lang: {
        type: StringConstructor;
        required: true;
    };
    pathFunc: {
        type: PropType<(name: string) => string>;
        required: true;
    };
    icon: {
        type: PropType<string[]>;
        required: true;
    };
}>>, {}>;
export default _default;
