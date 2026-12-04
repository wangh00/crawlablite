// Real graph geometry/reader + real SFC compilers. No network or production data.
const assert=require('node:assert/strict'), fs=require('node:fs'), path=require('node:path'), vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc'),sass=require('../frontend/node_modules/sass');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
function load(file,imports={}){const context={exports:{},setTimeout,clearTimeout,require(n){if(n in imports)return imports[n];throw Error('Unexpected import '+n);}};vm.runInNewContext(ts.transpileModule(read(file),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const geometry=load('frontend/src/utils/collectionGraph.ts'),data=load('frontend/src/services/collectionView.ts',{'@/utils/collectionGraph':geometry});
const id=n=>n.toString(16).padStart(24,'0'), clone=x=>JSON.parse(JSON.stringify(x)),close=(a,b)=>assert.ok(Math.abs(a-b)<1e-7,`${a} != ${b}`);
const projects=[{_id:id(100),name:'环保项目'},{_id:id(101),name:'舆情项目'}],spiders=[{_id:id(200),name:'监测',project_id:id(100)},{_id:id(201),name:'企业',project_id:id(100)},{_id:id(202),name:'新闻',project_id:id(101)},{_id:id(203),name:'独立',project_id:'0'.repeat(24)},{_id:id(204),name:'missing project',project_id:id(999)}];
const branch=(spider=200,count=2)=>({rows:Array.from({length:count},(_,i)=>({_id:id(500+i),spider_id:id(spider),status:i?'finished':'running'})),size:8,total:count,loaded:true,error:false,loading:false});
const make=(collapsed=new Set(),positions={},members=spiders)=>geometry.buildCollectionGraph(projects,members,{[id(200)]:branch()},collapsed,positions,'独立爬虫','项目');
const deferred=()=>{let resolve,reject;const promise=new Promise((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function test(name,fn){await fn();console.log('PASS:',name);}
(async()=>{
await test('exact parentage, independent zero/missing IDs, unresolved projects, no input mutation',()=>{
 const before=JSON.stringify([projects,spiders]),g=make();
 assert.equal(g.nodes.find(n=>n.spider?._id===id(200))?.parent,geometry.projectKey(id(100)));
 assert.equal(g.nodes.find(n=>n.spider?._id===id(203))?.parent,geometry.INDEPENDENT);
 assert.equal(g.nodes.find(n=>n.spider?._id===id(204))?.parent,geometry.projectKey(id(999)));
 assert.ok(g.nodes.find(n=>n.id===geometry.projectKey(id(999))).project.unresolved);
 assert.ok(g.nodes.filter(n=>n.task).every(n=>n.parent===geometry.spiderKey(id(200))));
 assert.equal(new Set(g.nodes.map(n=>n.id)).size,g.nodes.length);
 assert.ok(g.edges.every(e=>g.nodes.some(n=>n.id===e.from)&&g.nodes.some(n=>n.id===e.to)));
 assert.equal(JSON.stringify([projects,spiders]),before);
 assert.equal(geometry.independentSpider({}),true);assert.equal(geometry.independentSpider({project_id:id(999)}),false);
});
await test('hierarchy collapse hides only descendants; project trees never overlap',()=>{
 const closed=new Set([geometry.projectKey(id(101)),geometry.spiderKey(id(201))]),g=make(closed,{},spiders.slice(0,4));
 assert.ok(g.nodes.find(n=>n.id===geometry.projectKey(id(101))));assert.ok(!g.nodes.some(n=>n.spider?._id===id(202)));
 const list=g.nodes;for(let i=0;i<list.length;i++)for(let j=i+1;j<list.length;j++){const a=list[i],b=list[j];assert.ok(a.x+a.width<=b.x||b.x+b.width<=a.x||a.y+a.height<=b.y||b.y+b.height<=a.y,`${a.id} overlaps ${b.id}`);}
 const p1=g.nodes.filter(n=>n.root===geometry.projectKey(id(100))),p2=g.nodes.filter(n=>n.root===geometry.projectKey(id(101)));assert.ok(Math.min(...p2.map(n=>n.x))-Math.max(...p1.map(n=>n.x+n.width))>=320);
 const independent=g.nodes.find(n=>n.id===geometry.INDEPENDENT),second=g.nodes.find(n=>n.id===geometry.projectKey(id(101)));assert.ok(independent.y>second.y+second.height);assert.equal(independent.x,second.x);
 const rootCollapsed=make(new Set([geometry.projectKey(id(100))]));assert.ok(!rootCollapsed.nodes.some(n=>n.spider?.project_id===id(100)||n.task));
});
await test('drag affects only exact node coordinates; edges follow and ownership stays intact',()=>{
 const old=make(),key=geometry.spiderKey(id(200)),before=JSON.stringify(spiders),g=make(new Set(),{[key]:{x:1350,y:-50}});
 assert.equal(g.nodes.find(n=>n.id===key).x,1350);assert.equal(g.nodes.find(n=>n.id===key).y,-50);
 for(const n of g.nodes.filter(n=>n.id!==key)){const previous=old.nodes.find(p=>p.id===n.id);assert.equal(n.x,previous.x);assert.equal(n.y,previous.y);}
 assert.notEqual(g.edges.find(e=>e.to===key).path,old.edges.find(e=>e.to===key).path);assert.equal(JSON.stringify(spiders),before);
});
await test('cursor-anchored zoom, fit, clipping, bounds, finite clamps and viewport projections',()=>{
 for(const camera of [{x:-100,y:85,zoom:.3},{x:50,y:-290,zoom:1.7}])for(const anchor of [{x:0,y:0},{x:500,y:330}])for(const z of [.1,.5,1,3]){const before=geometry.worldPoint(anchor,camera),after=geometry.worldPoint(anchor,geometry.zoomAt(camera,anchor,z));close(before.x,after.x);close(before.y,after.y);}
 assert.equal(geometry.clampZoom(NaN),1);assert.equal(geometry.clampZoom(100),geometry.MAX_ZOOM);
 const nodes=make().nodes,b=geometry.boundsOf(nodes),viewport={width:1440,height:850},camera=geometry.fitCamera(b,viewport);
 for(const n of nodes){assert.ok(geometry.inViewport(n,camera,viewport));assert.ok(n.x*camera.zoom+camera.x>=0);assert.ok((n.y+n.height)*camera.zoom+camera.y<=viewport.height);}
 assert.equal(geometry.inViewport({x:10000,y:10000,width:280,height:100},{x:0,y:0,zoom:1},viewport),false);
 const focus=geometry.fitCamera(geometry.boundsOf([nodes[0]]),viewport);assert.equal(focus.zoom,1);
});
await test('storage schema is bounded, hostile/corrupt values ignored, only numeric layout/IDs survive',()=>{
 assert.equal(geometry.parseCollectionView('bad'),undefined);assert.equal(geometry.parseCollectionView('{"version":9}'),undefined);
 const parsed=geometry.parseCollectionView(JSON.stringify({version:1,token:'never preserved',positions:{bad:{x:3,y:4},[geometry.spiderKey(id(200))]:{x:5,y:9,project_id:'never preserved'},[geometry.taskKey(id(500))]:{x:'oops',y:1}},collapsed:['bad',geometry.projectKey(id(100)),1],camera:{x:1,y:2,zoom:200}}));
 assert.deepEqual(clone(parsed.positions),{[geometry.spiderKey(id(200))]:{x:5,y:9}});assert.deepEqual(clone(parsed.collapsed),[geometry.projectKey(id(100))]);assert.equal(parsed.camera.zoom,geometry.MAX_ZOOM);assert.ok(!JSON.stringify(parsed).includes('never preserved'));
});
await test('small screens start on a readable root; existing in-view cameras stay intact; grid never becomes dense noise',()=>{
 const nodes=make().nodes,viewport={width:370,height:647},camera=geometry.initialCollectionCamera(nodes,viewport);assert.ok(camera.zoom>=.7);assert.ok(geometry.inViewport(nodes[0],camera,viewport,0));
 const saved={x:-100,y:30,zoom:.8};assert.deepEqual(clone(geometry.initialCollectionCamera(nodes,{width:1400,height:850},saved)),saved);
 const outOfView={x:-10000,y:-9000,zoom:1};assert.notDeepEqual(clone(geometry.initialCollectionCamera(nodes,viewport,outOfView)),outOfView);
 for(const zoom of [.18,.2,.5,.8,1,2])assert.ok(geometry.collectionGridPeriod(zoom)>=24&&geometry.collectionGridPeriod(zoom)<=80);
});
await test('isolated resource reader uses stable bounded pagination, explicit totals, append/refresh and last-good data',async()=>{
 const calls=[],all=Array.from({length:236},(_,i)=>({_id:id(1000+i),name:'crawler'}));let fail=false;
 const state=vue.reactive(data.createCollectionState()),reader=new data.CollectionReader(async(url,p,o)=>{calls.push({url,p:clone(p),o});if(fail)throw Error('network');const rows=url==='/projects'?projects:all;return{data:rows.slice((p.page-1)*p.size,p.page*p.size),total:rows.length};},state);
 await reader.refresh();assert.equal(state.spiders.length,100);assert.equal(state.spiderTotal,236);assert.equal(state.loaded,true);assert.equal(state.loading,false);
 await reader.refresh(true);assert.equal(state.spiders.length,200);assert.equal(state.projects.length,2);assert.ok(calls.every(c=>c.p.all===undefined&&c.p.size===100&&c.o.timeout===10000));assert.ok(calls.every(c=>JSON.parse(c.p.sort)[0].d==='asc'));
 fail=true;const old=JSON.stringify(state.spiders);await reader.refresh();assert.equal(state.error,true);assert.equal(JSON.stringify(state.spiders),old);assert.equal(state.loading,false);
 fail=false;await reader.refresh(true);assert.equal(state.spiders.length,236);assert.equal(state.error,false);
});
await test('lazy task read is scoped, verified-progress opt-in, capped, single-flight and retryable after network failure',async()=>{
 const calls=[],state=vue.reactive(data.createCollectionState());state.spiders=clone(spiders);let fail=false;
 const gate=deferred();let gated=true;
 const reader=new data.CollectionReader(async(url,p)=>{calls.push({url,p:clone(p)});if(gated)await gate.promise;if(fail)throw Error('network');return{data:[...branch(200).rows,{_id:id(800),spider_id:id(999)}],total:93};},state);
 const a=reader.readTasks(id(200)),b=reader.readTasks(id(200));assert.equal(calls.length,1);gate.resolve();await Promise.all([a,b]);gated=false;
 assert.equal(state.tasks[id(200)].rows.length,2);assert.equal(state.tasks[id(200)].loaded,true);assert.equal(state.tasks[id(200)].loading,false);
 const p=calls[0].p;assert.equal(p.progress,true);assert.equal(p.stats,true);assert.equal(p.size,8);assert.equal(JSON.parse(p.sort)[0].d,'dsc');assert.deepEqual(JSON.parse(p.conditions),[{key:'spider_id',op:'eq',value:id(200)}]);
 for(let i=0;i<12;i++)await reader.readTasks(id(200),true);assert.ok(calls.every(c=>c.p.size<=40));
 fail=true;await reader.readTasks(id(200));assert.equal(state.tasks[id(200)].error,true);assert.equal(state.tasks[id(200)].rows.length,2);
 fail=false;await reader.readTasks(id(200));assert.equal(state.tasks[id(200)].error,false);assert.equal(state.tasks[id(200)].loading,false);
 const count=calls.length;await reader.readTasks('not-an-id');await reader.readTasks(id(900));assert.equal(calls.length,count);reader.dispose();await reader.readTasks(id(200));assert.equal(calls.length,count);
});
await test('unmount and removed branches discard late reads; poll concurrency bounded at four',async()=>{
 const gate=deferred(),state=vue.reactive(data.createCollectionState());state.spiders=clone(spiders);
 const reader=new data.CollectionReader(()=>gate.promise,state),reading=reader.readTasks(id(200));reader.dispose();gate.resolve({data:branch().rows,total:2});await reading;assert.equal(state.tasks[id(200)].loaded,false);
 const other=vue.reactive(data.createCollectionState());other.spiders=clone(spiders);const late=deferred(),r2=new data.CollectionReader(()=>late.promise,other);const p=r2.readTasks(id(200));delete other.tasks[id(200)];late.resolve({data:branch().rows,total:2});await p;assert.ok(!other.tasks[id(200)]);
 let current=0,peak=0;const many=vue.reactive(data.createCollectionState());many.spiders=Array.from({length:18},(_,i)=>({_id:id(300+i)}));const r3=new data.CollectionReader(async()=>{current++;peak=Math.max(peak,current);await new Promise(setImmediate);current--;return{data:[],total:0};},many);await r3.refreshTasks(many.spiders.map(s=>s._id));assert.equal(peak,4);
});
await test('background errors back off without blocking immediate manual retry',async()=>{
 const state=vue.reactive(data.createCollectionState());state.spiders=[clone(spiders[0])];let calls=0,fail=true;
 const reader=new data.CollectionReader(async()=>{calls++;if(fail)throw Error('network');return{data:branch().rows,total:2};},state);
 await reader.refreshTasks([id(200)],true);assert.equal(calls,1);assert.equal(state.tasks[id(200)].error,true);
 await reader.refreshTasks([id(200)],true);assert.equal(calls,1,'No repeated notification storm during failure backoff');
 fail=false;await reader.readTasks(id(200));assert.equal(calls,2);assert.equal(state.tasks[id(200)].error,false);
 await reader.refreshTasks([id(200)],true);assert.equal(calls,3,'Success clears backoff');
});
await test('real SFCs and dark selectors compile; new menu/route and existing lists coexist; no giant page heading',()=>{
 for(const file of ['views/collection/CollectionView.vue','components/collection/CollectionCanvas.vue','components/collection/CollectionNode.vue']){
 const p='frontend/src/'+file,{descriptor:d,errors}=sfc.parse(read(p),{filename:p});assert.deepEqual(errors,[]);const script=sfc.compileScript(d,{id:'collection-test'});const template=sfc.compileTemplate({source:d.template.content,filename:p,id:'collection-test',compilerOptions:{bindingMetadata:script.bindings}});assert.deepEqual(template.errors,[]);
 assert.ok(!d.template.content.includes('v-html'));
 for(const style of d.styles){const css=style.lang==='scss'?sass.compileString(style.content).css:style.content;const out=sfc.compileStyle({source:css,id:'data-v-collection-test',scoped:!!style.scoped});assert.deepEqual(out.errors,[]);if(file.endsWith('CollectionView.vue')&&style.scoped){assert.ok(out.code.includes(':root[data-theme=dark] .collection-view {'));assert.ok(!out.code.includes(':root[data-theme=dark] {'));}}
 }
 const page=read('frontend/src/views/collection/CollectionView.vue'),actions=read('frontend/src/components/task/TaskRowActions.vue');assert.ok(!/<h[12][\s>]/.test(page));assert.ok(page.includes('permission-path="/tasks"'));assert.ok(page.includes('canManageResource'));assert.ok(page.includes("allowed('/spiders','run')"));assert.ok(page.includes("store.commit('spider/showDialog','run')"));assert.ok(!page.includes('post('));assert.ok(!page.includes('setTableListFilter'));assert.ok(!page.includes('setTablePagination'));
 assert.ok(actions.includes('props.permissionPath || route.path'));assert.ok(actions.includes('if (props.refreshList)'));assert.ok(actions.includes('refreshList: true'));
 const route=read('frontend/src/router/index.ts');for(const p of ['...collection','...project','...spider','...task'])assert.ok(route.includes(p));
 const locale=vue.ref('zh'),text=load('frontend/src/utils/collectionViewText.ts',{vue,'vue-i18n':{useI18n:()=>({locale})}});assert.deepEqual(Object.keys(text.collectionZh),Object.keys(text.collectionEn));assert.equal(text.useCollectionViewText().value.independent,'独立爬虫');locale.value='en';assert.equal(text.useCollectionViewText().value.view,'Collection view');
});
console.log('Collection view regressions: all passed.');
})().catch(e=>{console.error(e);process.exitCode=1;});
