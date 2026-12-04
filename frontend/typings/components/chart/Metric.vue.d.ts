import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    title: {
        type: StringConstructor;
    };
    value: {
        type: (StringConstructor | NumberConstructor)[];
    };
    icon: {
        type: PropType<Icon>;
    };
    color: {
        type: StringConstructor;
    };
    clickable: {
        type: BooleanConstructor;
    };
}, {
    style: import("vue").ComputedRef<Partial<CSSStyleDeclaration>>;
    onClick: () => void;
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
    title: {
        type: StringConstructor;
    };
    value: {
        type: (StringConstructor | NumberConstructor)[];
    };
    icon: {
        type: PropType<Icon>;
    };
    color: {
        type: StringConstructor;
    };
    clickable: {
        type: BooleanConstructor;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    clickable: boolean;
}>;
export default _default;
