import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    activeKey: {
        type: StringConstructor;
        default: string;
    };
    collapsed: {
        type: BooleanConstructor;
        default: boolean;
    };
    toggle: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    onSelect: (index: string) => void;
    onToggle: () => void;
    getClassName: (item: NavItem) => string;
    t: {
        (key: string | number): string;
        (key: string | number, plural: number, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, defaultMsg: string, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], plural: number): string;
        (key: string | number, list: unknown[], defaultMsg: string): string;
        (key: string | number, named: Record<string, unknown>, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, named: Record<string, unknown>, plural: number): string;
        (key: string | number, named: Record<string, unknown>, defaultMsg: string): string;
    };
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("select" | "toggle")[], "select" | "toggle", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    items: {
        type: PropType<NavItem<any>[]>;
        default: () => any[];
    };
    activeKey: {
        type: StringConstructor;
        default: string;
    };
    collapsed: {
        type: BooleanConstructor;
        default: boolean;
    };
    toggle: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onSelect?: (...args: any[]) => any;
    onToggle?: (...args: any[]) => any;
}, {
    items: NavItem<any>[];
    collapsed: boolean;
    activeKey: string;
    toggle: boolean;
}>;
export default _default;
