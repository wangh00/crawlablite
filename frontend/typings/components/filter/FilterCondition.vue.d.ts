export declare const defaultFilterCondition: FilterConditionData;
export declare const getDefaultFilterCondition: () => FilterConditionData;
export declare const conditionTypesOptions: SelectOption[];
export declare const conditionTypesMap: {
    [key: string]: string;
};
declare const _default: import("vue").DefineComponent<{
    condition: {
        type: ObjectConstructor;
        required: false;
    };
}, {
    FILTER_OP_NOT_SET: string;
    conditionTypesOptions: SelectOption[];
    isInvalidValue: import("vue").ComputedRef<boolean>;
    onTypeChange: (conditionType: string) => void;
    onValueChange: (conditionValue: string) => void;
    onDelete: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("change" | "delete")[], "change" | "delete", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    condition: {
        type: ObjectConstructor;
        required: false;
    };
}>> & {
    onDelete?: (...args: any[]) => any;
    onChange?: (...args: any[]) => any;
}, {}>;
export default _default;
