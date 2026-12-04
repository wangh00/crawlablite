import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    confirmFunc: {
        type: PropType<() => void>;
        default: () => void;
    };
    title: {
        type: StringConstructor;
        required: true;
    };
    content: {
        type: StringConstructor;
    };
}, {
    visible: import("vue").Ref<boolean>;
    confirmLoading: import("vue").Ref<boolean>;
    onCancel: () => void;
    onConfirm: () => Promise<void>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("confirm" | "cancel")[], "confirm" | "cancel", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    confirmFunc: {
        type: PropType<() => void>;
        default: () => void;
    };
    title: {
        type: StringConstructor;
        required: true;
    };
    content: {
        type: StringConstructor;
    };
}>> & {
    onConfirm?: (...args: any[]) => any;
    onCancel?: (...args: any[]) => any;
}, {
    confirmFunc: () => void;
}>;
export default _default;
