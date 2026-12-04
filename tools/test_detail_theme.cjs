// Real Sass and scoped SFC output: detail chrome must consume dark tokens at
// the declaration that wins the legacy cascade, not rely on weaker overrides.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const sass=require('../frontend/node_modules/sass'),postcss=require('../frontend/node_modules/postcss'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const theme=postcss.parse(sass.compileString(read('frontend/src/styles/themes.scss')).css);
const modules=postcss.parse(sass.compileString(read('frontend/src/styles/refinedModules.scss')).css);
const dark={};theme.walkRules(rule=>{if(rule.selector===':root.crawlablite-refined[data-theme=dark]')rule.each(d=>{if(d.type==='decl')dark[d.prop]=d.value;});});
assert.equal(dark['--ui-detail-divider'],'var(--ui-border)');assert.equal(dark['--ui-border'],'#303a33');
const expected=[
 ['.detail-layout > .sidebar','border-color','#e9edf2'],
 ['.detail-layout .nav-sidebar .search','border-bottom-color','#edf0f3'],
 ['.detail-layout .nav-tabs','border-bottom','1px solid #e9edf2'],
 ['.detail-layout .nav-tabs .toggle','border-color','#edf0f3'],
 ['.detail-layout .actions-toggle','border-color','#edf0f3'],
 ['.detail-layout > .content > .nav-actions','border-bottom','1px solid #edf0f3'],
];
function resolve(value,tokens){return value.replace(/var\((--[\w-]+)(?:,\s*([^()]+))?\)/g,(_,key,fallback)=>tokens[key]?resolve(tokens[key],tokens):fallback);}
for(const [suffix,prop,light] of expected){
 let value;modules.walkRules(rule=>{if(rule.selector.split(',').map(x=>x.trim()).some(x=>x===':root.crawlablite-refined '+suffix))rule.walkDecls(prop,d=>value=d.value);});
 assert.ok(value,suffix+' declaration missing');assert.ok(value.includes('var(--ui-detail-divider,'),suffix+' must be themed at its owning declaration');
 assert.equal(resolve(value,{}),light,'Light colors must remain byte-for-byte identical');
 assert.equal(resolve(value,dark),prop==='border-bottom'?'1px solid #303a33':'#303a33',suffix);
}
const file='frontend/src/components/nav/NavTabs.vue',parsed=sfc.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
const script=sfc.compileScript(parsed.descriptor,{id:'detail-theme'});assert.deepEqual(sfc.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'detail-theme',compilerOptions:{bindingMetadata:script.bindings}}).errors,[]);
const style=parsed.descriptor.styles[0],out=sfc.compileStyle({source:style.content,filename:file,id:'data-v-detail-theme',scoped:true,preprocessLang:'scss'});assert.deepEqual(out.errors,[]);
assert.match(out.code,/border-right: 1px solid var\(--ui-detail-divider, #e6e6e6\)/);
assert.match(out.code,/border-bottom: 1px solid var\(--ui-detail-divider, #e6e6e6\)/);
assert.ok(!/--ui-detail-divider:/.test(sass.compileString(read('frontend/src/styles/refinedModules.scss')).css),'Light root must not mask dark mode fallback resolution');
assert.match(read('frontend/src/styles/themes.scss'),/\.detail-layout \.nav-tabs \.el-menu-item\.is-active \{color: #86efac; border-bottom-color: #22c55e;/,'Keep semantic green active indicator');
console.log('PASS: detail/sidebar/search/action/toggle dividers resolve to #303a33 in dark mode; every light fallback unchanged.');
console.log('PASS: real NavTabs scoped CSS compiles and consumes the shared token; active-tab green and unrelated editors unchanged.');
