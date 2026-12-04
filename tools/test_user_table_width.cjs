// Real user columns and installed Element Plus layout; no network/account mutations.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const source=read('frontend/src/views/user/list/useUserList.ts');
const context={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='vue-router')return {useRouter:()=>({push(){}})};
 if(name==='vuex')return {useStore:()=>({commit(){}})};
 if(name==='@/layouts/content/list/list')return {default:(ns,store,options)=>({actionFunctions:{deleteByIdConfirm(){}},...options})};
 if(name==='@/components/user/user')return {default:()=>({rolesOptions:vue.ref([])})};
 if(name==='@/utils')return {onListFilterChangeByKey:()=>()=>{}};
 if(name==='@/utils/i18n')return {translate:x=>x};
 if(name==='@/admin/umeng')return {sendEvent(){}};
 if(name.startsWith('@/constants'))return new Proxy({},{get:(o,k)=>k==='TABLE_COLUMN_NAME_ACTIONS'?'actions':k==='USERNAME_ADMIN'?'admin':String(k)});
 if(name.endsWith('.vue'))return {default:{}};
 throw Error('Unexpected dependency: '+name);
}};
vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);
const list=context.exports.default(),columns=list.tableColumns.value;
for(const key of ['username','email']){
 const col=columns.find(c=>c.key===key);assert.equal(col.width,undefined);assert.equal(Number(col.minWidth),180);assert.notEqual(col.resizable,false);
}
const role=columns.find(c=>c.key==='role'),actions=columns.find(c=>c.key==='actions');
assert.equal(role.width,'150');assert.equal(actions.width,'200');assert.equal(actions.fixed,'right');assert.equal(actions.buttons.length,2);
assert.equal(list.selectableFunction({username:'admin'}),false);assert.equal(list.selectableFunction({username:'member'}),true);
assert.equal(actions.buttons[1].disabled({username:'admin'}),true);
// The only behavior-source edits are width/resizing declarations; callbacks, filters,
// navigation, current-admin deletion protection and request wiring are byte-identical.
const before=read('artifacts/user-table-width-20261013/useUserList-before.ts');
const restored=source.replace(/minWidth: '180',(?:\s*resizable: false,)?/g,"width: '180',");
const normalize=s=>s.replace(/\r/g,'').replace(/[ \t]+/g,' ').replace(/\n +/g,'\n');
assert.equal(normalize(restored),normalize(before));
for(const file of ['frontend/src/views/user/list/UserList.vue','frontend/src/components/table/Table.vue','frontend/src/layouts/content/list/ListLayout.vue']){
 const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
 assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'user-width'}).errors,[]);
}
assert.match(read('frontend/src/views/user/list/UserList.vue'),/:table-fit="true"/);
assert.match(read('frontend/src/components/table/Table.vue'),/fit:\s*\{\s*type: Boolean,\s*default: false/);
assert.match(read('frontend/src/layouts/content/list/ListLayout.vue'),/tableFit:\s*\{\s*type: Boolean,\s*default: true/);
const ep={exports:{},require(name){
 if(name==='vue')return vue;
 if(name==='@vue/shared')return require('../frontend/node_modules/@vue/shared');
 if(name==='@vueuse/core')return {isClient:true};
 if(name==='./util.js')return {};
 throw Error('Unexpected layout import: '+name);
}};
vm.runInNewContext(read('frontend/node_modules/element-plus/lib/components/table/src/table-layout.js'),ep);
function layout(width,selected=columns,fit=true,gutter=0){
 const ctx=[{type:'selection',width:40,minWidth:40},...selected.map(c=>({...c,width:c.width===undefined?undefined:Number(c.width),minWidth:Number(c.minWidth||c.width)}))];
 const store={states:{columns:vue.ref(ctx),fixedColumns:vue.ref(ctx.filter(c=>c.type==='selection')),rightFixedColumns:vue.ref(ctx.filter(c=>c.fixed==='right'))}};
 const table={vnode:{el:{clientWidth:width}},store,state:{resizeState:vue.ref({width:0})}};
 const x=new ep.exports.default({table,store,fit});x.notifyObservers=()=>{};x.scrollY.value=gutter>0;x.gutterWidth=gutter;x.updateColumnsWidth();
 return {body:x.bodyWidth.value,scroll:x.scrollX.value,right:x.rightFixedWidth.value,cols:ctx};
}
for(const width of [314,599,750,1280,1615,1920,2560,1280,599,1920]){
 const x=layout(width);assert.equal(x.body,Math.max(750,width));assert.equal(x.scroll,width<750);assert.equal(x.right,200);
 const flex=x.cols.filter(c=>c.key==='username'||c.key==='email');
 assert.equal(flex.reduce((s,c)=>s+c.realWidth,0),Math.max(360,width-390));assert.ok(flex.every(c=>c.realWidth>=180));
}
const legacy=layout(1920,columns,false);assert.equal(legacy.body,750);
const gutter=layout(1920,columns,true,17);assert.equal(gutter.cols.reduce((s,c)=>s+(c.realWidth||c.width||c.minWidth),0),1903);
for(const hidden of ['username','email','role']){
 const x=layout(1920,columns.filter(c=>c.key!==hidden));assert.equal(x.body,1920);assert.equal(x.scroll,false);assert.equal(x.right,200);
}
console.log('PASS: real user columns / Element Plus layout; 314–2560px, resize/gutter/optional columns; balanced 180px-min flexible username/email, fixed 150px role + 200px actions; original callbacks and admin protections unchanged.');
