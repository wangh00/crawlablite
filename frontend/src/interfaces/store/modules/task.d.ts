import {Editor} from 'codemirror';

declare global {
  type TaskStoreModule = BaseModule<TaskStoreState, TaskStoreGetters, TaskStoreMutations, TaskStoreActions>;

  interface TaskStoreState extends BaseStoreState<Task> {
    panelLoading:boolean;panelError:boolean;panelUpdated:number;panelCounts?:Record<string,number>;panelSummaryError:boolean;panelProgressSupported:boolean;
    detailTarget:string;detailLoading:boolean;detailError:boolean;detailUpdated:number;
    operations:Record<string,{kind:string;stage:string}>;operationNotice?:{kind:string;stage:string;taskId:string;newIds?:string[];error?:string};
    logContent: string;
    logTaskId:string;logFollow:boolean;logMeta?:TaskLogMeta;logError:boolean;logLoading:boolean;
    logPagination: TablePagination;
    logTotal: number;
    logAutoUpdate: boolean;
    logCodeMirrorEditor?: Editor;
    dataDisplayAllFields: boolean;
  }

  interface TaskLogMeta {rotated:boolean;generation:number;retained_bytes:number;max_task_bytes:number;max_total_bytes:number;write_paused:boolean;pause_reason?:string;cleared_reason?:string;lines_clipped:boolean;legacy_capped:boolean;available:boolean;}

  interface TaskStoreGetters extends BaseStoreGetters<TaskStoreState> {
  }

  interface TaskStoreMutations extends BaseStoreMutations<Task> {
    invalidatePanelReads:StoreMutation<TaskStoreState>;invalidateDetailReads:StoreMutation<TaskStoreState>;
    setPanelRead:StoreMutation<TaskStoreState,Partial<TaskStoreState>>;mergePanelRows:StoreMutation<TaskStoreState,any>;
    setOperation:StoreMutation<TaskStoreState,{id:string;value?:{kind:string;stage:string}}>;
    setOperationNotice:StoreMutation<TaskStoreState,TaskStoreState['operationNotice']>;
    resetLogView:StoreMutation<TaskStoreState>;
    setLogTarget:StoreMutation<TaskStoreState,string>;
    setLogFollow:StoreMutation<TaskStoreState,boolean>;
    setLogLoading:StoreMutation<TaskStoreState,boolean>;
    setLogError:StoreMutation<TaskStoreState,boolean>;
    setLogResult:StoreMutation<TaskStoreState,any>;
    setLogContent: StoreMutation<TaskStoreState, string>;
    resetLogContent: StoreMutation<TaskStoreState>;
    setLogPagination: StoreMutation<TaskStoreState, TablePagination>;
    resetLogPagination: StoreMutation<TaskStoreState>;
    setLogTotal: StoreMutation<TaskStoreState, number>;
    resetLogTotal: StoreMutation<TaskStoreState>;
    enableLogAutoUpdate: StoreMutation<TaskStoreState>;
    disableLogAutoUpdate: StoreMutation<TaskStoreState>;
    setLogCodeMirrorEditor: StoreMutation<TaskStoreState, Editor|undefined>;
    setDataDisplayAllFields: StoreMutation<TaskStoreState, boolean>;
  }

  interface TaskStoreActions extends BaseStoreActions<Task> {
    operate:StoreAction<TaskStoreState,{task:Task;kind:'restart'|'cancel'|'delete'}>;
    getLogs: StoreAction<TaskStoreState, string>;
  }
}
