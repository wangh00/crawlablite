// Presentation metadata only; does not add routes, actions or permissions.
const pages: Record<string, {title: string; zh: string; en: string}> = {
  '/nodes': {title: 'router.menuItems.nodes', zh: '查看节点状态、执行能力与运行环境。', en: 'Monitor node availability, execution capacity and runtimes.'},
  '/projects': {title: 'router.menuItems.projects', zh: '按业务组织爬虫，集中管理采集项目。', en: 'Organize crawlers and manage your collection projects.'},
  '/schedules': {title: 'router.menuItems.schedules', zh: '管理执行计划，按设定时间自动启动爬虫。', en: 'Schedule when your crawlers run automatically.'},
  '/data-sources': {title: 'router.menuItems.ds', zh: '配置平台入库连接，管理采集结果的存储位置。', en: 'Configure database connections for collected results.'},
  '/users': {title: 'router.menuItems.users', zh: '管理平台账号、角色与访问权限。', en: 'Manage platform accounts, roles and access.'},
  '/tokens': {title: 'router.menuItems.tokens', zh: '管理 API 访问令牌，连接 SDK 与 AI Skill。', en: 'Manage API tokens and connect your SDK or AI Skill.'},
  '/environments': {title: 'router.menuItems.environment', zh: '管理任务可用的环境变量。', en: 'Manage environment variables available to tasks.'},
  '/notifications': {title: 'router.menuItems.notification', zh: '管理任务事件的通知规则与发送渠道。', en: 'Configure notification rules and delivery channels.'},
  '/tags': {title: 'router.menuItems.tags', zh: '整理资源标签，方便筛选和调度。', en: 'Organize resource labels for filtering and scheduling.'},
};

export function refinedPage(path: string, locale: string) {
  const page = pages[path.replace(/\/$/, '')];
  return page ? {title: page.title, description: locale.startsWith('zh') ? page.zh : page.en} : undefined;
}
