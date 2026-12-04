// Presentation only. Callers must pass the already permission-filtered menu.
const definitions = [
  {key: 'workspace', zh: '工作空间', en: 'Workspace', paths: ['/home', '/guide', '/tools']},
  {key: 'collection', zh: '采集管理', en: 'Collection', paths: ['/collection-view', '/projects', '/spiders', '/tasks', '/schedules', '/data-sources']},
  {key: 'infrastructure', zh: '基础设施', en: 'Infrastructure', paths: ['/nodes', '/runtime-environments', '/mounts']},
  {key: 'access', zh: '访问管理', en: 'Access', paths: ['/users', '/tokens']},
];

export function groupRefinedNavigation(items: MenuItem[], locale: string) {
  const used = new Set<string>();
  const groups = definitions.map(section => ({
    key: section.key,
    title: locale.startsWith('zh') ? section.zh : section.en,
    items: section.paths.flatMap(path => {
      const item = items.find(candidate => candidate.path === path);
      if (!item) return [];
      used.add(path);
      return [item];
    }),
  })).filter(group => group.items.length > 0);
  const other = items.filter(item => !used.has(item.path || ''));
  if (other.length) groups.push({key: 'other', title: locale.startsWith('zh') ? '其他' : 'Other', items: other});
  return groups;
}

export function refinedNavigationIcon(path?: string) {
  return ({
    '/home': 'layout-dashboard', '/guide': 'book-open', '/tools':'wrench', '/collection-view': 'workflow', '/projects': 'folder',
    '/spiders': 'bot', '/tasks': 'list-todo', '/schedules': 'calendar-clock',
    '/data-sources': 'database', '/nodes': 'server', '/runtime-environments': 'layers',
    '/mounts': 'folder-open', '/users': 'users', '/tokens': 'key-round',
    '/system': 'settings',
  } as Record<string, string>)[path || ''] || 'layers';
}
