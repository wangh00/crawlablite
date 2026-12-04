import {CollectionProject, TaskBranch, resourceId} from '@/utils/collectionGraph';

export const RESOURCE_PAGE = 100, TASK_PAGE = 8, MAX_TASKS = 40;
export interface CollectionState {
  projects: CollectionProject[]; spiders: Spider[];
  projectTotal: number; spiderTotal: number;
  loading: boolean; error: boolean; loaded: boolean;
  resourceSize: number; tasks: Record<string, TaskBranch>;
}
export const createCollectionState = (): CollectionState => ({projects: [], spiders: [], projectTotal: 0, spiderTotal: 0, loading: false, error: false, loaded: false, resourceSize: RESOURCE_PAGE, tasks: {}});
type Read = (url: string, params?: any, opts?: any) => Promise<any>;
const validRows = <T extends {_id?: string}>(response: any): T[] => {
  if (!Number.isSafeInteger(response?.total) || response.total < 0) throw Error('Invalid collection list response');
  // Legacy Go list handlers serialize a nil slice as null when total is zero.
  const rows = response.data == null && response.total === 0 ? [] : response.data;
  if (!Array.isArray(rows)) throw Error('Invalid collection list response');
  return [...new Map<string, T>(rows.filter((row: T) => resourceId(row?._id)).map((row: T) => [row._id!, row])).values()];
};
// Isolated reader: never changes the list pages' filters, selection or pagination.
export class CollectionReader {
  private generation = 0;
  private disposed = false;
  private pending = new Map<string, Promise<void>>();
  private failures = new Map<string, {attempts:number; retryAt:number}>();
  constructor(private read: Read, public state: CollectionState) {}
  dispose() {this.disposed = true; this.generation++;}
  async refresh(more = false) {
    if (this.disposed || this.state.loading) return;
    const generation = ++this.generation, size = Math.min(1000, this.state.resourceSize + (more ? RESOURCE_PAGE : 0));
    this.state.loading = true;
    try {
      // Stable IDs avoid page-boundary duplicates while new records are created.
      const getPages = async <T extends {_id?: string}>(url: string) => {
        const rows: T[] = []; let total = 0;
        for (let page = 1; (page - 1) * RESOURCE_PAGE < size; page++) {
          const response = await this.read(url, {page, size: RESOURCE_PAGE, sort: JSON.stringify([{key: '_id', d: 'asc'}])}, {timeout: 10000});
          const batch = validRows<T>(response); rows.push(...batch); total = response.total;
          if (this.disposed || generation !== this.generation) return {rows: [], total: 0};
          if (page * RESOURCE_PAGE >= total || !batch.length) break;
        }
        return {rows: [...new Map(rows.map(row => [row._id, row])).values()], total};
      };
      const [projects, spiders] = await Promise.all([getPages<CollectionProject>('/projects'), getPages<Spider>('/spiders')]);
      if (this.disposed || generation !== this.generation) return;
      Object.assign(this.state, {projects: projects.rows, spiders: spiders.rows, projectTotal: projects.total, spiderTotal: spiders.total, resourceSize: size, loaded: true, error: false});
      const ids = new Set(spiders.rows.filter(s => s.can_manage !== false).map(s => s._id));
      for (const id of Object.keys(this.state.tasks)) if (!ids.has(id)) delete this.state.tasks[id];
    } catch {if (!this.disposed && generation === this.generation) this.state.error = true;}
    finally {if (!this.disposed && generation === this.generation) this.state.loading = false;}
  }
  async readTasks(id: string, more = false): Promise<void> {
    if (this.disposed || !resourceId(id) || !this.state.spiders.some(s => s._id === id && s.can_manage !== false)) return;
    if (this.pending.has(id)) {await this.pending.get(id); if (more) return this.readTasks(id, true); return;}
    if (!this.state.tasks[id]) this.state.tasks[id] = {rows: [], size: TASK_PAGE, total: 0, loading: false, error: false, loaded: false};
    const branch = this.state.tasks[id];
    const size = Math.min(MAX_TASKS, branch.size + (more ? TASK_PAGE : 0));
    branch.loading = true;
    const promise = (async () => {
      try {
        const response = await this.read('/tasks', {page: 1, size, conditions: JSON.stringify([{key: 'spider_id', op: 'eq', value: id}]), sort: JSON.stringify([{key: '_id', d: 'dsc'}]), stats: true, progress: true}, {timeout: 10000});
        const rows = validRows<Task>(response).filter(row => row.spider_id === id);
        if (this.disposed || this.state.tasks[id] !== branch) return;
        Object.assign(branch, {rows, size, total: response.total, loaded: true, error: false});
        this.failures.delete(id);
      } catch {if (!this.disposed && this.state.tasks[id] === branch) {branch.error = true;const attempts=(this.failures.get(id)?.attempts||0)+1;this.failures.set(id,{attempts,retryAt:Date.now()+Math.min(120000,15000*2**Math.min(attempts-1,4))});}}
      finally {if (!this.disposed && this.state.tasks[id] === branch) branch.loading = false; this.pending.delete(id);}
    })();
    this.pending.set(id, promise); return promise;
  }
  async refreshTasks(ids: string[], background = false) {
    // Bounded parallelism; hidden/collapsed trees are supplied by the canvas owner.
    const unique = [...new Set(ids)].filter(id=>!background||(this.failures.get(id)?.retryAt||0)<=Date.now());
    for (let i = 0; i < unique.length && !this.disposed; i += 4) await Promise.all(unique.slice(i, i + 4).map(id => this.readTasks(id)));
  }
}
