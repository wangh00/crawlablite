declare const _default: import("vue").DefineComponent<{
    readonly: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    TASK_MODE_SELECTED_NODES: string;
    TASK_MODE_SELECTED_NODE_TAGS: string;
    allNodeSelectOptions: import("vue").ComputedRef<SelectOption[]>;
    allNodeTags: import("vue").ComputedRef<string[]>;
    allNodeDict: import("vue").ComputedRef<Map<string, BaseModel>>;
    allSpiderSelectOptions: import("vue").ComputedRef<SelectOption[]>;
    getNodeName: (id: string) => string;
    getSpiderName: (id: string) => string;
    getModeName: (id: string) => string;
    cancellable: import("vue").ComputedRef<boolean>;
    onCancel: () => Promise<void>;
    noNodeId: import("vue").ComputedRef<boolean>;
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
    allSpiderDict: import("vue").ComputedRef<Map<string, BaseModel>>;
    batchFormFields: import("vue").ComputedRef<FormTableField[]>;
    id: import("vue").ComputedRef<string | string[]>;
    modeOptions: SelectOption[];
    modeOptionsDict: import("vue").ComputedRef<Map<string, SelectOption>>;
    priorityOptions: SelectOption[];
    getPriorityLabel: (priority: number) => string;
    getNewForm: DefaultFormFunc<{} | CNode> | DefaultFormFunc<{} | Project> | DefaultFormFunc<{} | Spider> | DefaultFormFunc<{} | Task> | DefaultFormFunc<{} | Tag> | DefaultFormFunc<{} | DataCollection> | DefaultFormFunc<{} | Schedule> | DefaultFormFunc<{} | User> | DefaultFormFunc<{} | Token> | DefaultFormFunc<{} | CPlugin> | DefaultFormFunc<{} | Git> | DefaultFormFunc<{} | NotificationSetting> | DefaultFormFunc<{} | DataSource> | DefaultFormFunc<{} | Environment>;
    getNewFormList: () => any[];
    form: import("vue").ComputedRef<BaseModel>;
    formRef: import("vue").Ref<any>;
    isSelectiveForm: import("vue").ComputedRef<boolean>;
    selectedFormFields: import("vue").ComputedRef<string[]>;
    formList: import("vue").ComputedRef<BaseModel[]>;
    isBatchForm: import("vue").ComputedRef<boolean>;
    validateForm: () => Promise<any>;
    resetForm: () => void;
    isFormItemDisabled: (prop: string) => boolean;
    activeDialogKey: import("vue").ComputedRef<DialogKey>;
    createEditDialogTabName: import("vue").ComputedRef<CreateEditTabName>;
    createEditDialogVisible: import("vue").ComputedRef<boolean>;
    allListSelectOptions: import("vue").ComputedRef<SelectOption[]>;
    allListSelectOptionsWithEmpty: import("vue").ComputedRef<SelectOption[]>;
    allDict: import("vue").ComputedRef<Map<string, BaseModel>>;
    allTags: import("vue").ComputedRef<string[]>;
    confirmDisabled: import("vue").ComputedRef<boolean>;
    confirmLoading: import("vue").ComputedRef<boolean>;
    setConfirmLoading: (value: boolean) => void;
    actionFunctions: CreateEditDialogActionFunctions;
    onAdd: (index: number) => void;
    onClone: (index: number) => void;
    onDelete: (index: number) => void;
    onFieldChange: (rowIndex: number, prop: string, value: any) => void;
    onFieldRegister: (rowIndex: number, prop: string, formRef: import("vue").Ref<any>) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    readonly: {
        type: BooleanConstructor;
        default: boolean;
    };
}>>, {
    readonly: boolean;
}>;
export default _default;
