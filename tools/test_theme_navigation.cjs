// Real theme/navigation modules; all DOM, storage and lifecycle effects isolated.
const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const vue = require('../frontend/node_modules/vue');
const ts = require('../frontend/node_modules/typescript');
const sfc = require('../frontend/node_modules/@vue/compiler-sfc');
const sass = require('../frontend/node_modules/sass');
const root = path.resolve(__dirname, '..'), read = f => fs.readFileSync(path.join(root, f), 'utf8');
function load(source, imports = {}, globals = {}) {
  const context = {exports:{}, ...globals, require(n) {if (n in imports) return imports[n]; throw Error('Unexpected import: '+n);}};
  vm.runInNewContext(ts.transpileModule(source, {compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText, context);
  return context.exports;
}
function themeTest(blocked) {
  const values = new Map(), writes = [], events = new Map();
  const document = {documentElement:{dataset:{theme:'light'},style:{}}};
  const storage = {getItem:k=>{if(blocked)throw Error('Storage disabled'); return values.get(k)??null;},setItem:(k,v)=>{if(blocked)throw Error('Storage disabled');values.set(k,v);writes.push(k);}};
  const window = {addEventListener:(k,f)=>events.set(k,f),removeEventListener:(k,f)=>{if(events.get(k)===f)events.delete(k);}};
  const m = load(read('frontend/src/utils/theme.ts'), {vue}, {document,window,localStorage:storage});
  m.initTheme();const ui = m.useTheme();assert.equal(ui.isDark.value,false);
  ui.toggleTheme();assert.equal(ui.isDark.value,true);assert.equal(document.documentElement.dataset.theme,'dark');
  assert.equal(document.documentElement.style.colorScheme,'dark');
  if (!blocked) {assert.equal(values.get(m.THEME_KEY),'dark');m.initTheme();assert.equal(ui.isDark.value,true);}
  ui.toggleTheme();assert.equal(ui.theme.value,'light');
  const cleanup = m.startThemeSync();assert.equal(events.size,1);
  events.get('storage')({key:'token',newValue:'dark'});assert.equal(ui.theme.value,'light');
  events.get('storage')({key:m.THEME_KEY,newValue:'dark'});assert.equal(ui.theme.value,'dark');
  events.get('storage')({key:m.THEME_KEY,newValue:'not-a-theme'});assert.equal(ui.theme.value,'light');
  events.get('storage')({key:null,newValue:null});assert.equal(ui.theme.value,'light');
  m.startThemeSync();assert.equal(events.size,1,'Only one cross-tab listener');cleanup();assert.equal(events.size,1,'Old cleanup cannot remove new listener');
  const finalCleanup=m.startThemeSync();finalCleanup();assert.equal(events.size,0);
  assert.ok(writes.every(k=>k===m.THEME_KEY),'Appearance never overwrites auth/session keys');
}
themeTest(false);themeTest(true);
for (const initial of ['dark','light','invalid',null]) {
  const document={documentElement:{dataset:{},style:{}}};
  vm.runInNewContext(read('frontend/public/theme-init.js'),{document,localStorage:{getItem:()=>initial}});
  assert.equal(document.documentElement.dataset.theme,initial==='dark'?'dark':'light');
}
const initialDoc={documentElement:{dataset:{},style:{}}};
vm.runInNewContext(read('frontend/public/theme-init.js'),{document:initialDoc,localStorage:{getItem:()=>{throw Error('denied');}}});
assert.equal(initialDoc.documentElement.dataset.theme,'light');
assert.ok(read('frontend/index.html').indexOf('/theme-init.js')<read('frontend/index.html').indexOf('/src/main.ts'));
console.log('PASS: early theme restore, two-way switching, invalid/blocked storage, cross-tab sync, teardown and auth-key isolation.');

const mounted=[],unmounted=[],watchers=[],frames=new Map(),events=new Map();let seq=0,resizeCb,mutationCb,disconnects=0;
class RO{constructor(f){resizeCb=f;}observe(){}disconnect(){disconnects++;}}
class MO{constructor(f){mutationCb=f;}observe(){}disconnect(){disconnects++;}}
const raf=f=>{frames.set(++seq,f);return seq;},cancel=id=>frames.delete(id),flush=()=>{const batch=[...frames.values()];frames.clear();batch.forEach(f=>f());};
let target={left:8,top:314,width:221,height:37};
const menu={},selected={getBoundingClientRect:()=>target};
const parent={scrollTop:0,scrollLeft:0,clientTop:0,clientLeft:0,getBoundingClientRect:()=>({left:0,top:82}),querySelectorAll:()=>[selected],querySelector:()=>menu};
const sliding=load(read('frontend/src/utils/useSlidingNavigation.ts'),{vue:{...vue,onMounted:f=>mounted.push(f),onBeforeUnmount:f=>unmounted.push(f),watch:(g,f)=>{watchers.push(f);return ()=>{disconnects++;};}}},{ResizeObserver:RO,MutationObserver:MO,requestAnimationFrame:raf,cancelAnimationFrame:cancel,window:{addEventListener:(k,f)=>events.set(k,f),removeEventListener:(k,f)=>{if(events.get(k)===f)events.delete(k);}}});
const ui=sliding.useSlidingNavigation(vue.shallowRef(parent),()=>['/tasks']);mounted[0]();flush();
assert.equal(ui.indicatorStyle.value.transform,'translate3d(8px, 232px, 0)');assert.equal(ui.indicatorStyle.value.width,'221px');assert.equal(ui.indicatorReady.value,false);flush();assert.equal(ui.indicatorReady.value,true);
target={left:8,top:173,width:221,height:37};watchers[0]();resizeCb();mutationCb();assert.equal(frames.size,1,'Layout changes coalesce to one animation frame');flush();assert.equal(ui.indicatorStyle.value.transform,'translate3d(8px, 91px, 0)');
parent.scrollTop=50;target.top=123;resizeCb();flush();assert.equal(ui.indicatorStyle.value.transform,'translate3d(8px, 91px, 0)','Scroll coordinates remain content-relative');
target={left:6,top:123,width:52,height:37};resizeCb();flush();assert.equal(ui.indicatorStyle.value.width,'52px');
parent.querySelectorAll=()=>[];mutationCb();flush();assert.equal(ui.indicatorStyle.value.visibility,'hidden');
resizeCb();unmounted[0]();assert.equal(frames.size,0);assert.equal(events.size,0);assert.equal(disconnects,3);
mutationCb();assert.equal(frames.size,0,'No callbacks after teardown');
console.log('PASS: stable moving layer, real element geometry, scroll/collapse/permission changes, frame coalescing and full observer cleanup.');

for(const f of ['layouts/components/Header.vue','layouts/components/Sidebar.vue','views/home/Home.vue','views/task/detail/TaskDetail.vue','views/task/detail/actions/TaskDetailActionsCommon.vue']) {
 const filename='frontend/src/'+f,{descriptor,errors}=sfc.parse(read(filename),{filename});assert.deepEqual(errors,[]);
 const script=descriptor.scriptSetup?sfc.compileScript(descriptor,{id:f}):undefined;
 assert.deepEqual(sfc.compileTemplate({source:descriptor.template.content,filename,id:f,compilerOptions:{bindingMetadata:script?.bindings}}).errors,[]);
}
const source=read('frontend/src/styles/themes.scss'),css=sass.compileString(source).css;
assert.match(css,/data-theme=dark|data-theme="dark"|data-theme='dark'/);
assert.match(css,/prefers-reduced-motion/);assert.match(css,/transition: none/);
assert.match(source,/transition: transform 280ms/);assert.ok(!/filter:\s*invert|transition:\s*all/.test(source));
assert.match(source,/\.el-menu-item:hover,\.sidebar\.refined-sidebar \.el-sub-menu__title:hover \{background: #25312a !important/,'Dark hover must override the legacy important light background');
assert.match(source,/\.sliding-navigation \.el-menu-item\.is-active \{background: transparent !important; color: var\(--ui-selection-text\)/,'Active hover must not cover the moving green layer');
assert.match(read('frontend/src/layouts/components/Sidebar.vue'),/v-if="refined" class="sidebar-selection-indicator"/);
assert.ok(!read('frontend/src/layouts/components/Sidebar.vue').includes(':key="activePath"'),'Do not recreate the selected layer per route');
for(const locale of ['zh','en']) {const t=load(read(`frontend/src/i18n/lang/${locale}/modern-ui.ts`)).default;for(const k of ['themeToDark','themeToLight','themeDark','themeLight'])assert.ok(t[k]);}
function ratio(a,b){const lum=c=>{const v=c.slice(1).match(/../g).map(x=>parseInt(x,16)/255).map(x=>x<=.04045?x/12.92:((x+.055)/1.055)**2.4);return .2126*v[0]+.7152*v[1]+.0722*v[2];};const x=lum(a),y=lum(b);return (Math.max(x,y)+.05)/(Math.min(x,y)+.05);}
for(const [a,b] of [['#edf3ef','#171b18'],['#93a399','#171b18'],['#062510','#22c55e'],['#becac2','#202622'],['#86efac','#183c26'],['#fca5a5','#422326']])assert.ok(ratio(a,b)>=4.5,`${a}/${b}`);
console.log('PASS: shared SFCs/styles/bilingual controls compile; reduced motion, persistent selection and dark text/control contrast >=4.5:1.');

// Legacy header rules have higher specificity than generic dark-table rules.
// Their actual paint must consume dark tokens, with unchanged light fallbacks.
const darkTokens = css.match(/:root\.crawlablite-refined\[data-theme=dark\]\s*\{([^}]+)\}/)?.[1];
assert.ok(darkTokens, 'Dark tokens compile as a root-scoped block');
for (const [token,value] of Object.entries({
  '--ui-table-divider':'var(--ui-border)',
  '--ui-table-resize-handle':'#46584b',
  '--ui-table-resize-hover':'#799583',
  '--ui-table-resize-proxy':'#4ade80',
})) assert.ok(darkTokens.includes(`${token}: ${value};`), token);
for (const file of ['refined.scss','refinedModules.scss']) {
  const tableStyle = read('frontend/src/styles/'+file);
  assert.match(tableStyle,/border-right: 1px solid var\(--ui-table-divider, #e5e9e[ef]\)/);
  assert.match(tableStyle,/background: var\(--ui-table-resize-handle, #b8c3cc\)/);
  assert.match(tableStyle,/background: var\(--ui-table-resize-hover, #527b63\)/);
  assert.match(tableStyle,/border-left: 2px solid var\(--ui-table-resize-proxy, #527b63\)/);
}
assert.match(read('frontend/src/components/table/Table.vue'),/background: var\(--ui-table-resize-handle, #a1a1aa\)/);
assert.match(read('frontend/src/components/table/Table.vue'),/pointer-events: none/);
console.log('PASS: dark header dividers, resize handles/hover/proxy consume theme tokens even in high-specificity legacy rules; light fallbacks and passive handles retained.');
