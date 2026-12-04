import { PropType } from 'vue';
import { Editor } from 'codemirror';
import 'codemirror/mode/meta';
import '@/utils/codemirror';
declare const _default: import("vue").DefineComponent<{
    content: {
        type: StringConstructor;
        required: true;
        default: string;
    };
    activeNavItem: {
        type: PropType<FileNavItem>;
        required: false;
    };
    navItems: {
        type: PropType<FileNavItem[]>;
        required: true;
        default: () => any[];
    };
    defaultExpandedKeys: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
}, {
    fileEditor: import("vue").Ref<HTMLDivElement>;
    codeMirrorEditor: import("vue").Ref<HTMLDivElement>;
    tabs: import("vue").Ref<{
        id?: string;
        is_dir?: boolean;
        path?: string;
        name?: string;
        extension?: string;
        children?: any[];
    }[]>;
    activeFileItem: import("vue").ComputedRef<FileNavItem>;
    fileSearchString: import("vue").Ref<string>;
    navMenuCollapsed: import("vue").Ref<boolean>;
    styleRef: import("vue").Ref<HTMLDivElement>;
    codeMirrorTemplate: import("vue").Ref<HTMLDivElement>;
    showSettings: import("vue").Ref<boolean>;
    showCodeMirrorEditor: import("vue").ComputedRef<boolean>;
    navTabs: import("vue").Ref<import("vue").DefineComponent<{
        activeTab: {
            type: ObjectConstructor;
            required: false;
        };
        tabs: {
            type: ArrayConstructor;
            required: true;
            default: () => any[];
        };
        style: {
            type: ObjectConstructor;
            required: false;
            default: () => {};
        };
    }, {
        activeContextMenuItem: import("vue").Ref<FileNavItem>;
        navTabs: import("vue").Ref<HTMLDivElement>;
        navTabsWidth: import("vue").Ref<number>;
        navTabsOverflowWidth: import("vue").Ref<number>;
        showMoreVisible: import("vue").ComputedRef<boolean>;
        contextMenuClicking: import("vue").Ref<boolean>;
        getTitle: (item: FileNavItem) => string;
        onClick: (item: FileNavItem) => void;
        onClose: (item: FileNavItem) => void;
        onCloseOthers: (item: FileNavItem) => void;
        onCloseAll: () => void;
        onDragEnd: (items: FileNavItem[]) => void;
        onContextMenuShow: (item: FileNavItem) => void;
        onContextMenuHide: () => void;
        isShowContextMenu: (item: FileNavItem) => boolean;
    }, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("tab-click" | "tab-close" | "tab-close-others" | "tab-close-all" | "tab-dragend" | "show-more")[], "tab-click" | "tab-close" | "tab-close-others" | "tab-close-all" | "tab-dragend" | "show-more", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
        activeTab: {
            type: ObjectConstructor;
            required: false;
        };
        tabs: {
            type: ArrayConstructor;
            required: true;
            default: () => any[];
        };
        style: {
            type: ObjectConstructor;
            required: false;
            default: () => {};
        };
    }>> & {
        "onTab-click"?: (...args: any[]) => any;
        "onTab-close"?: (...args: any[]) => any;
        "onTab-close-others"?: (...args: any[]) => any;
        "onTab-close-all"?: (...args: any[]) => any;
        "onTab-dragend"?: (...args: any[]) => any;
        "onShow-more"?: (...args: any[]) => any;
    }, {
        style: Record<string, any>;
        tabs: unknown[];
    }>>;
    showMoreContextMenuVisible: import("vue").Ref<boolean>;
    languageMime: import("vue").ComputedRef<string>;
    options: import("vue").ComputedRef<FileEditorConfiguration>;
    style: import("vue").Ref<{
        backgroundColor?: string;
        color?: string;
        height?: string;
        backgroundColorGutters?: string;
    }>;
    files: import("vue").ComputedRef<FileNavItem[]>;
    extraStyle: import("vue").ComputedRef<string>;
    onNavItemClick: (item: FileNavItem) => void;
    onNavItemDbClick: (item: FileNavItem) => void;
    onNavItemDrop: (draggingItem: FileNavItem, dropItem: FileNavItem) => void;
    onContextMenuNewFile: (item: FileNavItem, name: string) => void;
    onContextMenuNewDirectory: (item: FileNavItem, name: string) => void;
    onContextMenuRename: (item: FileNavItem, name: string) => void;
    onContextMenuClone: (item: FileNavItem, name: string) => void;
    onContextMenuDelete: (item: FileNavItem) => void;
    onContentChange: (cm: Editor) => void;
    onTabClick: (tab: FileNavItem) => void;
    onTabClose: (tab: FileNavItem) => void;
    onTabCloseOthers: (tab: FileNavItem) => void;
    onTabCloseAll: () => void;
    onTabDragEnd: (newTabs: FileNavItem[]) => void;
    onToggleNavMenu: () => void;
    onShowMoreShow: () => void;
    onShowMoreHide: () => void;
    onClickShowMoreContextMenuItem: (tab: FileNavItem) => void;
    updateTabs: (item?: FileNavItem) => void;
    updateEditorContent: () => void;
    updateContentCache: (tab: FileNavItem, content: string) => void;
    onDropFiles: (files: InputFile[]) => void;
    onFileSearch: () => void;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("content-change" | "tab-click" | "node-click" | "node-db-click" | "node-drop" | "save-file" | "ctx-menu-new-file" | "ctx-menu-new-directory" | "ctx-menu-rename" | "ctx-menu-clone" | "ctx-menu-delete" | "drop-files")[], "content-change" | "tab-click" | "node-click" | "node-db-click" | "node-drop" | "save-file" | "ctx-menu-new-file" | "ctx-menu-new-directory" | "ctx-menu-rename" | "ctx-menu-clone" | "ctx-menu-delete" | "drop-files", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    content: {
        type: StringConstructor;
        required: true;
        default: string;
    };
    activeNavItem: {
        type: PropType<FileNavItem>;
        required: false;
    };
    navItems: {
        type: PropType<FileNavItem[]>;
        required: true;
        default: () => any[];
    };
    defaultExpandedKeys: {
        type: PropType<string[]>;
        required: false;
        default: () => any[];
    };
}>> & {
    "onContent-change"?: (...args: any[]) => any;
    "onTab-click"?: (...args: any[]) => any;
    "onNode-click"?: (...args: any[]) => any;
    "onNode-db-click"?: (...args: any[]) => any;
    "onNode-drop"?: (...args: any[]) => any;
    "onSave-file"?: (...args: any[]) => any;
    "onCtx-menu-new-file"?: (...args: any[]) => any;
    "onCtx-menu-new-directory"?: (...args: any[]) => any;
    "onCtx-menu-rename"?: (...args: any[]) => any;
    "onCtx-menu-clone"?: (...args: any[]) => any;
    "onCtx-menu-delete"?: (...args: any[]) => any;
    "onDrop-files"?: (...args: any[]) => any;
}, {
    content: string;
    navItems: FileNavItem[];
    defaultExpandedKeys: string[];
}>;
export default _default;
