declare const _default: import("vue").DefineComponent<{}, {
    activeKey: import("vue").Ref<string>;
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
    onSelect: (item: NavItem) => void;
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
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
