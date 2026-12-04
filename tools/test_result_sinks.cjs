const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const ts = require('../frontend/node_modules/typescript');
const compiler = require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'), read=p=>fs.readFileSync(path.join(root,p),'utf8');
for(const file of ['frontend/src/components/ds/DataSourceForm.vue','frontend/src/views/ds/list/DataSourceList.vue','frontend/src/views/spider/detail/actions/SpiderDetailActionsDataSource.vue']) {
 const parsed=compiler.parse(read(file),{filename:file}); assert.equal(parsed.errors.length,0);
 assert.equal(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'result-sinks'}).errors.length,0);
 if(parsed.descriptor.scriptSetup) compiler.compileScript(parsed.descriptor,{id:'result-sinks'});
}
const opts=read('frontend/src/components/ds/useDataSource.ts').split('const typeOptions =')[1].split('const getTypeOptionsWithDefault')[0];
assert.ok(opts.includes('DATA_SOURCE_TYPE_MYSQL') && opts.includes('DATA_SOURCE_TYPE_POSTGRESQL'));
assert.ok(!opts.includes('DATA_SOURCE_TYPE_MONGO') && !opts.includes('DATA_SOURCE_TYPE_KAFKA'));
assert.ok(read('frontend/src/views/ds/list/DataSourceList.vue').includes(":visible-buttons=\"['customize-columns']\""));
const defaults=read('frontend/src/store/modules/ds.ts');assert.ok(defaults.includes('auto_create_table: true'));
const form=read('frontend/src/components/ds/DataSourceForm.vue');assert.ok(form.includes('测试已保存连接') && form.includes('/data-sources/test'));
const utils={exports:{}};vm.runInNewContext(ts.transpileModule(read('frontend/src/utils/result.ts'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,utils);
const id='112233445566778899aabbcc';assert.equal(utils.exports.hasBoundResultMetadata({_id:id,name:'rows'},{col_id:id,col_name:'rows',data_source_id:id}),false);
const tab=read('frontend/src/views/spider/detail/tabs/SpiderDetailTabData.vue');assert.ok(tab.includes('form?.data_source_id') && tab.includes('form?.col_name'));
assert.ok(read('frontend/src/views/task/detail/actions/TaskDetailActionsData.vue').includes('v-if="!hasSQLSink"'));
console.log('Result sinks UI: templates/scripts, truthful SQL types, single-row operations, saved/draft tests, metadata/export guards and sink-change refresh passed');
