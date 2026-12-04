import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    results: {
        type: NumberConstructor;
        required: false;
    };
    status: {
        type: PropType<any>;
        required: false;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    clickable: {
        type: BooleanConstructor;
    };
    onClick: {
        type: FunctionConstructor;
        default: () => void;
    };
}, {
    data: import("vue").ComputedRef<TagProps>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    results: {
        type: NumberConstructor;
        required: false;
    };
    status: {
        type: PropType<any>;
        required: false;
    };
    size: {
        type: PropType<BasicSize>;
        required: false;
        default: string;
    };
    clickable: {
        type: BooleanConstructor;
    };
    onClick: {
        type: FunctionConstructor;
        default: () => void;
    };
}>>, {
    onClick: Function;
    size: BasicSize;
    clickable: boolean;
}>;
export default _default;
