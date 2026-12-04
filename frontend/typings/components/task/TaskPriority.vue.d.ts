import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    priority: {
        type: NumberConstructor;
        required: false;
        default: number;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
}, {
    data: import("vue").ComputedRef<TagProps>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    priority: {
        type: NumberConstructor;
        required: false;
        default: number;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    priority: number;
    size: BasicSize;
}>;
export default _default;
