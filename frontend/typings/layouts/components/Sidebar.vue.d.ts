declare const _default: import("vue").DefineComponent<{}, {
    sidebarCollapsed: import("vue").ComputedRef<boolean>;
    toggleIcon: import("vue").ComputedRef<string[]>;
    menuItems: import("vue").ComputedRef<MenuItem[]>;
    logo: string;
    logoIcon: string;
    activePath: import("vue").ComputedRef<string>;
    openedIndexes: import("vue").ComputedRef<string[]>;
    onMenuItemClick: (index: string, indexPath: string[]) => void;
    toggleSidebar: () => void;
    systemInfo: import("vue").ComputedRef<SystemInfo>;
    siteTitle: import("vue").ComputedRef<Setting>;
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
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
