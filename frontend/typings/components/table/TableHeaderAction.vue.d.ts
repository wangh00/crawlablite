declare const _default: import("vue").DefineComponent<{
    tooltip: {
        type: (ObjectConstructor | StringConstructor)[];
        required: false;
    };
    isHtml: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    icon: {
        type: (StringConstructor | ArrayConstructor)[];
        required: true;
    };
    status: {
        type: ObjectConstructor;
        required: false;
        default: () => {
            active: boolean;
            focused: boolean;
        };
    };
}, {
    classes: import("vue").ComputedRef<string[]>;
    onClick: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    tooltip: {
        type: (ObjectConstructor | StringConstructor)[];
        required: false;
    };
    isHtml: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    icon: {
        type: (StringConstructor | ArrayConstructor)[];
        required: true;
    };
    status: {
        type: ObjectConstructor;
        required: false;
        default: () => {
            active: boolean;
            focused: boolean;
        };
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    status: Record<string, any>;
    isHtml: boolean;
}>;
export default _default;
