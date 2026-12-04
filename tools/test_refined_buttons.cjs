const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const sass = require('../frontend/node_modules/sass');
const postcss = require('../frontend/node_modules/postcss');
const root = path.resolve(__dirname, '..');
const read = name => fs.readFileSync(path.join(root, name), 'utf8');
const css = sass.compile(path.join(root, 'frontend/src/styles/refinedButtons.scss')).css;
const ast = postcss.parse(css);
ast.walkRules(rule => assert.ok(rule.selector.includes(':root.crawlablite-refined'), rule.selector));
ast.walkDecls(decl => {
  for (const match of decl.value.matchAll(/#([\da-f]{3}|[\da-f]{6})\b/gi)) {
    const hex = match[1].length === 3 ? [...match[1]].map(x => x+x).join('') : match[1];
    const values = hex.match(/../g).map(x => parseInt(x, 16));
    assert.ok(Math.max(...values)-Math.min(...values) <= 10, 'Non-neutral button color: '+match[0]);
  }
  assert.ok(!/^(display|visibility|pointer-events|width|height|padding|font-size)$/.test(decl.prop), 'Do not override geometry or ACL: '+decl.prop);
});
const rules = [];
ast.walkRules(rule => rules.push(rule));
const base = rules.find(r => r.selector.endsWith(':where(button:not(.refined-sidebar-backdrop))'));
assert.ok(base, 'Exclude the mobile dismiss overlay');
for (const prop of ['background','color','border-color']) {
  assert.ok(base.nodes.some(n => n.prop === prop && n.important), 'Override hardcoded scoped '+prop);
}
const solid = rules.find(r => r.selector.includes('button.primary)') && !r.selector.includes(':hover'));
assert.ok(solid.nodes.some(n => n.prop === '--cl-action-bg' && n.value === '#18181b'));
assert.ok(solid.nodes.some(n => n.prop === '--cl-action-ink' && n.value === '#fff'));
const disabledIndex = rules.findIndex(r => r.selector.includes('button:disabled'));
assert.ok(disabledIndex > rules.findIndex(r => r.selector.includes('button.primary:hover')),
  'Disabled must win even when hovered or selected');
assert.ok(!/--(?:el|cl)-(?:success|danger|warning)-color:/.test(css), 'Keep semantic status colors');
const imports = read('frontend/src/styles/index.scss');
assert.ok(imports.indexOf("'./refinedButtons.scss'") > imports.indexOf("'./refinedModules.scss'"));
const login = read('frontend/src/views/login/Login.vue');
assert.match(login, /--login-accent: #18181b/);
assert.match(login, /login-submit:hover:not\(:disabled\) \{background:#27272a;border-color:#27272a/);
console.log('PASS: neutral solid/outline/native/button states, login, scoped override, semantic and ACL boundaries.');
