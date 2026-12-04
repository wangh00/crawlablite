import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    label: {
        type: StringConstructor;
    };
    placeholder: {
        type: StringConstructor;
    };
    filterable: {
        type: BooleanConstructor;
        default: boolean;
    };
    options: {
        type: PropType<SelectOption[]>;
    };
    optionsRemote: {
        type: PropType<FilterSelectOptionsRemote>;
    };
}, {
    internalModelValue: import("vue").Ref<any>;
    computedOptions: import("vue").ComputedRef<SelectOption[]>;
    onChange: (value: any) => void;
    onClear: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    label: {
        type: StringConstructor;
    };
    placeholder: {
        type: StringConstructor;
    };
    filterable: {
        type: BooleanConstructor;
        default: boolean;
    };
    options: {
        type: PropType<SelectOption[]>;
    };
    optionsRemote: {
        type: PropType<FilterSelectOptionsRemote>;
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    filterable: boolean;
}>;
export default _default;
