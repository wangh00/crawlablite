declare const _default: import("vue").DefineComponent<{}, {
    t: (path: string, args?: any) => string;
    nsDc: string;
    store: import("vuex").Store<any>;
    dataCollectionState: DataCollectionStoreState;
    keys: import("vue").Ref<string[]>;
    dialogVisible: import("vue").ComputedRef<boolean>;
    onDialogClose: () => void;
    onDialogConfirm: () => Promise<void>;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
