// Real SFC, routing, bilingual text and HTTP sequencing. All SMB operations are
// explicitly mocked; this test never contacts a NAS or alters a host mount.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const vue=require('../frontend/node_modules/vue'),ts=require('../frontend/node_modules/typescript'),sfc=require('../frontend/node_modules/@vue/compiler-sfc');
const {renderToString}=require('../frontend/node_modules/@vue/server-renderer');
const read=p=>fs.readFileSync(path.join(__dirname,'..',p),'utf8'),clone=x=>JSON.parse(JSON.stringify(x));
const queue=[],mounted=[],unmounted=[],intervals=[],notifications=[],confirms=[],copies=[];let allow=true;
const locale=vue.ref('zh'),store={getters:vue.reactive({'user/me':{role:'admin'}})};
function load(source,imports={},extra={}){const context={exports:{},...extra,require(name){if(name==='@/components/dialog/useDialogDismiss')return require('./dialog_test_adapter.cjs');if(name in imports)return imports[name];throw Error('Unexpected import '+name)}};vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2020,module:ts.ModuleKind.CommonJS}}).outputText,context);return context.exports;}
const helper=load(read('frontend/src/utils/networkMount.ts'),{vue,'vue-i18n':{useI18n:()=>({locale})}});
const {descriptor,errors}=sfc.parse(read('frontend/src/views/mount/NetworkMounts.vue'));
assert.deepEqual(errors,[]);const compiled=sfc.compileScript(descriptor,{id:'mount-test'});
const template=sfc.compileTemplate({id:'mount-test',filename:'NetworkMounts.vue',source:descriptor.template.content,compilerOptions:{bindingMetadata:compiled.bindings}});
assert.deepEqual(template.errors,[]);for(const style of descriptor.styles)assert.deepEqual(sfc.compileStyle({source:style.content,id:'mount-test',scoped:true}).errors,[]);
const deps={vue:{...vue,onMounted:f=>mounted.push(f),onBeforeUnmount:f=>unmounted.push(f)},vuex:{useStore:()=>store},'@/utils/networkMount':helper,'@/services/request':{default:()=>Object.fromEntries(['get','post','put','del'].map(method=>[method,(url,body,params,opts)=>new Promise((resolve,reject)=>queue.push({method,url,body:body===undefined?undefined:clone(body),opts,resolve,reject}))]))},'vue-clipboard3':{default:()=>({toClipboard:async value=>copies.push(value)})},'element-plus':{ElMessage:{success:msg=>notifications.push(msg)},ElMessageBox:{confirm:async(...args)=>{confirms.push(args);if(!allow)throw Error('cancel')}}}};
const Panel=load(compiled.content,deps,{setInterval:f=>(intervals.push(f),intervals.length),clearInterval(){}}).default;
const row=(id='nas-shared')=>({id,alias:id,source:'\\\\192.168.110.10\\shared',mount_path:'/mnt/crawlablite/'+id,username:'fixture',domain:'',read_only:false,has_credentials:true,discovered:false,status:'mounted'});
const report=(rows=[row()],extra={})=>({capabilities:{enabled:true,ready:true,root:'/mnt/crawlablite',scope:'host',in_use:false},mounts:rows,...extra});
const resolve=(r,data)=>r.resolve({data}),settle=async()=>{await vue.nextTick();await new Promise(setImmediate);await vue.nextTick();};
function setup(){const scope=vue.effectScope(),ui=scope.run(()=>Panel.setup({}, {expose(){}})),mount=mounted.at(-1),unmount=unmounted.at(-1);return {ui,mount,stop(){unmount();scope.stop()}};}
async function enter(data=report()){const p=setup();p.mount();const r=queue.shift();assert.equal(r.method,'get');assert.equal(r.url,'/mounts');resolve(r,data);await settle();return p;}
(async()=>{
  assert.deepEqual(Object.keys(helper.mountZh),Object.keys(helper.mountEn));
  for(const alias of ['../x','UPPER','a/b','', 'a'.repeat(49)])assert.equal(helper.validMountAlias(alias),false);
  assert.ok(helper.validMountAlias('nas-shared_2'));assert.equal(helper.sourceKey('\\\\nas\\shared/'),'//nas/shared');
  assert.ok(!descriptor.template.content.includes('v-html'));
  assert.equal((descriptor.template.content.match(/<cl-window-dialog\s/g)||[]).length,1,'Help and editing use the same teleported window');
  assert.ok(!/text\.name|row\.name|draft\.name/.test(descriptor.template.content));assert.ok(!compiled.content.includes('draft.value.name'));assert.ok(helper.mountZh.scopeHint.includes('Master / Worker'));assert.ok(helper.mountZh.busyHint.includes('本机'));
  assert.ok(read('frontend/src/router/index.ts').includes("path: '/mounts'"));assert.ok(read('frontend/src/layouts/components/Sidebar.vue').includes("item.path!=='/mounts'"));
  const routes=load(read('frontend/src/router/mount.ts')).default;assert.equal(routes[0].path,'mounts');assert.equal(routes[0].meta.requiresAdmin,true);assert.ok(!read('frontend/src/router/hooks/auth.ts').split('export const initRouterAuth')[0].includes('/mounts'));
  store.getters['user/me'].role='normal';const member=setup();member.mount();assert.equal(queue.length,0);member.stop();store.getters['user/me'].role='admin';
  const legacy=await enter(report([{...row(),mount_path:'/mnt/storage/nas-shared'}],{capabilities:{...report().capabilities,root:'/mnt/storage'}}));assert.equal(legacy.ui.root.value,'/mnt/storage');legacy.stop();
  const p=await enter();assert.equal(p.ui.root.value,'/mnt/crawlablite');assert.equal(p.ui.rows.value[0].mount_path,'/mnt/crawlablite/nas-shared');assert.equal(p.ui.rows.value.length,1);assert.equal(queue.length,0);assert.equal(p.ui.ready.value,true);
  intervals.at(-1)();let poll=queue.shift();assert.equal(poll.method,'get');resolve(poll,report(undefined,{capabilities:{...report().capabilities,in_use:true}}));await settle();assert.equal(p.ui.inUse.value,true);p.ui.report.value=report();
  p.ui.openNew();assert.equal(p.ui.draft.value.alias,'nas-shared-2');p.ui.draft.value.source='//192.168.110.10/shared';await p.ui.save();assert.ok(p.ui.formError.value);assert.equal(queue.length,0);
  assert.equal(p.ui.draft.value.key,'nas-shared-2');
  p.ui.draft.value.alias='new-directory';await settle();assert.equal(p.ui.draft.value.key,'new-directory');
  p.ui.keyTouched.value=true;p.ui.draft.value.key='nas';p.ui.draft.value.alias='nas-shared-2';await settle();assert.equal(p.ui.draft.value.key,'nas');
  p.ui.draft.value.key='nas-shared';await p.ui.save();assert.equal(p.ui.formError.value,helper.mountZh.duplicateKey);assert.equal(queue.length,0);
  p.ui.draft.value.key='../unsafe';await p.ui.save();assert.equal(p.ui.formError.value,helper.mountZh.invalidKey);assert.equal(queue.length,0);
  p.ui.draft.value.key='nas_shared';
  p.ui.draft.value.username='fixture';p.ui.draft.value.password='not-a-real-password';p.ui.draft.value.test_write=true;
  const saving=p.ui.save();await p.ui.save();assert.equal(p.ui.posting.value,true);let r=queue.shift();assert.equal(r.method,'post');assert.equal(r.url,'/mounts');assert.equal(r.body.password,'not-a-real-password');assert.ok(!('name' in r.body));assert.equal(r.body.test_write,true);assert.equal(r.opts.timeout,65000);assert.equal(queue.length,0);
  assert.equal(r.body.key,'nas_shared');
  resolve(r,row('nas-shared-2'));await settle();r=queue.shift();assert.equal(r.method,'get');resolve(r,report([row(),row('nas-shared-2')]));await saving;assert.equal(p.ui.dialogOpen.value,false);assert.equal(p.ui.draft.value.password,'');assert.equal(p.ui.posting.value,false);
  p.ui.openEdit({...row(),key:'stable_key'});assert.equal(p.ui.draft.value.password,'');p.ui.draft.value.alias='renamed';await settle();assert.equal(p.ui.draft.value.key,'stable_key');let promise=p.ui.save();r=queue.shift();assert.equal(r.method,'put');assert.equal(r.url,'/mounts/nas-shared');assert.equal(r.body.key,'stable_key');assert.equal(r.body.password,undefined);resolve(r,row());await settle();resolve(queue.shift(),report());await promise;
  p.ui.openEdit({...row(),has_credentials:false,username:''});promise=p.ui.save();r=queue.shift();assert.equal(r.body.password,undefined);resolve(r,row());await settle();resolve(queue.shift(),report());await promise;
  p.ui.openEdit(row());p.ui.draft.value.username='new-account';await p.ui.save();assert.equal(queue.length,0);assert.equal(p.ui.formError.value,helper.mountZh.passwordChanged);p.ui.closeDialog();
  allow=false;await p.ui.remove(row());assert.equal(queue.length,0);allow=true;promise=p.ui.remove(row());await settle();r=queue.shift();assert.equal(r.method,'del');assert.equal(r.url,'/mounts/nas-shared');assert.ok(confirms.at(-1)[0].includes('/mnt/crawlablite/nas-shared'));resolve(r,{});await settle();resolve(queue.shift(),report([]));await promise;
  p.ui.report.value=report();promise=p.ui.check(row());r=queue.shift();assert.equal(r.url,'/mounts/nas-shared/check');assert.deepEqual(r.body,{test_write:false});resolve(r,row());await settle();resolve(queue.shift(),report());await promise;
  p.ui.report.value=report([{...row(),status:'error',error:'temporary NAS failure'}]);promise=p.ui.check(p.ui.rows.value[0]);r=queue.shift();assert.equal(r.url,'/mounts/nas-shared/check');resolve(r,row());await settle();resolve(queue.shift(),report());await promise;assert.equal(p.ui.rows.value[0].status,'mounted');
  p.ui.report.value=report(undefined,{operation:{kind:'waiting',phase:'waiting_system',alias:''}});assert.equal(p.ui.busy.value,true);p.ui.openNew();assert.equal(p.ui.dialogOpen.value,false);assert.equal(queue.length,0);p.ui.report.value=report();
  await p.ui.copyPath('/mnt/crawlablite/nas-shared');assert.equal(copies.at(-1),'/mnt/crawlablite/nas-shared');
  p.ui.report.value=report(undefined,{capabilities:{...report().capabilities,in_use:true}});await p.ui.remove(row());assert.equal(queue.length,0);
  p.ui.openEdit(row());assert.equal(p.ui.dialogOpen.value,false);p.ui.openNew();assert.equal(p.ui.dialogOpen.value,true);p.ui.closeDialog();
  p.ui.report.value=report();p.ui.openEdit(row());p.ui.report.value=report(undefined,{capabilities:{...report().capabilities,in_use:true}});await p.ui.save();assert.equal(p.ui.formError.value,helper.mountZh.busyHint);assert.equal(queue.length,0);p.ui.closeDialog();
  p.ui.report.value=report();p.ui.openNew();Object.assign(p.ui.draft.value,{source:'//nas/share',username:'fixture',password:'not-a-real-password'});
  promise=p.ui.save();r=queue.shift();r.reject({response:{data:{error:'fixture network timeout'}}});await settle();resolve(queue.shift(),report());await promise;assert.equal(p.ui.formError.value,'fixture network timeout');assert.equal(p.ui.draft.value.password,'');assert.equal(queue.length,0,'ambiguous request was automatically repeated');
  // A late GET cannot overwrite a newer snapshot; navigation clears the secret.
  const old=p.ui.load();const late=queue.shift();promise=p.ui.load();resolve(queue.shift(),report([]));await promise;resolve(late,report());await old;assert.equal(p.ui.rows.value.length,0);
  p.ui.draft.value.password='clear-on-navigation';promise=p.ui.load();r=queue.shift();p.stop();assert.equal(p.ui.draft.value.password,'');resolve(r,report());await promise;assert.equal(p.ui.rows.value.length,0);
  // Render actual table cells, checking text escaping and responsive CSS.
  const rendered=await enter(report([{...row(),source:'\\\\nas\\shared',mount_path:'/mnt/crawlablite/<img onerror=alert(1)>/very-long-path'}]));
  const C={...Panel,setup:()=>rendered.ui,render:load(template.code,{vue}).render};const app=vue.createSSRApp(C);
  const buttons=[];
  for(const name of ['ElButton','ClWindowDialog'])app.component(name,{props:['modelValue'],setup:(props,ctx)=>()=>{
    if(name==='ClWindowDialog'&&!props.modelValue)return null;
    const content=[...(ctx.slots.default?.()||[]),...(ctx.slots.footer?.({dismiss:close=>close()})||[])];
    if(name==='ElButton')buttons.push({attrs:ctx.attrs,text:content.map(v=>v.children).join('')});
    return vue.h(name==='ElButton'?'button':'section',ctx.attrs,content);
  }});
  app.component('FontAwesomeIcon',{render:()=>vue.h('svg')});app.config.warnHandler=()=>{};
  let html=await renderToString(app);assert.ok(html.includes('&lt;img onerror=alert(1)&gt;'));assert.ok(!html.includes('<img onerror'));assert.ok(html.includes('very-long-path'));assert.ok(html.includes('局域网原路径'));assert.ok(html.includes('挂载标识'));assert.equal((html.match(/<th(?:\s|>)/g)||[]).length,5);
  // General guidance belongs in one on-demand dialog, not around the table.
  for(const text of [helper.mountZh.scopeHint,helper.mountZh.local,helper.mountZh.sdkExample,helper.mountZh.intro,'from crawlablite import mount_path'])assert.ok(!html.includes(text),text);
  let helpButton=buttons.find(b=>b.attrs['aria-haspopup']==='dialog');assert.ok(helpButton);assert.equal(helpButton.text,helper.mountZh.help);assert.equal(helpButton.attrs['aria-expanded'],false);
  const snapshot=clone(rendered.ui.report.value),draftBefore=clone(rendered.ui.draft.value);
  helpButton.attrs.onClick();await settle();assert.equal(rendered.ui.helpOpen.value,true);buttons.length=0;html=await renderToString(app);
  for(const text of [helper.mountZh.scopeHint,helper.mountZh.local,helper.mountZh.helpScope,helper.mountZh.helpUsage,helper.mountZh.sdkExample,helper.mountZh.sdkHint,'from crawlablite import mount_path','writable=True'])assert.ok(html.includes(text),text);
  assert.ok(!html.includes('<img onerror'));assert.ok(!html.includes('sudo bash'),'Setup instructions are conditional');
  assert.equal(buttons.find(b=>b.attrs['aria-haspopup']==='dialog').attrs['aria-expanded'],true);
  buttons.find(b=>b.text===helper.mountZh.helpClose).attrs.onClick();await settle();html=await renderToString(app);assert.ok(!html.includes('from crawlablite import mount_path'));assert.equal(rendered.ui.helpOpen.value,false);
  assert.equal(rendered.ui.helpMode.value,true,'Retain help content during the close animation');
  assert.deepEqual(clone(rendered.ui.report.value),snapshot);assert.deepEqual(clone(rendered.ui.draft.value),draftBefore);assert.equal(queue.length,0,'Reading help must not call mount APIs');
  rendered.ui.openNew();assert.equal(rendered.ui.helpMode.value,false);rendered.ui.draft.value.password='unsaved-secret';rendered.ui.helpOpen.value=true;assert.equal(rendered.ui.helpOpen.value,false,'Help cannot replace an open credential form');rendered.ui.closeDialog();
  rendered.ui.report.value=report(undefined,{capabilities:{...report().capabilities,in_use:true},operation:{kind:'waiting',phase:'waiting_system',alias:''}});
  rendered.ui.error.value='fixture operational error';buttons.length=0;html=await renderToString(app);assert.ok(html.includes(helper.mountZh.busyHint));assert.ok(html.includes('fixture operational error'));assert.ok(!html.includes(helper.mountZh.scopeHint));
  helpButton=buttons.find(b=>b.attrs['aria-haspopup']==='dialog');assert.ok(!helpButton.attrs.disabled,'Help remains available while mounts are busy');helpButton.attrs.onClick();html=await renderToString(app);assert.ok(html.includes(helper.mountZh.sdkExample));rendered.ui.helpOpen.value=false;rendered.ui.error.value='';
  rendered.ui.report.value=report(undefined,{capabilities:{...report().capabilities,ready:false,reason:'fixture setup required'}});html=await renderToString(app);assert.ok(html.includes('fixture setup required'));assert.ok(!html.includes('sudo bash'));rendered.ui.helpOpen.value=true;html=await renderToString(app);assert.ok(html.includes(helper.mountZh.setupHint));assert.ok(html.includes('sudo bash scripts/enable-network-mounts.sh'));rendered.ui.report.value=report();
  // Chrome compiles native patterns with the v flag. A bare hyphen inside a
  // character class silently disabled validation in the previous form.
  for(const pattern of descriptor.template.content.matchAll(/pattern="([^"]+)"/g)){const regex=new RegExp('^(?:'+pattern[1]+')$','v');assert.ok(regex.test('nas-shared_2'));assert.ok(!regex.test('../bad'));}
  locale.value='en';html=await renderToString(app);assert.ok(html.includes('Network share'));assert.ok(html.includes('Path for crawlers'));for(const text of [helper.mountEn.help,helper.mountEn.scopeHint,helper.mountEn.local,helper.mountEn.sdkExample])assert.ok(html.includes(text),text);
  store.getters['user/me'].role='normal';await settle();assert.equal(rendered.ui.helpOpen.value,false);html=await renderToString(app);assert.ok(!html.includes(helper.mountEn.sdkExample));assert.ok(html.includes(helper.mountEn.adminOnly));store.getters['user/me'].role='admin';rendered.stop();locale.value='zh';
  assert.ok(descriptor.styles[0].content.includes('@media(max-width:700px)'));assert.ok(descriptor.styles[0].content.includes('prefers-reduced-motion'));assert.equal(queue.length,0);
  console.log('PASS: network mounts real SFC/styles/SSR, on-demand bilingual usage dialog, help open/close without mutations, visible operational errors and busy protection, conditional setup, role-revocation cleanup, authenticated/admin entry, GET-only entry, source/path table, validation, explicit write probe, existing mount without password, saved-password omission, credential replacement, save/delete/check/copy, no duplicate or automatic replay, stale requests and secret cleanup. No real NAS or host changes.');
})().catch(e=>{console.error(e);process.exitCode=1});
