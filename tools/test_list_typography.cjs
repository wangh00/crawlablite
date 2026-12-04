const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const crypto = require('node:crypto');
const sass = require('../frontend/node_modules/sass');
const postcss = require('../frontend/node_modules/postcss');
const ts = require('../frontend/node_modules/typescript');
const root = path.resolve(__dirname, '..');
const read = name => fs.readFileSync(path.join(root, name), 'utf8');
const css = sass.compile(path.join(root, 'frontend/src/styles/listTypography.scss')).css;
const ast = postcss.parse(css), rules = [];
ast.walkRules(rule => {
  assert.ok(rule.selector.includes(':root.crawlablite-refined'), 'opt-in scope: '+rule.selector);
  assert.ok(!/CodeMirror|console-output|terminal-output/.test(rule.selector), 'keep editor and log font boundaries');
  rules.push(rule);
});
const find = selector => rules.find(r => r.selector.includes(selector));
const decl = (rule, key) => rule.nodes.find(n => n.prop === key)?.value;
assert.match(css, /--cl-list-font: var\(--cl-ui-font\)/);
assert.ok(!/@font-face|https?:|url\(/.test(css), 'list styles use the shared local font, never a CDN');
assert.equal(decl(find('.list-layout .el-table,'), 'font-size'), '14px');
assert.equal(decl(find('th.el-table__cell,'), 'font-weight'), '600');
assert.equal(decl(find('.task-list .task-identity-name'), 'font-weight'), '600');
assert.equal(decl(find('.task-list .task-identity-meta,'), 'font-size'), '12px');
assert.match(css, /\.spider-entry-command\s*\{[^}]*text-overflow: ellipsis/);
assert.match(css, /\.spider-entry-command\s*\{[^}]*var\(--cl-list-mono\)/);
assert.ok(!/\.el-button[^{}]*\{/.test(css), 'do not undo black button styling');
for(const selector of ['.mount-table th','.result-table th','.python-environments-page .inventory th']) assert.ok(find(selector),selector);
const imports = read('frontend/src/styles/index.scss');
assert.ok(imports.indexOf("'./fontFaces.scss'") < imports.indexOf("'./refined.scss'"));
assert.ok(imports.indexOf("'./listTypography.scss'") > imports.indexOf("'./refinedButtons.scss'"));
assert.match(imports, /font-family: var\(--cl-ui-font\)/);
assert.match(read('frontend/src/styles/refined.scss'), /font: 14px\/1\.5 var\(--cl-ui-font\)/);
assert.match(read('frontend/src/views/login/Login.vue'), /font-family: var\(--cl-ui-font\)/);

// A font stack is not proof of a new font. Check the actual vendored binaries,
// exact hashes, all Unicode mappings, real variable weights and local build URLs.
const fontCss = sass.compile(path.join(root, 'frontend/src/styles/fontFaces.scss')).css;
const fontAst = postcss.parse(fontCss), faces = [];
fontAst.walkAtRules('font-face', rule => faces.push(rule));
const manifest = JSON.parse(read('frontend/public/fonts/noto-sans-sc/manifest.json'));
const fontDir = path.join(root, manifest.source_asset_directory);
assert.equal(manifest.family, 'Noto Sans SC');
assert.deepEqual(manifest.weight_range, [400, 700]);
assert.match(fontCss, /--cl-ui-font: "Noto Sans SC"/);
assert.ok(!/https?:|local\(/.test(fontCss), 'font display must work without internet or installed fonts');
assert.equal(faces.length, manifest.files.length);
assert.ok(faces.length > 50 && faces.length < 200, 'Unicode subsets, not one blocking CJK download');
assert.ok(manifest.files.reduce((n, f) => n + f.bytes, 0) < 6 * 1024 * 1024);
assert.deepEqual(fs.readdirSync(fontDir).sort(), manifest.files.map(f => f.file).sort());
const covered = new Set();
for (const face of faces) {
  assert.equal(decl(face, 'font-family'), '"Noto Sans SC"');
  assert.equal(decl(face, 'font-style'), 'normal');
  assert.equal(decl(face, 'font-weight'), '400 700');
  assert.equal(decl(face, 'font-display'), 'swap');
  const url = decl(face, 'src').match(/url\("?([^\s"\)]+)"?\)/)?.[1];
  assert.ok(url?.startsWith('../assets/fonts/noto-sans-sc/'), url);
  const entry = manifest.files.find(f => f.file === path.basename(url));
  assert.ok(entry, url);
  const bytes = fs.readFileSync(path.join(fontDir, entry.file));
  assert.equal(bytes.subarray(0, 4).toString(), 'wOF2');
  assert.equal(bytes.readUInt32BE(8), bytes.length);
  assert.equal(bytes.length, entry.bytes);
  assert.equal(crypto.createHash('sha256').update(bytes).digest('hex'), entry.sha256);
  for (const token of decl(face, 'unicode-range').split(/,\s*/)) {
    const [lo, hi = lo] = token.replace(/^U\+/i, '').split('-').map(s => parseInt(s, 16));
    assert.ok(lo >= 0 && hi >= lo && hi <= 0x10ffff, token);
    for (let n = lo; n <= hi; n++) covered.add(n);
  }
}
for (const char of '爬虫名称启动入口任务当前阶段进度运行环境挂载用户名邮箱角色项目节点定时数据源令牌使用说明焚烧数据检测平台全部中文ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789') {
  assert.ok(covered.has(char.codePointAt(0)), 'missing UI glyph: ' + char);
}
assert.match(read('frontend/public/fonts/noto-sans-sc/OFL.txt'), /SIL OPEN FONT LICENSE Version 1\.1/);
const locales = ['zh','en'].map(lang => {
  const context={exports:{}};
  vm.runInNewContext(ts.transpileModule(read(`frontend/src/i18n/lang/${lang}/modern-ui.ts`),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);
  return context.exports.default;
});
assert.equal(locales[0].spiderEntry, '启动入口');assert.equal(locales[1].spiderEntry,'Startup command');
assert.deepEqual(Object.keys(locales[0]),Object.keys(locales[1]));
console.log('PASS: real self-hosted Noto Sans SC WOFF2 with exact hashes, Unicode subsets/coverage, variable 400–700, offline menu/form/list font, 14px body / 13px semibold headers, native lists, bilingual startup entry, editor/icon/button boundaries preserved.');
