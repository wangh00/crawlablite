import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    buttonType: {
        type: PropType<ButtonType>;
        default: string;
    };
    label: {
        type: StringConstructor;
        default: string;
    };
    tooltip: {
        type: StringConstructor;
    };
    icon: {
        type: PropType<Icon>;
        default: () => string[];
    };
    type: {
        type: PropType<BasicType>;
        default: string;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    disabled: {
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    buttonType: {
        type: PropType<ButtonType>;
        default: string;
    };
    label: {
        type: StringConstructor;
        default: string;
    };
    tooltip: {
        type: StringConstructor;
    };
    icon: {
        type: PropType<Icon>;
        default: () => string[];
    };
    type: {
        type: PropType<BasicType>;
        default: string;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    label: string;
    icon: Icon;
    type: BasicType;
    disabled: boolean;
    size: BasicSize;
    buttonType: ButtonType;
}>;
export default _default;
