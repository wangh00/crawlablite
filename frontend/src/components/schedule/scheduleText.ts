import {computed} from 'vue';
import {useI18n} from 'vue-i18n';

const zh={
  create:'新建定时任务',edit:'编辑定时任务',submitCreate:'创建计划',save:'保存计划',cancel:'取消',
  batchEdit:'批量编辑定时任务',batchIntro:'只修改所选字段；其余计划设置保持原样。',
  intro:'选择爬虫和执行时间。保存计划不会立即运行。',
  name:'计划名称',namePlaceholder:'例如：每天更新商品数据',spider:'目标爬虫',chooseSpider:'选择可管理的爬虫',
  cadence:'执行时间',cron:'Cron 表达式',cronPlaceholder:'例如：0 9 * * *',
  hourly:'每小时整点',daily:'每天 09:00',weekday:'工作日 09:00',
  cronGuide:'五段依次为「分 时 日 月 周」，按调度器时区执行。',
  emptyCron:'选择常用时间或输入 Cron，再查看下次触发。',checking:'正在检查表达式…',
  invalid:'Cron 表达式无效，请检查输入。',previewError:'暂时无法预览；保存时仍会由服务端校验。',
  validNext:'按此表达式下次触发',noMatch:'该表达式目前没有可计算的触发时间。',platformZone:'调度器时区',
  enabled:'启用计划',enabledHint:'按计划触发；关闭时仅保存设置。',
  advanced:'高级设置',advancedHint:'命令、参数、节点和优先级',override:'留空沿用爬虫设置',
  cmd:'启动命令',param:'运行参数',mode:'执行节点',inherit:'沿用爬虫设置',priority:'优先级',
  nodeIds:'指定节点',nodeHint:'不选则沿用爬虫已配置的节点。',description:'备注',
  requiredName:'请输入计划名称。',requiredSpider:'请选择目标爬虫。',requiredCron:'请输入 Cron 表达式。',
  requiredMode:'请选择支持的执行方式。',saved:'计划已保存',writeError:'未能确认保存结果。请检查提示；请求结果不明时先刷新列表核对。',
  settings:'计划设置',seeHistory:'在定时任务详情查看下次触发',
  history:'触发记录',historyHelp:'记录计划到点后的入队结果；任务执行成功与否请查看任务详情。',
  next:'下次触发',recent:'最近 20 次 · 保留 30 天',refresh:'刷新',historyLoading:'正在读取触发记录…',
  historyError:'暂时无法读取触发记录。',historyEmpty:'没有触发记录。上线前和停机期间的触发不会补记。',
  localClock:'触发时间（本机时区）',status:'入队结果',task:'关联任务',viewTask:'查看任务',allTasks:'查看计划任务',
  nextState:{disabled:'已暂停',waiting:'等待调度器接管',invalid:'Cron 表达式无效',no_match:'没有可计算的触发时间',scheduled:'—'},
  state:{queued:'已入队',not_queued:'未入队',partial:'部分已入队',unconfirmed:'入队结果未确认'},
  reason:{
    python_node_unavailable:'绑定的 Python 环境所在节点未在线，或节点已停用。',
    no_online_node:'没有符合配置的在线节点。',
    selected_node_unavailable:'指定的节点未在线或未启用。',
    python_node_mismatch:'所选节点与绑定的 Python 环境不一致。',
    source_recovery_required:'爬虫源码仍有待恢复的发布，请先在文件页处理。',
    spider_missing:'关联的爬虫已不存在。',
    dispatch_unconfirmed:'未能确认入队结果；请对照关联任务或服务日志，不要直接补跑。',
  },
};

