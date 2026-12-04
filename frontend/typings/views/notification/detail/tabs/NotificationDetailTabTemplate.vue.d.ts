import 'simplemde/dist/simplemde.min.js';
declare const _default: import("vue").DefineComponent<{}, {
    form: import("vue").ComputedRef<BaseModel>;
    simpleMDERef: import("vue").Ref<any>;
    internalTitle: import("vue").Ref<any>;
    onTitleChange: (title: string) => void;
    t: (path: string, args?: any) => string;
    triggersList: import("vue").ComputedRef<import("element-plus").DataItem[]>;
    navItems: import("vue").ComputedRef<NavItem<BaseModel>[]>;
    activeId: import("vue").ComputedRef<string>;
    navSidebar: import("vue").Ref<{
        scroll: (id: string) => void;
    }>;
    navActions: import("vue").Ref<{
        getHeight: () => string;
    }>;
    showActionsToggleTooltip: import("vue").Ref<boolean>;
    tabs: import("vue").ComputedRef<NavItem<any>[]>;
    activeTabName: import("vue").ComputedRef<string>;
    sidebarCollapsed: import("vue").ComputedRef<boolean>;
    actionsCollapsed: import("vue").ComputedRef<boolean>;
    contentContainerStyle: import("vue").ComputedRef<{
        height: string;
    }>;
    getForm: () => Promise<any>;
    onNavSidebarSelect: (item: NavItem<any>) => Promise<void>;
    onNavSidebarToggle: (value: boolean) => void;
    onActionsToggle: () => void;
    onNavTabsSelect: (tabName: string) => void;
    onNavTabsToggle: () => void;
    onBack: () => void;
    onSave: () => Promise<void>;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
