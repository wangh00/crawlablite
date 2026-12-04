// Presentation only: no requests, mutations, storage routing or runtime inference.
type Translator = (key:string, values?:Record<string,any>)=>string;
export function platformResultTarget(spider:any={},sources:any[]=[],collections:any[]=[],t:Translator):string {
  const collection=spider.col_id ? collections.find(item=>item._id===spider.col_id) : undefined;
  const name=String(spider.col_name || collection?.name || '').trim();
  if(!name)return t('modernUi.noPlatformTarget');
  const source=!spider.data_source_id || spider.data_source_id==='000000000000000000000000'
    ? t('modernUi.defaultMongo') : (sources.find(item=>item._id===spider.data_source_id)?.name || t('modernUi.customSource'));
  return `${source} / ${name}`;
}
export function executionSummary(options:any={},modes:any[]=[],t:Translator):string {
  const mode=options.mode || 'random';
  const fallback:Record<string,string>={random:'runRandom', 'all-nodes':'runAllNodes','selected-nodes':'runSelectedNodes','selected-node-tags':'runSelectedTags'};
  let label=modes.find(item=>item.value===mode)?.label || t('modernUi.'+(fallback[mode] || 'runUnknownMode'));
  if(mode==='selected-nodes')label+=' · '+t('modernUi.runNodeCount',{count:options.node_ids?.length || 0});
  if(mode==='selected-node-tags')label+=' · '+t('modernUi.runTagCount',{count:options.node_tags?.length || 0});
  const timeout=Number(options.timeout_seconds || 0);
  return [label,t('modernUi.runPriority',{priority:options.priority ?? 5}),timeout>0?t('modernUi.runTimeout',{seconds:timeout}):t('modernUi.runUnlimited')].join(' · ');
}
export function platformCount(value:unknown):string {
  if(value===null || value===undefined || (typeof value==='string' && !value.trim()))return '—';
  if(typeof value!=='number' && typeof value!=='string')return '—';
  const count=Number(value);
  return Number.isFinite(count) && count>=0 ? count.toLocaleString() : '—';
}
