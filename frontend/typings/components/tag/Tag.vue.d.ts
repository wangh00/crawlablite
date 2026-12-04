import { PropType } from 'vue';
export declare const tagProps: {
    label: {
        type: StringConstructor;
    };
    tooltip: {
        type: StringConstructor;
    };
    type: {
        type: PropType<BasicType>;
    };
    color: {
        type: PropType<string>;
    };
    backgroundColor: {
        type: PropType<string>;
    };
    borderColor: {
        type: PropType<string>;
    };
    icon: {
        type: PropType<string | string[]>;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    width: {
        type: StringConstructor;
    };
    effect: {
        type: PropType<BasicEffect>;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    closable: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    tag: {
        type: PropType<Tag>;
    };
    className: {
        type: StringConstructor;
    };
};
declare const _default: import("vue").DefineComponent<{
    label: {
        type: StringConstructor;
    };
    tooltip: {
        type: StringConstructor;
    };
    type: {
        type: PropType<BasicType>;
    };
    color: {
        type: PropType<string>;
    };
    backgroundColor: {
        type: PropType<string>;
    };
    borderColor: {
        type: PropType<string>;
    };
    icon: {
        type: PropType<string | string[]>;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    width: {
        type: StringConstructor;
    };
    effect: {
        type: PropType<BasicEffect>;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    closable: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    tag: {
        type: PropType<Tag>;
    };
    className: {
        type: StringConstructor;
    };
}, {
    tagRef: import("vue").Ref<import("element-plus/es/utils/types").SFCWithInstall<import("vue").DefineComponent<{
        readonly closable: BooleanConstructor;
        readonly type: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, "" | "info" | "success" | "warning" | "danger", unknown>;
        readonly hit: BooleanConstructor;
        readonly disableTransitions: BooleanConstructor;
        readonly color: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, unknown, unknown>;
        readonly size: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, "small" | "large" | "default", unknown>;
        readonly effect: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "light", unknown, "plain" | "light" | "dark", unknown>;
    }, {
        ns: {
            namespace: import("vue").ComputedRef<string>;
            b: (blockSuffix?: string) => string;
            e: (element?: string) => string;
            m: (modifier?: string) => string;
            be: (blockSuffix?: string, element?: string) => string;
            em: (element?: string, modifier?: string) => string;
            bm: (blockSuffix?: string, modifier?: string) => string;
            bem: (blockSuffix?: string, element?: string, modifier?: string) => string;
            is: (name: string, state?: boolean) => string;
        };
        classes: import("vue").ComputedRef<string[]>;
        handleClose: (event: MouseEvent) => void;
        handleClick: (event: MouseEvent) => void;
    }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {
        close: (evt: MouseEvent) => boolean;
        click: (evt: MouseEvent) => boolean;
    }, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
        readonly closable: BooleanConstructor;
        readonly type: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, "" | "info" | "success" | "warning" | "danger", unknown>;
        readonly hit: BooleanConstructor;
        readonly disableTransitions: BooleanConstructor;
        readonly color: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "", unknown, unknown, unknown>;
        readonly size: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, unknown, unknown, "small" | "large" | "default", unknown>;
        readonly effect: import("element-plus/es/utils/props").BuildPropReturn<StringConstructor, "light", unknown, "plain" | "light" | "dark", unknown>;
    }>> & {
        onClose?: (evt: MouseEvent) => any;
        onClick?: (evt: MouseEvent) => any;
    }, {
        type: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "" | "info" | "success" | "warning" | "danger", unknown>;
        size: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "small" | "large" | "default", unknown>;
        color: string;
        closable: boolean;
        effect: import("element-plus/es/utils/props").BuildPropType<StringConstructor, "plain" | "light" | "dark", unknown>;
        hit: boolean;
        disableTransitions: boolean;
    }>> & Record<string, any>>;
    onClick: (ev?: Event) => void;
    onClose: (ev?: Event) => void;
    cls: import("vue").ComputedRef<string[]>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("close" | "click" | "mouseenter" | "mouseleave")[], "close" | "click" | "mouseenter" | "mouseleave", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    label: {
        type: StringConstructor;
    };
    tooltip: {
        type: StringConstructor;
    };
    type: {
        type: PropType<BasicType>;
    };
    color: {
        type: PropType<string>;
    };
    backgroundColor: {
        type: PropType<string>;
    };
    borderColor: {
        type: PropType<string>;
    };
    icon: {
        type: PropType<string | string[]>;
    };
    size: {
        type: PropType<BasicSize>;
        default: string;
    };
    spinning: {
        type: BooleanConstructor;
        default: boolean;
    };
    width: {
        type: StringConstructor;
    };
    effect: {
        type: PropType<BasicEffect>;
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
    closable: {
        type: BooleanConstructor;
        default: boolean;
    };
    disabled: {
        type: BooleanConstructor;
        default: boolean;
    };
    tag: {
        type: PropType<Tag>;
    };
    className: {
        type: StringConstructor;
    };
}>> & {
    onClose?: (...args: any[]) => any;
    onClick?: (...args: any[]) => any;
    onMouseenter?: (...args: any[]) => any;
    onMouseleave?: (...args: any[]) => any;
}, {
    disabled: boolean;
    size: BasicSize;
    clickable: boolean;
    spinning: boolean;
    closable: boolean;
}>;
export default _default;
