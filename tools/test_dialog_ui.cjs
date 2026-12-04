// Check the shared modal contract and execute its real draft/close composables.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const vue = require('../frontend/node_modules/vue');
const ts = require('../frontend/node_modules/typescript');
const sfc = require('../frontend/node_modules/@vue/compiler-sfc');

const root = path.join(__dirname, '../frontend/src');
const read = file => fs.readFileSync(path.join(root, file), 'utf8');
function* vueFiles(dir) {
  for (const item of fs.readdirSync(dir, {withFileTypes: true})) {
    const file = path.join(dir, item.name);
    if (item.isDirectory()) yield* vueFiles(file);
    else if (file.endsWith('.vue')) yield file;
  }
}
for (const file of vueFiles(root)) {
  const text = fs.readFileSync(file, 'utf8');
  if (path.basename(file) !== 'WindowDialog.vue') {
    assert.doesNotMatch(text, /<el-dialog(?=[\s>])/, file + ' bypasses the shared viewport overlay');
  }
  for (const tag of text.match(/<el-drawer\b[^>]+>/g) || []) assert.match(tag, /\bappend-to-body\b/, file);
}
const win = 'components/dialog/WindowDialog.vue';
const {descriptor, errors} = sfc.parse(read(win), {filename: win});
assert.deepEqual(errors, []);
const script = sfc.compileScript(descriptor, {id: win});
assert.deepEqual(sfc.compileTemplate({
  id: win, filename: win, source: descriptor.template.content,
  compilerOptions: {bindingMetadata: script.bindings, isTS: true},
}).errors, []);
assert.match(descriptor.template.content, /\bappend-to-body\b/);
assert.match(descriptor.template.content, /:close-on-click-modal="closeOnClickModal && !busy"/);
assert.doesNotMatch(read('components/dialog/Dialog.vue'), /v-html="title"/);
assert.match(read('components/dialog/CreateEditDialog.vue'), /props\.type === 'create' && !props\.noBatch/);
assert.match(read('components/token/TokenCreateDialog.vue'), /:close-on-click-modal="!rawToken"/);

const prompts = [];
let unmount;
let safeFocus = 0;
const imports = {
  vue: {...vue, onBeforeUnmount: callback => {unmount = callback;}},
  'vue-i18n': {useI18n: () => ({t: key => key})},
  'element-plus': {
    ElMessageBox: options => new Promise((resolve, reject) => prompts.push({options, resolve, reject})),
  },
};
const context = {
  exports: {},
  document: {querySelectorAll: () => [{focus: () => {safeFocus++;}}]},
  require: name => imports[name],
};
vm.runInNewContext(ts.transpileModule(read('components/dialog/useDialogDismiss.ts'), {
  compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020},
}).outputText, context);
const {useDialogDismiss, useDialogDirty} = context.exports;
const scope = vue.effectScope();
const open = vue.ref(false), busy = vue.ref(false), draft = vue.ref({name: '', selected: []});
const {dirty, requestClose} = scope.run(() => {
  const dirty = useDialogDirty(() => open.value, () => draft.value);
  vue.watch(open, value => {if (value) draft.value.generated = 'derived on open';});
  return {dirty, requestClose: useDialogDismiss(() => open.value, () => busy.value, () => dirty.value)};
});
let closes = 0;
const close = () => {closes++; open.value = false;};

(async () => {
  await requestClose(close);
  assert.equal(closes, 0);
  open.value = true;
  await vue.nextTick();
  assert.equal(dirty.value, false, 'derived form defaults are not edits');
  await requestClose(close);
  assert.equal(closes, 1, 'an untouched window closes at once');
  open.value = true;
  await vue.nextTick();
  busy.value = true;
  await requestClose(close);
  assert.equal(closes, 1);
  assert.equal(prompts.length, 0, 'busy dialogs neither close nor prompt');
  busy.value = false;
  draft.value.description = 'typed and cleared';
  delete draft.value.description;
  draft.value.description = '';
  assert.equal(dirty.value, false, 'clearing a previously empty input is not a change');
  draft.value.selected.push('');
  assert.equal(dirty.value, true, 'an explicit empty array element is meaningful');
  draft.value.selected.pop();
  draft.value.selected.push('extra-field');
  assert.equal(dirty.value, true, 'state changes inside controls count without DOM click heuristics');
  let pending = requestClose(close);
  await requestClose(close);
  assert.equal(prompts.length, 1, 'repeated backdrop/Escape opens just one confirmation');
  const first = prompts.shift();
  assert.equal(first.options.closeOnClickModal, false);
  assert.equal(first.options.cancelButtonClass, 'cl-keep-editing');
  first.reject('cancel');
  await pending;
  assert.equal(safeFocus, 1);
  assert.equal(closes, 1);
  assert.equal(open.value, true);
  assert.equal(draft.value.selected[0], 'extra-field', 'Keep editing retains the draft');
  draft.value.selected.pop();
  assert.equal(dirty.value, false);
  draft.value.name = 'first draft';
  pending = requestClose(close);
  const oldPrompt = prompts.shift();
  open.value = false;
  await vue.nextTick();
  draft.value = {name: '', selected: []};
  open.value = true;
  await vue.nextTick();
  draft.value.name = 'new draft';
  const nextPending = requestClose(close);
  const newPrompt = prompts.shift();
  oldPrompt.resolve('confirm');
  await pending;
  assert.equal(open.value, true, 'a confirmation from the previous opening never closes a new window');
  assert.equal(closes, 1);
  newPrompt.resolve('confirm');
  await nextPending;
  assert.equal(closes, 2);
  await vue.nextTick();
  open.value = true;
  await vue.nextTick();
  draft.value.name = 'busy after prompt';
  pending = requestClose(close);
  busy.value = true;
  prompts.shift().resolve('confirm');
  await pending;
  assert.equal(closes, 2);
  busy.value = false;
  pending = requestClose(close);
  unmount();
  prompts.shift().resolve('confirm');
  await pending;
  assert.equal(closes, 2, 'a late confirmation after unmount does nothing');
  console.log('PASS: shared overlay, click-outside policy, draft comparison, safe confirmation focus, busy and stale guards.');
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
}).finally(() => scope.stop());
