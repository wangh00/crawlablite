// No browser credentials, live network calls or production state.
const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const root = path.resolve(__dirname, '..');
const read = name => fs.readFileSync(path.join(root, name), 'utf8');
const ts = require('../frontend/node_modules/typescript');
const vue = require('../frontend/node_modules/vue');
const compiler = require('../frontend/node_modules/@vue/compiler-sfc');
const sass = require('../frontend/node_modules/sass');
function load(source, imports = {}) {
  const context = {exports: {}, setTimeout, clearTimeout, console, require(name) {
    if (name in imports) return imports[name];
    throw Error('Unexpected dependency: ' + name);
  }};
  vm.runInNewContext(ts.transpileModule(source, {compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020}}).outputText, context);
  return context.exports;
}
const files = ['layouts/NormalLayout.vue', 'layouts/components/Sidebar.vue', 'layouts/components/SidebarItem.vue', 'views/task/list/TaskList.vue', 'components/icon/UiIcon.vue'];
for (const file of files) {
  const filename = 'frontend/src/' + file;
  const {descriptor, errors} = compiler.parse(read(filename), {filename});
  assert.deepEqual(errors, []);
  const script = descriptor.scriptSetup ? compiler.compileScript(descriptor, {id: file}) : undefined;
  assert.deepEqual(compiler.compileTemplate({source: descriptor.template.content, filename, id: file, compilerOptions: {bindingMetadata: script?.bindings}}).errors, []);
  for (const style of descriptor.styles) assert.deepEqual(compiler.compileStyle({source: style.content, id: file, scoped: style.scoped, preprocessLang: style.lang}).errors, []);
}
const css = sass.compile(path.join(root, 'frontend/src/styles/refined.scss'), {style: 'expanded'}).css;
assert.ok(css.includes(':root.crawlablite-refined'));
assert.match(read('frontend/src/router/index.ts'), /props: \{refined: true\}/, 'approved shared theme must be enabled explicitly on the main route');
assert.match(read('frontend/src/layouts/NormalLayout.vue'), /refined: \{type: Boolean, default: false\}/);
for (const selector of css.matchAll(/([^{}]+)\{/g)) {
  const value = selector[1].trim();
  if (!value.startsWith('@')) assert.ok(value.includes('.crawlablite-refined'), value);
}
assert.match(read('frontend/src/views/task/list/TaskList.vue'), /pointer-events:none/); // inherited passive resize indicators
console.log('PASS: real templates and scoped stylesheet compile; approved theme enabled explicitly, reusable layout stays opt-out.');

const nav = load(read('frontend/src/utils/refinedNavigation.ts'));
const permitted = [{path: '/tasks', title: 'Tasks'}, {path: '/spiders', title: 'Crawlers'}, {path: '/custom', title: 'Custom', children: [{path: 'nested'}]}];
const grouped = nav.groupRefinedNavigation(permitted, 'zh');
assert.equal(grouped[0].title, '采集管理');
const all = grouped.flatMap(group => group.items);
assert.equal(all.length, permitted.length);
assert.ok(all.every(item => permitted.includes(item)), 'do not reconstruct/broaden menu permissions');
assert.ok(!all.some(item => ['/users', '/mounts'].includes(item.path)));
assert.equal(all.find(item => item.path === '/custom').children[0].path, 'nested');
assert.equal(nav.groupRefinedNavigation(permitted, 'en')[0].title, 'Collection');
assert.equal(nav.refinedNavigationIcon('/tasks'), 'list-todo');
assert.equal(nav.refinedNavigationIcon('/custom'), 'layers');
assert.match(read('frontend/src/components/icon/UiIcon.vue'), /from 'lucide-vue-next'/);
assert.ok(!read('frontend/src/components/icon/UiIcon.vue').includes('<svg'));
console.log('PASS: navigation groups reuse only permitted items, retain extensions/nesting and bilingual labels; icons come from Lucide.');

const taskSource = read('frontend/src/views/task/list/TaskList.vue');
assert.match(taskSource, /v-model="searchDraft"/);
assert.match(taskSource, /@keyup.enter="submitSearch\(\)"/);
assert.match(taskSource, /onBeforeUnmount\(cancelSearch\)/);
assert.match(taskSource, /if \(refined && searchDraft.value.trim\(\) !== filterValue.value.search\)/);
assert.match(taskSource, /v-auth="ACTION_ADD"/);
assert.match(taskSource, /refined&&!noActions&&canCreate/);
assert.match(css, /\[hidden\]\s*\{\s*display: none !important/);
assert.match(read('frontend/src/components/table/Table.vue'), /:resizable="isColumnResizable\(c\)"/);
assert.match(read('frontend/previews/refined-ui/vite.config.ts'), /host: '127.0.0.1'/);
assert.ok(!read('frontend/previews/refined-ui/vite.config.ts').includes('proxy:'));
console.log('PASS: task search is editable and debounced with teardown, Enter works; creation ACL and native resize are retained.');

(async () => {
  const base = load(read('frontend/previews/task-panel/fixture.ts'));
  const factory = load(read('frontend/previews/refined-ui/fixture.ts'), {'../task-panel/fixture': base});
  const fixture = factory.createRefinedFixture();
  const request = (url, method = 'get', data, params = {}) => fixture.adapter({url, method, data, params});
  const list = await request('/tasks');
  assert.equal(list.data.total, 14); assert.equal(list.data.data.length, 10);
  assert.equal(list.data.data[0].progress.snapshot.completed, 1286);
  const filtered = await request('/tasks', 'get', undefined, {conditions: JSON.stringify([{key: 'status', op: 'eq', value: 'running'}])});
  assert.equal(filtered.data.total, 4);
  const empty = await request('/tasks', 'get', undefined, {conditions: JSON.stringify([{key: 'cmd', op: 'c', value: 'no-match-preview'}])});
  assert.equal(empty.data.total, 0);
  await assert.rejects(() => request('http://203.0.113.10:8080/api/tasks'), /remote API/);
  await assert.rejects(() => request('/unknown-route'), /No fixture handler/);
  const before = fixture.state.rows.length;
  const created = await request('/tasks', 'post', JSON.stringify({spider_id: fixture.state.spiders[0]._id, cmd: 'python -u main.py', mode: 'random', priority: 5}));
  assert.equal(created.data.data.status, 'pending'); assert.equal(fixture.state.rows.length, before + 1);
  fixture.state.role = 'readonly';
  await assert.rejects(() => request('/tasks', 'post', '{}'), /Read-only/);
  const oldLock = JSON.parse(read('artifacts/refined-ui-preview-20261105/before/frontend/package-lock.json'));
  const newLock = JSON.parse(read('frontend/package-lock.json'));
  const changed = Object.keys(oldLock.packages).filter(key => oldLock.packages[key].version !== newLock.packages[key]?.version);
  assert.deepEqual(changed, [], 'do not upgrade unrelated dependencies');
  assert.equal(newLock.packages['node_modules/lucide-vue-next'].version, '0.468.0');
  console.log('PASS: in-memory filters/creation, remote and unknown calls refused, read-only enforced; no unrelated package version changed.');
  console.log('5 refined UI groups passed; production was never contacted.');
})().catch(error => {console.error(error); process.exitCode = 1;});
