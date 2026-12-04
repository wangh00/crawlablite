declare const _default: import("vue").DefineComponent<{
    collapsed: BooleanConstructor;
    minHeight: StringConstructor;
}, {
    navActions: import("vue").Ref<HTMLDivElement>;
    style: import("vue").ComputedRef<{
        minHeight: string;
    }>;
    classes: import("vue").ComputedRef<string[]>;
    getHeight: () => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    collapsed: BooleanConstructor;
    minHeight: StringConstructor;
}>>, {
    collapsed: boolean;
}>;
export default _default;
