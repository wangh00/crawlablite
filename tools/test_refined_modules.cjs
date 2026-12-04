const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const root = path.resolve(__dirname, '..');
const read = name => fs.readFileSync(path.join(root, name), 'utf8');
const compiler = require('../frontend/node_modules/@vue/compiler-sfc');
const ts = require('../frontend/node_modules/typescript');
const sass = require('../frontend/node_modules/sass');
for (const name of ['components/layout/RefinedListHeading.vue', 'layouts/content/list/ListLayout.vue', 'views/login/Login.vue']) {
  const filename = 'frontend/src/' + name;
  const {descriptor, errors} = compiler.parse(read(filename), {filename}); assert.deepEqual(errors, []);
  const script = descriptor.scriptSetup ? compiler.compileScript(descriptor, {id: name}) : undefined;
  assert.deepEqual(compiler.compileTemplate({source: descriptor.template.content, filename, id: name, compilerOptions: {bindingMetadata: script?.bindings}}).errors, []);
  for (const style of descriptor.styles) assert.deepEqual(compiler.compileStyle({source: style.content, id: name, scoped: style.scoped, preprocessLang: style.lang}).errors, []);
}
const css = sass.compile(path.join(root, 'frontend/src/styles/refinedModules.scss')).css;
for (const match of css.matchAll(/([^{}]+)\{/g)) {
  const selector = match[1].trim();
  if (!selector.startsWith('@')) assert.ok(selector.includes(':root.crawlablite-refined'), selector);
}
assert.match(css, /pointer-events: none/);
assert.ok(!css.includes('.CodeMirror') && !css.includes('terminal-output'), 'keep editor and log themes intact');
console.log('PASS: shared headings/list/login templates compile; module styles are gated and native resize/editor boundaries retained.');
const context = {exports: {}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/refinedPage.ts'), {compilerOptions: {module: ts.ModuleKind.CommonJS}}).outputText, context);
const page = context.exports.refinedPage;
for (const key of ['nodes', 'projects', 'schedules', 'data-sources', 'users', 'tokens']) {
  assert.ok(page('/'+key, 'zh').description);
  assert.ok(page('/'+key+'/', 'en').description);
  assert.equal(page('/'+key+'/000000000000000000000001/overview', 'zh'), undefined, 'do not add list heading to details');
}
assert.equal(page('/tasks', 'zh'), undefined, 'task owns its heading');
assert.equal(page('/spiders', 'zh'), undefined, 'crawler owns its heading');
const list = read('frontend/src/layouts/content/list/ListLayout.vue');
assert.match(list, /v-if="refined && !embedded"/);
assert.match(list, /v-auth="ACTION_ADD"/);
assert.match(list, /props.actionFunctions\?\.getList\(\)/);
assert.match(read('frontend/src/router/index.ts'), /props: \{refined: true\}/);
assert.match(css, /flex-basis: 100% !important/);
assert.match(css, /\.run-command-card \.el-form-item__label\s*\{\s*color: #d8e8df/);
const frontendDefault=read('Dockerfile').match(/ARG FRONTEND_ASSET_DIR=(deployment\/frontend-[^\s]+)/)?.[1];
assert.ok(frontendDefault,'prebuilt UI must use a versioned release directory');
assert.ok(read('scripts/build-runtime-image.py').includes('default="'+frontendDefault+'"'),'Dockerfile and release builder must use the same UI');
console.log('PASS: bilingual metadata covers existing modules only, avoids duplicate/detail headings; embedded lists, permissions and request logic unchanged.');
