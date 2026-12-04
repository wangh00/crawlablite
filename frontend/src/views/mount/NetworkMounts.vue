<template>
  <main class="mount-page">
    <header class="mount-heading"><h1>{{ text.title }}</h1><el-button v-if="admin" aria-haspopup="dialog" :aria-expanded="helpOpen" @click="helpOpen=true">{{ text.help }}</el-button></header>
    <div v-if="!admin" class="notice" role="status">{{ text.adminOnly }}</div>
    <template v-else>
      <div class="mount-toolbar"><el-button type="primary" :disabled="!ready || busy" @click="openNew"><font-awesome-icon :icon="['fa','plus']"/> {{ text.add }}</el-button><el-button :loading="loading" @click="load()">{{ text.refresh }}</el-button></div>
      <div v-if="error" class="notice failure" role="alert">{{ error }}</div>
      <div v-if="report && !ready" class="notice" role="status"><strong>{{ report.capabilities.reason }}</strong></div>
      <div v-if="report?.operation" class="operation" role="status" aria-live="polite"><span class="spinner" aria-hidden="true"/>{{ phaseLabel(report.operation.phase) }}<span v-if="report.operation.alias"> · {{ report.operation.alias }}</span></div>
      <div class="mount-table-wrap" :aria-busy="loading || busy">
        <table class="mount-table"><thead><tr><th>{{ text.key }}</th><th>{{ text.source }}</th><th>{{ text.path }}</th><th>{{ text.status }}</th><th>{{ text.actions }}</th></tr></thead><tbody>
          <tr v-for="row in rows" :key="row.id">
            <td :data-label="text.key"><code>{{ row.key || row.alias }}</code></td>
            <td :data-label="text.source"><code>{{ row.source }}</code><small v-if="row.discovered">{{ text.discovered }}</small></td>
            <td :data-label="text.path"><div class="path-cell"><code>{{ row.mount_path }}</code><button class="icon-button" type="button" :aria-label="text.copy" :title="text.copy" @click="copyPath(row.mount_path)"><font-awesome-icon :icon="['fa','copy']"/></button></div></td>
            <td :data-label="text.status"><span class="status" :class="row.status">{{ statusLabel(row.status) }}</span><small>{{ row.read_only ? text.readOnlyTag : text.readWriteTag }}</small><small v-if="row.error" class="row-error">{{ row.error }}</small><small v-else-if="row.writable===true" class="verified">{{ text.writeChecked }}</small></td>
            <td :data-label="text.actions"><div class="row-actions"><el-button size="small" :disabled="!ready || busy || !['mounted','error'].includes(row.status)" @click="check(row)">{{ text.check }}</el-button><el-button size="small" :disabled="!ready || busy || inUse" :title="inUse ? text.busyHint : text.edit" @click="openEdit(row)">{{ text.edit }}</el-button><el-button size="small" :disabled="!ready || busy || inUse" :title="inUse ? text.busyHint : text.remove" @click="remove(row)">{{ text.remove }}</el-button></div></td>
          </tr>
          <tr v-if="!rows.length"><td colspan="5" class="empty"><font-awesome-icon :icon="['fa','folder-open']"/><strong>{{ text.empty }}</strong><span>{{ text.emptyHint }}</span></td></tr>
        </tbody></table>
      </div>
      <p v-if="inUse" class="scope-hint" role="status">{{ text.busyHint }}</p>
      <cl-window-dialog v-model="dialogOpen" :title="helpMode ? text.help : editingId ? text.editTitle : text.add" :width="helpMode ? '640px' : '560px'"
                        :busy="!helpMode && posting" :dirty="!helpMode && dirty" @opened="focusHelp" @closed="clearPassword">
        <div v-if="helpMode" ref="helpContent" class="mount-help">
          <section><h2>{{ text.helpScope }}</h2><ul><li>{{ text.scopeHint }}</li><li>{{ text.local }}</li></ul></section>
          <section><h2>{{ text.helpUsage }}</h2><ul><li>{{ text.intro }}</li><li>{{ text.keyHint }}</li><li>{{ text.helpChanges }}</li></ul></section>
          <section><h2>{{ text.sdkExample }}</h2><pre>{{ sdkExample }}</pre><p>{{ text.sdkHint }}</p></section>
          <section v-if="report && !ready"><h2>{{ text.setup }}</h2><p>{{ text.setupHint }}</p><code>sudo bash scripts/enable-network-mounts.sh</code></section>
        </div>
        <form v-if="!helpMode" id="network-mount-config" class="mount-form" autocomplete="off" @submit.prevent="save">
          <label>{{ text.source }}<input v-model="draft.source" :disabled="inUse && !!editingId" placeholder="\\192.168.110.10\shared" maxlength="700" required/></label>
          <label>{{ text.key }}<input v-model="draft.key" :disabled="inUse && !!editingId" maxlength="48" pattern="[a-z0-9](?:[a-z0-9_]|-){0,47}" :title="text.aliasHint" required @input="keyTouched=true"/><small>{{ text.keyHint }}</small></label>
          <label>{{ text.alias }}<input v-model="draft.alias" :disabled="inUse && !!editingId" maxlength="48" pattern="[a-z0-9](?:[a-z0-9_]|-){0,47}" :title="text.aliasHint" required/><small class="path-preview">{{ root }}/{{ draft.alias || '…' }}</small></label>
          <div class="credentials-grid"><label>{{ text.username }}<input v-model="draft.username" :disabled="inUse && !!editingId" maxlength="256" autocomplete="off"/></label><label>{{ text.password }}<input v-model="draft.password" :disabled="inUse && !!editingId" type="password" maxlength="2048" autocomplete="new-password" :placeholder="editing?.has_credentials ? text.savedPassword : ''"/></label></div>
          <details class="advanced"><summary>{{ text.domain }} · {{ text.optional }}</summary><input v-model="draft.domain" :disabled="inUse && !!editingId" :aria-label="text.domain" maxlength="256"/></details>
          <div class="mount-options"><label><input v-model="draft.read_only" type="checkbox" :disabled="inUse && !!editingId"/>{{ text.readOnly }}</label><label><input v-model="draft.test_write" type="checkbox" :disabled="draft.read_only || inUse && !!editingId"/>{{ text.testWrite }}</label></div>
          <small v-if="draft.test_write && !draft.read_only">{{ text.testWriteHint }}</small>
          <small v-if="editing?.status==='mounted' && !editing.has_credentials">{{ text.existingPassword }}</small>
          <div v-if="inUse && editingId" class="notice">{{ text.busyHint }}</div>
          <div v-if="formError" class="form-error" role="alert">{{ formError }}</div>
          <div v-if="posting" class="form-progress" role="status" aria-live="polite"><span class="spinner" aria-hidden="true"/>{{ report?.operation ? phaseLabel(report.operation.phase) : text.saving }}</div>
        </form>
        <template #footer="{dismiss}">
          <el-button v-if="helpMode" @click="helpOpen=false">{{ text.helpClose }}</el-button>
          <template v-else>
            <el-button :disabled="posting" @click="dismiss(closeDialog)">{{ text.cancel }}</el-button>
            <el-button type="primary" native-type="submit" form="network-mount-config" :loading="posting" :disabled="!ready || posting">{{ editingId ? text.save : text.mount }}</el-button>
          </template>
        </template>
      </cl-window-dialog>
    </template>
  </main>
