import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    column: {
        type: PropType<TableColumn<any>>;
        required: true;
    };
    row: {
        type: ObjectConstructor;
        required: true;
    };
    rowIndex: {
        type: NumberConstructor;
        required: true;
    };
}, () => import("vue").VNode<import("vue").RendererNode, import("vue").RendererElement, {
    [key: string]: any;
}>, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    column: {
        type: PropType<TableColumn<any>>;
        required: true;
    };
    row: {
        type: ObjectConstructor;
        required: true;
    };
    rowIndex: {
        type: NumberConstructor;
        required: true;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {}>;
export default _default;
