declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    placement: {
        type: StringConstructor;
        default: string;
    };
    clicking: {
        type: BooleanConstructor;
        default: boolean;
    };
    tabs: {
        type: ArrayConstructor;
        default: () => any[];
    };
}, {
    items: import("vue").ComputedRef<ContextMenuItem[]>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "tab-click"[], "tab-click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    placement: {
        type: StringConstructor;
        default: string;
    };
    clicking: {
        type: BooleanConstructor;
        default: boolean;
    };
    tabs: {
        type: ArrayConstructor;
        default: () => any[];
    };
}>> & {
    "onTab-click"?: (...args: any[]) => any;
}, {
    visible: boolean;
    placement: string;
    clicking: boolean;
    tabs: unknown[];
}>;
export default _default;
