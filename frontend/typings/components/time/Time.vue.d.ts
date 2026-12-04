import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    time: {
        type: PropType<string | Date>;
        required: false;
        default: () => Date;
    };
    ago: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    format: {
        type: StringConstructor;
        required: false;
        default: string;
    };
}, {
    label: import("vue").ComputedRef<string>;
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    time: {
        type: PropType<string | Date>;
        required: false;
        default: () => Date;
    };
    ago: {
        type: BooleanConstructor;
        required: false;
        default: boolean;
    };
    format: {
        type: StringConstructor;
        required: false;
        default: string;
    };
}>>, {
    time: string | Date;
    format: string;
    ago: boolean;
}>;
export default _default;
