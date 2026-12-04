import {computed, nextTick, onBeforeUnmount, onMounted, ref, Ref, watch} from 'vue';

// Stable keys keep a native drag on the correct column. Unlike a blanket
// freeze, the adjacent column absorbs spare space so the table stays filled.
const MAX_WIDTH = 10000;
const positiveWidth = (value: unknown) => {
  const width = typeof value === 'number' ? value : Number.parseFloat(String(value));
  return Number.isFinite(width) && width > 0 ? width : undefined;
};

export const isColumnResizable = (column: TableColumn) => column.key !== 'actions' && column.resizable !== false;

export const minimumColumnWidth = (column?: TableColumn): number => {
  if (column?.key === 'actions') return positiveWidth(column.minWidth) || positiveWidth(column.width) || 96;
  if (positiveWidth(column?.resizeMinWidth)) return Math.min(MAX_WIDTH, positiveWidth(column?.resizeMinWidth)!);
  // Approximate the translated header, including padding/filter controls.
  const textWidth = Array.from(column?.label || '').reduce((sum, ch) => sum + (ch.charCodeAt(0) > 255 ? 14 : 7), 0);
  return Math.max(96, Math.min(180, textWidth + 40));
};

export const freezeColumnWidths = (columns: TableColumnCtx[], key: string, nextWidth: number, definitions: TableColumn[] = [], available = 0, oldWidth?: number): Record<string, number> => {
  const target = columns.find(column => column.columnKey === key && column.type !== 'selection');
  if (!target || !positiveWidth(nextWidth)) return {};
  const widths: Record<string, number> = {};
  const definition = (c: TableColumnCtx) => definitions.find(d => d.key === c.columnKey);
  let selectionWidth = 0;
  for (const column of columns) {
    if (column.type === 'selection') {selectionWidth += positiveWidth(column.realWidth) || positiveWidth(column.width) || 40; continue;}
    if (!column.columnKey) continue;
    const width = column === target ? positiveWidth(oldWidth) || positiveWidth(column.realWidth) || nextWidth
      : positiveWidth(column.realWidth) || positiveWidth(column.width) || positiveWidth(column.minWidth);
    if (width) widths[column.columnKey] = width;
  }
  const before = Object.values(widths).reduce((sum, w) => sum + w, selectionWidth);
  const previous = widths[key];
  widths[key] = Math.max(minimumColumnWidth(definition(target)), Math.min(MAX_WIDTH, nextWidth));
  const adjacent = columns.slice(columns.indexOf(target) + 1).find(c => c.columnKey && c.type !== 'selection')
    || columns.find(c => c !== target && c.columnKey && c.type !== 'selection');
  if (available > 0 && adjacent) {
    const neighbor = adjacent.columnKey, delta = widths[key] - previous;
    // Grow within the viewport first, then allow horizontal scrolling if the
    // adjacent header has reached its readable minimum. Other columns stay put.
    if (before <= available + 1 && delta > 0) widths[neighbor] = Math.max(minimumColumnWidth(definition(adjacent)), widths[neighbor] - delta);
    const total = Object.values(widths).reduce((sum, w) => sum + w, selectionWidth);
    if (total < available) widths[neighbor] += available - total;
  } else if (available > 0 && !adjacent) {
    widths[key] = Math.max(widths[key], available - selectionWidth);
  }
  return widths;
};

export const useColumnSizing = (props: TableProps, table: Ref<any>) => {
  const manualWidths = ref<Record<string, number>>({});
  const hasManualWidths = computed(() => Object.keys(manualWidths.value).length > 0);
  const effectiveFit = computed(() => !!props.fit && !hasManualWidths.value);
  const visible = () => table.value?.store?.states?.columns?.value as TableColumnCtx[] || [];
  const fillColumn = computed(() => {
    if (!props.fit || hasManualWidths.value) return undefined;
    const keys = new Set(visible().map(c => c.columnKey));
    const definitions = props.columns.filter(c => keys.size ? keys.has(c.key) : !c.defaultHidden);
    if (definitions.some(c => !positiveWidth(c.width))) return undefined;
    return (definitions.find(c => !c.fixed && c.key !== 'actions') || definitions[0])?.key;
  });
  const columnWidth = (column: TableColumn) => manualWidths.value[column.key]
    ?? (props.fit && (column.key === fillColumn.value || column.width === 'auto') ? undefined : column.width);
  const columnMinWidth = (column: TableColumn) => manualWidths.value[column.key] ? minimumColumnWidth(column)
    : positiveWidth(column.minWidth) || positiveWidth(column.width) || minimumColumnWidth(column);
  const availableWidth = () => {
    const instance = table.value;
    const width = instance?.$el?.clientWidth || instance?.vnode?.el?.clientWidth || 0;
    const layout = instance?.layout;
    const unwrap = (v: any) => v?.value ?? v;
    return width - (unwrap(layout?.scrollY) ? unwrap(layout?.gutterWidth) || 0 : 0);
  };
  let lastDragged = '';
  const applyWidths = (widths: Record<string, number>) => {
    manualWidths.value = {...manualWidths.value, ...widths};
    for (const column of visible()) {
      const width = widths[column.columnKey];
      if (width) column.width = column.realWidth = width;
    }
  };

  const onColumnDragEnd = (nextWidth: number, oldWidth: number, dragged: TableColumnCtx) => {
    const definition = props.columns.find(column => column.key === dragged.columnKey);
    if (!definition || !isColumnResizable(definition)) return;
    const columns = visible();
    const widths = freezeColumnWidths(columns, dragged.columnKey, nextWidth, props.columns, props.fit ? availableWidth() : 0, oldWidth);
    if (!Object.keys(widths).length) return;
    lastDragged = dragged.columnKey;
    // The native handler schedules a layout on the next animation frame. Do
    // this synchronously too, so it cannot redistribute the other flex column.
    applyWidths(widths);
  };

  const reflow = () => {
    if (!props.fit || !hasManualWidths.value) return;
    const columns = visible(), key = columns.find(c => c.columnKey === lastDragged)?.columnKey
      || columns.find(c => c.type !== 'selection' && c.columnKey)?.columnKey;
    if (!key) return;
    const width = manualWidths.value[key] || positiveWidth(columns.find(c => c.columnKey === key)?.realWidth);
    if (!width) return;
    applyWidths(freezeColumnWidths(columns, key, width, props.columns, availableWidth(), width));
    table.value?.doLayout?.();
  };
  let observer: ResizeObserver | undefined;
  onMounted(() => {
    if (typeof ResizeObserver === 'undefined' || !table.value?.$el) return;
    observer = new ResizeObserver(reflow); observer.observe(table.value.$el);
  });
  watch(() => visible().map(c => c.columnKey).join('|'), () => {void nextTick(reflow);});
  onBeforeUnmount(() => observer?.disconnect());

  const guardResizeStart = (event: MouseEvent) => {
    const th = (event.target as Element)?.closest?.('th');
    if (!th) return;
    const right = th.getBoundingClientRect().right;
    if (event.button !== 0 || !th.classList.contains('cl-column-resizable') || event.clientX < right - 8 || event.clientX > right) {
      // Old Element Plus can retain a stale draggingColumn after moving over
      // a non-resizable header. Never let an ordinary/header-button click start
      // a resize of that column. Do not cancel the click/default focus behavior.
      event.stopPropagation();
    }
  };

  const resetWidths = () => {manualWidths.value = {};};
  return {manualWidths, hasManualWidths, effectiveFit, columnWidth, columnMinWidth,
    isColumnResizable, onColumnDragEnd, guardResizeStart, resetWidths, reflow};
};
