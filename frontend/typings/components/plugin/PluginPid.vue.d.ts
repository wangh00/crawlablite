import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    status: {
        type: PropType<PluginStatus[]>;
        required: false;
        default: () => any[];
    };
}, {
    getType: (s: PluginStatus) => BasicType;
    statusWithPid: import("vue").ComputedRef<PluginStatus[]>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    status: {
        type: PropType<PluginStatus[]>;
        required: false;
        default: () => any[];
    };
}>>, {
    status: PluginStatus[];
}>;
export default _default;
