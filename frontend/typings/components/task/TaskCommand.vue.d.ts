import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    task: {
        type: PropType<Task>;
        required: true;
    };
    spider: {
        type: PropType<Spider>;
        default: () => {};
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
}, {
    data: import("vue").ComputedRef<TagProps>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    task: {
        type: PropType<Task>;
        required: true;
    };
    spider: {
        type: PropType<Spider>;
        default: () => {};
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    spider: {};
    size: BasicSize;
}>;
export default _default;
