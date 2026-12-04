import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    branchSelectOptions: {
        type: PropType<SelectOption[]>;
        default: () => any[];
    };
}, {
    onUrlChange: (url: string) => void;
    onCurrentBranchChange: (currentBranch: string) => void;
    gitBranchSelectOptions: import("vue").ComputedRef<SelectOption[]>;
    isCurrentBranchDisabled: import("vue").ComputedRef<boolean>;
    onUsernameChange: (username: string) => void;
    onPasswordChange: (password: string) => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "change"[], "change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    branchSelectOptions: {
        type: PropType<SelectOption[]>;
        default: () => any[];
    };
}>> & {
    onChange?: (...args: any[]) => any;
}, {
    branchSelectOptions: SelectOption[];
}>;
export default _default;
