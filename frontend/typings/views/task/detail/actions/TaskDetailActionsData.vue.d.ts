declare const _default: import("vue").DefineComponent<{}, {
    get: <T = any, R = ResponseWithData<T>, PM = any>(url: string, params?: PM, opts?: import("axios").AxiosRequestConfig) => Promise<R>;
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
    ns: string;
    nsDc: string;
    store: import("vuex").Store<any>;
    taskState: TaskStoreState;
    dataCollectionState: DataCollectionStoreState;
    allSpiderDict: import("vue").ComputedRef<Map<string, BaseModel>>;
    spider: import("vue").ComputedRef<BaseModel>;
    colName: import("vue").Ref<string>;
    target: () => string;
    conditions: () => {
        key: string;
        op: string;
        value: string;
    }[];
    displayAllFields: import("vue").Ref<boolean>;
    onDisplayAllFieldsChange: (val: boolean) => void;
    inferFields: () => Promise<void>;
    onClickInferDataFieldsTypes: () => Promise<void>;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
