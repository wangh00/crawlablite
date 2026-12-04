declare const _default: import("vue").DefineComponent<{
    disabled: {
        type: BooleanConstructor;
        default: boolean;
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
    ACTION_BACK: string;
    ACTION_SAVE: string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "back"[], "back", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    showBackButton: {
        type: BooleanConstructor;
        default: boolean;
    };
    showSaveButton: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onBack?: (...args: any[]) => any;
}, {
    disabled: boolean;
    showBackButton: boolean;
    showSaveButton: boolean;
}>;
export default _default;
