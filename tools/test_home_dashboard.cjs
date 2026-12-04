const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const ts=require('../frontend/node_modules/typescript'),vue=require('../frontend/node_modules/vue'),compiler=require('../frontend/node_modules/@vue/compiler-sfc'),dayjs=require('../frontend/node_modules/dayjs');
function load(source,imports={},globals={}){
 const context={exports:{},...globals,require(name){if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};
 vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);return context.exports;
}
const helper=load(read('frontend/src/views/home/dashboard.ts'));
assert.equal(helper.formatCount(26339),'26,339');assert.equal(helper.formatCount(0),'0');
for(const bad of [undefined,null,'',NaN,Infinity,{},true,-1])assert.equal(helper.formatCount(bad),'—');
const dist=helper.taskDistribution([{node_name:'A',tasks:2},{node_name:'B',tasks:6},{tasks:2},{tasks:0},{tasks:Infinity},null],'node_name','unknown','#708b76');
assert.equal(dist.length,3);assert.equal(dist[0].count,6);assert.equal(dist[0].share,60);assert.equal(dist[2].label,'unknown');assert.equal(dist.reduce((s,d)=>s+d.share,0),100);
assert.equal(helper.taskDistribution(null,'status','unknown','#708b76').length,0);
assert.equal(helper.taskDistribution([{spider_name:'<img src=x onerror=alert(1)>',tasks:1}],'spider_name','unknown','#708b76')[0].label,'<img src=x onerror=alert(1)>');
const locale=vue.ref('zh'),isDark=vue.ref(false),t=(key)=>key;
const span=load(read('frontend/src/utils/stats.ts'),{dayjs:{default:dayjs}}).spanDateRange;
for(const file of ['frontend/src/views/home/Home.vue','frontend/src/components/chart/LineChart.vue']){
 const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
 assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'home-ui'}).errors,[]);
}
const homeScript=compiler.parse(read('frontend/src/views/home/Home.vue')).descriptor.script.content;
const snapshot={overview:{nodes:3,projects:2,spiders:5,schedules:0,tasks:9,error_tasks:1,results:24,users:1},daily:[{date:dayjs().format('YYYY-MM-DD'),tasks:2,results:3}],tasks:{by_status:[{status:'finished',tasks:8},{status:'error',tasks:1}],by_node:[{node_name:'master',tasks:9}],by_spider:[{spider_name:'test',tasks:9}]}};
const calls=[],routes=[],mounted=[],unmount=[],pending=[];let mode='ok';
function response(url){return {data:snapshot[url.split('/').at(-1)]};}
const component=load(homeScript,{
 vue:{...vue,onMounted:f=>mounted.push(f),onBeforeUnmount:f=>unmount.push(f)},'vue-i18n':{useI18n:()=>({t,locale})},'vue-router':{useRouter:()=>({push:p=>routes.push(p)})},dayjs:{default:dayjs},'@/utils/stats':{spanDateRange:span},'./dashboard':helper,
 '@/utils/theme':{useTheme:()=>({isDark})},
 '@/services/request':{default:()=>({get:url=>{calls.push(url);if(mode==='deferred')return new Promise((resolve,reject)=>pending.push({url,resolve,reject}));if(mode==='error'&&url==='/stats/daily')return Promise.reject(Error('network'));return Promise.resolve(response(url));}})},
}).default;
(async()=>{
 const x=component.setup();assert.equal(x.hasData.value,false);assert.equal(mounted.length,1);await mounted[0]();
 assert.deepEqual(calls,['/stats/overview','/stats/daily','/stats/tasks']);assert.equal(x.hasData.value,true);assert.equal(x.loading.value,false);assert.equal(x.metrics.value.find(m=>m.key==='results').value,24);assert.equal(x.dailyConfig.value.data.length,31);assert.equal(x.hasTrendData.value,true);
 assert.deepEqual(Array.from(x.distributionGroups.value,g=>g.key),['status','node','spider']);assert.equal(x.distributionGroups.value[0].items[0].label,'components.task.status.label.finished');
 const lightData=x.chartConfig.value.data,callsBeforeTheme=calls.length;
 assert.deepEqual(Array.from(x.chartConfig.value.option.color),['#16a34a','#2563eb']);
 isDark.value=true;assert.deepEqual(Array.from(x.chartConfig.value.option.color),['#22c55e','#60a5fa']);
 assert.equal(x.chartConfig.value.data,lightData);assert.equal(calls.length,callsBeforeTheme,'Theme changes never refetch or mutate statistics');
 assert.equal(x.distributionGroups.value[0].items[0].color,'#22c55e');isDark.value=false;
 for(const metric of x.metrics.value)x.onMetricClick(metric);assert.deepEqual(routes,['/nodes','/projects','/spiders','/schedules','/tasks','/tasks','/users']);
 const previous=JSON.stringify(x.metrics.value),updated=x.updatedAt.value;
 mode='deferred';const first=x.refresh();assert.equal(x.loading.value,true);await x.refresh();assert.equal(pending.length,3);
 pending.find(p=>p.url==='/stats/daily').reject(Error('network'));await new Promise(setImmediate);assert.equal(x.loading.value,true,'Wait for remaining requests before enabling refresh');
 pending.filter(p=>p.url!=='/stats/daily').forEach(p=>p.resolve(response(p.url)));await first;assert.equal(x.loadError.value,true);assert.equal(x.loading.value,false);assert.equal(JSON.stringify(x.metrics.value),previous);assert.equal(x.updatedAt.value,updated);
 mode='ok';snapshot.overview={nodes:0,projects:0,spiders:0,schedules:0,tasks:0,error_tasks:0,results:0,users:0};snapshot.daily=[];snapshot.tasks={by_status:null,by_node:null,by_spider:null};await x.refresh();assert.equal(x.loadError.value,false);assert.equal(x.hasTrendData.value,false);assert.ok(x.metrics.value.every(m=>m.value===0));assert.ok(x.distributionGroups.value.every(g=>g.items.length===0));
 mode='error';const initial=component.setup();await initial.refresh();assert.equal(initial.hasData.value,false);assert.equal(initial.loadError.value,true);
 mode='deferred';const final=component.setup();pending.length=0;const inflight=final.refresh();unmount.at(-1)();pending.forEach(p=>p.resolve(response(p.url)));await inflight;assert.equal(final.hasData.value,false);const count=calls.length;await final.refresh();assert.equal(calls.length,count,'No requests after unmount');
 const chartSource=compiler.parse(read('frontend/src/components/chart/LineChart.vue')).descriptor.script.content;
 function chartTest(observerEnabled){
  const lifecycle={mount:[],unmount:[],watch:[]},options=[],events=[];let observed=0,disconnected=0,resized=0,disposed=0,observerCallback;
  const chart={setOption:o=>options.push(o),resize:function(){assert.equal(this,chart,'ECharts instance must not be wrapped in a Vue deep Proxy');resized++;},dispose:()=>disposed++};
  const win={matchMedia:()=>({matches:true}),addEventListener:n=>events.push('add '+n),removeEventListener:n=>events.push('remove '+n)};
  class RO{constructor(cb){observerCallback=cb}observe(){observed++}disconnect(){disconnected++}}
  const c=load(chartSource,{vue:{...vue,onMounted:f=>lifecycle.mount.push(f),onUnmounted:f=>lifecycle.unmount.push(f),watch:(get,cb)=>lifecycle.watch.push(cb)},echarts:{init:()=>chart},'@/utils/i18n':{translate:t},'vue-i18n':{useI18n:()=>({locale})}},{window:win,ResizeObserver:observerEnabled?RO:undefined}).default;
  const props={config:{dataMetas:[{key:'tasks',name:'tasks',yAxisIndex:0},{key:'results',name:'results',yAxisIndex:1}],data:[{date:'2026-10-12',tasks:2,results:3}],option:{legend:{right:4},yAxis:[{name:'tasks'},{name:'results'}],series:[{lineStyle:{width:3},type:'bar',data:['ignored']},{lineStyle:{type:'dashed'}}]}},theme:'light',isTimeSeries:true,labelKey:'date',valueKey:'value'};
  const x=c.setup(props,{});x.elRef.value={};lifecycle.mount[0]();assert.equal(options[0].legend.right,4);assert.equal(options[0].animation,false);assert.equal(options[0].series.length,2);assert.equal(options[0].series[1].data[0][1],3);assert.equal(lifecycle.watch.length,4);
  assert.equal(options[0].series[0].lineStyle.width,3);assert.equal(options[0].series[0].type,'line');assert.equal(options[0].series[0].data[0][1],2);assert.equal(options[0].series[1].lineStyle.type,'dashed');
  assert.equal(props.config.option.yAxis[0].name,'tasks','Translation must not overwrite option keys for later locale/theme changes');
  if(observerEnabled){assert.equal(observed,1);observerCallback();assert.equal(resized,1);}else assert.ok(events.includes('add resize'));
  lifecycle.unmount[0]();assert.equal(disposed,1);assert.ok(events.includes('remove resize'));if(observerEnabled)assert.equal(disconnected,1);
 }
 chartTest(true);chartTest(false);
 const css=read('frontend/src/styles/modern.scss');assert.match(css,/\.crawlablite-modern \.spider-list \.modern-spider-title \.nav-link \{[^}]*font-size:15px;[^}]*font-weight:700;/);assert.match(css,/\.modern-spider-name p \{[^}]*font-size:12px/);
 for(const f of ['frontend/src/views/home/Home.vue','frontend/src/views/home/dashboard.ts'])for(const forbidden of ['v-html','createPreviewFixture','原版对照','setInterval','/spiders/run'])assert.equal(read(f).includes(forbidden),false,f);
 console.log('PASS: real home templates/helpers and 3 unchanged GET endpoints; no fake zero during loading/error; atomic snapshot, duplicate-refresh guard, empty/stale/unmount, routes, counts/shares, 15px/700 crawler titles; chart legend/locale/resize/dispose/reduced-motion.');
})().catch(e=>{console.error(e);process.exitCode=1});
