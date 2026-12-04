// Runs the installed Element Plus layout algorithm against real crawler column definitions.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const listSource=read('frontend/src/views/spider/list/useSpiderList.ts');
const context={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='vue-router')return {useRouter:()=>({push(){}})};
 if(name==='vuex')return {useStore:()=>({commit(){},state:{spider:{tablePagination:{page:1,size:10}}},getters:{'user/me':{_id:'000000000000000000000001',role:'admin'},'project/allDict':new Map()}})};
 if(name==='@/utils/ownership'){const x={exports:{}};vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/ownership.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,x);return x.exports;}
 if(name==='@/layouts/content/list/list')return {default:(ns,store,options)=>({actionFunctions:{deleteByIdConfirm(){}},...options})};
 if(name==='@/components/project/project')return {default:()=>({allListSelectOptions:vue.ref([])})};
 if(name==='@/utils/list')return {setupListComponent(){},onListFilterChangeByKey:()=>()=>{}};
 if(name==='@/utils/runResults'){const x={exports:{}};vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/runResults.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,x);return x.exports;}
 if(name==='@/utils/i18n')return {translate:x=>x};
 if(name==='@/admin/umeng')return {sendEvent(){}};
 if(name.startsWith('@/constants'))return new Proxy({},{get:(o,k)=>k==='TABLE_COLUMN_NAME_ACTIONS'?'actions':String(k)});
 if(name.endsWith('.vue'))return {default:{}};
 throw Error('Unexpected import: '+name);
}};
vm.runInNewContext(ts.transpileModule(listSource,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);
const columns=context.exports.default().tableColumns.value;
const name=columns.find(c=>c.key==='name'),actions=columns.find(c=>c.key==='actions');
const entry=columns.find(c=>c.key==='cmd');
assert.equal(name.width,undefined);assert.equal(Number(name.minWidth),240);assert.notEqual(name.resizable,false);
assert.equal(Number(entry.minWidth),180);assert.equal(entry.defaultHidden,undefined,'startup entry is visible by default');
assert.equal(columns.indexOf(entry),columns.indexOf(name)+1);
assert.equal(entry.label,'modernUi.spiderEntry');
const sample={_id:'000000000000000000000001',name:'示例爬虫',cmd:'python -u main.py --title "中文 空格"'};
assert.equal(name.value(sample).children.at(-1),null,'do not fall back to command or a placeholder below the name');
assert.equal(name.value({...sample,description:'项目说明'}).children.at(-1).children,'项目说明');
for(const cmd of [sample.cmd,'node index.js','python "目录/入口.py"','<img src=x onerror=alert(1)>','']){
 const rendered=entry.value({...sample,cmd});
 assert.equal(rendered.type,'code');assert.equal(rendered.children,cmd||'—');assert.equal(rendered.props.title,cmd);assert.equal(rendered.props.innerHTML,undefined);
}
assert.equal(actions.width,'204');assert.equal(actions.fixed,'right');assert.equal(actions.buttons(sample).length,5);
for(const file of ['frontend/src/components/table/Table.vue','frontend/src/layouts/content/list/ListLayout.vue','frontend/src/views/spider/list/SpiderList.vue']){
 const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
 assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'table-width'}).errors,[]);
}
assert.match(read('frontend/src/components/table/Table.vue'),/:fit="effectiveFit"/);
assert.match(read('frontend/src/components/table/Table.vue'),/fit:\s*\{\s*type: Boolean,\s*default: false/);
assert.match(read('frontend/src/layouts/content/list/ListLayout.vue'),/:fit="tableFit"/);
assert.match(read('frontend/src/layouts/content/list/ListLayout.vue'),/tableFit:\s*\{\s*type: Boolean,\s*default: true/);
assert.match(read('frontend/src/views/spider/list/SpiderList.vue'),/:table-fit="true"/);
const ep={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='@vue/shared')return require('../frontend/node_modules/@vue/shared');
 if(name==='@vueuse/core')return {isClient:true};
 if(name==='./util.js')return {};
 throw Error('Unexpected layout dependency: '+name);
}};
vm.runInNewContext(read('frontend/node_modules/element-plus/lib/components/table/src/table-layout.js'),ep);
function layout(width,selected,fit=true,gutter=0){
 const ctx=[{type:'selection',width:40,minWidth:40},...selected.map(c=>({...c,width:c.width===undefined?undefined:Number(c.width),minWidth:Number(c.minWidth||c.width)}))];
 const store={states:{columns:vue.ref(ctx),fixedColumns:vue.ref(ctx.filter(c=>c.type==='selection')),rightFixedColumns:vue.ref(ctx.filter(c=>c.fixed==='right'))}};
 const table={vnode:{el:{clientWidth:width}},store,state:{resizeState:vue.ref({width:0})}};
 const x=new ep.exports.default({table,store,fit});x.notifyObservers=()=>{};x.scrollY.value=gutter>0;x.gutterWidth=gutter;x.updateColumnsWidth();
 return {body:x.bodyWidth.value,scroll:x.scrollX.value,right:x.rightFixedWidth.value,cols:ctx};
}
const defaults=columns.filter(c=>!c.defaultHidden);
for(const width of [599,958,1076,1280,1664,1920,2560,1280,1920]){
 const x=layout(width,defaults),n=x.cols.find(c=>c.key==='name'),c=x.cols.find(c=>c.key==='cmd');
 assert.equal(x.body,Math.max(1076,width));assert.equal(x.scroll,width<1076);assert.ok(n.realWidth>=240);assert.ok(c.realWidth>=180);assert.equal(n.realWidth+c.realWidth,Math.max(420,width-656));assert.equal(x.right,204);
 assert.equal(x.cols.filter(c=>c.width).reduce((s,c)=>s+c.width,0),656);
}
const old=layout(1920,defaults,false);assert.equal(old.body,1076);assert.equal(old.cols.find(c=>c.key==='name').realWidth,240);assert.equal(old.cols.find(c=>c.key==='cmd').realWidth,180);
const gutter=layout(1920,defaults,true,17);assert.equal(gutter.cols.filter(c=>['name','cmd'].includes(c.key)).reduce((s,c)=>s+c.realWidth,0),1247);
for(const selected of [[...defaults,columns.find(c=>c.key==='stats')],defaults.filter(c=>c.key!=='results'),defaults.filter(c=>c.key!=='cmd')]){
 const x=layout(1920,selected);assert.equal(x.body,1920);assert.equal(x.scroll,false);assert.equal(x.right,204);
}
console.log('PASS: separate safe startup command, description-only name cell; real Element Plus layout at 599-2560px, gutter, optional columns; 240px name / 180px command minima, fixed actions and legacy fit default retained.');