</template>

<script setup lang="ts">
import {computed,onBeforeUnmount,onMounted,ref,watch} from 'vue';
import {useStore} from 'vuex';
import {ElMessage,ElMessageBox} from 'element-plus';
import useClipboard from 'vue-clipboard3';
import useRequest from '@/services/request';
import {MountReport,NetworkMount,sourceKey,useMountText,validMountAlias} from '@/utils/networkMount';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';

const store=useStore(),text=useMountText(),{get,post,put,del}=useRequest(),{toClipboard}=useClipboard();
const admin=computed(()=>store.getters['user/me']?.role==='admin');
const report=ref<MountReport>(),loading=ref(false),posting=ref(false),error=ref(''),dialogOpen=ref(false),helpMode=ref(false),helpContent=ref<HTMLElement>(),editingId=ref(''),formError=ref('');
// One dialog avoids competing focus traps in the installed Element Plus version.
// Keep its mode through the leave transition so closing help never flashes a form.
const helpOpen=computed({get:()=>dialogOpen.value&&helpMode.value,set:open=>{if(open){if(dialogOpen.value)return;helpMode.value=true;dialogOpen.value=true;}else if(helpMode.value)dialogOpen.value=false;}});
function focusHelp(){if(helpOpen.value)helpContent.value?.closest('[role="dialog"]')?.querySelector<HTMLButtonElement>('button')?.focus();}
const emptyDraft=()=>({source:'',alias:'nas-shared',key:'nas-shared',username:'',password:'',domain:'',read_only:false,test_write:false});
const draft=ref(emptyDraft()),editing=ref<NetworkMount>(),keyTouched=ref(false);
const dirty=useDialogDirty(()=>dialogOpen.value,()=>draft.value);
const rows=computed(()=>report.value?.mounts||[]),ready=computed(()=>!!report.value?.capabilities.ready),inUse=computed(()=>!!report.value?.capabilities.in_use),root=computed(()=>report.value?.capabilities.root||'/mnt/storage'),busy=computed(()=>posting.value||!!report.value?.operation);
let live=false,revision=0,timer:ReturnType<typeof setInterval>|undefined;
const message=(e:any)=>String(e?.response?.data?.error || text.value.networkError);
const statusLabel=(status:string)=>(text.value as any)[status]||text.value.error;
const phaseLabel=(phase:string)=>(text.value as any)[phase]||text.value.saving;
const sdkExample=computed(()=>{const row=rows.value[0],key=row?.key||row?.alias||'nas-shared',source=row?.source||'\\\\192.168.110.10\\shared';return 'from crawlablite import mount_path\n\nbase = mount_path('+JSON.stringify(key)+', writable=True)\n# '+text.value.source+'\nbase = mount_path(source='+JSON.stringify(source)+', writable=True)\noutput_file = base / "crawler-output" / "result.json"';});
async function load(quiet=false){
  if(!admin.value)return;const current=++revision;if(!quiet){loading.value=true;error.value='';}
  try{const res=await get('/mounts');if(live&&current===revision)report.value=res.data;}
  catch(e){if(live&&current===revision&&!quiet)error.value=message(e);}
  finally{if(live&&current===revision)loading.value=false;}
}
function clearPassword(){draft.value.password='';}
function closeDialog(){if(posting.value)return;clearPassword();dialogOpen.value=false;formError.value='';}
function openNew(){if(!ready.value||busy.value)return;editingId.value='';editing.value=undefined;keyTouched.value=false;draft.value=emptyDraft();let i=2;while(rows.value.some(r=>r.alias===draft.value.alias||(r.key||r.alias)===draft.value.alias))draft.value.alias='nas-shared-'+i++;draft.value.key=draft.value.alias;formError.value='';helpMode.value=false;dialogOpen.value=true;}
function openEdit(row:NetworkMount){if(!ready.value||busy.value||inUse.value)return;editingId.value=row.id;editing.value={...row};keyTouched.value=true;draft.value={source:row.source,alias:row.alias,key:row.key||row.alias,username:row.username,domain:row.domain,password:'',read_only:row.read_only,test_write:false};formError.value='';helpMode.value=false;dialogOpen.value=true;}
async function save(){
  if(!admin.value||!ready.value||posting.value)return;formError.value='';
  if(inUse.value&&editingId.value){formError.value=text.value.busyHint;return;}
  if(!draft.value.source.trim()){formError.value=text.value.required;return;}
  if(!validMountAlias(draft.value.alias.trim())){formError.value=text.value.invalidAlias;return;}
  if(!validMountAlias(draft.value.key.trim())){formError.value=text.value.invalidKey;return;}
  if(rows.value.some(r=>r.id!==editingId.value&&(r.key||r.alias)===draft.value.key.trim())){formError.value=text.value.duplicateKey;return;}
  const old=editing.value,credentialsChanged=!!old&&(old.username!==draft.value.username.trim()||old.domain!==draft.value.domain.trim());
  const unchanged=!!old&&old.status==='mounted'&&sourceKey(old.source)===sourceKey(draft.value.source)&&old.alias===draft.value.alias&&old.read_only===draft.value.read_only&&!credentialsChanged&&!draft.value.password;
  if(!unchanged&&(!old?.has_credentials||credentialsChanged)&&(!draft.value.username.trim()||!draft.value.password)){formError.value=credentialsChanged?text.value.passwordChanged:text.value.needsLogin;return;}
  const payload:any={source:draft.value.source.trim(),alias:draft.value.alias.trim(),key:draft.value.key.trim(),username:draft.value.username.trim(),domain:draft.value.domain.trim(),read_only:draft.value.read_only,test_write:!draft.value.read_only&&draft.value.test_write};
  if(draft.value.password)payload.password=draft.value.password;
  posting.value=true;const id=editingId.value;
  try{if(id)await put('/mounts/'+encodeURIComponent(id),payload,undefined,{timeout:65000});else await post('/mounts',payload,undefined,{timeout:65000});if(live){clearPassword();dialogOpen.value=false;ElMessage.success(id?text.value.updated:text.value.created);}}
  catch(e){if(live)formError.value=message(e);}
  finally{payload.password=undefined;clearPassword();if(live){posting.value=false;await load(true);}}
}
async function remove(row:NetworkMount){
  if(!admin.value||!ready.value||busy.value||inUse.value)return;
  try{await ElMessageBox.confirm(text.value.confirmRemove+'\n'+row.mount_path,text.value.confirmTitle,{confirmButtonText:text.value.confirmAction,cancelButtonText:text.value.cancel,type:'warning'});}catch{return;}
  if(!live||!admin.value||busy.value)return;posting.value=true;error.value='';
  try{await del('/mounts/'+encodeURIComponent(row.id),undefined,undefined,{timeout:45000});if(live)ElMessage.success(text.value.removed);}
  catch(e){if(live)error.value=message(e);}
  finally{if(live){posting.value=false;await load(true);}}
}
async function check(row:NetworkMount){
  if(!admin.value||!ready.value||busy.value||!['mounted','error'].includes(row.status))return;posting.value=true;error.value='';
  try{await post('/mounts/'+encodeURIComponent(row.id)+'/check',{test_write:false},undefined,{timeout:30000});if(live)ElMessage.success(text.value.checked);}
  catch(e){if(live)error.value=message(e);}
  finally{if(live){posting.value=false;await load(true);}}
}
async function copyPath(path:string){try{await toClipboard(path);if(live)ElMessage.success(text.value.copied);}catch{if(live)error.value=text.value.copyFailed;}}
watch(()=>draft.value.read_only,readOnly=>{if(readOnly)draft.value.test_write=false;});
watch(()=>draft.value.alias,alias=>{if(!editingId.value&&!keyTouched.value)draft.value.key=alias;});
watch(admin,allowed=>{if(!live)return;if(allowed)load();else{revision++;clearPassword();dialogOpen.value=false;helpOpen.value=false;report.value=undefined;}});
// Local-only status reads keep Worker task protection current without probing NAS.
onMounted(()=>{live=true;load();timer=setInterval(()=>{if(live&&admin.value)load(true);},2000);});
onBeforeUnmount(()=>{live=false;revision++;clearPassword();if(timer)clearInterval(timer);});
</script>

