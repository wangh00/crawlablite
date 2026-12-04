declare const _default: import("vue").DefineComponent<{
    name: {
        type: StringConstructor;
        required: true;
    };
    isDir: {
        type: BooleanConstructor;
        required: false;
    };
}, {
    html: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    name: {
        type: StringConstructor;
        required: true;
    };
    isDir: {
        type: BooleanConstructor;
        required: false;
    };
}>>, {
    isDir: boolean;
}>;
export default _default;
