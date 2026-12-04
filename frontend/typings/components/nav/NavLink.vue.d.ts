import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    path: {
        type: StringConstructor;
        default: string;
    };
    label: {
        type: (BooleanConstructor | StringConstructor | NumberConstructor)[];
        default: string;
    };
    icon: {
        type: PropType<Icon>;
        default: string;
    };
    external: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    onClick: () => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    path: {
        type: StringConstructor;
        default: string;
    };
    label: {
        type: (BooleanConstructor | StringConstructor | NumberConstructor)[];
        default: string;
    };
    icon: {
        type: PropType<Icon>;
        default: string;
    };
    external: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    label: string | number | boolean;
    icon: Icon;
    path: string;
    external: boolean;
}>;
export default _default;
