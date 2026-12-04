<template>
  <cl-window-dialog :model-value="modelValue" :title="rawToken?text.result:text.create" width="620px" custom-class="token-create-dialog"
    :close-on-click-modal="!rawToken" :busy="busy" :dirty="!rawToken && dirty" :before-close="beforeClose"
    @update:model-value="emit('update:modelValue',$event)" @closed="reset">
    <div v-if="rawToken" class="token-once">
      <p class="token-warning">{{text.once}}</p>
      <label for="created-token">{{text.secret}}</label>
      <input id="created-token" :type="visible?'text':'password'" :value="rawToken" readonly autocomplete="off" spellcheck="false"/>
      <div class="token-once-actions">
        <button type="button" @click="visible=!visible">{{visible?text.hide:text.show}}</button>
        <button type="button" class="primary" @click="copy">{{text.copy}}</button>
      </div>
      <dl class="token-created-meta"><dt>{{text.scope}}</dt><dd>{{(text as any)[createdRecord?.scope||'run']}}</dd><dt>{{text.expires}}</dt><dd>{{createdRecord?.expires_at?new Date(createdRecord.expires_at).toLocaleString():''}}</dd></dl>
    </div>
    <form v-else class="token-form" @submit.prevent @keydown.enter.stop.prevent>
      <p class="token-form-intro">{{text.createHint}}</p>
      <label for="token-name">{{text.name}}</label>
      <input id="token-name" v-model="name" maxlength="60" :placeholder="text.namePlaceholder" :disabled="busy" autocomplete="off"/>
      <div class="token-field-grid">
        <div><label for="token-scope">{{text.scope}}</label><select id="token-scope" v-model="scope" :disabled="busy"><option value="read">{{text.read}}</option><option value="run">{{text.run}}</option><option value="manage">{{text.manage}}</option><option v-if="isAdmin" value="full">{{text.full}}</option></select></div>
        <div><label for="token-ttl">{{text.lifetime}}</label><select id="token-ttl" v-model.number="days" :disabled="busy"><option v-for="day in [1,7,30,90,365]" :key="day" :value="day">{{day}} {{text.days}}</option></select></div>
      </div>
      <p v-if="scope==='manage'" class="token-hint">{{text.manageHint}}</p>
      <div v-if="scope==='full'" class="token-warning"><p>{{text.fullWarning}}</p><label class="token-check"><input v-model="acknowledged" type="checkbox" :disabled="busy"/>{{text.acknowledge}}</label></div>
      <template v-else>
        <label for="token-range">{{text.range}}</label>
        <select id="token-range" v-model="restricted" :disabled="busy"><option :value="false">{{text.all}}</option><option :value="true">{{text.selected}}</option></select>
        <div v-if="restricted" class="token-spiders">
          <input v-model="search" :placeholder="text.searchSpiders" :aria-label="text.searchSpiders" :disabled="busy"/>
          <p v-if="loading">{{text.loading}}</p>
          <p v-else-if="loadError" role="alert">{{loadError}} <button type="button" @click="loadSpiders">{{text.reload}}</button></p>
          <div v-else class="token-spider-options">
            <label v-for="spider in filteredSpiders" :key="spider._id" class="token-check">
              <input v-model="selectedIds" type="checkbox" :value="spider._id" :disabled="busy || (selectedIds.length>=100 && !selectedIds.includes(spider._id||''))"/>{{spider.name}}
            </label>
            <span v-if="!filteredSpiders.length">{{text.noSpiders}}</span>
          </div>
          <p v-if="truncated" class="token-hint">{{text.limited}}</p>
          <p class="token-hint">{{text.selectHint}}</p>
        </div>
      </template>
    </form>
    <p v-if="error" class="token-error" role="alert">{{error}}</p>
    <template #footer="{dismiss}">
      <el-button :disabled="busy" @click="dismiss(close)">{{rawToken?text.close:text.cancel}}</el-button>
      <el-button v-if="!rawToken" type="primary" :disabled="!canCreate" :loading="busy" @click="create">{{text.createButton}}</el-button>
    </template>
  </cl-window-dialog>
