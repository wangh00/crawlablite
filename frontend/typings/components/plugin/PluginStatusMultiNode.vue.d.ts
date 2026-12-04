import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    status: {
        type: PropType<PluginStatus[]>;
        required: false;
        default: () => any[];
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
}, {
    tags: import("vue").ComputedRef<TagProps[]>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    status: {
        type: PropType<PluginStatus[]>;
        required: false;
        default: () => any[];
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    status: PluginStatus[];
    size: BasicSize;
}>;
export default _default;
