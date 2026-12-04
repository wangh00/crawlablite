import { SetupContext } from 'vue';
declare const useHeader: (props: TableProps, ctx: SetupContext) => {
    onHeaderChange: (column: TableColumn, sort: SortData, filter: FilterConditionData[]) => void;
};
export default useHeader;
