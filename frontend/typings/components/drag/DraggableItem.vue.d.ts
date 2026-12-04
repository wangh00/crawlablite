import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    item: {
        type: PropType<DraggableItemData>;
        required: true;
    };
    dragging: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    classes: import("vue").ComputedRef<any[]>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("d-start" | "d-end" | "d-enter" | "d-leave")[], "d-start" | "d-end" | "d-enter" | "d-leave", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    item: {
        type: PropType<DraggableItemData>;
        required: true;
    };
    dragging: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    "onD-start"?: (...args: any[]) => any;
    "onD-end"?: (...args: any[]) => any;
    "onD-enter"?: (...args: any[]) => any;
    "onD-leave"?: (...args: any[]) => any;
}, {
    dragging: boolean;
}>;
export default _default;
