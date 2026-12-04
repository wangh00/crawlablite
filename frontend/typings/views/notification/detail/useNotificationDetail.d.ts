import { DataItem } from 'element-plus';
declare const useNotificationDetail: () => {
    form: import("vue").ComputedRef<BaseModel>;
    triggersList: import("vue").ComputedRef<DataItem[]>;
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
};
export default useNotificationDetail;
