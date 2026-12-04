declare const _default: import("vue").DefineComponent<{}, {
    tableColumns: import("vue").ComputedRef<TableColumns<EnvDepsDependency>>;
    tableData: import("vue").ComputedRef<any[]>;
    spiderData: import("vue").Ref<{
        dependency_type: string;
        dependencies: any[];
    }>;
    spiderDataDependencyTypeLabel: import("vue").ComputedRef<string>;
    spiderDataDependencyTypeType: import("vue").ComputedRef<"info" | "primary">;
    spiderDataDependencyTypeTooltip: import("vue").ComputedRef<string>;
    allNodes: import("vue").ComputedRef<CNode[]>;
    onSelect: (rows: EnvDepsDependency[]) => void;
    onDialogClose: (key: string) => void;
    onInstall: ({ mode, upgrade, nodeIds }: {
        mode: string;
        upgrade: boolean;
        nodeIds: string[];
    }) => Promise<void>;
    onUninstall: ({ mode, nodeIds }: {
        mode: string;
        nodeIds: string[];
    }) => Promise<void>;
    dialogVisible: import("vue").Ref<{
        [key: string]: boolean;
    }>;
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
    onInstallByConfig: () => Promise<void>;
    t: (path: string, args?: any) => string;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
