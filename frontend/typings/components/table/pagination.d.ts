import { SetupContext } from 'vue';
declare const usePagination: (props: TableProps, ctx: SetupContext) => {
    onCurrentChange: (page: number) => void;
    onSizeChange: (size: number) => void;
};
export default usePagination;
