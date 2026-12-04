declare const _default: import("vue").DefineComponent<{}, {
    sidebarCollapsed: import("vue").ComputedRef<boolean>;
    locale: import("vue").WritableComputedRef<string>;
    langName: import("vue").ComputedRef<string>;
    username: import("vue").ComputedRef<string>;
    setLang: (lang: Lang) => void;
    onLogout: () => void;
    onClickDisclaimer: () => void;
    onClickMySettings: () => void;
    systemInfo: import("vue").ComputedRef<SystemInfo>;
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
