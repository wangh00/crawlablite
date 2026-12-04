import { SetupContext } from 'vue';
declare const useData: (props: TableProps, ctx: SetupContext) => {
    tableData: import("vue").ComputedRef<TableData<TableAnyRowData>>;
};
export default useData;
