export declare global {
  interface Spider extends BaseModel {
    can_manage?: boolean;
    python_environment_id?: string;
    collaborator_ids?: string[];
    sharing_revision?: number;
    storage_scan?: StorageScanReport;
    storage_annotation_stale?: boolean;
    storage_annotation?: "auto" | "self_managed" | "not_self_managed";
    name?: string;
    display_name?: string;
    spider_type?: string;
    cmd?: string;
    param?: string;
    priority?: number;
    col_id?: string;
    col_name?: string;
    data_source_id?: string;
    mode?: TaskMode;
    node_ids?: string[];
    node_tags?: string[];
    project_id?: string;
    project_name?: string;
    description?: string;
    update_ts?: string;
    create_ts?: string;
    last_task?: Task;
    stat?: SpiderStat;
    incremental_sync?: boolean;
  }

  interface SpiderSharingUser { _id: string; username: string; missing?: boolean; }
  interface SpiderCollaborationState {
    collaborator_ids: string[]; members: SpiderSharingUser[]; candidates: SpiderSharingUser[];
    creator?: SpiderSharingUser; revision: number; can_edit: boolean; candidates_truncated: boolean;
  }

  interface StorageScanReport {
    version: number;
    status: "not_detected" | "dependency_only" | "suspected" | "write_detected";
    libraries: string[];
    findings: {path: string; line: number; kind: string; library: string; operation: string}[];
    warnings: string[];
    partial: boolean;
    stale: boolean;
    scanned_ts?: string;
    scanned_files: number;
    skipped_files: number;
  }

  interface SpiderStat {
    _id: number;
    last_task?: Task;
    tasks: number;
    results: number;
    wait_duration: number;
    runtime_duration: number;
    total_duration: number;
    average_wait_duration: number;
    average_runtime_duration: number;
    average_total_duration: number;
  }

  interface RunParameterPreset {
    id: string;
    name: string;
    param: string;
    use_args: boolean;
    args: string[];
    timeout_seconds: number;
  }
  interface RunPresetState { presets: RunParameterPreset[]; revision: number; }
  interface ArgumentHint {
    names: string[]; dest: string; positional: boolean; required: boolean|null;
    help: string; help_state: 'missing'|'known'|'suppressed'|'dynamic';
    default_kind: 'explicit'|'implicit'|'parser'|'set_defaults'|'dynamic'|'suppressed'|'redacted'|'unknown';
    default_text: string; type_name: string; action: string; nargs_text: string;
    choices_text: string; choices_state: 'none'|'known'|'dynamic';
    group: string; group_required: boolean; parser: string; path: string; line: number; notes: string[];
  }
  interface ArgumentHintsReport {
    version: number; status: 'ok'|'partial'|'not_detected'|'unavailable'|'unsupported'; entry: string;
    arguments: ArgumentHint[]; warnings: {code: string; path?: string; line?: number}[];
    partial: boolean; source_sha256: string; scanned_ts?: string;
  }
  interface SpiderRunOptions {
    args?: string[];
    use_args?: boolean;
    timeout_seconds?: number;
    mode?: string;
    node_ids?: string[];
    node_tags?: string[];
    cmd?: string;
    param?: string;
    schedule_id?: string;
    priority?: number;
  }
}
