import { PropType } from 'vue';
declare const _default: import("vue").DefineComponent<{
    column: {
        type: PropType<TableColumn<any>>;
        required: false;
    };
    searchString: {
        type: StringConstructor;
        required: false;
    };
    conditions: {
        type: PropType<FilterConditionData[]>;
        required: false;
        default: () => any[];
    };
}, {
    internalSearchString: import("vue").Ref<string>;
    internalConditions: import("vue").Ref<{
        key?: string;
        op?: string;
        value?: any;
    }[]>;
    internalItems: import("vue").Ref<string[]>;
    filteredItems: import("vue").ComputedRef<SelectOption[]>;
    onAddCondition: () => void;
    onConditionsChange: (newConditions: FilterConditionData[]) => void;
    onItemsChange: (newItems: string[]) => void;
    onSearch: (value?: string) => void;
    onClear: () => void;
    onEnter: () => void;
    Search: import("vue").DefineComponent<{}, {}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, import("vue").EmitsOptions, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<{}>, {}>;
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
}, unknown, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, ("change" | "clear" | "enter")[], "clear" | "change" | "enter", import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{
    column: {
        type: PropType<TableColumn<any>>;
        required: false;
    };
    searchString: {
        type: StringConstructor;
        required: false;
    };
    conditions: {
        type: PropType<FilterConditionData[]>;
        required: false;
        default: () => any[];
    };
}>> & {
    onChange?: (...args: any[]) => any;
    onClear?: (...args: any[]) => any;
    onEnter?: (...args: any[]) => any;
}, {
    conditions: FilterConditionData[];
}>;
export default _default;