const en:typeof zh={
  create:'New schedule',edit:'Edit schedule',submitCreate:'Create schedule',save:'Save schedule',cancel:'Cancel',
  batchEdit:'Edit schedules',batchIntro:'Only selected fields will change. All other settings are kept.',
  intro:'Choose a crawler and a schedule. Saving does not start a run.',
  name:'Schedule name',namePlaceholder:'e.g. Daily product refresh',spider:'Crawler',chooseSpider:'Choose a crawler you manage',
  cadence:'Schedule time',cron:'Cron expression',cronPlaceholder:'e.g. 0 9 * * *',
  hourly:'At the top of every hour',daily:'Daily at 09:00',weekday:'Weekdays at 09:00',
  cronGuide:'Five fields: minute, hour, day, month, weekday. The scheduler timezone applies.',
  emptyCron:'Choose a preset or enter Cron to preview the next trigger.',checking:'Checking the expression…',
  invalid:'Invalid Cron expression. Check the input.',previewError:'Preview unavailable. The server still validates on save.',
  validNext:'Next trigger for this expression',noMatch:'No upcoming time could be calculated for this expression.',platformZone:'Scheduler timezone',
  enabled:'Enable schedule',enabledHint:'Triggers at the configured times. When off, settings are saved only.',
  advanced:'Advanced settings',advancedHint:'Command, arguments, nodes and priority',override:'Leave blank to inherit from the crawler',
  cmd:'Command',param:'Arguments',mode:'Execution nodes',inherit:'Inherit crawler settings',priority:'Priority',
  nodeIds:'Selected nodes',nodeHint:'Leave empty to use the crawler’s configured nodes.',description:'Notes',
  requiredName:'Enter a schedule name.',requiredSpider:'Choose a crawler.',requiredCron:'Enter a Cron expression.',
  requiredMode:'Choose a supported execution mode.',saved:'Schedule saved',writeError:'Save could not be confirmed. Check the response; if uncertain, refresh the list first.',
  settings:'Schedule settings',seeHistory:'See schedule details for the next trigger',
  history:'Trigger history',historyHelp:'Shows dispatch outcomes at scheduled times. See the task for its execution status.',
  next:'Next trigger',recent:'20 latest · retained for 30 days',refresh:'Refresh',historyLoading:'Reading trigger history…',
  historyError:'Trigger history is unavailable.',historyEmpty:'No trigger records. Earlier and offline periods are not backfilled.',
  localClock:'Triggered at (local time)',status:'Dispatch outcome',task:'Linked tasks',viewTask:'View task',allTasks:'Scheduled tasks',
  nextState:{disabled:'Paused',waiting:'Waiting for the scheduler',invalid:'Invalid Cron expression',no_match:'No calculated trigger time',scheduled:'—'},
  state:{queued:'Queued',not_queued:'Not queued',partial:'Partially queued',unconfirmed:'Not confirmed'},
  reason:{
    python_node_unavailable:'The node that owns the bound Python environment is offline or disabled.',
    no_online_node:'No online node matches the configuration.',
    selected_node_unavailable:'A selected node is offline or disabled.',
    python_node_mismatch:'The selected nodes do not match the bound Python environment.',
    source_recovery_required:'Recover the interrupted source release in the crawler’s Files tab first.',
    spider_missing:'The associated crawler no longer exists.',
    dispatch_unconfirmed:'Dispatch could not be confirmed. Check task records or server logs before retrying.',
  },
};

export const useScheduleText=()=>{
  const {locale}=useI18n();
  return computed(()=>String(locale.value).startsWith('zh')?zh:en);
};

export function schedulerClock(value?:string){
  // The server has already converted the timestamp to the scheduler's zone.
  // Do not recalculate it in the browser's zone.
  const time=value?.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2}:\d{2})(?:\.\d+)?(Z|[+-]\d{2}:\d{2})$/);
  return time?{value:time[1]+' '+time[2],offset:time[3]==='Z'?'UTC':('UTC'+time[3])}:undefined;
}

export type TriggerState=keyof typeof zh.state;
export type TriggerReason=keyof typeof zh.reason;
export type ScheduleNextRunState=keyof typeof zh.nextState;
export interface ScheduleTriggerRow {
  _id:string;triggered_at:string;state:TriggerState;reason?:TriggerReason;task_ids?:string[];task_count:number;
}
export interface ScheduleTriggerData {
  next_run:{state:ScheduleNextRunState;time_zone:string;at?:string};
  triggers:ScheduleTriggerRow[];
}
export interface ScheduleCronPreview {valid:boolean;time_zone:string;next_run_at?:string}
