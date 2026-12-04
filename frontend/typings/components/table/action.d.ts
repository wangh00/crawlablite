import { Ref, SetupContext } from 'vue';
declare const useAction: (props: TableProps, ctx: SetupContext, table: Ref, actionFunctions?: ListLayoutActionFunctions) => {
    selection: Ref<TableAnyRowData[]>;
    onSelectionChange: (value: TableData<TableAnyRowData>) => void;
    onAdd: () => void;
    onEdit: () => Promise<void>;
    onDelete: () => Promise<void>;
    onExport: () => void;
    clearSelection: () => void;
};
export default useAction;
