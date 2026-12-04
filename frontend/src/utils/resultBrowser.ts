export const resultText = (value: unknown, pretty = false): string => {
  if (value === undefined) return '—';
  if (typeof value === 'string') return value;
  try { return JSON.stringify(value, null, pretty ? 2 : undefined) ?? '—'; } catch { return '[unavailable]'; }
};
export const resultFields = (rows: Record<string, unknown>[]): string[] => [...new Set(rows.flatMap(row => Object.keys(row)))];
export const typedFilterValue = (value: string, type: string): unknown => {
  if (type === 'number') { if (!value.trim() || !Number.isFinite(Number(value))) throw new Error('finite number required'); return Number(value); }
  if (type === 'boolean') { if (!['true','false'].includes(value)) throw new Error('true / false required'); return value === 'true'; }
  if (type === 'null') return null;
  return value;
};
