// Canvas coordinates are presentation only. No ownership is ever persisted here.
export interface Point { x: number; y: number }
export interface Camera extends Point { zoom: number }
export interface Rect extends Point { width: number; height: number }
export interface CollectionProject extends Project { spiders?: number; unresolved?: boolean }
export interface TaskBranch { rows: Task[]; total: number; size: number; loading: boolean; error: boolean; loaded: boolean }
export interface GraphNode extends Rect {
  id: string;
  kind: 'project' | 'independent' | 'spider' | 'task' | 'more';
  parent?: string;
  root: string;
  title: string;
  count: number;
  expanded: boolean;
  project?: CollectionProject;
  spider?: Spider;
  task?: Task;
  branch?: TaskBranch;
}
export interface GraphEdge { id: string; from: string; to: string; path: string }
export const INDEPENDENT = 'independent';
export const NODE_WIDTH = 300;
export const MIN_ZOOM = .18, MAX_ZOOM = 2;
export const projectKey = (id: string) => `project:${id}`;
export const spiderKey = (id: string) => `spider:${id}`;
export const taskKey = (id: string) => `task:${id}`;
export const resourceId = (value: unknown): value is string => typeof value === 'string' && /^[a-f0-9]{24}$/i.test(value) && !/^0{24}$/.test(value);
export const independentSpider = (spider: Spider) => !spider.project_id || /^0{24}$/.test(spider.project_id);
const finite = (value: unknown): value is number => typeof value === 'number' && Number.isFinite(value);
export const clampZoom = (zoom: number) => Math.max(MIN_ZOOM, Math.min(MAX_ZOOM, finite(zoom) ? zoom : 1));
export const worldPoint = (point: Point, camera: Camera): Point => ({x: (point.x - camera.x) / camera.zoom, y: (point.y - camera.y) / camera.zoom});
export function zoomAt(camera: Camera, anchor: Point, zoom: number): Camera {
  const z = clampZoom(zoom), point = worldPoint(anchor, camera);
  return {x: anchor.x - point.x * z, y: anchor.y - point.y * z, zoom: z};
}
export function boundsOf(nodes: Rect[]): Rect {
  if (!nodes.length) return {x: 0, y: 0, width: NODE_WIDTH, height: 100};
  const x = Math.min(...nodes.map(n => n.x)), y = Math.min(...nodes.map(n => n.y));
  return {x, y, width: Math.max(...nodes.map(n => n.x + n.width)) - x, height: Math.max(...nodes.map(n => n.y + n.height)) - y};
}
export function fitCamera(bounds: Rect, viewport: {width: number; height: number}, maxZoom = 1): Camera {
  const zoom = clampZoom(Math.min(maxZoom, Math.max(1, viewport.width - 128) / Math.max(1, bounds.width), Math.max(1, viewport.height - 156) / Math.max(1, bounds.height)));
  return {x: (viewport.width - bounds.width * zoom) / 2 - bounds.x * zoom, y: (viewport.height - bounds.height * zoom) / 2 - bounds.y * zoom, zoom};
}
export function inViewport(rect: Rect, camera: Camera, viewport: {width: number; height: number}, overscan = 200) {
  return rect.x * camera.zoom + camera.x < viewport.width + overscan && (rect.x + rect.width) * camera.zoom + camera.x > -overscan && rect.y * camera.zoom + camera.y < viewport.height + overscan && (rect.y + rect.height) * camera.zoom + camera.y > -overscan;
}
export function collectionGridPeriod(zoom: number) {
  const step=40*clampZoom(zoom);
  // Skip minor grid subdivisions while zoomed out, instead of making visual noise.
  return step*2**Math.max(0,Math.ceil(Math.log2(24/step)));
}
export function initialCollectionCamera(nodes: GraphNode[], viewport: {width:number;height:number}, saved?: Camera): Camera {
  if(saved && !(viewport.width<600&&!nodes.some(n=>!n.parent&&inViewport(n,saved,viewport,0))))return saved;
  const all=fitCamera(boundsOf(nodes),viewport);if(all.zoom>=.72)return all;
  const root=nodes.find(n=>!n.parent);if(!root)return all;
  const tree=fitCamera(boundsOf(nodes.filter(n=>n.root===root.id)),viewport);if(tree.zoom>=.55)return tree;
  const focused=fitCamera(boundsOf([root]),viewport);
  return {...focused,y:56-root.y*focused.zoom};
}

