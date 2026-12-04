import {FILTER_OP_EQUAL} from '@/constants/filter';
import {NODE_STATUS_ONLINE} from '@/constants/node';

// Scope the server query, never filter an already-paginated array in the browser.
export function nodeListConditions(filters: FilterConditionData[], showHistory: boolean): FilterConditionData[] {
  const copy = filters.map(c => ({...c}));
  return showHistory ? copy : [
    ...copy,
    {key: 'status', op: FILTER_OP_EQUAL, value: NODE_STATUS_ONLINE},
    {key: 'active', op: FILTER_OP_EQUAL, value: true},
  ];
}

export function nodeStatusSelection(filters: FilterConditionData[]): string {
  const status = filters.filter(c => c.key === 'status');
  if (status.length === 0) return '';
  if (status.length === 1 && status[0].op === FILTER_OP_EQUAL && typeof status[0].value === 'string') {
    return status[0].value;
  }
  return 'custom';
}
