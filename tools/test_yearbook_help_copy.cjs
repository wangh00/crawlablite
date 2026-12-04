const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const ts=require('../frontend/node_modules/typescript');
const source=fs.readFileSync(path.join(__dirname,'../frontend/src/views/tools/yearbookText.ts'),'utf8');
const context={exports:{}};
vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText,context);
const {yearbookZh:zh,yearbookEn:en}=context.exports;
for(const [locale,text,maxChars,maxLine] of [['zh',zh,320,70],['en',en,1000,180]]){
  assert.equal(text.helpLines.length,6,locale+' help must remain a short checklist');
  assert.ok(text.helpLines.join('').length<=maxChars,locale+' help is too verbose');
  assert.ok(text.helpLines.every(line=>line.length<=maxLine),locale+' help has a long paragraph');
}
const copy=zh.helpLines.join('\n');
for(const rule of ['XLS/XLSX','预览','下载','保留原目录','仅有失败的目录','成功 / 失败','一份处理清单',
                   '人数[1](人)','人数[2](人)','不合并列','不修改数据','续表','父子层级','解析说明',
                   '500','RAR','7z','加密压缩包','15 分钟','重启清空','内存','不写入项目或数据库']){
  assert.ok(copy.includes(rule),'Missing essential help: '+rule);
}
assert.ok(zh.singleHint.includes('20 MiB')&&zh.batchHint.includes('64 MiB'),'Upload limits remain beside the file picker');
assert.ok(en.helpLines[2].includes('People[1](persons)')&&en.helpLines[2].includes('People[2](persons)'));
console.log('PASS: concise bilingual help, key directory/numbering/privacy rules and inline upload limits.');
