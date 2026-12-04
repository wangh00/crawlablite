const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path');
const compiler = require('../frontend/node_modules/@vue/compiler-sfc');
const dom = require('../frontend/node_modules/@vue/compiler-dom');
const root = path.resolve(__dirname, '..');
const read = file => fs.readFileSync(path.join(root, file), 'utf8');
const files = [
  'components/layout/RefinedListHeading.vue', 'views/home/Home.vue',
  'views/spider/list/SpiderList.vue', 'views/task/list/TaskList.vue',
  'views/guide/UsageGuide.vue', 'views/env/RuntimeEnvironments.vue',
  'views/env/deps/python/PythonEnvironmentManager.vue',
  'views/env/deps/node/NodeRuntimeManager.vue',
];
const headings = new Set(['refined-list-heading','modern-list-heading','home-heading',
  'home-panel-heading','task-page-heading','guide-heading','guide-section-heading',
  'runtime-heading','page-heading','node-heading']);
let titleCount = 0;
for (const file of files) {
  const filename = 'frontend/src/'+file;
  const {descriptor, errors} = compiler.parse(read(filename), {filename});
  assert.deepEqual(errors, [], filename);
  const script = descriptor.scriptSetup ? compiler.compileScript(descriptor, {id:file}) : undefined;
  const template = compiler.compileTemplate({source:descriptor.template.content, filename,
    id:file, compilerOptions:{bindingMetadata:script?.bindings}});
  assert.deepEqual(template.errors, [], filename);
  function walk(node, inHeading = false) {
    if (node.type === 1) {
      const classes = node.props.find(p => p.type === 6 && p.name === 'class')?.value?.content || '';
      inHeading ||= classes.split(/\s+/).some(c => headings.has(c));
      assert.ok(!(inHeading && node.tag === 'p'), filename+': heading subtitle still rendered');
      if (inHeading && ['h1','h2','component'].includes(node.tag)) titleCount++;
    }
    for (const child of node.children || []) walk(child, inHeading);
  }
  walk(dom.baseParse(descriptor.template.content));
}
assert.ok(titleCount >= 13, 'Page titles and guide/chart section titles remain');
const python = read('frontend/src/views/env/deps/python/PythonEnvironmentManager.vue');
for (const value of ['Python {{ selected.python_version }}','text.sharedEnvironment','text.installRisk','selected.error']) {
  assert.ok(python.includes(value), 'Do not remove runtime facts or safety messages: '+value);
}
assert.ok(read('frontend/src/views/task/list/TaskList.vue').includes('task-update'), 'Keep last-refresh time');
assert.ok(read('frontend/src/views/mount/NetworkMounts.vue').includes('row.error'), 'Keep mount failure details');
console.log('PASS: explanatory subtitles removed from shared/custom page and section headings; titles, environment facts, timestamps and safety messages retained.');
