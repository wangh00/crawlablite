declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    modalClass: {
        type: StringConstructor;
    };
    title: {
        type: StringConstructor;
        required: false;
    };
    top: {
        type: StringConstructor;
        required: false;
        default: string;
    };
    width: {
        type: StringConstructor;
        required: false;
    };
    zIndex: {
        type: NumberConstructor;
        required: false;
    };
    confirmDisabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    confirmLoading: {
        type: BooleanConstructor;
        default: boolean;
    };
    className: {
        type: StringConstructor;
    };
}, {
    onClose: () => void;
    onConfirm: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("confirm" | "close")[], "confirm" | "close", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    modalClass: {
        type: StringConstructor;
    };
    title: {
        type: StringConstructor;
        required: false;
    };
    top: {
        type: StringConstructor;
        required: false;
        default: string;
    };
    width: {
        type: StringConstructor;
        required: false;
    };
    zIndex: {
        type: NumberConstructor;
        required: false;
    };
    confirmDisabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    confirmLoading: {
        type: BooleanConstructor;
        default: boolean;
    };
    className: {
        type: StringConstructor;
    };
}>> & {
    onClose?: (...args: any[]) => any;
    onConfirm?: (...args: any[]) => any;
}, {
    top: string;
    visible: boolean;
    confirmLoading: boolean;
    confirmDisabled: boolean;
}>;
export default _default;
