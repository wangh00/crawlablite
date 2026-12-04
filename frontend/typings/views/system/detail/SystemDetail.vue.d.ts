declare const _default: import("vue").DefineComponent<{}, {
    t: (path: string, args?: any) => string;
    ns: string;
    store: import("vuex").Store<any>;
    state: SystemStoreState;
    siteTitle: import("vue").Ref<{
        [x: string]: any;
        key: string;
        value: {
            [key: string]: any;
        };
        _id?: string;
        tags?: {
            [x: string]: any;
            name?: string;
            color?: string;
            col?: string;
            _id?: string;
            tags?: any[];
        }[];
    }>;
    onSiteTitleChange: () => void;
    onSave: () => Promise<void>;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
