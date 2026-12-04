// Presentation helpers only: no data-source queries, writes or fabricated counts.
export function dashboardPalette(dark: boolean) {
  return {
    tasks: dark ? '#22c55e' : '#16a34a',
    results: dark ? '#60a5fa' : '#2563eb',
    spider: dark ? '#a78bfa' : '#8b5cf6',
    text: dark ? '#a5b1a9' : '#64748b',
    grid: dark ? '#2a322d' : '#e8edf3',
    tooltip: dark ? '#202622' : '#ffffff',
    tooltipText: dark ? '#ecf3ee' : '#17212f',
    status: {finished: dark ? '#22c55e' : '#16a34a', running: dark ? '#60a5fa' : '#2563eb',
      pending: dark ? '#fbbf24' : '#d97706', error: dark ? '#f87171' : '#dc2626',
      cancelled: dark ? '#94a3b8' : '#64748b', abnormal: dark ? '#fb923c' : '#ea580c'},
  };
}

export function homeTrendOption(dark: boolean) {
  const p = dashboardPalette(dark);
  return {
    animationDuration: 300, animationDurationUpdate: 200,
    backgroundColor: 'transparent', color: [p.tasks, p.results],
    textStyle: {fontFamily: 'Noto Sans SC, Segoe UI, Microsoft YaHei, sans-serif', color: p.text, fontSize: 11},
    grid: {left: 16, right: 16, top: 56, bottom: 12, containLabel: true},
    legend: {top: 0, right: 4, itemWidth: 22, itemHeight: 10, textStyle: {fontSize: 12, color: p.text}},
    tooltip: {trigger: 'axis', confine: true, backgroundColor: p.tooltip, borderColor: p.grid,
      textStyle: {color: p.tooltipText, fontSize: 12}, axisPointer: {type: 'line', lineStyle: {color: p.text, type: 'dashed'}}},
    xAxis: {type: 'time', axisLine: {show: false}, axisTick: {show: false}, splitLine: {show: false}, axisLabel: {color: p.text, fontSize: 11, hideOverlap: true}},
    yAxis: [
      {name: 'modernUi.homeTaskCount', position: 'left', min: 0, minInterval: 1, axisLabel: {color: p.text}, nameTextStyle: {color: dark ? p.tasks : '#15803d'}, splitLine: {lineStyle: {color: p.grid, type: 'dashed'}}},
      {name: 'modernUi.homeResultCount', position: 'right', min: 0, minInterval: 1, axisLabel: {color: p.text}, nameTextStyle: {color: p.results}, splitLine: {show: false}},
    ],
    // Distinct line patterns as well as colors; no smoothing that invents peaks.
    series: [
      {symbol: 'circle', symbolSize: 6, showSymbol: false, smooth: false, lineStyle: {width: 3}, areaStyle: {opacity: 0.08}},
      {symbol: 'diamond', symbolSize: 7, showSymbol: false, smooth: false, lineStyle: {width: 2.5, type: 'dashed'}},
    ],
  };
}

export const parseCount = (value: unknown): number | undefined => {
  if (typeof value !== 'number' && typeof value !== 'string') return;
  if (typeof value === 'string' && !value.trim()) return;
  const n = Number(value);
  return Number.isFinite(n) && n >= 0 ? n : undefined;
};

export const formatCount = (value: unknown, locale = 'zh'): string => {
  const n = parseCount(value);
  return n === undefined ? '—' : n.toLocaleString(locale, {maximumFractionDigits: 0});
};

export const taskDistribution = (rows: unknown, labelKey: string, fallback: string,
  color: string, label?: (value: string) => string, colors?: Record<string, string>) => {
  if (!Array.isArray(rows)) return [];
  const items = rows.flatMap((row, index) => {
    if (!row || typeof row !== 'object') return [];
    const count = parseCount(row.tasks);
    if (count === undefined || count === 0) return [];
    const raw = typeof row[labelKey] === 'string' ? row[labelKey].trim() : '';
    return [{key: String(index), label: raw ? (label ? label(raw) : raw) : fallback,
      count, color: colors?.[raw] || color}];
  }).sort((a, b) => b.count - a.count);
  const total = items.reduce((sum, item) => sum + item.count, 0);
  return items.map(item => ({...item, share: total ? Math.min(100, item.count / total * 100) : 0}));
};