export function buildCollectionGraph(projects: CollectionProject[], spiders: Spider[], tasks: Record<string, TaskBranch>, collapsed: Set<string>, positions: Record<string, Point>, independentLabel: string, unknownProjectLabel: string) {
  const nodes: GraphNode[] = [], byId = new Map<string, GraphNode>(), children = new Map<string, GraphNode[]>();
  const add = (node: GraphNode) => {nodes.push(node); byId.set(node.id, node); if (node.parent) children.set(node.parent, [...(children.get(node.parent) || []), node]);};
  // Missing/inaccessible project records are never silently reclassified as independent.
  const known = new Set(projects.map(p => p._id));
  const roots = projects.filter(p => resourceId(p._id));
  for (const spider of spiders) if (!independentSpider(spider) && resourceId(spider.project_id) && !known.has(spider.project_id)) {
    known.add(spider.project_id);
    roots.push({_id: spider.project_id, name: spider.project_name || `${unknownProjectLabel} #${spider.project_id.slice(-6)}`, unresolved: true});
  }
  const makeRoot = (id: string, project?: CollectionProject) => {
    const members = spiders.filter(s => project ? s.project_id === project._id : independentSpider(s));
    const root: GraphNode = {id, kind: project ? 'project' : 'independent', root: id, title: project?.name || independentLabel, count: members.length, expanded: !collapsed.has(id), project, x: 0, y: 70, width: NODE_WIDTH, height: 86};
    add(root);
    if (!root.expanded) return;
    for (const spider of members) {
      if (!resourceId(spider._id)) continue;
      const id = spiderKey(spider._id), branch = spider.can_manage === false ? undefined : tasks[spider._id];
      add({id, kind: 'spider', root: root.id, parent: root.id, title: spider.name || `#${spider._id.slice(-6)}`, spider, branch, count: branch?.loaded ? branch.total : -1, expanded: spider.can_manage !== false && !collapsed.has(id), x: 0, y: 292, width: NODE_WIDTH, height: 116});
      if (spider.can_manage === false || collapsed.has(id)) continue;
      for (const task of branch?.rows || []) if (resourceId(task._id)) add({id: taskKey(task._id), kind: 'task', root: root.id, parent: id, title: `#${task._id.slice(-6)}`, task: {...task, spider}, count: 0, expanded: false, x: 0, y: 550, width: NODE_WIDTH, height: 170});
      if (branch?.loaded && branch.total > branch.rows.length) add({id: `more:${spider._id}`, kind: 'more', root: root.id, parent: id, title: '', spider, branch, count: branch.total - branch.rows.length, expanded: false, x: 0, y: 550, width: NODE_WIDTH, height: 170});
    }
  };
  roots.forEach(project => makeRoot(projectKey(project._id!), project));
  makeRoot(INDEPENDENT);
  const widths = new Map<string, number>();
  const measure = (id: string): number => { const row = children.get(id) || []; const width = Math.max(NODE_WIDTH, row.reduce((sum, n) => sum + measure(n.id), 0) + Math.max(0, row.length - 1) * 56); widths.set(id, width); return width; };
  const place = (node: GraphNode, left: number) => {
    const width = widths.get(node.id)!; node.x = left + (width - NODE_WIDTH) / 2;
    let cursor = left;
    for (const child of children.get(node.id) || []) {place(child, cursor); cursor += widths.get(child.id)! + 56;}
  };
  let cursor = 70, lastLeft = cursor;
  const rootNodes = nodes.filter(n => !n.parent);
  for (const [index, root] of rootNodes.entries()) {
    const width = measure(root.id), previous = rootNodes[index - 1];
    // Use spare vertical space beside a collapsed project, without introducing
    // enclosing zones or reducing the separation between actual project trees.
    const stackIndependent = root.id === INDEPENDENT && index > 1 && previous && !(children.get(previous.id)?.length);
    const left = stackIndependent ? lastLeft : cursor;
    place(root, left);
    if (stackIndependent) {
      for (const node of nodes) if (node.root === root.id) node.y += 300;
    } else {lastLeft = left; cursor += width + 320;}
  }
  // A manual position belongs to that exact node, not its neighbours/parent.
  for (const node of nodes) if (positions[node.id]) Object.assign(node, positions[node.id]);
  const edges: GraphEdge[] = nodes.filter(n => n.parent).map(node => {
    const parent = byId.get(node.parent!)!, ax = parent.x + parent.width / 2, ay = parent.y + parent.height, bx = node.x + node.width / 2, by = node.y;
    const mid = (ay + by) / 2;
    return {id: `${parent.id}/${node.id}`, from: parent.id, to: node.id, path: `M ${ax} ${ay} C ${ax} ${mid}, ${bx} ${mid}, ${bx} ${by}`};
  });
  return {nodes, edges};
}

export interface SavedCollectionView {version: 1; positions: Record<string, Point>; collapsed: string[]; camera?: Camera}
const nodeKey = (key: string) => /^(project|spider|task|more):[a-f0-9]{24}$/i.test(key) || key === INDEPENDENT;
// Treat browser storage as untrusted; persist only bounded coordinates and IDs.
export function parseCollectionView(raw: string | null): SavedCollectionView | undefined {
  try {
    if (!raw || raw.length > 300000) return;
    const data = JSON.parse(raw); if (data?.version !== 1) return;
    const positions: Record<string, Point> = {};
    for (const [key, value] of Object.entries(data.positions || {}).slice(0, 2000)) {
      const p = value as Point;
      if (nodeKey(key) && finite(p?.x) && finite(p?.y) && Math.abs(p.x) <= 1000000 && Math.abs(p.y) <= 1000000) positions[key] = {x: p.x, y: p.y};
    }
    const camera = data.camera;
    return {version: 1, positions, collapsed: Array.isArray(data.collapsed) ? data.collapsed.filter((key: unknown) => typeof key === 'string' && nodeKey(key)).slice(0, 2000) : [], camera: finite(camera?.x) && finite(camera?.y) && Math.abs(camera.x) <= 1000000 && Math.abs(camera.y) <= 1000000 && finite(camera?.zoom) ? {x: camera.x, y: camera.y, zoom: clampZoom(camera.zoom)} : undefined};
  } catch { return; }
}