<style scoped>
.mount-page{padding:28px 32px;color:#355044;min-width:0;box-sizing:border-box}.mount-heading{display:flex;align-items:center;justify-content:space-between;gap:20px;margin-bottom:24px}.mount-heading h1{margin:0 0 8px;font-size:25px;color:#293e33;font-weight:600}.mount-heading p{margin:0;font-size:12px;line-height:1.8;color:#7b8b81}.scope{border:1px solid #dce6dc;background:#eef4ec;border-radius:20px;padding:7px 12px;font-size:11px;white-space:nowrap}.mount-toolbar{display:flex;align-items:center;gap:8px;margin-bottom:18px;flex-wrap:wrap}.mount-toolbar .el-button+.el-button{margin-left:0}.local-hint{margin-left:auto;color:#8a978e;font-size:11px}.notice{padding:12px 15px;border:1px solid #e3e6d9;background:#f7f7ef;border-radius:7px;font-size:12px;line-height:1.8;margin:12px 0}.notice strong{font-weight:500}.notice details{margin-top:6px}.notice summary,.advanced summary{cursor:pointer;color:#42725a}.notice p{margin:8px 0}.failure,.form-error{color:#a44b42;background:#fff4f1;border-color:#efd9d2}.mount-table-wrap{border:1px solid #dfe7df;border-radius:9px;overflow:hidden;background:#fff}.mount-table{width:100%;border-collapse:collapse;table-layout:auto;font-size:12px;text-align:left}.mount-table th{font-size:11px;font-weight:500;color:#6f8274;background:#f6f8f3;padding:14px 16px;border-bottom:1px solid #e4eade;white-space:nowrap}.mount-table td{padding:17px 16px;border-bottom:1px solid #edf0e8;vertical-align:top}.mount-table tbody tr:last-child td{border-bottom:0}.mount-table td strong{display:block;font-weight:500;min-width:90px}.mount-table small{display:block;color:#8c998f;line-height:1.7;font-size:10px;margin-top:5px}.mount-table code{font:11px/1.8 Consolas,monospace;overflow-wrap:anywhere}.path-cell{display:flex;align-items:flex-start;gap:8px}.icon-button{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;flex-shrink:0;background:#fff;border:1px solid #dbe5dc;border-radius:6px;color:#57826a;cursor:pointer}.icon-button:hover{background:#f0f6ed}.icon-button:focus-visible{outline:2px solid #507c60;outline-offset:2px}.row-actions{display:flex;gap:5px;white-space:nowrap}.row-actions .el-button+.el-button{margin-left:0}.status{display:inline-block;padding:3px 8px;background:#f0f0eb;color:#8b8c74;border-radius:4px;white-space:nowrap;font-size:11px}.status.mounted{background:#edf5eb;color:#438458}.status.error,.status.needs_auth,.status.conflict{background:#fff0e9;color:#b5754f}.mount-table .row-error{color:#a15c49;max-width:230px}.mount-table .verified{color:#5c8765}.mount-table .empty{text-align:center;padding:55px 20px;color:#9ba79b}.empty>svg{font-size:25px;margin-bottom:12px;color:#a1b599}.empty strong{font-size:14px;color:#788c78}.empty span{display:block;font-size:12px;margin-top:9px}.scope-hint{font-size:11px;line-height:1.8;color:#8e9c90;margin:12px 0}.operation,.form-progress{display:flex;align-items:center;gap:8px;color:#55785d;font-size:12px;padding:10px 0}.spinner{height:12px;width:12px;border:2px solid #dce7d8;border-top-color:#4f7d5b;border-radius:50%;display:inline-block;animation:spin 1s linear infinite}@keyframes spin{to{transform:rotate(360deg)}}.mount-form{display:flex;flex-direction:column;gap:16px}.mount-form>label,.credentials-grid label{display:flex;flex-direction:column;gap:7px;font-size:12px;color:#516958}.mount-form input:not([type=checkbox]){width:100%;box-sizing:border-box;padding:9px 11px;font-size:12px;border:1px solid #dce3d9;border-radius:6px;color:#365243;background:#fff;outline:none}.mount-form input:focus{border-color:#6c9a76;box-shadow:0 0 0 2px #edf4e8}.mount-form input:disabled{background:#f5f6f1;color:#9aa393}.mount-form small{font-size:11px;color:#8a988c;line-height:1.7}.mount-form .path-preview{font:11px/1.7 Consolas,monospace;color:#6e8f68}.credentials-grid{display:grid;grid-template-columns:1fr 1fr;gap:14px}.advanced{font-size:11px}.advanced input{margin-top:8px}.mount-options{display:flex;gap:22px;font-size:12px}.mount-options label{display:flex;align-items:center;gap:5px}.mount-options input{accent-color:#386e50}.form-error{border:1px solid #efd9d2;border-radius:6px;padding:10px 12px;font-size:12px}.mount-form footer{display:flex;justify-content:flex-end;gap:8px;border-top:1px solid #e8eddf;padding-top:17px;margin-top:5px}.mount-form footer .el-button+.el-button{margin-left:0}@media(prefers-reduced-motion:reduce){.spinner{animation:none}}@media(max-width:1000px){.mount-page{padding:22px 18px}.mount-table th,.mount-table td{padding:13px 10px}.row-actions{flex-wrap:wrap}.local-hint{display:none}}@media(max-width:700px){.mount-heading{align-items:flex-start;flex-wrap:wrap;gap:12px}.mount-table thead{display:none}.mount-table,.mount-table tbody,.mount-table tr,.mount-table td{display:block;width:100%;box-sizing:border-box}.mount-table tr{padding:10px 14px;border-bottom:1px solid #e1e8dc}.mount-table tr:last-child{border-bottom:0}.mount-table td{border:0!important;padding:7px 0}.mount-table td:not(.empty):before{content:attr(data-label);display:block;color:#8b9b8d;font-size:10px;margin-bottom:4px}.mount-table .empty{padding:28px 8px}.credentials-grid{grid-template-columns:1fr}.row-actions{padding-bottom:7px}.scope{font-size:10px}}
.mount-help{display:flex;flex-direction:column;gap:22px;color:#475569;font-size:13px;line-height:1.8}.mount-help h2{margin:0 0 8px;color:#18181b;font-size:14px;font-weight:600}.mount-help ul{margin:0;padding-left:20px}.mount-help li+li{margin-top:4px}.mount-help p{margin:8px 0 0}.mount-help pre{margin:0;padding:14px 16px;border:1px solid #e2e8f0;border-radius:8px;background:#f8fafc;color:#0f172a;overflow-x:auto;font:12px/1.8 Consolas,monospace}.mount-help section>code{display:block;margin-top:8px;overflow-wrap:anywhere;font-size:12px}
</style>
