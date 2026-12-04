// Compile the real action SFC. All navigation, confirmations and mutations stay in memory.
const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const vue = require('../frontend/node_modules/vue');
const ts = require('../frontend/node_modules/typescript');
const sfc = require('../frontend/node_modules/@vue/compiler-sfc');
const {renderToString} = require('../frontend/node_modules/@vue/server-renderer');
const read = file => fs.readFileSync(path.join(__dirname, '..', file), 'utf8');
function load(source, imports = {}) {
  const context = {exports: {}, require(name) {
    if (name in imports) return imports[name];
    throw Error('Unexpected import ' + name);
  }};
  vm.runInNewContext(ts.transpileModule(source, {compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020}}).outputText, context);
  return context.exports;
}
const ownership = load(read('frontend/src/utils/ownership.ts'));
const progress = load(read('frontend/src/utils/taskProgress.ts'));
const locale = vue.ref('zh');
const text = load(read('frontend/src/utils/taskPanelText.ts'), {vue, 'vue-i18n': {useI18n: () => ({locale})}});
const {descriptor, errors} = sfc.parse(read('frontend/src/components/task/TaskRowActions.vue'));
assert.deepEqual(errors, []);
const script = sfc.compileScript(descriptor, {id: 'task-table-controls'});
const template = sfc.compileTemplate({source: descriptor.template.content, filename: 'TaskRowActions.vue', id: 'task-table-controls', compilerOptions: {bindingMetadata: script.bindings}});
assert.deepEqual(template.errors, []);
for (const style of descriptor.styles) assert.deepEqual(sfc.compileStyle({source: style.content, id: 'task-table-controls', scoped: true}).errors, []);

async function boot({task = {_id: 'task-1', status: 'error'}, detail = false, showDelete = false, role = 'admin', denied = []} = {}) {
  const calls = [], confirmations = [];
  const store = {
    state: vue.reactive({task: {operations: {}, detailTarget: ''}, layout: {actionVisibleFn: (_, action) => !denied.includes(action)}}),
    getters: {'user/me': {_id: 'viewer', role}},
    commit(...args) { calls.push(['commit', ...args]); },
    async dispatch(...args) { calls.push(['dispatch', ...args]); return args[0] === 'task/operate' ? {ok: true} : undefined; },
  };
  const component = load(script.content, {
    vue, vuex: {useStore: () => store},
    'vue-router': {useRoute: () => ({path: '/tasks', params: {}}), useRouter: () => ({push: route => calls.push(['push', route])})},
    'element-plus': {ElMessageBox: {confirm: async (...args) => {confirmations.push(args);}}},
    '@/utils/ownership': ownership, '@/utils/taskProgress': progress, '@/utils/taskPanelText': text,
  }).default;
  let ui;
  const setup = component.setup;
  component.setup = (props, ctx) => (ui = setup(props, ctx));
  component.render = load(template.code, {vue}).render;
  const app = vue.createSSRApp({render: () => vue.h(component, {task, detail, showDelete})});
  app.config.warnHandler = () => {};
  app.component('ElTooltip', {setup: (_, ctx) => () => ctx.slots.default?.()});
  app.component('RouterLink', {props: ['to'], setup: (props, ctx) => () => vue.h('a', {...ctx.attrs, href: props.to}, ctx.slots.default?.())});
  app.component('FontAwesomeIcon', {props: ['icon'], setup: (props, ctx) => () => vue.h('svg', {...ctx.attrs, 'data-icon': props.icon[1]})});
  app.component('ElDropdown', {setup: (_, ctx) => () => vue.h('div', [ctx.slots.default?.(), ctx.slots.dropdown?.()])});
  app.component('ElDropdownMenu', {setup: (_, ctx) => () => vue.h('ul', ctx.slots.default?.())});
  app.component('ElDropdownItem', {props: ['command', 'disabled'], setup: (props, ctx) => () => vue.h('li', {'data-command': props.command, 'aria-disabled': !!props.disabled}, ctx.slots.default?.())});
  app.component('ElButton', {props: ['disabled'], setup: (props, ctx) => () => vue.h('button', {...ctx.attrs, disabled: props.disabled}, ctx.slots.default?.())});
  return {html: await renderToString(app), ui, store, calls, confirmations};
}

