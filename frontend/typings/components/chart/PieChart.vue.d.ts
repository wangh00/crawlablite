import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    config: {
        type: PropType<EChartsConfig>;
        required: true;
    };
    width: {
        type: StringConstructor;
        default: string;
    };
    height: {
        type: StringConstructor;
        default: string;
    };
    theme: {
        type: StringConstructor;
        default: string;
    };
    labelKey: {
        type: StringConstructor;
    };
    valueKey: {
        type: StringConstructor;
    };
}, {
    isEmpty: import("vue").ComputedRef<boolean>;
    style: import("vue").ComputedRef<Partial<CSSStyleDeclaration>>;
    elRef: import("vue").Ref<HTMLDivElement>;
    render: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    config: {
        type: PropType<EChartsConfig>;
        required: true;
    };
    width: {
        type: StringConstructor;
        default: string;
    };
    height: {
        type: StringConstructor;
        default: string;
    };
    theme: {
        type: StringConstructor;
        default: string;
    };
    labelKey: {
        type: StringConstructor;
    };
    valueKey: {
        type: StringConstructor;
    };
}>>, {
    width: string;
    height: string;
    theme: string;
}>;
export default _default;
