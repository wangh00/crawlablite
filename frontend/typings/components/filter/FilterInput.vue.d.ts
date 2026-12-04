declare const _default: import("vue").DefineComponent<{
    label: {
        type: StringConstructor;
    };
    placeholder: {
        type: StringConstructor;
    };
}, {
    internalModelValue: import("vue").Ref<any>;
    onChange: import("vue-debounce").DebounceInstance<[value: any]>;
    onClear: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    label: {
        type: StringConstructor;
    };
    placeholder: {
        type: StringConstructor;
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {}>;
export default _default;
