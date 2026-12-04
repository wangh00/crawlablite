// UI motion regression: router identity, Vue template compilation and compiled CSS.
const assert=require('node:assert/strict');
const fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const ts=require('../frontend/node_modules/typescript');
const compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const sass=require('../frontend/node_modules/sass');
const postcss=require('../frontend/node_modules/postcss');
const root=path.resolve(__dirname,'..');
const read=p=>fs.readFileSync(path.join(root,p),'utf8');
const context={exports:{}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/route-motion.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);
const key=context.exports.getRouteMotionKey;
const make=(tab,id='one',query={})=>({path:`/spiders/${id}/${tab}`,query,params:{id},matched:[{name:'Root'},{name:'SpiderDetail',path:'/spiders/:id'},{path:tab}]});
assert.equal(key(make('overview'),1),key(make('files'),1));
assert.equal(key(make('files'),1),key(make('files','two'),1));
assert.equal(key(make('files'),1),key(make('files','one',{page:2}),1));
assert.notEqual(key(make('overview'),2),key(make('files'),2));
assert.equal(key(make('files'),2),key(make('files','two'),2));
assert.equal(key({path:'/fallback',matched:[]},1),'/fallback');
assert.notEqual(key({path:'/tasks',matched:[{}, {name:'TaskList'}]},1),key({path:'/spiders',matched:[{}, {name:'SpiderList'}]},1));
for(const file of ['frontend/src/components/motion/RouteMotion.vue','frontend/src/layouts/NormalLayout.vue','frontend/src/layouts/content/detail/DetailLayout.vue','frontend/src/components/dialog/Dialog.vue','frontend/src/layouts/components/Sidebar.vue','frontend/src/views/spider/detail/actions/SpiderDetailActionsCommon.vue']){
 const parsed=compiler.parse(read(file),{filename:file});assert.equal(parsed.errors.length,0);
 const compiled=compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'ui-experience'});
 assert.equal(compiled.errors.length,0,file);
}
const parsed=compiler.parse(read('frontend/src/components/motion/RouteMotion.vue')).descriptor;
const transition=parsed.template.ast.children.find(n=>n.type===1&&n.tag==='router-view').children.find(n=>n.type===1&&n.tag==='transition');
assert.ok(transition);
assert.ok(transition.children.find(n=>n.type===1&&n.tag==='div'), 'Element wrapper supports fragment-root legacy pages');
const vue=require('../frontend/node_modules/vue');const events=[];
const dialogCtx={exports:{},require(name){if(name==='vue')return vue;if(name==='vue-i18n')return {useI18n:()=>({t:k=>k})};throw new Error(name)}};
vm.runInNewContext(ts.transpileModule(compiler.parse(read('frontend/src/components/dialog/Dialog.vue')).descriptor.script.content,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,dialogCtx);
const dialog=dialogCtx.exports.default.setup({}, {emit:e=>events.push(e)});dialog.onClose();dialog.onConfirm();assert.deepEqual(events,['close','confirm']);
assert.equal(read('frontend/src/components/dialog/Dialog.vue').includes("visible ? 'visible' : 'hidden'"),false,'Do not hide panel before its leave animation');
const css=sass.compile(path.join(root,'frontend/src/styles/index.scss'),{logger:{warn(){},debug(){}}}).css;
const tree=postcss.parse(css);
const rules=selector=>{const found=[];tree.walkRules(r=>{if(r.selector===selector)found.push(r)});return found};
const property=(rule,prop)=>rule.nodes.find(n=>n.type==='decl'&&n.prop===prop)?.value;
assert.ok(rules(':root').some(r=>property(r,'--cl-menu-bg')==='#000000'));
assert.ok(rules(':root').some(r=>property(r,'--cl-menu-text')==='#ffffff'));
const shell=rules('.route-motion-shell')[0];assert.equal(property(shell,'height'),'100%');assert.equal(property(shell,'transform'),undefined);assert.equal(property(shell,'will-change'),undefined);
assert.ok(rules('.el-button:not(.is-circle):not(.is-round)').some(r=>property(r,'border-radius')==='var(--cl-control-radius)'));
assert.ok(rules('.dialog-fade-enter-active').some(r=>property(r,'animation')?.includes('cl-overlay-in')));
assert.ok(rules('.dialog-fade-enter-active .el-dialog').some(r=>property(r,'animation')?.includes('cl-dialog-in')));
const reduced=[];tree.walkAtRules('media',r=>{if(r.params==='(prefers-reduced-motion: reduce)')reduced.push(r)});assert.ok(reduced.length>=1);
assert.ok(reduced.some(media=>media.nodes.some(r=>r.selector===':root'&&property(r,'--cl-motion-page')==='1ms')));
assert.ok(reduced.some(media=>media.nodes.some(r=>r.selector?.includes('sidebar-selection-indicator')&&property(r,'transition')==='none')));
console.log('UI experience: stable route reuse, nested tab changes, element wrapper, unchanged dialog events, black/white theme, rounded controls, panel animation and reduced-motion CSS passed.');

// Exercise the real CSS loader with delayed mocked imports, without a browser.
(async()=>{
 const source=read('frontend/src/package/utils.ts');
 const sf=ts.createSourceFile('utils.ts',source,ts.ScriptTarget.Latest,true);
 const statement=sf.statements.find(n=>ts.isVariableStatement(n)&&n.declarationList.declarations.some(d=>d.name.getText(sf)==='importStylesheets'));
 assert.ok(statement);
 const requested=[],pending={};
 const loaderCtx={exports:{},require(name){requested.push(name);return new Promise(resolve=>pending[name]=resolve)}};
 vm.runInNewContext(ts.transpileModule(statement.getText(sf),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,loaderCtx);
 let completed=false;const ready=loaderCtx.exports.importStylesheets().then(()=>completed=true);
 await new Promise(setImmediate);
 assert.equal(requested.length,3);assert.equal(requested.includes('@/styles/index.scss'),false);
 assert.equal(completed,false);
 for(const name of requested)pending[name]({});
 await new Promise(setImmediate);
 assert.equal(requested.at(-1),'@/styles/index.scss');assert.equal(completed,false);
 pending['@/styles/index.scss']({});await ready;assert.equal(completed,true);
 const boot=ts.createSourceFile('create-app.ts',read('frontend/src/package/create-app.ts'),ts.ScriptTarget.Latest,true);
 const awaited=[];
 function walk(n){if(ts.isAwaitExpression(n)&&ts.isCallExpression(n.expression)&&n.expression.expression.getText(boot)==='importStylesheets')awaited.push(n);ts.forEachChild(n,walk)}
 walk(boot);assert.equal(awaited.length,1);
 console.log('CSS bootstrap: waits for all base styles, then theme overrides, before the awaited application mount.');
})().catch(e=>{console.error(e);process.exitCode=1});

// Exercise the real collection watcher: no request for unset/zero IDs.
const spiderDetailText=read('frontend/src/views/spider/detail/useSpiderDetail.ts');
const spiderDetailAst=ts.createSourceFile('useSpiderDetail.ts',spiderDetailText,ts.ScriptTarget.Latest,true);
let collectionWatch;
function findCollectionWatch(n){
 if(ts.isCallExpression(n)&&n.expression.getText(spiderDetailAst)==='watch'&&n.arguments[0]?.getText(spiderDetailAst)==='() => state.form?.col_id')collectionWatch=n;
 ts.forEachChild(n,findCollectionWatch);
}
findCollectionWatch(spiderDetailAst);assert.ok(collectionWatch);
const mongoContext={exports:{}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/mongo.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,mongoContext);
const dispatched=[];let onCollectionChange;
vm.runInNewContext(ts.transpileModule(collectionWatch.getText(spiderDetailAst),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,{
 watch:(_,callback)=>onCollectionChange=callback,
 isZeroObjectId:mongoContext.exports.isZeroObjectId,
 store:{dispatch:(...args)=>dispatched.push(args)},nsDc:'dataCollection',
});
for(const id of [undefined,null,'','000000000000000000000000'])onCollectionChange(id);
assert.equal(dispatched.length,0);
onCollectionChange('507f1f77bcf86cd799439011');
assert.deepEqual(dispatched,[['dataCollection/getById','507f1f77bcf86cd799439011']]);
const detailActions=compiler.parse(read('frontend/src/views/spider/detail/actions/SpiderDetailActionsCommon.vue')).descriptor;
const runDialog=detailActions.template.ast.children.find(n=>n.type===1&&n.tag==='cl-run-spider-dialog');
assert.ok(runDialog);assert.equal(runDialog.props.some(p=>p.type===7&&p.name==='if'),false,'Keep detail run dialog mounted for its close animation');
console.log('Dialog regression: detail run dialog survives close transition; unset/zero collection IDs make no request, real IDs retain original read.');
