import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    tags: {
        type: PropType<Tag[]>;
        default: () => any[];
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
}, {
    onClick: (tag: Tag) => void;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, "click"[], "click", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    tags: {
        type: PropType<Tag[]>;
        default: () => any[];
    };
    clickable: {
        type: BooleanConstructor;
        default: boolean;
    };
}>> & {
    onClick?: (...args: any[]) => any;
}, {
    clickable: boolean;
    tags: Tag[];
}>;
export default _default;
