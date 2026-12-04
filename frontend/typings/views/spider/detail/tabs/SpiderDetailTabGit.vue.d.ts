declare const _default: import("vue").DefineComponent<{}, {
    dialogVisible: import("vue").Ref<{
        checkout: boolean;
    }>;
    gitForm: import("vue").ComputedRef<Git>;
    activeTabKey: import("vue").Ref<string>;
    tabItems: import("vue").ComputedRef<NavItem<any>[]>;
    onTabSelect: (key: string) => void;
    gitChangeSelection: import("vue").ComputedRef<TableData<GitChange>>;
    gitRemoteRefs: import("vue").ComputedRef<SelectOption[]>;
    internalGitRefType: import("vue").Ref<string>;
    checkoutFormRef: import("vue").Ref<import("vue").DefineComponent<{
        model: {
            type: import("vue").PropType<FormModel>;
            default: () => {};
        };
        inline: {
            type: BooleanConstructor;
            default: boolean;
        };
        labelWidth: {
            type: StringConstructor;
            default: string;
        };
        size: {
            type: StringConstructor;
            default: string;
        };
        grid: {
            type: NumberConstructor;
            default: number;
        };
        rules: {
            type: import("vue").PropType<FormRules>;
        };
    }, {
        formRef: import("vue").Ref<any>;
        validate: () => Promise<any>;
        resetFields: () => any;
        clearValidate: () => any;
    }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, "validate", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
        model: {
            type: import("vue").PropType<FormModel>;
            default: () => {};
        };
        inline: {
            type: BooleanConstructor;
            default: boolean;
        };
        labelWidth: {
            type: StringConstructor;
            default: string;
        };
        size: {
            type: StringConstructor;
            default: string;
        };
        grid: {
            type: NumberConstructor;
            default: number;
        };
        rules: {
            type: import("vue").PropType<FormRules>;
        };
    }>>, {
        size: string;
        grid: number;
        model: {};
        labelWidth: string;
        inline: boolean;
    }>>;
    checkoutForm: import("vue").Ref<{
        type: string;
        name: string;
    }>;
    GIT_REF_TYPE_BRANCH: string;
    GIT_REF_TYPE_TAG: string;
    onClickCheckout: () => Promise<void>;
    onDialogCheckoutClose: () => void;
    onRefTypeChange: (refType: string) => void;
    loading: import("vue").Ref<{
        checkout: boolean;
        pull: boolean;
        commit: boolean;
    }>;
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
    gitCurrentBranch: import("vue").ComputedRef<string>;
    gitCurrentBranchLoading: import("vue").ComputedRef<boolean>;
    onClickPull: () => Promise<void>;
    onClickCommit: () => Promise<void>;
    onDialogCheckoutConfirm: () => Promise<void>;
    saveFile: () => Promise<void>;
    saveGit: () => Promise<void>;
    gitCheckoutFormRef: import("vue").Ref<import("vue").DefineComponent<{
        model: {
            type: import("vue").PropType<FormModel>;
            default: () => {};
        };
        inline: {
            type: BooleanConstructor;
            default: boolean;
        };
        labelWidth: {
            type: StringConstructor;
            default: string;
        };
        size: {
            type: StringConstructor;
            default: string;
        };
        grid: {
            type: NumberConstructor;
            default: number;
        };
        rules: {
            type: import("vue").PropType<FormRules>;
        };
    }, {
        formRef: import("vue").Ref<any>;
        validate: () => Promise<any>;
        resetFields: () => any;
        clearValidate: () => any;
    }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, "validate", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
        model: {
            type: import("vue").PropType<FormModel>;
            default: () => {};
        };
        inline: {
            type: BooleanConstructor;
            default: boolean;
        };
        labelWidth: {
            type: StringConstructor;
            default: string;
        };
        size: {
            type: StringConstructor;
            default: string;
        };
        grid: {
            type: NumberConstructor;
            default: number;
        };
        rules: {
            type: import("vue").PropType<FormRules>;
        };
    }>>, {
        size: string;
        grid: number;
        model: {};
        labelWidth: string;
        inline: boolean;
    }>>;
    gitCheckoutForm: import("vue").Ref<{
        type: string;
        name: string;
    }>;
    gitDialogVisible: import("vue").Ref<{
        checkout: boolean;
    }>;
    gitLoading: import("vue").Ref<{
        checkout: boolean;
        pull: boolean;
        commit: boolean;
    }>;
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
