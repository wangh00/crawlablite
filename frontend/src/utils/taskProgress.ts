// Display-only projection of verified v1 telemetry. Never infer progress from
// elapsed time, output rows, process liveness or a terminal task status.
export interface TaskProgressSnapshot {
    schema_version: number;
    sequence: number;
    phase: string;
    phase_label?: string;
    completed: number;
    total: number | null;
    unit: string;
    failed?: number;
    skipped?: number;
    message?: string;
}
export interface TaskProgressView {
    schema_version: number;
    task_status: string;
    reported: boolean;
    snapshot: TaskProgressSnapshot | null;
    received_ts?: string | null;
    phase_percent?: number | null;
    rate_per_second?: number | null;
    eta_seconds?: number | null;
    stale?: boolean;
    stalled?: boolean;
    finishing?: boolean;
}
export const taskActive = (task: any) => task?.status === 'pending' || task?.status === 'running' || task?.execution_claimed === true;
export const taskStopping = (task: any) => task?.status === 'cancelled' && task?.execution_claimed === true;
const count = (n: unknown): n is number => typeof n === 'number' && Number.isSafeInteger(n) && n >= 0;
export function projectTaskProgress(task: any, now = Date.now()) {
    const v: TaskProgressView | undefined = task?.progress, s = v?.snapshot;
    const base = { reported: false, snapshot: null as TaskProgressSnapshot | null, percent: null as number | null, stale: false, stalled: false, finishing: false, rate: null as number | null, eta: null as number | null, received: 0 };
    if (v?.schema_version !== 1 || !v.reported || v.task_status !== task?.status || !s || s.schema_version !== 1 || !count(s.sequence) || s.sequence < 1 || !count(s.completed) || !(s.total === null || count(s.total) && s.total >= s.completed) || typeof s.phase !== 'string' || !/^[a-zA-Z0-9_.:-]{1,64}$/.test(s.phase) || typeof s.unit !== 'string' || !s.unit.trim() || s.unit.length > 32 || s.phase_label !== undefined && (typeof s.phase_label !== 'string' || s.phase_label.length > 64) || s.message !== undefined && (typeof s.message !== 'string' || s.message.length > 160) || s.failed !== undefined && !count(s.failed) || s.skipped !== undefined && !count(s.skipped) || (s.failed || 0) + (s.skipped || 0) > s.completed)
        return base;
    const received = Date.parse(v.received_ts || '');
    if (!Number.isFinite(received) || received <= 0)
        return base;
    const running = task.status === 'running', stale = running && (!!v.stale || now - received > 15000), stalled = running && !!v.stalled;
    const percent = s.total !== null && s.total > 0 ? s.completed / s.total * 100 : null;
    const rate = running && !stale && !stalled && typeof v.rate_per_second === 'number' && Number.isFinite(v.rate_per_second) && v.rate_per_second > 0 ? v.rate_per_second : null;
    const eta = rate !== null && s.total !== null && s.total > s.completed && typeof v.eta_seconds === 'number' && Number.isSafeInteger(v.eta_seconds) && v.eta_seconds >= 0 && v.eta_seconds <= 2592000 ? v.eta_seconds : null;
    return { reported: true, snapshot: s, percent, stale, stalled, finishing: running && percent === 100, rate, eta, received };
}
export type TaskEtaState = 'unreported' | 'waiting' | 'stopping' | 'ended' | 'stale' | 'stalled' | 'zeroTotal' | 'complete' | 'unknownTotal' | 'sampling' | 'ready';
// Availability comes only from a verified report, never from old reserved fields
// or the presence of an SDK in the project. Keep unavailable reasons explicit.
export function taskEtaState(task: any, progress: ReturnType<typeof projectTaskProgress>): TaskEtaState {
    if (!progress.reported || !progress.snapshot)
        return 'unreported';
    if (task.status === 'pending')
        return 'waiting';
    if (taskStopping(task) || task.execution_claimed && task.status !== 'running')
        return 'stopping';
    if (task.status !== 'running')
        return 'ended';
    if (progress.stale)
        return 'stale';
    if (progress.stalled)
        return 'stalled';
    if (progress.snapshot.total === 0)
        return 'zeroTotal';
    if (progress.finishing)
        return 'complete';
    if (progress.snapshot.total === null)
        return 'unknownTotal';
    return progress.eta === null ? 'sampling' : 'ready';
}
export function taskDuration(task: any, now = Date.now()): number | null {
    const start = Date.parse(task?.stat?.start_ts || ''), end = Date.parse(task?.stat?.end_ts || '');
    if (!Number.isFinite(start) || start <= 0)
        return null;
    if (Number.isFinite(end) && end >= start)
        return end - start;
    if (task?.status === 'running' || task?.execution_claimed)
        return Math.max(0, now - start);
    const stored = task?.stat?.runtime_duration;
    return typeof stored === 'number' && Number.isFinite(stored) && stored >= 0 ? stored : null;
}
export function shortDuration(ms: number | null): string {
    if (ms === null || !Number.isFinite(ms) || ms < 0)
        return '—';
    const seconds = Math.floor(ms / 1000), hours = Math.floor(seconds / 3600), minutes = Math.floor(seconds / 60) % 60;
    return hours ? `${hours}h ${minutes}m` : minutes ? `${minutes}m ${seconds % 60}s` : `${seconds}s`;
}
export function taskDate(value?: string): string { const d = new Date(value || ''); return Number.isNaN(d.getTime()) || d.getFullYear() < 2000 ? '—' : d.toLocaleString(); }
export const taskNumber = (value: number) => value.toLocaleString(undefined, { maximumFractionDigits: 1 });
// Rounding a nearly complete phase must not turn it into a false 100%.
export const taskPercent = (value: number) => taskNumber(value >= 100 ? 100 : Math.min(value, 99.9));
