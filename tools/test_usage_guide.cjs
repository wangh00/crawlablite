// Real guide SFC and route definitions. Read-only fixtures, never a live API.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript');
const sfc=require('../frontend/node_modules/@vue/compiler-sfc'),{renderToString}=require('../frontend/node_modules/@vue/server-renderer');
const read=file=>fs.readFileSync(path.join(__dirname,'..',file),'utf8');
function load(source,imports={},globals={}){const context={exports:{},...globals,require(name){if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};vm.runInNewContext(ts.transpileModule(source.replace(/import\.meta/g,'({env:{BASE_URL:"/"}})'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,context);return context.exports;}
const content=load(read('frontend/src/views/guide/guideContent.ts'));
const locale=vue.ref('zh');
const source=read('frontend/src/views/guide/UsageGuide.vue'),{descriptor,errors}=sfc.parse(source);
assert.deepEqual(errors,[]);
const script=sfc.compileScript(descriptor,{id:'usage-guide-test'});
const template=sfc.compileTemplate({source:descriptor.template.content,filename:'UsageGuide.vue',id:'usage-guide-test',compilerOptions:{bindingMetadata:script.bindings}});
assert.deepEqual(template.errors,[]);
assert.ok(descriptor.styles.every(style=>style.scoped));
for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,id:'usage-guide-test',scoped:true}).errors,[]);
const paths=content.guideZh.modules.map(module=>module.path);
async function render(role='admin',visible=paths,reducedMotion=false){
  const calls=[];
  const store={getters:{'user/me':{role},'layout/sidebarMenuItems':visible.map(path=>({path}))},dispatch(){calls.push('dispatch')},commit(){calls.push('commit')}};
  const component=load(script.content,{vue,vuex:{useStore:()=>store},'vue-i18n':{useI18n:()=>({locale})},'./guideContent':content,
    '@/services/skill':{useSkillDownload:name=>({busy:vue.ref(false),failed:vue.ref(false),download:()=>calls.push('download:'+name)})},
    '@/components/token/TokenSkillHelp.vue':{default:{name:'TokenSkillHelp',render:()=>null}},
  },{window:{matchMedia:()=>({matches:reducedMotion})}}).default;
  let ui;const setup=component.setup;component.setup=(props,ctx)=>(ui=setup(props,ctx));
  component.render=load(template.code,{vue}).render;
  const app=vue.createSSRApp({render:()=>vue.h(component)});
  app.component('RouterLink',{props:['to'],setup:(props,ctx)=>()=>vue.h('a',{...ctx.attrs,href:props.to},ctx.slots.default?.())});
  app.component('FontAwesomeIcon',{props:['icon'],render(){return vue.h('svg',{'aria-hidden':'true'})}});
  app.component('ElButton',{props:['loading','type'],setup:(props,ctx)=>()=>vue.h('button',{...ctx.attrs,disabled:props.loading},ctx.slots.default?.())});
  app.config.warnHandler=()=>{};
  return {html:await renderToString(app),calls,ui};
}
(async()=>{
  const guideRoutes=load(read('frontend/src/router/guide.ts'),{'vue-router':{}}).default;
  assert.equal(guideRoutes.length,1);assert.equal(guideRoutes[0].path,'guide');assert.equal(guideRoutes[0].name,'UsageGuide');
  const routesSource=read('frontend/src/router/index.ts'),imports={};
  for(const [,name] of routesSource.matchAll(/from\s+['"]([^'"]+)['"]/g)){
    imports[name]=name==='@/router/guide'?{default:guideRoutes}:name==='@/constants/router'?{ROUTER_ROOT_NAME_ROOT:'Root'}:name==='vue-router'?{}:name.startsWith('@/router/hooks/')?{}:{default:[]};
  }
  const router=load(routesSource,imports);
  const root=router.getDefaultRoutes().find(route=>route.name==='Root');
  assert.equal(root.path,'/');assert.ok(root.children.some(route=>route.name==='UsageGuide'));
  assert.ok(!read('frontend/src/router/hooks/auth.ts').split('export const initRouterAuth')[0].includes('/guide'),'guide stays inside authenticated layout');
  const menu=router.getDefaultSidebarMenuItems();assert.equal(menu.filter(item=>item.path==='/guide').length,1);assert.equal(menu[1].path,'/guide');
  assert.ok(read('frontend/src/i18n/lang/zh/router.ts').includes("guide: '使用说明'"));
  assert.ok(read('frontend/src/i18n/lang/en/router.ts').includes("guide: 'Usage guide'"));
  assert.ok(read('frontend/src/interfaces/i18n/router.d.ts').includes('guide: string'));
  console.log('PASS: guide route inherits authentication; sidebar and both language contracts are registered.');

  assert.deepEqual(Object.keys(content.guideZh),Object.keys(content.guideEn));
  for(const key of ['steps','modules'])assert.deepEqual(content.guideZh[key].map(item=>[item.key,item.path]),content.guideEn[key].map(item=>[item.key,item.path]));
  assert.deepEqual(content.guideZh.moduleGroups.map(group=>[group.key,...group.members]),content.guideEn.moduleGroups.map(group=>[group.key,...group.members]));
  const grouped=content.guideZh.moduleGroups.flatMap(group=>group.members);
  assert.equal(new Set(grouped).size,content.guideZh.modules.length);
  assert.deepEqual([...grouped].sort(),Array.from(content.guideZh.modules,module=>module.key).sort());
  assert.equal(content.guideZh.steps.length,6);assert.equal(content.guideZh.steps[0].optional,true);
  const admin=await render();assert.deepEqual(admin.calls,[]);
  assert.equal((admin.html.match(/class="guide-flow-step"/g)||[]).length,6);
  for(let i=1;i<=6;i++)assert.ok(admin.html.includes(`data-step="${i}"`));
  for(const item of content.guideZh.modules)assert.ok(admin.html.includes(`href="${item.path}"`));
  assert.equal((admin.html.match(/class="guide-module-group"/g)||[]).length,3);
  assert.equal((admin.html.match(/class="guide-module-row"/g)||[]).length,10);
  assert.equal((admin.html.match(/<h2 /g)||[]).length,4);
  assert.ok(admin.html.includes('aria-label="本页内容"'));
  assert.ok(admin.html.indexOf('class="guide-outline"')<admin.html.indexOf('class="guide-document"'),'contents must be reachable before the document in keyboard order');
  assert.ok(!source.includes('guide-module-grid')&&!source.includes('.guide-flow-step[data-step='));
  assert.ok(admin.html.includes('不执行代码')&&admin.html.includes('一次运行'));
  assert.ok(admin.html.includes('不必手动填写结果集')&&admin.html.includes('不会创建 MongoDB'));
  assert.ok(admin.html.includes('argparse')&&admin.html.includes('不自动填参')&&admin.html.includes('当前阶段'));
  assert.equal((admin.html.match(/<details/g)||[]).length,4);
  assert.equal((admin.html.match(/class="guide-skill-card"/g)||[]).length,2);
  assert.deepEqual(content.guideZh.skills.map(s=>s.name),content.guideEn.skills.map(s=>s.name));
  for(const skill of content.guideZh.skills)assert.ok(admin.html.includes('aria-label="下载 ZIP '+skill.name+'"'));
  assert.ok(admin.html.includes('无需平台令牌')&&admin.html.includes('对应权限的 API 令牌'));
  assert.ok(admin.html.includes('不会自动安装')&&admin.html.includes('CRAWLABLITE_BASE_URL')&&admin.html.includes('scripts/client.py check'));
  assert.ok(admin.html.includes('没有 Skills 功能')&&admin.html.includes('不含账号或令牌'));
  assert.equal(admin.ui.connectionOpen.value,false);
  assert.ok(!/v-html|<iframe|<img|https?:\/\//.test(source));
  assert.ok(!/fetch\(|axios|useRequest|\.dispatch\(|\.commit\(/.test(source));
  console.log('PASS: six-step flow, four document sections, two Skill downloads with distinct requirements and collapsed Agent setup; no requests on mount.');

  const readonly=await render('readonly');assert.ok(!readonly.html.includes('href="/users"'));assert.ok(readonly.html.includes('href="/tasks"'));
  const limited=await render('user',['/tasks']);assert.ok(limited.html.includes('href="/tasks"'));
  for(const p of paths.filter(p=>p!=='/tasks'))assert.ok(!limited.html.includes(`href="${p}"`),p);
  const empty=await render('readonly',[]);assert.ok(!empty.html.includes('<a '));assert.ok(empty.html.includes('创建项目'));
  assert.equal((limited.html.match(/class="guide-module-group"/g)||[]).length,1);
  assert.ok(!empty.html.includes('class="guide-module-group"'),'empty permission groups must not leave headings behind');
  for(const item of [readonly,limited,empty])assert.deepEqual(item.calls,[]);
  locale.value='en';const english=await render();locale.value='zh';assert.ok(english.html.includes('Quick start')&&english.html.includes('run again'));
  assert.equal((english.html.match(/class="guide-flow-step"/g)||[]).length,6);
  console.log('PASS: restricted navigation and admin-only Users stay hidden; English and read-only users retain the guide.');
  const navigation=[];
  const section={querySelector:selector=>{assert.equal(selector,'h2');return {focus:options=>navigation.push(['focus',options.preventScroll])}},scrollIntoView:options=>navigation.push(['scroll',options.block,options.behavior])};
  admin.ui.modulesSection.value=section;admin.ui.jumpTo('modules');
  assert.deepEqual(navigation,[['focus',true],['scroll','start','smooth']]);
  const reduced=await render('admin',paths,true);reduced.ui.notesSection.value=section;reduced.ui.jumpTo('notes');
  assert.deepEqual(navigation.slice(2),[['focus',true],['scroll','start','auto']]);
  reduced.ui.jumpTo('flow');assert.equal(navigation.length,4,'missing target is harmless');
  assert.deepEqual(admin.calls,[]);assert.deepEqual(reduced.calls,[]);
  admin.ui.skillsSection.value=section;admin.ui.jumpTo('skills');assert.deepEqual(navigation.slice(4),[['focus',true],['scroll','start','smooth']]);
  admin.ui.downloads['crawlablite-adapt'].download();admin.ui.downloads['crawlablite-control'].download();
  assert.deepEqual(admin.calls,['download:crawlablite-adapt','download:crawlablite-control']);
  admin.ui.downloads['crawlablite-adapt'].failed.value=true;
  assert.equal(admin.ui.downloads['crawlablite-control'].failed.value,false,'cards must not share failure state');
  console.log('PASS: on-page contents focuses the target heading, honors reduced motion and never changes routes or task state.');
  console.log('4 usage-guide groups passed; no API requests, environment installs or task creation.');
})().catch(error=>{console.error(error);process.exitCode=1});
