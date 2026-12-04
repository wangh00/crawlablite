declare const _default: import("vue").DefineComponent<{}, {
    items: import("vue").Ref<{
        id: string;
        title?: string;
        subtitle?: string;
        data?: any;
        icon?: string | string[];
        tooltip?: string;
        emphasis?: boolean;
        style?: any;
        disabled?: boolean;
        label?: string;
        value?: any;
        children?: any[];
    }[]>;
    activeKey: import("vue").Ref<string>;
    activeItem: import("vue").Ref<{
        id: string;
        title?: string;
        subtitle?: string;
        data?: any;
        icon?: string | string[];
        tooltip?: string;
        emphasis?: boolean;
        style?: any;
        disabled?: boolean;
        label?: string;
        value?: any;
        children?: any[];
    }>;
    defaultCheckedKeys: import("vue").Ref<string[]>;
    onSelect: (item: NavItem) => void;
    onCheck: (item: NavItem, checked: boolean, items: NavItem[]) => void;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
