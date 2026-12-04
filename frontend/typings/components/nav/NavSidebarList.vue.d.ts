import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    activeKey: {
        type: StringConstructor;
    };
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
}, {
    onSelect: (id: string) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "select"[], "select", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    activeKey: {
        type: StringConstructor;
    };
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
}>> & {
    onSelect?: (...args: any[]) => any;
}, {
    items: NavItem<any>[];
}>;
export default _default;
