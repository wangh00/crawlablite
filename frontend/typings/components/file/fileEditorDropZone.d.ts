declare const useFileEditorDropZone: () => {
    getRootProps: ({ onKeyDown, onFocus, onBlur, onClick, onDragEnter, onDragenter, onDragOver, onDragover, onDragLeave, onDragleave, onDrop, ...rest }?: {
        [key: string]: any;
    }) => {
        tabIndex?: number;
        onKeyDown: () => void;
        onFocus: () => void;
        onBlur: () => void;
        onClick: () => void;
        onDragenter: () => void;
        onDragover: () => void;
        onDragleave: () => void;
        onDrop: () => void;
        ref: import("vue").Ref<import("vue").RendererElement>;
    };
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
};
export default useFileEditorDropZone;
