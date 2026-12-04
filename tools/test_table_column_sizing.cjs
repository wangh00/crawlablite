const assert = require('node:assert/strict');
const fs = require('node:fs'),path = require('node:path'),vm = require('node:vm');
const vue = require('../frontend/node_modules/vue');
const ts = require('../frontend/node_modules/typescript');
const compiler = require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=n=>fs.readFileSync(path.join(root,n),'utf8');
const context={exports:{},require:n=>{assert.equal(n,'vue');return {...vue,onMounted(){},onBeforeUnmount(){}};}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/components/table/sizing.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);
const {freezeColumnWidths,isColumnResizable,useColumnSizing}=context.exports;
const defs=[{key:'name',minWidth:240},{key:'cmd',minWidth:180},{key:'project_id',width:96},{key:'description',width:'auto'},{key:'actions',width:204}];
const initial=[{columnKey:undefined,type:'selection',width:40,realWidth:40},...defs.map((d,i)=>({columnKey:d.key,type:'default',width:typeof d.width==='number'?d.width:undefined,minWidth:d.minWidth,realWidth:[300,260,96,400,204][i]}))];
const columns=vue.ref(initial.map(c=>({...c}))),table=vue.shallowRef({store:{states:{columns}}}),props=vue.reactive({fit:true,columns:defs});
const sizing=useColumnSizing(props,table);
assert.equal(sizing.effectiveFit.value,true);
assert.ok(isColumnResizable(defs[0]));assert.equal(isColumnResizable(defs.at(-1)),false);
assert.equal(isColumnResizable({key:'locked',resizable:false}),false);
assert.equal(Object.keys(freezeColumnWidths(columns.value,'missing',100)).length,0);
assert.equal(Object.keys(freezeColumnWidths(columns.value,'cmd',NaN)).length,0);
function drag(key,next){const c=columns.value.find(c=>c.columnKey===key);const before=columns.value.map(c=>({key:c.columnKey,width:c.realWidth||c.width}));const old=c.realWidth;c.width=c.realWidth=next;sizing.onColumnDragEnd(next,old,c);for(const b of before){if(b.key!==key){const n=columns.value.find(c=>c.columnKey===b.key);assert.equal(n.realWidth||n.width,b.width,'unrelated column must not change: '+b.key);}}return before;}
drag('cmd',200);assert.equal(columns.value.find(c=>c.columnKey==='name').width,300);
assert.equal(sizing.columnWidth(defs[1]),200);assert.equal(sizing.columnMinWidth(defs[1]),96);assert.equal(sizing.effectiveFit.value,false);
const layoutModule={exports:{},require:name=>{
 if(name==='vue')return vue;
 if(name==='@vue/shared')return require('../frontend/node_modules/@vue/shared');
 if(name==='@vueuse/core')return {isClient:true};
 if(name==='./util.js')return {};
 throw Error('Unexpected layout dependency '+name);
}};
vm.runInNewContext(read('frontend/node_modules/element-plus/lib/components/table/src/table-layout.js'),layoutModule);
for(const fit of [true,false]){
 const copy=columns.value.map(c=>({...c})),states={columns:vue.ref(copy),fixedColumns:vue.ref([]),rightFixedColumns:vue.ref([])};
 const store={states},engine=new layoutModule.exports.default({table:{vnode:{el:{clientWidth:1800}},store,state:{resizeState:vue.ref({width:0})}},store,fit});engine.notifyObservers=()=>{};engine.updateColumnsWidth();
 assert.deepEqual(copy.map(c=>c.realWidth),[40,300,200,96,400,204],'installed engine must not redistribute remaining space after a drag');
}
drag('name',420);drag('cmd',145);drag('project_id',175);drag('name',180);
for(const c of defs)assert.equal(sizing.columnWidth(c),columns.value.find(x=>x.columnKey===c.key).width);
assert.equal(sizing.columnWidth({key:'description',width:'auto'}),400,'legacy auto columns are frozen by key too');
// Hide/reorder: never map the dragged column by its old numeric position.
columns.value=[columns.value[0],columns.value[3],columns.value[1],columns.value[5],columns.value[2]];
drag('cmd',220);assert.equal(sizing.columnWidth(defs[1]),220);assert.equal(sizing.columnWidth(defs[0]),180);
const snapshot=JSON.stringify(sizing.manualWidths.value);sizing.onColumnDragEnd(20,204,columns.value.find(c=>c.columnKey==='actions'));assert.equal(JSON.stringify(sizing.manualWidths.value),snapshot);
sizing.resetWidths();assert.equal(sizing.effectiveFit.value,true);assert.equal(sizing.columnWidth(defs[0]),undefined);assert.equal(sizing.columnWidth(defs[3]),undefined);assert.equal(sizing.columnMinWidth(defs[0]),240);
props.fit=false;assert.equal(sizing.effectiveFit.value,false,'legacy non-fit layout stays non-fit');
assert.equal(sizing.columnWidth(defs[3]),'auto');
let stopped=0;const th={classList:{contains:c=>c==='cl-column-resizable'},getBoundingClientRect:()=>({right:400})};
const event=(x,button=0,target=th)=>({target:{closest:()=>target},button,clientX:x,stopPropagation:()=>stopped++});
sizing.guardResizeStart(event(397));assert.equal(stopped,0);
sizing.guardResizeStart(event(300));sizing.guardResizeStart(event(397,2));sizing.guardResizeStart(event(399,0,{...th,classList:{contains:()=>false}}));assert.equal(stopped,3,'prevent stale native drag from normal or fixed-header clicks');
const file='frontend/src/components/table/Table.vue',parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'column-sizing'}).errors,[]);
for(const style of parsed.descriptor.styles)assert.deepEqual(compiler.compileStyle({source:style.content,id:'column-sizing',scoped:style.scoped,preprocessLang:style.lang}).errors,[]);
assert.match(read(file),/@header-dragend="onColumnDragEnd"/);assert.match(read(file),/:fit="effectiveFit"/);
assert.match(read(file),/v-if="hasManualWidths"/);assert.match(read(file),/refreshColumns\(\)/);
assert.match(read('frontend/src/components/table/column.ts'),/!manualWidths\?\.value\[column.key\]/);
assert.match(read('frontend/src/components/table/column.ts'),/observer\?\.disconnect\(\)/);
assert.match(read('frontend/src/components/table/column.ts'),/Object.keys\(manualWidths\?\.value \|\| \{\}\).length/);
console.log('PASS: resizing only changes the selected stable key, freezes all visible widths before native redistribution, survives reorder/auto columns, guards fixed headers, resets layout without data mutation.');
