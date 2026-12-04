import { PropType } from 'vue';
import { ElUpload, UploadFile } from 'element-plus/lib/components/upload/src/upload.type';
declare const _default: import("vue").DefineComponent<{
    mode: {
        type: PropType<any>;
    };
    getInputProps: {
        type: PropType<() => void>;
    };
    open: {
        type: PropType<() => void>;
    };
}, {
    uploadRef: import("vue").Ref<ElUpload>;
    FILE_UPLOAD_MODE_FILES: string;
    FILE_UPLOAD_MODE_DIR: string;
    modeOptions: import("vue").ComputedRef<FileUploadModeOption[]>;
    internalMode: import("vue").Ref<string>;
    dirPath: import("vue").Ref<string>;
    onFileChange: (file: UploadFile, fileList: UploadFile[]) => void;
    clearFiles: () => void;
    onModeChange: (mode: string) => void;
    dirInfo: import("vue").Ref<FileUploadInfo>;
    setInfo: (info: FileUploadInfo) => void;
    resetInfo: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("mode-change" | "files-change")[], "mode-change" | "files-change", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    mode: {
        type: PropType<any>;
    };
    getInputProps: {
        type: PropType<() => void>;
    };
    open: {
        type: PropType<() => void>;
    };
}>> & {
    "onMode-change"?: (...args: any[]) => any;
    "onFiles-change"?: (...args: any[]) => any;
}, {}>;
export default _default;
