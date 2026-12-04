import { Ref, SetupContext } from 'vue';
import { Table } from 'element-plus/lib/components/table/src/table/defaults';
declare const useStore: (props: TableProps, ctx: SetupContext, table: Ref<Table<any> | undefined>) => {
    store: import("vue").ComputedRef<TableStore>;
};
export default useStore;
