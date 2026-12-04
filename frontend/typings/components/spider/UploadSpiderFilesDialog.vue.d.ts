import { FileWithPath } from 'file-selector';
declare const _default: import("vue").DefineComponent<{}, {
    fileUploadRef: import("vue").Ref<any>;
    mode: import("vue").ComputedRef<any>;
    files: import("vue").ComputedRef<FileWithPath[]>;
    fileUploadVisible: import("vue").ComputedRef<boolean>;
    confirmLoading: import("vue").Ref<boolean>;
    confirmDisabled: import("vue").ComputedRef<boolean>;
    onClickUpload: () => void;
    onUploadClose: () => void;
    onUploadConfirm: () => Promise<void>;
    onModeChange: (value: string) => void;
    onFilesChange: (fileList: FileWithPath[]) => void;
    getInputProps: ({ onChange, onClick, ...rest }?: {
        onChange?: () => void;
        onClick?: () => void;
    }) => {
        accept: string;
        multiple: boolean;
        style: string;
        type: string;
        onChange: () => void;
        onClick: () => void;
        autoComplete: string;
        tabIndex: number;
        ref: import("vue").Ref<import("vue").RendererElement>;
    };
    open: () => void;
    title: import("vue").ComputedRef<string>;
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
