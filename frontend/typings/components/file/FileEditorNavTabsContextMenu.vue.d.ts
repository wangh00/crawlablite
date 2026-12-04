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
    items: readonly {
        readonly title: string;
        readonly icon?: string | readonly string[];
        readonly action?: () => void;
        readonly className?: string;
    }[];
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("close" | "hide" | "close-others" | "close-all")[], "close" | "hide" | "close-others" | "close-all", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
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
    onClose?: (...args: any[]) => any;
    onHide?: (...args: any[]) => any;
    "onClose-others"?: (...args: any[]) => any;
    "onClose-all"?: (...args: any[]) => any;
}, {
    visible: boolean;
    placement: string;
    clicking: boolean;
}>;
export default _default;
