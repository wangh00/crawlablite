import {computed, onBeforeMount, onBeforeUnmount, onMounted, ref, Ref, SetupContext} from 'vue';
import {Table} from 'element-plus/lib/components/table/src/table/defaults';
import {cloneArray, plainClone} from '@/utils/object';
import useStore from '@/components/table/store';
import {getColumnWidth, getTableWidth} from '@/utils/table';
import {sendEvent} from '@/admin/umeng';

const useColumns = (props: TableProps, ctx: SetupContext, table: Ref<Table<any> | undefined>, wrapper: Ref<Element>, manualWidths?: Ref<Record<string, number>>) => {
  const {columns} = props;

  const {store} = useStore(props, ctx, table);

  const columnsTransferVisible = ref<boolean>(false);

  const internalSelectedColumnKeys = ref<string[]>([]);

  const columnsMap = computed<TableColumnsMap>(() => {
    const map = {} as TableColumnsMap;
    columns.forEach(c => {
      map[c.key] = c;
    });
    return map;
  });

  const columnsCtx = computed<TableColumnCtx[]>(() => {
    return table.value?.store.states.columns.value || [];
  });

  const columnCtxMap = computed<TableColumnCtxMap>(() => {
    const map = {} as TableColumnCtxMap;
    columnsCtx.value.forEach(c => {
      map[c.columnKey] = c;
    });
    return map;
  });

  const selectedColumns = computed<TableColumn[]>(() => {
    return internalSelectedColumnKeys.value.map(key => columnsMap.value[key]);
  });

  const defaultSelectedColumns = computed<TableColumn[]>(() => {
    return columns.filter(d => !d.defaultHidden);
  });

  const onShowColumnsTransfer = () => {
    columnsTransferVisible.value = true;

    sendEvent('click_table_columns_customize_show');
  };

  const onHideColumnsTransfer = () => {
    columnsTransferVisible.value = false;

    sendEvent('click_table_columns_customize_hide');
  };

  const isColumnsEqual = (columnKeys: string[]) => {
    const columnKeysSorted = cloneArray(columnKeys).sort().join(',');
    const internalSelectedColumnKeysSorted = cloneArray(internalSelectedColumnKeys.value).sort().join(',');
    return columnKeysSorted === internalSelectedColumnKeysSorted;
  };

  const updateColumns = (columnKeys?: string[]) => {
    if (!store.value) return;

    if (!columnKeys) {
      columnKeys = selectedColumns.value.map(d => d.key);
    }

    // selection column keys
    const selectionColumnKeys = columnsCtx.value.filter(d => d.type === 'selection').map(d => d.columnKey);

    // table width
    const tableWidth = getTableWidth(wrapper.value);

    // table width
    let tableFixedTotalWidth = 0;
    columns.map((d) => getColumnWidth(d) as number).filter(w => !!w).forEach((w: number) => {
      tableFixedTotalWidth += w;
    });

    // auto width
    const autoWidth = tableWidth ? (tableWidth - tableFixedTotalWidth - 40 - 12) : 0;

    // columns to update
    const columnsToUpdate = selectionColumnKeys.concat(columnKeys).map(key => {
      const columnCtx = columnCtxMap.value[key];
      const column = columnsMap.value[key];
      if (column && column.width === 'auto' && !props.fit && !manualWidths?.value[column.key]) {
        if (autoWidth) {
          columnCtx.width = autoWidth > 400 ? autoWidth : 400;
        }
      }
      return columnCtx;
    });

    // update columns
    if (isColumnsEqual(columnKeys)) {
      store.value?.commit('setColumns', columnsToUpdate);
      store.value?.updateColumns();
    }
    internalSelectedColumnKeys.value = columnKeys;

    // set table width to 100%
    // wrapper.value.querySelectorAll('.el-table__body').forEach((el: HTMLTableElement) => {
    //   el.setAttribute('style', 'width: 100%');
    // });
  };

  const onColumnsChange = (value: string[]) => {
    updateColumns(value);

    sendEvent('click_table_columns_customize_change');
  };

  const initColumns = () => {
    if (defaultSelectedColumns.value.length < columns.length) {
      internalSelectedColumnKeys.value = plainClone(defaultSelectedColumns.value.map(d => d.key));
    } else {
      internalSelectedColumnKeys.value = cloneArray(columns.map(d => d.key));
    }
  };

  onBeforeMount(() => {
    initColumns();
  });

  let observer: ResizeObserver | undefined;
  let frame: number | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let lastWidth = 0;
  onMounted(() => {
    timer = setTimeout(updateColumns, 0);
    if (typeof ResizeObserver === 'undefined' || !wrapper.value) return;
    observer = new ResizeObserver(entries => {
      const width = entries[0]?.contentRect.width || 0;
      if (width <= 0 || Math.abs(width - lastWidth) < .5) return;
      lastWidth = width;
      // A route transition/scrollbar can change the initial available width.
      // Recalculate default auto columns only; never undo a manual drag.
      if (Object.keys(manualWidths?.value || {}).length) return;
      if (frame !== undefined) cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        frame = undefined;
        if (!table.value || Object.keys(manualWidths?.value || {}).length) return;
        updateColumns();
        (table.value as any).doLayout?.();
      });
    });
    observer.observe(wrapper.value);
  });
  onBeforeUnmount(() => {
    observer?.disconnect();
    if (frame !== undefined) cancelAnimationFrame(frame);
    if (timer !== undefined) clearTimeout(timer);
  });

  return {
    internalSelectedColumnKeys,
    columnsMap,
    columnsTransferVisible,
    selectedColumns,
    onShowColumnsTransfer,
    onHideColumnsTransfer,
    onColumnsChange,
    refreshColumns: updateColumns,
  };
};

export default useColumns;
