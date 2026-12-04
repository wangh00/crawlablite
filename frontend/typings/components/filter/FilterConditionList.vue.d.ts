declare const _default: import("vue").DefineComponent<{
    conditions: {
        type: ArrayConstructor;
        required: false;
        default: () => any[];
    };
}, {
    onChange: (index: number, condition: FilterConditionData) => void;
    onDelete: (index: number) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    conditions: {
        type: ArrayConstructor;
        required: false;
        default: () => any[];
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    conditions: unknown[];
}>;
export default _default;
