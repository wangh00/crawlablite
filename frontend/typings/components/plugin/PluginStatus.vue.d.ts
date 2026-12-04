import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    status: {
        type: PropType<string>;
        required: false;
        default: () => any[];
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    error: {
        type: PropType<string>;
        required: false;
    };
}, {
    data: import("vue").ComputedRef<TagProps>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    status: {
        type: PropType<string>;
        required: false;
        default: () => any[];
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    error: {
        type: PropType<string>;
        required: false;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    status: string;
    size: BasicSize;
}>;
export default _default;
