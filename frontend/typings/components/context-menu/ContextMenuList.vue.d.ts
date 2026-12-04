import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    items: {
        type: PropType<ContextMenuItem[]>;
        default: () => any[];
    };
}, {
    onClick: (item: ContextMenuItem) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    items: {
        type: PropType<ContextMenuItem[]>;
        default: () => any[];
    };
}>>, {
    items: ContextMenuItem[];
}>;
export default _default;
