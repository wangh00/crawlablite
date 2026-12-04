const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript');
const root=path.resolve(__dirname,'..'),read=n=>fs.readFileSync(path.join(root,n),'utf8');
const module_={exports:{},require:n=>{assert.equal(n,'vue');return {...vue,onMounted(){},onBeforeUnmount(){}};}};
vm.runInNewContext(ts.transpileModule(read('frontend/src/components/table/sizing.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,module_);
const {freezeColumnWidths,minimumColumnWidth,useColumnSizing}=module_.exports;
const defs=[{key:'name',label:'爬虫名称',minWidth:240},{key:'cmd',label:'启动入口',minWidth:180},{key:'project_id',label:'项目',width:96},{key:'description',label:'描述',width:'auto'},{key:'actions',label:'操作',width:204}];
const initial=[{type:'selection',width:40,realWidth:40},...defs.map((d,i)=>({columnKey:d.key,type:'default',width:typeof d.width==='number'?d.width:undefined,minWidth:d.minWidth,realWidth:[300,260,96,400,204][i]}))];
const columns=vue.ref(initial.map(c=>({...c}))),table=vue.shallowRef({$el:{clientWidth:1300},store:{states:{columns}},doLayout(){}}),props=vue.reactive({fit:true,columns:defs});
const sizing=useColumnSizing(props,table),sum=()=>columns.value.reduce((s,c)=>s+(c.realWidth||c.width||0),0);
assert.equal(minimumColumnWidth(defs[0]),96);assert.equal(minimumColumnWidth({key:'x',label:'Long header',resizeMinWidth:110}),110);
function drag(key,next){const c=columns.value.find(c=>c.columnKey===key);const old=c.realWidth;c.width=c.realWidth=next;sizing.onColumnDragEnd(next,old,c);}
drag('cmd',200);assert.equal(sizing.columnWidth(defs[1]),200);assert.equal(sizing.columnWidth(defs[2]),156);assert.equal(sizing.columnWidth(defs[0]),300);assert.equal(sum(),1300);
drag('name',420);assert.equal(sizing.columnWidth(defs[1]),96);assert.equal(sum(),1316,'scroll only after the adjacent readable minimum is reached');
drag('name',180);assert.equal(sum(),1300);assert.equal(sizing.columnWidth(defs[0]),180);assert.equal(sizing.columnWidth(defs[1]),320);
const engineModule={exports:{},require:n=>n==='vue'?vue:n==='@vue/shared'?require('../frontend/node_modules/@vue/shared'):n==='@vueuse/core'?{isClient:true}:n==='./util.js'?{}:(()=>{throw Error(n)})()};
vm.runInNewContext(read('frontend/node_modules/element-plus/lib/components/table/src/table-layout.js'),engineModule);
function layout(width,cols){const store={states:{columns:vue.ref(cols.map(c=>({...c}))),fixedColumns:vue.ref([]),rightFixedColumns:vue.ref([])}};const e=new engineModule.exports.default({table:{vnode:{el:{clientWidth:width}},store,state:{resizeState:vue.ref({width:0})}},store,fit:false});e.notifyObservers=()=>{};e.updateColumnsWidth();return e;}
assert.equal(layout(1300,columns.value).bodyWidth.value,1300,'body reaches the right edge');
drag('description',120);assert.equal(sizing.columnWidth(defs[4]),484);assert.equal(sum(),1300);assert.equal(layout(1300,columns.value).bodyWidth.value,1300);
drag('cmd',30);assert.equal(sizing.columnWidth(defs[1]),96,'Chinese labels cannot collapse into one-character lines');assert.equal(sum(),1300);
table.value.$el.clientWidth=1800;sizing.reflow();assert.equal(sum(),1800,'a wider viewport after dragging also fills the right edge');
table.value.$el.clientWidth=900;sizing.reflow();assert.equal(sum(),1800,'a narrow viewport scrolls rather than crushing manual widths');
columns.value=[columns.value[0],columns.value[3],columns.value[1],columns.value[4],columns.value[5],columns.value[2]];
table.value.$el.clientWidth=1800;drag('cmd',220);assert.equal(sizing.columnWidth(defs[1]),220);assert.equal(sizing.columnWidth(defs[0]),180);
columns.value=columns.value.filter(c=>c.columnKey!=='description');sizing.reflow();assert.ok(sum()>=1800,'hiding a column cannot introduce a blank tail');
sizing.resetWidths();props.columns=[{key:'one',label:'名称',width:160},{key:'actions',label:'操作',width:120}];columns.value=[];
assert.equal(sizing.columnWidth(props.columns[0]),undefined,'all-fixed lists have one elastic data field');assert.equal(sizing.columnMinWidth(props.columns[0]),160);
// Scrollbar budget and the single-data-column case have no unmanaged tail.
const single=[{type:'selection',width:40,realWidth:40},{columnKey:'one',realWidth:560}];
const resized=freezeColumnWidths(single,'one',96,props.columns,600,560);assert.equal(resized.one,560);
assert.match(read('frontend/src/components/table/Table.vue'),/white-space:nowrap/);assert.match(read('frontend/src/components/table/TableHeader.vue'),/:title="column.label"/);
console.log('PASS: readable adjacent resize, full-width installed-engine body, last data column, viewport resizing, hide/reorder, single-column fill and fixed-layout fallback.');
