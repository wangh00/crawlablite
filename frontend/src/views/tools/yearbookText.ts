export type YearbookFileStatus = 'success' | 'review' | 'failed';
export interface YearbookFileResult {
  source:string;
  status:YearbookFileStatus;
  code?:string;
  message?:string;
  locations?:Array<{sheet:string;cell?:string}>;
}
export interface YearbookReport {
  items:YearbookFileResult[];
  success:number;
  review:number;
  failed:number;
  truncated?:boolean;
}
export interface YearbookJob {
  id:string;request_id:string;mode:'single'|'batch';status:'queued'|'running'|'finished'|'partial'|'failed'|'cancelled';
  progress:{phase:string;total:number;completed:number;current:string;success:number;failed:number;ignored:number};
  filename:string;size:number;error?:string;error_code?:string;expires_at?:string;report?:YearbookReport;
}
export const yearbookZh={
  title:'年鉴解析',back:'工具',help:'说明',single:'单个文件',batch:'批量解析',
  choose:'选择 Excel 文件',batchChoose:'选择文件 / 压缩包',folder:'选择文件夹',drop:'也可以拖入文件',
  singleHint:'XLS / XLSX · 最多 20 MiB',batchHint:'多个文件、整个文件夹或压缩包 · 合计最多 64 MiB',
  selected:'已选择',items:'项',remove:'移除',clear:'清空',more:'更多文件',numbered:'为重复列名编号',
  start:'开始解析',uploading:'上传中',queued:'等待处理',scanning:'扫描文件与压缩包',parsing:'解析并校验',packaging:'正在打包',
  finished:'解析完成',partial:'部分文件已完成',failed:'无法解析',cancelled:'已取消',
  success:'成功',failure:'失败',ignored:'跳过其它文件',processed:'已处理',cancel:'取消解析',reset:'新建解析',
  xlsx:'下载 XLSX',zip:'下载结果 ZIP',report:'下载处理报告 ZIP',downloading:'下载中…',expires:'结果保留至',
  reconnect:'重新获取进度',pollError:'进度暂时无法更新，后台可能仍在处理，请重新获取进度，不要重复提交。',
  submitError:'提交未获确认，未自动重复创建；再次提交会核对同一请求。',downloadError:'下载失败，请检查登录状态后重试。',
  cancelError:'取消未获确认，请重新获取进度核对。',expired:'结果已过期、已清除或服务已重启，请重新导入。',
  unsupported:'格式不支持，请选择 XLS、XLSX 文件。',tooMany:'一次最多选择 500 项。',tooLarge:'单文件上限 20 MiB，批量总量上限 64 MiB。',
  noMatches:'未找到 XLS、XLSX 或支持的压缩包；其它文件不会上传。',
  preview:{title:'结果预览',readonly:'只读',files:'个文件',search:'搜索结果文件',loading:'正在读取预览…',retry:'重新加载',empty:'没有可预览的 XLSX，请下载处理报告查看原因。',noMatches:'没有匹配的文件',error:'预览读取失败，请重试或下载文件查看。',expired:'预览已过期或已清除，请重新导入。',rows:'数据行',columns:'列',sheet:'工作表',previousColumns:'前一组列',nextColumns:'后一组列',columnRange:'当前列',truncated:'部分长文本已截断显示，下载文件保留完整内容。',noRows:'这个工作表没有数据行',fileList:'结果文件',table:'导出结果表格'},
  helpLines:[
    '导入 XLS/XLSX，支持批量、文件夹及 ZIP/TAR 系压缩包；结果可预览并下载。',
    '批量保留原目录；仅有失败的目录增加“成功 / 失败”子目录，全包共用一份处理清单。',
    '重复列名可编号，如“人数[1](人)”“人数[2](人)”；不合并列、不修改数据。',
    '支持上下、左右续表和父子层级；异常及对齐依据见“解析说明”，不确定时不强行合并。',
    '最多 500 个 Excel；RAR、7z 和加密压缩包暂不支持。',
    '文件仅在内存处理，不写入项目或数据库；结果保留 15 分钟，重启清空，请及时下载。',
  ],
};
export const yearbookEn:typeof yearbookZh={
  title:'Yearbook parser',back:'Tools',help:'Help',single:'Single file',batch:'Batch',
  choose:'Choose Excel file',batchChoose:'Choose files / archives',folder:'Choose folder',drop:'Or drop files here',
  singleHint:'XLS / XLSX · up to 20 MiB',batchHint:'Files, folders or archives · up to 64 MiB total',
  selected:'Selected',items:'items',remove:'Remove',clear:'Clear',more:'more files',numbered:'Number duplicate column names',
  start:'Parse files',uploading:'Uploading',queued:'Queued',scanning:'Scanning files and archives',parsing:'Parsing and verifying',packaging:'Packaging',
  finished:'Complete',partial:'Partially complete',failed:'Could not parse',cancelled:'Cancelled',
  success:'Succeeded',failure:'Failed',ignored:'Other files skipped',processed:'Processed',cancel:'Cancel',reset:'New conversion',
  xlsx:'Download XLSX',zip:'Download result ZIP',report:'Download report ZIP',downloading:'Downloading…',expires:'Available until',
  reconnect:'Refresh progress',pollError:'Progress is unavailable. Processing may continue. Refresh progress instead of submitting again.',
  submitError:'Submission was not confirmed. No automatic resubmit; retrying will check the same request.',downloadError:'Download failed. Check your login and retry.',
  cancelError:'Cancellation was not confirmed. Refresh progress to check.',expired:'Results expired, were cleared, or the service restarted. Import again.',
  unsupported:'Unsupported format. Choose an XLS or XLSX file.',tooMany:'Select up to 500 items.',tooLarge:'Single files: 20 MiB. Batch uploads: 64 MiB total.',
  noMatches:'No XLS, XLSX or supported archives found. Other files are not uploaded.',
  preview:{title:'Result preview',readonly:'Read only',files:'files',search:'Search result files',loading:'Loading preview…',retry:'Reload',empty:'No XLSX to preview. Download the processing report for details.',noMatches:'No matching files',error:'Preview unavailable. Retry or download the file.',expired:'Preview expired or was cleared. Import again.',rows:'data rows',columns:'columns',sheet:'Worksheet',previousColumns:'Previous columns',nextColumns:'Next columns',columnRange:'Columns shown',truncated:'Some long text is shortened in the preview. Downloads retain full content.',noRows:'This worksheet has no data rows',fileList:'Result files',table:'Exported worksheet'},
  helpLines:[
    'Import XLS/XLSX files, folders or ZIP/TAR-based archives. Batch processing, previews and downloads are supported.',
    'Batch exports keep the original folders. Only folders with failures gain 成功 / 失败 subfolders. One report covers all files.',
    'Optionally number duplicate names, e.g. “People[1](persons)” and “People[2](persons)”. No columns are merged; data is unchanged.',
    'Continuation tables and parent/child levels are supported. See 解析说明 for exceptions and alignment evidence; uncertain matches are not forced.',
    'Up to 500 Excel files. RAR, 7z and encrypted archives are unsupported.',
    'Files stay in memory, not projects or databases. Download within 15 minutes; a restart clears results.',
  ],
};
export const isYearbookActive=(job?:YearbookJob)=>!!job&&['queued','running'].includes(job.status);
export const yearbookPercent=(job?:YearbookJob)=>job?.progress.total?Math.min(100,Math.max(0,Math.floor(job.progress.completed/job.progress.total*100))):0;
