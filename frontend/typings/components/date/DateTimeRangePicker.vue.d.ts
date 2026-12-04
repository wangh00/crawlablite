declare const _default: import("vue").DefineComponent<{
    className: {
        type: StringConstructor;
    };
    type: {
        type: import("vue").PropType<RangePickerType>;
        default: string;
    };
    modelValue: {
        type: import("vue").PropType<RangeItem>;
    };
    options: {
        type: import("vue").PropType<RangeItemOption[]>;
        default: () => any[];
    };
}, {
    optionItems: import("vue").ComputedRef<RangeItemOption[]>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    className: {
        type: StringConstructor;
    };
    type: {
        type: import("vue").PropType<RangePickerType>;
        default: string;
    };
    modelValue: {
        type: import("vue").PropType<RangeItem>;
    };
    options: {
        type: import("vue").PropType<RangeItemOption[]>;
        default: () => any[];
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    type: RangePickerType;
    options: RangeItemOption[];
}>;
export default _default;
