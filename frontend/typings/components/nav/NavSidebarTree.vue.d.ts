import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    activeKey: {
        type: StringConstructor;
    };
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    showCheckbox: {
        type: BooleanConstructor;
        default: boolean;
    };
    defaultCheckedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandAll: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    treeRef: import("vue").Ref<any>;
    onNodeClick: (item: NavItem) => void;
    onCheckChange: (item: NavItem, checked: boolean) => void;
    getClass: (item: NavItem) => string | undefined;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("select" | "check")[], "select" | "check", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    activeKey: {
        type: StringConstructor;
    };
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    showCheckbox: {
        type: BooleanConstructor;
        default: boolean;
    };
    defaultCheckedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandedKeys: {
        type: PropType<string[]>;
        default: () => any[];
    };
    defaultExpandAll: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onCheck?: (...args: any[]) => any;
    onSelect?: (...args: any[]) => any;
}, {
    items: NavItem<any>[];
    defaultExpandedKeys: string[];
    defaultExpandAll: boolean;
    defaultCheckedKeys: string[];
    showCheckbox: boolean;
}>;
export default _default;
