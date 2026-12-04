import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    cron: {
        type: StringConstructor;
        required: false;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    iconOnly: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
}, {
    data: import("vue").ComputedRef<TagProps>;
    next: import("vue").ComputedRef<string>;
    description: import("vue").ComputedRef<string>;
    isValid: import("vue").ComputedRef<boolean>;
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
    cron: {
        type: StringConstructor;
        required: false;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    iconOnly: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
}>>, {
    size: BasicSize;
    iconOnly: boolean;
}>;
export default _default;
