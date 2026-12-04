// Pure presentation / real SFC tests. No server, user credentials or live tasks.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const ts=require('../frontend/node_modules/typescript'),vue=require('../frontend/node_modules/vue');
const compiler=require('../frontend/node_modules/@vue/compiler-sfc'),ssr=require('../frontend/node_modules/@vue/server-renderer');
function load(source,imports={}){const context={exports:{},require(name){if(name in imports)return imports[name];throw Error('Unexpected presentation dependency: '+name);}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);return context.exports;}
const utils=load(read('frontend/src/utils/runResults.ts'));
const zh=load(read('frontend/src/i18n/lang/zh/modern-ui.ts')).default,en=load(read('frontend/src/i18n/lang/en/modern-ui.ts')).default;
assert.deepEqual(Object.keys(zh),Object.keys(en));
function translate(dict){return (key,values={})=>{assert.ok(key.startsWith('modernUi.'));assert.ok(dict[key.slice(9)],key);return Object.entries(values).reduce((s,[k,v])=>s.replace('{'+k+'}',String(v)),dict[key.slice(9)]);};}
for(const dict of [zh,en]){
 const t=translate(dict),zero='000000000000000000000000',meta=[{_id:'col',name:'metadata_name'}];
 assert.equal(utils.platformResultTarget({},[],[],t),dict.noPlatformTarget);
 assert.equal(utils.platformResultTarget({},[],[{name:'must_not_match'}],t),dict.noPlatformTarget);
 for(const id of [undefined,'',zero])assert.equal(utils.platformResultTarget({data_source_id:id,col_name:'items'},[],meta,t),dict.defaultMongo+' / items');
 assert.equal(utils.platformResultTarget({col_id:'col'},[],meta,t),dict.defaultMongo+' / metadata_name');
 assert.equal(utils.platformResultTarget({data_source_id:'ds',col_name:'custom'},[{_id:'ds',name:'Example SQL'}],meta,t),'Example SQL / custom');
 assert.equal(utils.platformResultTarget({data_source_id:'unknown',col_name:'custom'},[],[],t),dict.customSource+' / custom');
 const crawler=Object.freeze({col_name:'long_'.repeat(100),storage_annotation:'self_managed'});
 assert.equal(utils.platformResultTarget(crawler,[],[],t),dict.defaultMongo+' / '+crawler.col_name);
 const defaults=Object.freeze({mode:'random',priority:5,timeout_seconds:0});
 assert.equal(utils.executionSummary(defaults,[],t),[dict.runRandom,t('modernUi.runPriority',{priority:5}),dict.runUnlimited].join(' · '));
 assert.equal(utils.executionSummary({mode:'all-nodes',priority:0,timeout_seconds:900},[],t),[dict.runAllNodes,t('modernUi.runPriority',{priority:0}),t('modernUi.runTimeout',{seconds:900})].join(' · '));
 assert.ok(utils.executionSummary({mode:'selected-nodes',node_ids:['a','b']},[],t).includes(t('modernUi.runNodeCount',{count:2})));
 assert.ok(utils.executionSummary({mode:'selected-node-tags',node_tags:['tag']},[],t).includes(t('modernUi.runTagCount',{count:1})));
 assert.ok(utils.executionSummary({mode:'random'},[{value:'random',label:'Actual translated mode'}],t).startsWith('Actual translated mode'));
}
for(const value of [undefined,null,'',' ',NaN,Infinity,-1,'garbage',false,{},[]])assert.equal(utils.platformCount(value),'—');
for(const value of [0,'0'])assert.equal(utils.platformCount(value),'0');
assert.equal(utils.platformCount(12480),Number(12480).toLocaleString());
for(const file of ['components/spider/RunSpiderDialog.vue','components/spider/ResultStorageNotice.vue','views/spider/detail/tabs/SpiderDetailTabData.vue','views/task/detail/tabs/TaskDetailTabData.vue','views/data/list/CursorResultList.vue']){
 const parsed=compiler.parse(read('frontend/src/'+file),{filename:file});assert.deepEqual(parsed.errors,[]);
 assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'run-results'}).errors,[]);
 if(parsed.descriptor.scriptSetup)compiler.compileScript(parsed.descriptor,{id:'run-results'});
}
const noticeSource=read('frontend/src/components/spider/ResultStorageNotice.vue');
const parsed=compiler.parse(noticeSource,{filename:'ResultStorageNotice.vue'});
const locale=vue.ref('zh');
const notice=load(compiler.compileScript(parsed.descriptor,{id:'run-results',inlineTemplate:true,templateOptions:{ssr:true}}).content,{vue,'vue/server-renderer':ssr,'vue-i18n':{useI18n:()=>({locale})}}).default;
(async()=>{
 const render=props=>ssr.renderToString(vue.createSSRApp({render:()=>vue.h(notice,props)}));
 let html=await render({target:'MongoDB / <img src=x onerror=alert(1)>',annotation:'self_managed'});
 assert.ok(html.includes('仅通过平台保存时使用'));assert.ok(html.includes('原有存储与平台保存可以同时使用'));assert.ok(html.includes('原代码处理'));
 assert.ok(html.includes('&lt;img'));assert.ok(!html.includes('<img'));assert.ok(!html.includes('<script'));
 assert.ok(html.includes('不会因此创建 MongoDB'));assert.ok(html.includes('调用平台提供的保存方法'));
 html=await render({target:'MySQL / old_task_table',scope:'task',taskSnapshot:true,compact:true,annotation:'self_managed',annotationStale:true});
 assert.ok(html.includes('这次任务的结果保存位置'));assert.ok(html.includes('创建任务时记录'));assert.ok(html.includes('old_task_table'));assert.ok(html.includes('需要复核'));assert.ok(!html.includes('result-storage-summary'));assert.ok(html.includes('爬虫后来修改的位置'));
 html=await render({target:'mongo / compatibility_target',scope:'task'});assert.ok(html.includes('当前兼容查询位置'));assert.ok(html.includes('不能保证就是当时'));assert.ok(!html.includes('创建任务时记录'));
 locale.value='en';html=await render({target:'MongoDB / items'});assert.ok(html.includes('Platform result location'));assert.ok(html.includes('does not create a MongoDB result collection'));
 const crawler=read('frontend/src/views/spider/detail/tabs/SpiderDetailTabData.vue'),task=read('frontend/src/views/task/detail/tabs/TaskDetailTabData.vue');
 assert.ok(crawler.includes('<cl-result-list'));assert.ok(!crawler.match(/v-if="[^"\n]*annotation/));
 assert.ok(task.includes('`${storage.type} / ${storage.table}`'));assert.ok(!task.includes('platformResultTarget'));
 const list=read('frontend/src/views/spider/list/useSpiderList.ts');assert.ok(list.includes('platformCount(row.stat?.results)'));assert.ok(list.includes('modernUi.platformCountHint'));
 const dialog=read('frontend/src/components/spider/RunSpiderDialog.vue');assert.match(dialog, /<cl-window-dialog\s+:busy="submitting"/);assert.ok(dialog.includes('if (submitting.value) return;'));assert.ok(dialog.includes("options.mode==='all-nodes'"));
 console.log('PASS: real run/result helpers + compiled/SSR SFCs; bilingual targets/modes/defaults/counts, known zero vs missing, long names/escaped HTML, SDK-only explanations, advisory dual-storage/stale annotations, task snapshots, no hidden results or new storage routing.');
})().catch(e=>{console.error(e);process.exitCode=1;});