</template>
<script lang="ts" setup>
import {computed,onBeforeUnmount,ref,watch} from 'vue';
import {useI18n} from 'vue-i18n';
import {ElMessage} from 'element-plus';
import useClipboard from 'vue-clipboard3';
import useRequest from '@/services/request';
import {tokenZh,tokenEn} from '@/utils/tokenText';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';
const props=defineProps({modelValue:{type:Boolean,required:true},isAdmin:{type:Boolean,default:false}});
const emit=defineEmits(['update:modelValue','created']);const {get,post}=useRequest();const {toClipboard}=useClipboard();const {locale}=useI18n();
const text=computed(()=>locale.value==='en'?tokenEn:tokenZh);
const name=ref('');const scope=ref('run');const days=ref(30);const restricted=ref(false);const selectedIds=ref<string[]>([]);const search=ref('');const acknowledged=ref(false);
const spiders=ref<Spider[]>([]);const loading=ref(false);const loadError=ref('');const truncated=ref(false);const busy=ref(false);const error=ref('');
const rawToken=ref('');const visible=ref(false);const createdRecord=ref<Token>();let alive=true;let sequence=0;
const filteredSpiders=computed(()=>spiders.value.filter(s=>String(s.name||'').toLowerCase().includes(search.value.trim().toLowerCase())));
const canCreate=computed(()=>!busy.value && !!name.value.trim() && (scope.value!=='full' || (props.isAdmin && acknowledged.value)) && (!restricted.value || (!loading.value && !loadError.value && selectedIds.value.length>0)));
function reset(){sequence++;name.value='';scope.value='run';days.value=30;restricted.value=false;selectedIds.value=[];search.value='';acknowledged.value=false;rawToken.value='';visible.value=false;createdRecord.value=undefined;error.value='';spiders.value=[];loadError.value='';loading.value=false;truncated.value=false;}
function close(){if(!busy.value){rawToken.value='';visible.value=false;createdRecord.value=undefined;emit('update:modelValue',false)}}
function beforeClose(done:()=>void){if(!busy.value){rawToken.value='';visible.value=false;createdRecord.value=undefined;done()}}
async function loadSpiders(){const seq=++sequence;loading.value=true;loadError.value='';try{const res=await get<any,ResponseWithListData<Spider>>('/spiders',{page:1,size:1000});if(!alive||seq!==sequence||!props.modelValue)return;if(!Array.isArray(res?.data))throw Error('Invalid crawler list');spiders.value=res.data;truncated.value=(res.total||0)>res.data.length;}catch{if(alive&&seq===sequence)loadError.value=text.value.loadError;}finally{if(alive&&seq===sequence)loading.value=false;}}
watch(()=>props.modelValue,open=>{if(open)reset();else{sequence++;rawToken.value='';visible.value=false;createdRecord.value=undefined;}});
const dirty=useDialogDirty(()=>props.modelValue,()=>[name.value,scope.value,days.value,restricted.value,selectedIds.value,acknowledged.value]);
watch(restricted,value=>{if(value&&props.modelValue)loadSpiders()});
watch(scope,value=>{acknowledged.value=false;if(value==='full'){restricted.value=false;selectedIds.value=[]}});
onBeforeUnmount(()=>{alive=false;sequence++;rawToken.value='';createdRecord.value=undefined;});
async function create(){if(!canCreate.value)return;busy.value=true;error.value='';try{const res=await post<any,ResponseWithData<{token:string;record:Token;shown_once:boolean}>>('/tokens',{name:name.value.trim(),scope:scope.value,ttl_days:days.value,spider_ids:restricted.value?[...selectedIds.value]:[]});if(!alive||!props.modelValue)return;if(!res?.data?.token||!res.data.shown_once)throw Error('Invalid creation response');rawToken.value=res.data.token;createdRecord.value=res.data.record;emit('created');}catch{if(alive)error.value=text.value.createError;}finally{if(alive)busy.value=false;}}
async function copy(){try{await toClipboard(rawToken.value);ElMessage.success(text.value.copied);}catch{error.value=text.value.copyError}}
</script>
<style lang="scss" scoped>

:global(.el-dialog.token-create-dialog){width:min(620px,calc(100vw - 32px))!important;max-height:calc(100vh - 32px);max-height:calc(100dvh - 32px);margin:16px auto!important;display:flex;flex-direction:column;overflow:hidden;border-radius:12px}
:global(.token-create-dialog .el-dialog__body){min-height:0;flex:1;overflow-y:auto;padding:20px}
:global(.token-create-dialog .el-dialog__header){flex-shrink:0;margin:0;padding:19px 20px;border-bottom:1px solid #e9ede3}
:global(.token-create-dialog .el-dialog__footer){flex-shrink:0;padding:16px 20px;border-top:1px solid #e9ede3;background:#fbfcf9}

.token-form,.token-once{color:#526457;font-size:13px;min-width:0}label{display:block;margin:14px 0 6px;font-size:12px;color:#526457}input:not([type=checkbox]),select{box-sizing:border-box;width:100%;height:36px;border:1px solid #d9e2d6;border-radius:6px;background:#fff;padding:0 10px;color:#354f42;font:inherit;min-width:0}button{border:1px solid #cdded2;background:#fff;border-radius:6px;color:#316b50;padding:7px 12px;font:inherit;cursor:pointer}button.primary{background:#306c51;color:#fff}.token-form-intro{margin:0 0 18px;color:#7b877e;font-size:12px;line-height:1.7}.token-field-grid{display:grid;grid-template-columns:1.4fr 1fr;gap:18px}.token-hint{font-size:11px;color:#7b877e;line-height:1.65}.token-warning{background:#fff8eb;border:1px solid #eeddb9;border-radius:7px;padding:12px;font-size:12px;line-height:1.7;color:#8a6432;margin-top:14px}.token-warning p{margin:0}.token-check{display:flex;align-items:center;gap:7px;margin:8px 0;line-height:1.6}.token-check input{flex-shrink:0;accent-color:#306c51}.token-spiders{margin-top:12px}.token-spider-options{max-height:155px;overflow:auto;margin-top:10px;padding:5px 10px;border:1px solid #e4e9df;border-radius:6px}.token-once-actions{display:flex;gap:9px;margin-top:12px}.token-created-meta{display:grid;grid-template-columns:auto 1fr;gap:10px 18px;font-size:12px;margin:20px 0 0}dd{margin:0;overflow-wrap:anywhere}.token-error{color:#b34d4d;font-size:12px;line-height:1.65}input:focus-visible,select:focus-visible,button:focus-visible{outline:2px solid #327355;outline-offset:2px}input:disabled,select:disabled{opacity:.6}
@media(max-width:480px){.token-field-grid{grid-template-columns:1fr;gap:0}.token-created-meta{grid-template-columns:1fr;gap:5px}}
</style>