(async () => {
  const list = await boot();
  assert.equal((list.html.match(/class="task-action-button /g) || []).length, 3);
  assert.match(list.html, /<button[^>]+view-btn[^>]+aria-label="查看"/);
  assert.match(list.html, /<a[^>]+view-logs-btn[^>]+aria-label="日志"[^>]+href="\/tasks\/task-1\/logs"/);
  for (const icon of ['search', 'file-alt', 'ellipsis-h']) assert.ok(list.html.includes(`data-icon="${icon}"`));
  assert.ok(!/<a[^>]*>\s*<button/.test(list.html), 'log navigation remains a real link, not nested interactive controls');
  assert.match(list.html, /aria-haspopup="menu"/);
  await list.ui.operate('logs'); await list.ui.operate('data');
  assert.deepEqual(list.calls, [['push', '/tasks/task-1/logs'], ['push', '/tasks/task-1/data']]);
  console.log('PASS: bordered icon controls keep accessible names, real log links and menu semantics.');

  const readonly = await boot({role: 'readonly'});
  assert.ok(readonly.html.includes('view-btn') && readonly.html.includes('view-logs-btn'));
  for (const command of ['restart', 'cancel', 'delete']) {
    assert.ok(!readonly.html.includes(`data-command="${command}"`));
    await readonly.ui.operate(command);
  }
  assert.equal(readonly.calls.length, 0); assert.equal(readonly.confirmations.length, 0);
  const hidden = await boot({denied: ['view', 'viewLogs', 'viewData', 'restart', 'cancel', 'delete']});
  assert.ok(!hidden.html.includes('task-action-button'));
  await hidden.ui.operate('logs'); assert.equal(hidden.calls.length, 0);
  console.log('PASS: read-only users keep read controls; hidden or unauthorized actions stay unavailable.');

  const active = await boot({task: {_id: 'active', status: 'cancelled', execution_claimed: true}});
  assert.match(active.html, /data-command="restart" aria-disabled="true"/);
  assert.ok(!active.html.includes('data-command="delete"'));
  await active.ui.operate('restart'); await active.ui.operate('delete');
  assert.equal(active.calls.length, 0);
  await active.ui.operate('cancel'); assert.equal(active.confirmations.length, 1);
  assert.equal(active.calls[0][1], 'task/operate'); assert.equal(active.calls[0][2].kind, 'cancel');
  for (const stage of ['submitting', 'uncertain']) {
    list.store.state.task.operations['task-1'] = {stage};
    assert.equal(list.ui.busy.value, true);
    const before = list.calls.length;
    await list.ui.operate('restart'); await list.ui.operate('delete');
    assert.equal(list.calls.length, before, 'button styling must not bypass duplicate-submit guards');
  }
  const detail = await boot({detail: true});
  assert.ok(!detail.html.includes('view-btn') && !detail.html.includes('view-logs-btn'));
  assert.ok(detail.html.includes('重新运行'));
  for(const duplicate of ['完整日志','查看数据','ellipsis-h','task-delete-button']) assert.ok(!detail.html.includes(duplicate),duplicate);
  const overview = await boot({detail:true,showDelete:true});
  assert.ok(overview.html.includes('task-delete-button') && overview.html.includes('删除记录'));
  assert.ok(!overview.html.includes('ellipsis-h'));
  await overview.ui.operate('delete');assert.equal(overview.confirmations.length,1);assert.equal(overview.calls[0][2].kind,'delete');
  for(const options of [{role:'readonly'},{denied:['delete']},{task:{_id:'a',status:'running'}},{task:{_id:'a',status:'cancelled',execution_claimed:true}}]){
    const guarded=await boot({...options,detail:true,showDelete:true});assert.ok(!guarded.html.includes('task-delete-button'));
  }
  assert.match(read('frontend/src/views/task/detail/TaskDetail.vue'),/:show-delete="activeTabName==='overview'"/);
  locale.value = 'en'; const english = await boot(); locale.value = 'zh';
  assert.ok(english.html.includes('aria-label="Inspect"') && english.html.includes('aria-label="Logs"'));
  console.log('PASS: active/stopping tasks, duplicate submissions, detail controls and translations are preserved.');

  const table = sfc.parse(read('frontend/src/views/task/list/TaskList.vue')).descriptor;
  const localStyle = table.styles.map(style => style.content).join('\n');
  for (const style of table.styles) assert.deepEqual(sfc.compileStyle({source: style.content, id: 'task-list-controls', scoped: true}).errors, []);
  assert.ok(table.styles.every(style => style.scoped));
  assert.match(localStyle, /th\.el-table__cell:not\(\.gutter\)[^{]+\{\s*border-right:1px solid/);
  assert.match(localStyle, /td\.el-table__cell:not\(:last-child\)[^{]+\{\s*border-right:1px solid/);
  assert.match(localStyle, /::after\)[^{]*\{[^}]*pointer-events:none/);
  assert.match(localStyle, /el-table__column-resize-proxy\)[^{]*\{\s*border-left:2px solid/);
  const nativeTable = read('frontend/src/components/table/Table.vue');
  assert.match(nativeTable, /:resizable="isColumnResizable\(c\)"/);
  assert.match(nativeTable, /\sborder\s/);
  console.log('PASS: task-only column borders and passive resize indicators keep native drag events with stable independent widths.');
  console.log('4 task-table control groups passed; no server connection or real task mutation.');
})().catch(error => {console.error(error); process.exitCode = 1;});
