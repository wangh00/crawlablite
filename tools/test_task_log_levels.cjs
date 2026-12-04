const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm');
const ts=require('../frontend/node_modules/typescript');
const context={exports:{}};
vm.runInNewContext(ts.transpileModule(fs.readFileSync('frontend/src/utils/taskLog.ts','utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);
const {cleanLogText,parseTaskLog,filterTaskLog,taskLogView}=context.exports;
let checks=0;function test(name,fn){fn();checks++;console.log('PASS: '+name)}
const plain=v=>JSON.parse(JSON.stringify(v));
test('Loguru colors stripped, levels detected and timestamps not rewritten',()=>{
 const text='\x1b[32m2026-10-20 15:41:33.123\x1b[0m | \x1b[31mERROR   \x1b[0m | main:run:3 - 错误';
 const [r]=parseTaskLog(text);assert.equal(r.level,'ERROR');assert.equal(r.raw,text);assert.ok(r.lines[0].startsWith('2026-10-20 15:41:33'));assert.ok(!r.lines[0].includes('\x1b'));
});
test('plain print text, embedded level words and arbitrary JSON never guessed',()=>{
 for(const s of ['failed: ERROR in remote response','print: level=error','{"type":"ERROR","message":"not a log"}','{"level":"BOGUS","message":"keep"}','2026-10-20 15:00:00 user said ERROR','{"record":null}','null','[1,2]']){
  const [r]=parseTaskLog(s);assert.equal(r.level,'OTHER',s);assert.equal(r.lines[0],s);
 }
});
test('logging standard, level prefixes and aliases',()=>{
 for(const [text,level] of [['INFO:main:ready','INFO'],['[WARN] timeout','WARNING'],['2026-10-20 15:41:33,001 - my.module - ERROR - failed','ERROR'],['2026-10-20 15:41:33 INFO ready','INFO'],['2026-10-20T15:41:33+08:00 [DEBUG] details','DEBUG'],['FATAL: quit','CRITICAL'],['SUCCESS finished','SUCCESS']])assert.equal(parseTaskLog(text)[0].level,level,text);
});
test('Loguru serialized text preserves traceback without dumping record metadata',()=>{
 const text='2026-10-20 15:00:00 | ERROR | main:run:2 - failed\nTraceback (most recent call last):\nValueError: detail\n';
 const raw=JSON.stringify({text,record:{time:{repr:'2026-10-20 15:00:00+08:00'},level:{name:'ERROR',no:40},message:'failed',extra:{hidden:'metadata'}}});
 const [r]=parseTaskLog(raw);assert.equal(r.level,'ERROR');assert.equal(r.lines.join('\n'),text.trimEnd());assert.equal(r.raw,raw);assert.ok(!r.lines.join('').includes('metadata'));
});
test('generic JSON, aliases, offset and multiline exception preserved',()=>{
 const [r]=parseTaskLog(JSON.stringify({severity:'WARN',msg:'request failed',logger:'worker',timestamp:'2026-10-20T07:00:00Z',exception:'Exception: detail\n  more'}));
 assert.equal(r.level,'WARNING');assert.ok(r.lines[0].startsWith('2026-10-20T07:00:00Z | WARNING | worker'));assert.ok(r.lines.includes('Exception: detail'));
});
test('partial JSON and HTML remain inert text; OSC hyperlinks/CSI removed',()=>{
 for(const text of ['{"level":"ERROR","message":','<img src=x onerror=alert(1)>'])assert.equal(parseTaskLog(text)[0].lines[0],text);
 assert.equal(cleanLogText('\x1b]8;;https://bad.invalid\x1b\\link\x1b]8;;\x1b\\\x1b[31m red\x1b[0m'),'link red');
 assert.equal(cleanLogText('\x9b31mred\x9b0m'),'red');
});
test('error traceback travels through filters, later plain print does not inherit it',()=>{
 const text='ERROR:main:failed\nTraceback (most recent call last):\n  File "main.py", line 2\n    raise ValueError("needle")\nValueError: needle\nordinary print after error\nINFO:main:recovered';
 const entries=parseTaskLog(text),filtered=filterTaskLog(entries,'ERROR','NEEDLE');assert.equal(filtered.length,1);assert.equal(filtered[0].lines.length,5);assert.equal(entries[1].level,'OTHER');assert.equal(entries[2].level,'INFO');assert.ok(!filtered[0].raw.includes('ordinary print'));
});
test('standalone traceback classified, cross-page orphan lines not guessed',()=>{
 assert.equal(parseTaskLog('Traceback (most recent call last):\n  File "x", line 2\nRuntimeError: fail')[0].level,'ERROR');assert.equal(parseTaskLog('  File "x", line 2')[0].level,'OTHER');
});
test('filters match whole event, stay page-local and never change raw source',()=>{
 const content='INFO:ok\nERROR:bad\nplain',entries=parseTaskLog(content);assert.equal(filterTaskLog(entries,'OTHER')[0].raw,'plain');assert.equal(filterTaskLog(entries,'ALL',' ok ').length,1);assert.equal(filterTaskLog(entries,'ERROR','absent').length,0);assert.equal(entries.map(x=>x.raw).join('\n'),content);assert.deepEqual(plain(parseTaskLog('')),[]);
});
test('structured expansion is bounded even for one giant multiline JSON event',()=>{
 const raw=JSON.stringify({level:'ERROR',message:'line\n'.repeat(9000)}),entries=parseTaskLog(raw),view=taskLogView(entries);assert.equal(view.clipped,true);assert.equal(view.levels.length,4000);assert.ok(view.text.length<=512*1024);assert.equal(entries[0].raw,raw);
 const bytes=taskLogView([{level:'INFO',lines:['x'.repeat(512*1024+1)],raw:'',sourceLine:1}]);assert.equal(bytes.clipped,true);assert.equal(bytes.levels.length,0);
});
console.log('PASS: '+checks+' log presentation groups; no writes, requests or log mutations.');
