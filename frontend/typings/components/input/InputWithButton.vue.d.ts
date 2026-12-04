import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    modelValue: {
        type: StringConstructor;
    };
    placeholder: {
        type: StringConstructor;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    buttonType: {
        type: PropType<BasicType>;
        default: string;
    };
    buttonLabel: {
        type: StringConstructor;
        default: string;
    };
    buttonIcon: {
        type: PropType<string | string[]>;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    id: {
        type: StringConstructor;
    };
    className: {
        type: StringConstructor;
    };
}, {
    internalValue: import("vue").Ref<string>;
    isFaIcon: () => boolean;
    onClick: () => void;
    onInput: (value: string) => void;
    onBlur: () => void;
    onFocus: () => void;
    onKeyUpEnter: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("input" | "click" | "update:model-value" | "blur" | "focus" | "keyup.enter")[], "input" | "click" | "update:model-value" | "blur" | "focus" | "keyup.enter", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    modelValue: {
        type: StringConstructor;
    };
    placeholder: {
        type: StringConstructor;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    buttonType: {
        type: PropType<BasicType>;
        default: string;
    };
    buttonLabel: {
        type: StringConstructor;
        default: string;
    };
    buttonIcon: {
        type: PropType<string | string[]>;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    id: {
        type: StringConstructor;
    };
    className: {
        type: StringConstructor;
    };
}>> & {
    onClick?: (...args: any[]) => any;
    "onUpdate:model-value"?: (...args: any[]) => any;
    onFocus?: (...args: any[]) => any;
    onBlur?: (...args: any[]) => any;
    onInput?: (...args: any[]) => any;
    "onKeyup.enter"?: (...args: any[]) => any;
}, {
    disabled: boolean;
    size: BasicSize;
    buttonType: BasicType;
    buttonLabel: string;
}>;
export default _default;
