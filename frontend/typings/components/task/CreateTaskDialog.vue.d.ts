declare const _default: import("vue").DefineComponent<{
    title: {
        type: StringConstructor;
    };
    noBatch: {
        type: BooleanConstructor;
    };
}, {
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
    title: {
        type: StringConstructor;
    };
    noBatch: {
        type: BooleanConstructor;
    };
}>>, {
    noBatch: boolean;
}>;
export default _default;
