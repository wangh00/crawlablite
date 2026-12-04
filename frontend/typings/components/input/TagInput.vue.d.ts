import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    modelValue: {
        type: PropType<Tag[]>;
        default: () => any[];
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    inputItemRef: import("vue").Ref<import("vue").DefineComponent<{
        modelValue: {
            type: PropType<Tag>;
        };
        placeholder: {
            type: StringConstructor;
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
        predefinedColors: readonly string[];
        internalValue: import("vue").Ref<{
            [x: string]: any;
            name?: string;
            color?: string;
            col?: string;
            _id?: string;
            tags?: any[];
        }>;
        isFocus: import("vue").Ref<boolean>;
        inputRef: import("vue").Ref<import("element-plus/es/utils/types").SFCWithInstall<import("vue").DefineComponent<{
            readonly size: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, never, false, "small" | "large" | "default", never>;
            readonly disabled: BooleanConstructor;
            readonly modelValue: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string | number>, "", unknown, unknown, unknown>;
            readonly type: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "text", unknown, unknown, unknown>;
            readonly resize: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, "none" | "both" | "horizontal" | "vertical", unknown>;
            readonly autosize: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<boolean | {
                minRows?: number;
                maxRows?: number;
            }>, false, unknown, unknown, unknown>;
            readonly autocomplete: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "off", unknown, unknown, unknown>;
            readonly placeholder: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, unknown, unknown>;
            readonly form: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, unknown, unknown>;
            readonly readonly: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly clearable: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly showPassword: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly showWordLimit: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly suffixIcon: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string | import("vue").Component<any, any, any, import("vue").ComputedOptions, import("vue").MethodOptions>>, "", unknown, unknown, unknown>;
            readonly prefixIcon: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string | import("vue").Component<any, any, any, import("vue").ComputedOptions, import("vue").MethodOptions>>, "", unknown, unknown, unknown>;
            readonly label: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, unknown, unknown>;
            readonly tabindex: import("element-plus/es/utils/props").BuildPropReturn<readonly [NumberConstructor, StringConstructor], unknown, unknown, unknown, unknown>;
            readonly validateEvent: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, true, unknown, unknown, unknown>;
            readonly inputStyle: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<import("element-plus/es/utils/types").StyleValue>, () => import("element-plus/es/utils/types").Mutable<{}>, unknown, unknown, unknown>;
        }, {
            input: import("vue").Ref<HTMLInputElement>;
            textarea: import("vue").Ref<HTMLTextAreaElement>;
            attrs: import("vue").ComputedRef<Record<string, unknown>>;
            inputSize: import("vue").ComputedRef<import("element-plus/es/utils/types").ComponentSize>;
            validateState: import("vue").ComputedRef<string>;
            validateIcon: import("vue").ComputedRef<any>;
            containerStyle: import("vue").ComputedRef<import("element-plus/es/utils/types").StyleValue>;
            computedTextareaStyle: import("vue").ComputedRef<import("element-plus/es/utils/types").StyleValue>;
            inputDisabled: import("vue").ComputedRef<boolean>;
            showClear: import("vue").ComputedRef<boolean>;
            showPwdVisible: import("vue").ComputedRef<boolean>;
            isWordLimitVisible: import("vue").ComputedRef<boolean>;
            textLength: import("vue").ComputedRef<number>;
            hovering: import("vue").Ref<boolean>;
            inputExceed: import("vue").ComputedRef<boolean>;
            passwordVisible: import("vue").Ref<boolean>;
            inputOrTextarea: import("vue").ComputedRef<HTMLInputElement | HTMLTextAreaElement>;
            suffixVisible: import("vue").ComputedRef<boolean>;
            needStatusIcon: import("vue").ComputedRef<boolean>;
            resizeTextarea: () => void;
            handleInput: (event: Event) => void;
            handleChange: (event: Event) => void;
            handleFocus: (event: FocusEvent) => void;
            handleBlur: (event: FocusEvent) => void;
            handleCompositionStart: (event: CompositionEvent) => void;
            handleCompositionUpdate: (event: CompositionEvent) => void;
            handleCompositionEnd: (event: CompositionEvent) => void;
            handlePasswordVisible: () => void;
            clear: () => void;
            select: () => void;
            focus: () => void;
            blur: () => void;
            onMouseLeave: (evt: MouseEvent) => void;
            onMouseEnter: (evt: MouseEvent) => void;
            handleKeydown: (evt: KeyboardEvent) => void;
            nsInput: {
                namespace: import("vue").ComputedRef<string>;
                b: (blockSuffix?: string) => string;
                e: (element?: string) => string;
                m: (modifier?: string) => string;
                be: (blockSuffix?: string, element?: string) => string;
                em: (element?: string, modifier?: string) => string;
                bm: (blockSuffix?: string, modifier?: string) => string;
                bem: (blockSuffix?: string, element?: string, modifier?: string) => string;
                is: (name: string, state?: boolean) => string;
            };
            nsTextarea: {
                namespace: import("vue").ComputedRef<string>;
                b: (blockSuffix?: string) => string;
                e: (element?: string) => string;
                m: (modifier?: string) => string;
                be: (blockSuffix?: string, element?: string) => string;
                em: (element?: string, modifier?: string) => string;
                bm: (blockSuffix?: string, modifier?: string) => string;
                bem: (blockSuffix?: string, element?: string, modifier?: string) => string;
                is: (name: string, state?: boolean) => string;
            };
        }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {
            "update:modelValue": (value: string) => boolean;
            input: (value: string) => boolean;
            change: (value: string) => boolean;
            focus: (evt: FocusEvent) => boolean;
            blur: (evt: FocusEvent) => boolean;
            clear: () => boolean;
            mouseleave: (evt: MouseEvent) => boolean;
            mouseenter: (evt: MouseEvent) => boolean;
            keydown: (evt: KeyboardEvent) => boolean;
            compositionstart: (evt: CompositionEvent) => boolean;
            compositionupdate: (evt: CompositionEvent) => boolean;
            compositionend: (evt: CompositionEvent) => boolean;
        }, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
            readonly size: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, never, false, "small" | "large" | "default", never>;
            readonly disabled: BooleanConstructor;
            readonly modelValue: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string | number>, "", unknown, unknown, unknown>;
            readonly type: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "text", unknown, unknown, unknown>;
            readonly resize: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, "none" | "both" | "horizontal" | "vertical", unknown>;
            readonly autosize: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<boolean | {
                minRows?: number;
                maxRows?: number;
            }>, false, unknown, unknown, unknown>;
            readonly autocomplete: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "off", unknown, unknown, unknown>;
            readonly placeholder: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, unknown, unknown>;
            readonly form: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, unknown, unknown>;
            readonly readonly: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly clearable: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly showPassword: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly showWordLimit: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, false, unknown, unknown, unknown>;
            readonly suffixIcon: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string | import("vue").Component<any, any, any, import("vue").ComputedOptions, import("vue").MethodOptions>>, "", unknown, unknown, unknown>;
            readonly prefixIcon: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<string | import("vue").Component<any, any, any, import("vue").ComputedOptions, import("vue").MethodOptions>>, "", unknown, unknown, unknown>;
            readonly label: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, unknown, unknown>;
            readonly tabindex: import("element-plus/es/utils/props").BuildPropReturn<readonly [NumberConstructor, StringConstructor], unknown, unknown, unknown, unknown>;
            readonly validateEvent: import("element-plus/es/utils/props").BuildPropReturn<BooleanConstructor, true, unknown, unknown, unknown>;
            readonly inputStyle: import("element-plus/es/utils/props").BuildPropReturn<import("element-plus/es/utils/props").PropWrapper<import("element-plus/es/utils/types").StyleValue>, () => import("element-plus/es/utils/types").Mutable<{}>, unknown, unknown, unknown>;
        }>> & {
            onChange?: (value: string) => any;
            onMouseenter?: (evt: MouseEvent) => any;
            onMouseleave?: (evt: MouseEvent) => any;
            onKeydown?: (evt: KeyboardEvent) => any;
            onFocus?: (evt: FocusEvent) => any;
            onBlur?: (evt: FocusEvent) => any;
            onInput?: (value: string) => any;
            "onUpdate:modelValue"?: (value: string) => any;
            onCompositionend?: (evt: CompositionEvent) => any;
            onCompositionstart?: (evt: CompositionEvent) => any;
            onCompositionupdate?: (evt: CompositionEvent) => any;
            onClear?: () => any;
        }, {
            type: string;
            size: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "small" | "large" | "default", never>;
            disabled: boolean;
            modelValue: import("element-plus/es/utils/props").BuildPropType<import("element-plus/es/utils/props").PropWrapper<string | number>, unknown, unknown>;
            label: string;
            form: string;
            resize: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "none" | "both" | "horizontal" | "vertical", unknown>;
            autosize: boolean | {
                minRows?: number;
                maxRows?: number;
            };
            autocomplete: string;
            placeholder: string;
            readonly: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
            clearable: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
            showPassword: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
            showWordLimit: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
            suffixIcon: import("element-plus/es/utils/props").BuildPropType<import("element-plus/es/utils/props").PropWrapper<string | import("vue").Component<any, any, any, import("vue").ComputedOptions, import("vue").MethodOptions>>, unknown, unknown>;
            prefixIcon: import("element-plus/es/utils/props").BuildPropType<import("element-plus/es/utils/props").PropWrapper<string | import("vue").Component<any, any, any, import("vue").ComputedOptions, import("vue").MethodOptions>>, unknown, unknown>;
            tabindex: import("element-plus/es/utils/props").BuildPropType<readonly [NumberConstructor, StringConstructor], unknown, unknown>;
            validateEvent: import("element-plus/es/utils/props").BuildPropType<BooleanConstructor, unknown, unknown>;
            inputStyle: import("element-plus/es/utils/types").StyleValue;
        }>> & Record<string, any>>;
        isNew: import("vue").ComputedRef<boolean>;
        onClick: () => void;
        onInput: (name: string) => void;
        onBlur: () => void;
        onFocus: () => void;
        focus: () => void;
        onCheck: () => void;
        onClose: () => void;
        onDelete: () => void;
        onSelect: (value: Tag) => void;
        isDisabled: (key: string) => boolean;
        fetchSuggestions: (queryString: string, callback: (data: Tag[]) => void) => Promise<void>;
    }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("input" | "close" | "click" | "update:model-value" | "check" | "blur" | "focus" | "delete" | "keyup.enter")[], "input" | "close" | "click" | "update:model-value" | "check" | "blur" | "focus" | "delete" | "keyup.enter", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
        modelValue: {
            type: PropType<Tag>;
        };
        placeholder: {
            type: StringConstructor;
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
        onClose?: (...args: any[]) => any;
        onDelete?: (...args: any[]) => any;
        onClick?: (...args: any[]) => any;
        "onUpdate:model-value"?: (...args: any[]) => any;
        onFocus?: (...args: any[]) => any;
        onBlur?: (...args: any[]) => any;
        onInput?: (...args: any[]) => any;
        "onKeyup.enter"?: (...args: any[]) => any;
        onCheck?: (...args: any[]) => any;
    }, {
        disabled: boolean;
        size: BasicSize;
    }>>;
    selectedValue: import("vue").Ref<{
        [x: string]: any;
        isEdit?: boolean;
        name?: string;
        color?: string;
        col?: string;
        _id?: string;
        tags?: {
            [x: string]: any;
            name?: string;
            color?: string;
            col?: string;
            _id?: string;
            tags?: any[];
        }[];
    }[]>;
    addButtonTooltip: import("vue").ComputedRef<string>;
    onFocus: (index: number, ev?: Event) => void;
    onBlur: (index: number, ev?: Event) => void;
    onAdd: () => void;
    onEdit: (index: number, ev?: Event) => void;
    onDelete: (index: number, ev?: Event) => void;
    onCheck: (index: number, value?: Tag, ev?: Event) => void;
    onClose: (index: number, ev?: Event) => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("update:model-value" | "change")[], "update:model-value" | "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    modelValue: {
        type: PropType<Tag[]>;
        default: () => any[];
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    "onUpdate:model-value"?: (...args: any[]) => any;
    onChange?: (...args: any[]) => any;
}, {
    disabled: boolean;
    modelValue: Tag[];
}>;
export default _default;
