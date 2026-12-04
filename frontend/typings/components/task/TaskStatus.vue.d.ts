import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    status: {
        type: PropType<any>;
        required: false;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    error: {
        type: StringConstructor;
        required: false;
    };
}, {
    data: import("vue").ComputedRef<TagProps>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    status: {
        type: PropType<any>;
        required: false;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    error: {
        type: StringConstructor;
        required: false;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    size: BasicSize;
}>;
export default _default;
