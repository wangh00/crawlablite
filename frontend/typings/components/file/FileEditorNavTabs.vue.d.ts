declare const _default: import("vue").DefineComponent<{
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
}>;
export default _default;
