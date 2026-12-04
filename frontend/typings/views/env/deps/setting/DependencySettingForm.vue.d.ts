declare const _default: import("vue").DefineComponent<{
    form: {
        type: ObjectConstructor;
        default: () => void;
    };
}, {
    internalForm: import("vue").Ref<{}>;
    onChange: () => void;
    t: (path: string, args?: any) => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    form: {
        type: ObjectConstructor;
        default: () => void;
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    form: Record<string, any>;
}>;
export default _default;
