declare const _default: import("vue").DefineComponent<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    placement: {
        type: StringConstructor;
        default: string;
    };
    clicking: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    items: import("vue").ComputedRef<ContextMenuItem[]>;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("hide" | "new-file" | "new-directory" | "rename" | "clone" | "delete")[], "hide" | "new-file" | "new-directory" | "rename" | "clone" | "delete", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    visible: {
        type: BooleanConstructor;
        default: boolean;
    };
    placement: {
        type: StringConstructor;
        default: string;
    };
    clicking: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onClone?: (...args: any[]) => any;
    onDelete?: (...args: any[]) => any;
    onHide?: (...args: any[]) => any;
    "onNew-file"?: (...args: any[]) => any;
    "onNew-directory"?: (...args: any[]) => any;
    onRename?: (...args: any[]) => any;
}, {
    visible: boolean;
    placement: string;
    clicking: boolean;
}>;
export default _default;
