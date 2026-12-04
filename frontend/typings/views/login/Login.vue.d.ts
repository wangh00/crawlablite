declare const _default: import("vue").DefineComponent<{}, {
    loginForm: import("vue").Ref<{
        username: string;
        password: string;
        confirmPassword?: string;
        email?: string;
    }>;
    loginFormRef: import("vue").Ref<any>;
    loginRules: LoginRules;
    isShowMobileWarning: import("vue").Ref<boolean>;
    allowRegister: import("vue").Ref<boolean>;
    isSignup: import("vue").ComputedRef<boolean>;
    loading: import("vue").Ref<boolean>;
    lang: import("vue").ComputedRef<string>;
    logo: string;
    setLang: (lang: Lang) => void;
    onLogin: () => Promise<void>;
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
