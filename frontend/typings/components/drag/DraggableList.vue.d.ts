declare const _default: import("vue").DefineComponent<{
    items: {
        type: ArrayConstructor;
        required: true;
    };
    itemKey: {
        type: StringConstructor;
        default: string;
    };
}, {
    orderedItems: import("vue").ComputedRef<DraggableItemData[]>;
    onTabDragStart: (item: DraggableItemData) => void;
    onTabDragEnd: () => void;
    onTabDragEnter: (item: DraggableItemData) => void;
    onTabDragLeave: (item: DraggableItemData) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "d-end"[], "d-end", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    items: {
        type: ArrayConstructor;
        required: true;
    };
    itemKey: {
        type: StringConstructor;
        default: string;
    };
}>> & {
    "onD-end"?: (...args: any[]) => any;
}, {
    itemKey: string;
}>;
export default _default;
