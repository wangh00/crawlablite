declare const _default: import("vue").DefineComponent<{}, {
    TASK_MODE_SELECTED_NODES: string;
    TASK_MODE_SELECTED_NODE_TAGS: string;
    visible: import("vue").ComputedRef<boolean>;
    title: import("vue").ComputedRef<string>;
    formRef: import("vue").Ref<any>;
    options: import("vue").Ref<SpiderRunOptions>;
    modeOptions: SelectOption[];
    allNodeSelectOptions: import("vue").ComputedRef<SelectOption[]>;
    allNodeTags: import("vue").ComputedRef<string[]>;
    priorityOptions: SelectOption[];
    onClose: () => void;
    onConfirm: () => Promise<void>;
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
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
