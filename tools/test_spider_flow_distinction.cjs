// Presentation regression only. No requests, user credentials or crawler execution.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const compiler=require('../frontend/node_modules/@vue/compiler-sfc');
const root=path.resolve(__dirname,'..'),read=p=>fs.readFileSync(path.join(root,p),'utf8');
const parse=file=>{
 const parsed=compiler.parse(read(file),{filename:file});assert.deepEqual(parsed.errors,[]);
 assert.deepEqual(compiler.compileTemplate({source:parsed.descriptor.template.content,filename:file,id:'flow-distinction'}).errors,[]);
 for(const style of parsed.descriptor.styles){const css=compiler.compileStyle({source:style.content,filename:file,id:'flow-distinction',scoped:style.scoped});assert.deepEqual(css.errors,[]);}
 return parsed.descriptor;
};
const create=parse('frontend/src/components/spider/CreateEditSpiderDialog.vue');
const form=parse('frontend/src/components/spider/SpiderCreateForm.vue');
const run=parse('frontend/src/components/spider/RunSpiderDialog.vue');
const elements=ast=>{const result=[];const visit=n=>{if(n.type===1)result.push(n);for(const c of n.children||[])visit(c);};visit(ast);return result;};
const prop=(node,name)=>node.props.find(p=>p.name===name)?.value?.content;
const binding=(node,name)=>node.props.find(p=>p.type===7&&p.name==='bind'&&p.arg?.content===name)?.exp?.content;
const createEls=elements(create.template.ast),runEls=elements(run.template.ast),formEls=elements(form.template.ast);
const drawer=createEls.find(n=>n.tag==='el-drawer');assert.ok(drawer);
assert.equal(prop(drawer,'direction'),'rtl');assert.equal(prop(drawer,'custom-class'),'spider-create-drawer');
assert.equal(prop(drawer,'size'),'min(860px, calc(100vw - 16px))');assert.ok(!createEls.some(n=>n.tag==='el-dialog'));
assert.ok(drawer.props.some(p=>p.name==='append-to-body'));
for(const p of ['close-on-click-modal','show-close'])assert.equal(binding(drawer,p),'!creating');
assert.equal(binding(drawer,'before-close'),'dismissCreate');
assert.ok(createEls.some(n=>n.tag==='aside'&&prop(n,'class')==='create-guide'));
assert.ok(createEls.some(n=>n.tag==='div'&&prop(n,'class')==='create-form-scroll'));
assert.ok(create.template.content.includes("t('modernUi.createNoRun')"));
assert.ok(create.template.content.includes("t('modernUi.createNextTitle')"));
assert.ok(create.template.content.includes("actionFunctions.onTabChange('batch')"));
assert.ok(!create.template.content.includes('startRun'));
const runPanel=runEls.find(n=>n.tag==='cl-window-dialog');assert.ok(runPanel);
assert.equal(binding(runPanel,'busy'),'submitting');
assert.equal(prop(runPanel,'modal-class'),'spider-run-overlay');assert.ok(!runEls.some(n=>n.tag==='el-drawer'));
assert.ok(run.template.content.includes('run-command-card'));assert.ok(run.template.content.includes("t('modernUi.runPurpose')"));
assert.match(read('frontend/src/components/dialog/WindowDialog.vue'), /align-items: center;\s*justify-content: center;/);
assert.ok(!run.template.content.includes('createName'));assert.ok(!run.template.content.includes('createProject'));
// Required fields stay visible. Description is project metadata, not hidden among run settings.
const id=n=>prop(n,'id');const name=formEls.find(n=>id(n)==='create-spider-name');
const command=formEls.find(n=>id(n)==='create-spider-command');assert.ok(name&&command);
for(const field of [name,command]){
 const ancestors=[];const find=(node,stack=[])=>{if(node===field)ancestors.push(...stack);for(const c of node.children||[])find(c,[...stack,node]);};find(form.template.ast);
 assert.ok(!ancestors.some(n=>n.tag==='details'),'Required field hidden in a fold');
}
assert.ok(form.template.content.indexOf('prop="description"')<form.template.content.indexOf('id="create-launch-title"'));
assert.ok(!form.template.content.includes('prop="col_name"'));assert.ok(form.template.content.includes('useGeneratedName'));
const ids=formEls.map(id).filter(Boolean);assert.equal(new Set(ids).size,ids.length);
for(const node of formEls.filter(n=>n.tag==='el-form-item'&&prop(n,'for'))){assert.ok(ids.includes(prop(node,'for')));}
const locale=lang=>JSON.parse(read(`frontend/src/i18n/lang/${lang}/modern-ui.ts`).replace(/^export default\s*/, '').replace(/;\s*$/, ''));
const zh=locale('zh'),en=locale('en');assert.deepEqual(Object.keys(zh),Object.keys(en));
assert.match(zh.createDefaultCommand,/默认/);assert.match(zh.createNoRun,/不启动/);assert.match(zh.runPurpose,/执行/);
for(const key of ['createPurpose','createGuideTitle','createNextTitle','createDescription','createDefaultCommand','createDefaultsHint','runPurpose'])assert.ok(zh[key]&&en[key]);
assert.ok(!zh.createMore.includes('描述'));
console.log('PASS: distinct project drawer vs centered execution dialog; purpose labels, visible required fields, metadata placement, connected labels, supported footer, responsive scoped CSS and bilingual copy.');
