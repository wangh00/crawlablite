import {computed} from 'vue';
import {useI18n} from 'vue-i18n';
export const collectionZh = {
  view: '采集视图', search: '搜索节点', noMatches: '未找到节点', locate: '定位项目', chooseProject: '选择项目',
  autoLayout: '自动布局', fit: '查看全图', newProject: '新建项目', refresh: '刷新', independent: '独立爬虫', unknownProject: '项目', locateAgain: '重新定位选中项目',
  project: '项目', spider: '爬虫', task: '任务', group: '分组', details: '详情', files: '文件', logs: '查看日志', run: '新建任务',
  expand: '展开', collapse: '收起', expandTasks: '展开已有任务', collapseTasks: '收起任务', expandSpiders: '展开爬虫', collapseSpiders: '收起爬虫', drag: '拖动节点', moveOnly: '拖动仅调整视图，不改变归属',
  noTasks: '暂无任务', loading: '正在加载…', readFailed: '读取失败，点击重试', resourcesFailed: '读取失败，保留上次视图。', retry: '重试',
  runOpenFailed: '无法读取爬虫配置，请重试。',
  catalogOnly: '仅可浏览', managerOnly: '任务与配置仅管理者可见',
  moreResources: '加载更多项目 / 爬虫', resourceLimit: '已载入前 1000 条，请前往列表查看其余资源',
  moreTasks: '加载更多任务', allTasks: '全部任务', recent: '最近', countTasks: '个任务', countSpiders: '个爬虫', loadedSpiders: '已载入',
  empty: '还没有项目或爬虫', emptyAction: '前往爬虫列表创建', emptyProject: '暂无爬虫',
  zoomIn: '放大', zoomOut: '缩小', resetZoom: '恢复 100%', pan: '拖动画布', help: '操作说明', close: '关闭',
  helpBody: '拖动空白处平移，滚轮缩放。点击节点显示操作，拖动节点调整位置；右上角箭头只展开或收起已有节点。选择爬虫后点击“新建任务”，确认运行设置后才会启动。定位项目只移动视角，不隐藏其他项目。布局保存在当前浏览器，不影响爬虫配置。',
  keyboard: '键盘：方向键平移，+ / − 缩放，F 查看全图，Esc 取消选择。节点把手可用方向键移动。',
  autoConfirm: '自动布局会重置当前浏览器中的节点位置，不改变项目和爬虫的归属。继续？', confirm: '重新布局', cancel: '取消',
  minimap: '画布缩略图，点击定位', error: '错误', running: '运行中', pending: '排队中', finished: '已完成', cancelled: '已取消', abnormal: '异常', stopping: '停止中', unknown: '状态未知',
  partial: '仅显示已载入资源', layoutSaved: '布局已保存', storageBlocked: '浏览器禁止保存布局，本次仍可正常使用', locateDone: '已定位',
};
export const collectionEn: typeof collectionZh = {
  view: 'Collection view', search: 'Search nodes', noMatches: 'No nodes found', locate: 'Locate project', chooseProject: 'Choose a project',
  autoLayout: 'Auto layout', fit: 'Fit all', newProject: 'New project', refresh: 'Refresh', independent: 'Independent crawlers', unknownProject: 'Project', locateAgain: 'Recenter selected project',
  project: 'Project', spider: 'Crawler', task: 'Task', group: 'Group', details: 'Details', files: 'Files', logs: 'View logs', run: 'New task',
  expand: 'Expand', collapse: 'Collapse', expandTasks: 'Show existing tasks', collapseTasks: 'Hide tasks', expandSpiders: 'Show crawlers', collapseSpiders: 'Hide crawlers', drag: 'Move node', moveOnly: 'Moving nodes changes the view, not ownership',
  noTasks: 'No tasks yet', loading: 'Loading…', readFailed: 'Read failed. Retry', resourcesFailed: 'Read failed. Last view retained.', retry: 'Retry',
  runOpenFailed: 'Could not load crawler settings. Please retry.',
  catalogOnly: 'Catalog only', managerOnly: 'Tasks and settings are visible to managers only',
  moreResources: 'Load more projects / crawlers', resourceLimit: 'First 1,000 records loaded. Open lists for the remaining resources.',
  moreTasks: 'Load more tasks', allTasks: 'All tasks', recent: 'Latest', countTasks: 'tasks', countSpiders: 'crawlers', loadedSpiders: 'Loaded',
  empty: 'No projects or crawlers yet', emptyAction: 'Create a crawler in the list', emptyProject: 'No crawlers yet',
  zoomIn: 'Zoom in', zoomOut: 'Zoom out', resetZoom: 'Reset to 100%', pan: 'Pan canvas', help: 'Help', close: 'Close',
  helpBody: 'Drag the background to pan; scroll to zoom. Select nodes for actions; drag nodes to reposition them. Corner arrows only show or hide existing nodes. Select a crawler and choose New task to review settings before starting. Locating a project moves the camera without hiding other projects. Layout is saved in this browser only.',
  keyboard: 'Keyboard: arrows to pan, + / − to zoom, F to fit, Esc to clear selection. Use arrows on a node grip to move it.',
  autoConfirm: 'Reset node positions in this browser? Project and crawler ownership will not change.', confirm: 'Reset layout', cancel: 'Cancel',
  minimap: 'Canvas minimap. Click to locate', error: 'Error', running: 'Running', pending: 'Queued', finished: 'Finished', cancelled: 'Cancelled', abnormal: 'Abnormal', stopping: 'Stopping', unknown: 'Unknown status',
  partial: 'Showing loaded resources only', layoutSaved: 'Layout saved', storageBlocked: 'Browser storage is unavailable; layout will last for this visit only', locateDone: 'Located',
};
export const useCollectionViewText = () => {const {locale} = useI18n(); return computed(() => locale.value.startsWith('zh') ? collectionZh : collectionEn);};
