export declare const contextMenuDefaultProps: {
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
};
export declare const contextMenuDefaultEmits: string[];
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
}, {
    onClickOutside: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, string[], string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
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
}>> & {
    [x: string & `on${string}`]: (...args: any[]) => any;
}, {
    visible: boolean;
    placement: string;
    clicking: boolean;
}>;
export default _default;
