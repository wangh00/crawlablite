// Advisory labels only. This helper never chooses an execution or result-storage mode.
export function storageBadge(spider: any = {}) {
 const scan = spider?.storage_scan;
 const annotation = spider?.storage_annotation;
 const labels: Record<string, [string, string]> = {
  not_detected: ['未检测到入库代码', 'info'],
  dependency_only: ['检测到数据库依赖', 'info'],
  suspected: ['疑似自主入库', 'warning'],
  write_detected: ['发现入库相关代码', 'warning'],
 };
 let [label, type] = labels[scan?.status] || ['尚未扫描', 'info'];
 if (annotation === 'self_managed') [label, type] = ['自带入库（用户确认）', 'warning'];
 if (annotation === 'not_self_managed') [label, type] = ['无自主入库（用户确认）', 'info'];
 if (scan?.stale || spider?.storage_annotation_stale) label = '需复核 · ' + label;
 else if (scan?.partial) label = '部分扫描 · ' + label;
 const tooltip = '静态分析仅发现依赖或写入相关代码，不证明实际执行；未检出不代表没有。标记不会修改入库行为。';
 return {label, type, tooltip};
}
