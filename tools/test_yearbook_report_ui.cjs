const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript');
const {renderToString}=require('../frontend/node_modules/vue/server-renderer');
const sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const dir=path.join(__dirname,'../frontend/src/views/tools');
function evaluate(source){
  const context={exports:{},require(id){assert.equal(id,'vue');return vue}};
  const js=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
  vm.runInNewContext(js,context);
  return context.exports;
}
const {yearbookReportZh:zh,yearbookReportEn:en}=evaluate(fs.readFileSync(path.join(dir,'yearbookReportText.ts'),'utf8'));
assert.deepEqual(Object.keys(zh.status),Object.keys(en.status));
assert.deepEqual(Object.keys(zh.hints),Object.keys(en.hints));
const filename=path.join(dir,'YearbookFileReport.vue');
const {descriptor,errors}=sfc.parse(fs.readFileSync(filename,'utf8'));
assert.deepEqual(errors,[]);
const styles=descriptor.styles.map(style=>sfc.compileStyle({id:'report',source:style.content,filename,scoped:true}));
for(const style of styles)assert.deepEqual(style.errors,[]);
const Component=evaluate(sfc.compileScript(descriptor,{id:'report',inlineTemplate:true}).content).default;
function render(report,text=zh,batch=true){
  const app=vue.createSSRApp(Component,{report,text,batch});
  app.component('el-tag',{render(){return vue.h('span',null,this.$slots.default?.())}});
  app.component('el-button',{render(){return vue.h('button',null,this.$slots.default?.())}});
  return renderToString(app);
}
(async()=>{
  const review={source:'目录/<b>单位</b>.xlsx',status:'review',code:'unspecified_unit',
    message:'<script>原文</script>',locations:[{sheet:'统计',cell:'A1'}]};
  const failed={source:'目录/损坏.xlsx',status:'failed',code:'toString'};
  const good={source:'目录/好表.xlsx',status:'success'};
  const mixed={items:[good,failed,review],review:1,failed:1,success:1};
  const page=await render(mixed);
  assert.ok(page.includes('文件处理明细')&&page.includes('统计!A1')&&page.includes(zh.hints.unspecified_unit));
  assert.ok(page.indexOf('单位')<page.indexOf('损坏.xlsx')&&page.indexOf('损坏.xlsx')<page.indexOf('好表.xlsx'),'attention items are listed first');
  assert.ok(page.includes('&lt;b&gt;单位&lt;/b&gt;')&&page.includes('&lt;script&gt;原文&lt;/script&gt;'),'untrusted text is escaped');
  assert.ok(page.includes(zh.fallback)&&page.includes(zh.exported));
  for(const label of Object.values(zh.status))assert.ok(page.includes(label));
  const single=await render({items:[review],review:1,failed:0,success:0},en,false);
  assert.ok(single.includes('Needs review')&&!single.includes('Filter files by status'),'single failure does not show batch filters');
  const long=await render({items:Array.from({length:11},(_,i)=>({...good,source:'file-'+(i+1)+'.xlsx'})),
    review:0,failed:0,success:12,truncated:true});
  assert.ok(long.includes(zh.truncated)&&long.includes('file-10.xlsx')&&!long.includes('file-11.xlsx')&&long.includes(zh.next));
  console.log('PASS: rendered mixed outcome, precise source location, stable-code hints, escaped source text, pagination and the single-file state.');
})().catch(error=>{console.error(error);process.exitCode=1});
