declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
    };
    names: {
        type: ArrayConstructor;
        default: () => any[];
    };
    nodes: {
        type: ArrayConstructor;
        default: () => any[];
    };
    loading: {
        type: BooleanConstructor;
    };
}, {
    mode: import("vue").Ref<string>;
    upgrade: import("vue").Ref<boolean>;
    nodeIds: import("vue").Ref<any[]>;
    onConfirm: () => void;
    onClose: () => void;
    t: (path: string, args?: any) => string;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("confirm" | "close")[], "confirm" | "close", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
    };
    names: {
        type: ArrayConstructor;
        default: () => any[];
    };
    nodes: {
        type: ArrayConstructor;
        default: () => any[];
    };
    loading: {
        type: BooleanConstructor;
    };
}>> & {
    onClose?: (...args: any[]) => any;
    onConfirm?: (...args: any[]) => any;
}, {
    loading: boolean;
    visible: boolean;
    names: unknown[];
    nodes: unknown[];
}>;
export default _default;
