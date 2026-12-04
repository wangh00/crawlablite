import { PropType } from 'vue';
export declare const rangePickerProps: {
    className: {
        type: StringConstructor;
    };
    type: {
        type: PropType<RangePickerType>;
        default: string;
    };
    modelValue: {
        type: PropType<RangeItem>;
    };
    options: {
        type: PropType<RangeItemOption[]>;
        default: () => any[];
    };
};
export declare const getRangeItemOption: (label: string, key: RangeItemKey, value: RangeItemValue) => RangeItemOption;
declare const _default: import("vue").DefineComponent<{
    className: {
        type: StringConstructor;
    };
    type: {
        type: PropType<RangePickerType>;
        default: string;
    };
    modelValue: {
        type: PropType<RangeItem>;
    };
    options: {
        type: PropType<RangeItemOption[]>;
        default: () => any[];
    };
}, {
    internalValue: import("vue").Ref<RangeItem>;
    internalRange: import("vue").Ref<DateRange>;
    onChange: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    className: {
        type: StringConstructor;
    };
    type: {
        type: PropType<RangePickerType>;
        default: string;
    };
    modelValue: {
        type: PropType<RangeItem>;
    };
    options: {
        type: PropType<RangeItemOption[]>;
        default: () => any[];
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    type: RangePickerType;
    options: RangeItemOption[];
}>;
export default _default;
