import { PropType } from 'vue';
export declare const navSidebarContentProps: {
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    activeKey: {
        type: StringConstructor;
    };
    showCheckbox: {
        type: BooleanConstructor;
        default: boolean;
    };
};
declare const _default: import("vue").DefineComponent<{
    defaultCheckedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandAll: {
        type: BooleanConstructor;
        default: boolean;
    };
    noSearch: {
        type: BooleanConstructor;
        default: boolean;
    };
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    activeKey: {
        type: StringConstructor;
    };
    showCheckbox: {
        type: BooleanConstructor;
        default: boolean;
    };
    type: {
        type: PropType<NavSidebarType>;
        default: string;
    };
    collapsed: {
        type: BooleanConstructor;
    };
    showActions: {
        type: BooleanConstructor;
    };
}, {
    toggling: import("vue").Ref<boolean>;
    searchString: import("vue").Ref<string>;
    navMenu: import("vue").Ref<import("element-plus/es/utils/types").SFCWithInstall<import("vue").DefineComponent<{
        readonly mode: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "vertical", unknown, "horizontal" | "vertical", unknown>;
        readonly defaultActive: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, unknown, unknown>;
        readonly defaultOpeneds: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string[]>, () => [], unknown, unknown, unknown>;
        readonly uniqueOpened: BooleanConstructor;
        readonly router: BooleanConstructor;
        readonly menuTrigger: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "hover", unknown, "click" | "hover", unknown>;
        readonly collapse: BooleanConstructor;
        readonly backgroundColor: StringConstructor;
        readonly textColor: StringConstructor;
        readonly activeTextColor: StringConstructor;
        readonly collapseTransition: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, true, unknown, unknown, unknown>;
        readonly ellipsis: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, true, unknown, unknown, unknown>;
    }, () => import("vue").VNode<import("vue").RendererNode, import("vue").RendererElement, {
        [key: string]: any;
    }>, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {
        close: (index: string, indexPath: string[]) => boolean;
        open: (index: string, indexPath: string[]) => boolean;
        select: (index: string, indexPath: string[], item: import("element-plus").MenuItemClicked, routerResult?: Promise<void | import("vue-router").NavigationFailure>) => boolean;
    }, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
        readonly mode: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "vertical", unknown, "horizontal" | "vertical", unknown>;
        readonly defaultActive: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, unknown, unknown>;
        readonly defaultOpeneds: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string[]>, () => [], unknown, unknown, unknown>;
        readonly uniqueOpened: BooleanConstructor;
        readonly router: BooleanConstructor;
        readonly menuTrigger: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "hover", unknown, "click" | "hover", unknown>;
        readonly collapse: BooleanConstructor;
        readonly backgroundColor: StringConstructor;
        readonly textColor: StringConstructor;
        readonly activeTextColor: StringConstructor;
        readonly collapseTransition: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, true, unknown, unknown, unknown>;
        readonly ellipsis: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, true, unknown, unknown, unknown>;
    }>> & {
        onClose?: (index: string, indexPath: string[]) => any;
        onOpen?: (index: string, indexPath: string[]) => any;
        onSelect?: (index: string, indexPath: string[], item: import("element-plus").MenuItemClicked, routerResult?: Promise<void | import("vue-router").NavigationFailure>) => any;
    }, {
        mode: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "horizontal" | "vertical", unknown>;
        ellipsis: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
        collapse: boolean;
        defaultActive: string;
        defaultOpeneds: string[];
        menuTrigger: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "click" | "hover", unknown>;
        collapseTransition: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
        uniqueOpened: boolean;
        router: boolean;
    }>> & {
        MenuItem: import("vue").DefineComponent<{
            readonly index: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string>, null, unknown, unknown, unknown>;
            readonly route: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<import("vue-router").RouteLocationRaw>, unknown, unknown, unknown, unknown>;
            readonly disabled: BooleanConstructor;
        }, {
            Effect: {
                LIGHT: string;
                DARK: string;
            };
            parentMenu: import("vue").ComputedRef<import("vue").ComponentInternalInstance>;
            rootMenu: import("element-plus").MenuProvider;
            paddingStyle: import("vue").ComputedRef<import("vue").CSSProperties>;
            active: import("vue").ComputedRef<boolean>;
            handleClick: () => void;
        }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {
            click: (item: import("element-plus").MenuItemRegistered) => boolean;
        }, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
            readonly index: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string>, null, unknown, unknown, unknown>;
            readonly route: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<import("vue-router").RouteLocationRaw>, unknown, unknown, unknown, unknown>;
            readonly disabled: BooleanConstructor;
        }>> & {
            onClick?: (item: import("element-plus").MenuItemRegistered) => any;
        }, {
            disabled: boolean;
            index: string;
            route: import("element-plus/es/utils/props").BuildPropType<import("element-plus/es/utils/props").PropWrapper<import("vue-router").RouteLocationRaw>, unknown, unknown>;
        }>;
        MenuItemGroup: import("vue").DefineComponent<{
            readonly title: StringConstructor;
        }, {
            levelPadding: import("vue").ComputedRef<number>;
        }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, Record<string, any>, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
            readonly title: StringConstructor;
        }>>, {}>;
        SubMenu: import("vue").DefineComponent<{
            readonly index: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, true, unknown, unknown>;
            readonly showTimeout: import("element-plus/es/utils/props").BuildPropReturn<NumberConstructor, 300, unknown, unknown, unknown>;
            readonly hideTimeout: import("element-plus/es/utils/props").BuildPropReturn<NumberConstructor, 300, unknown, unknown, unknown>;
            readonly popperClass: StringConstructor;
            readonly disabled: BooleanConstructor;
            readonly popperAppendToBody: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, undefined, unknown, unknown, unknown>;
        }, () => import("vue").VNode<import("vue").RendererNode, import("vue").RendererElement, {
            [key: string]: any;
        }>, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, Record<string, any>, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
            readonly index: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, true, unknown, unknown>;
            readonly showTimeout: import("element-plus/es/utils/props").BuildPropReturn<NumberConstructor, 300, unknown, unknown, unknown>;
            readonly hideTimeout: import("element-plus/es/utils/props").BuildPropReturn<NumberConstructor, 300, unknown, unknown, unknown>;
            readonly popperClass: StringConstructor;
            readonly disabled: BooleanConstructor;
            readonly popperAppendToBody: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, undefined, unknown, unknown, unknown>;
        }>>, {
            disabled: boolean;
            popperAppendToBody: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
            showTimeout: number;
            hideTimeout: number;
        }>;
    }>;
    toggleTooltipValue: import("vue").Ref<boolean>;
    filteredItems: import("vue").ComputedRef<NavItem<any>[]>;
    classes: import("vue").ComputedRef<any[]>;
    onSelectList: (index: number) => void;
    onSelectTree: (item: NavItem) => void;
    onCheckTree: (item: NavItem, checked: boolean, items: NavItem[]) => void;
    scroll: (id: string) => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("select" | "check")[], "select" | "check", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    defaultCheckedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandAll: {
        type: BooleanConstructor;
        default: boolean;
    };
    noSearch: {
        type: BooleanConstructor;
        default: boolean;
    };
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    activeKey: {
        type: StringConstructor;
    };
    showCheckbox: {
        type: BooleanConstructor;
        default: boolean;
    };
    type: {
        type: PropType<NavSidebarType>;
        default: string;
    };
    collapsed: {
        type: BooleanConstructor;
    };
    showActions: {
        type: BooleanConstructor;
    };
}>> & {
    onCheck?: (...args: any[]) => any;
    onSelect?: (...args: any[]) => any;
}, {
    type: NavSidebarType;
    items: NavItem<any>[];
    defaultExpandedKeys: string[];
    defaultExpandAll: boolean;
    defaultCheckedKeys: string[];
    showCheckbox: boolean;
    collapsed: boolean;
    showActions: boolean;
    noSearch: boolean;
}>;
export default _default;
