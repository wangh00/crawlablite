import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    storeNamespace: {
        type: PropType<ListStoreNamespace>;
        required: true;
    };
    noSidebar: {
        type: BooleanConstructor;
        default: boolean;
    };
    navItemNameKey: {
        type: StringConstructor;
        default: string;
    };
    showBackButton: {
        type: BooleanConstructor;
        default: boolean;
    };
    showSaveButton: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    computedNavItems: import("vue").ComputedRef<NavItem<any>[]>;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    storeNamespace: {
        type: PropType<ListStoreNamespace>;
        required: true;
    };
    noSidebar: {
        type: BooleanConstructor;
        default: boolean;
    };
    navItemNameKey: {
        type: StringConstructor;
        default: string;
    };
    showBackButton: {
        type: BooleanConstructor;
        default: boolean;
    };
    showSaveButton: {
        type: BooleanConstructor;
        default: boolean;
    };
}>>, {
    showBackButton: boolean;
    showSaveButton: boolean;
    noSidebar: boolean;
    navItemNameKey: string;
}>;
export default _default;
