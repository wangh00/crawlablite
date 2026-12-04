<template>
  <span class="spider-clear-files-button">
    <el-button type="danger" plain :disabled="!canManage || disabled || submitting" :loading="submitting" @click="open">
      <font-awesome-icon :icon="['fa', 'trash-alt']" aria-hidden="true"/>
      <span>{{ t('modernUi.clearFiles') }}</span>
    </el-button>
    <cl-window-dialog v-model="visible" :title="t('modernUi.clearFiles')" width="540px" destroy-on-close :busy="submitting">
      <div v-if="loading" class="clear-loading" role="status">{{ t('modernUi.clearFilesChecking') }}</div>
      <form v-else class="clear-files-form" @submit.prevent="submit">
        <p class="clear-target">{{ policy.confirm_name || spider?.name }}</p>
        <el-alert :title="t('modernUi.clearFilesWarning')" type="warning" :closable="false" show-icon/>
        <p class="clear-scope">{{ t('modernUi.clearFilesScope') }}</p>
        <el-alert v-if="error || policy.reason" :title="error || policy.reason" type="error" :closable="false" show-icon/>
        <label :for="inputId">{{ t('modernUi.clearFilesConfirmLabel') }}</label>
        <el-input :id="inputId" v-model="confirmation" :placeholder="policy.confirm_name" :disabled="!policy.can_clear || submitting" autocomplete="off"/>
        <p v-if="submitting" class="clear-progress" role="status" aria-live="polite">{{ t('modernUi.clearFilesProgress') }}</p>
      </form>
      <template #footer>
        <div class="clear-files-footer">
          <el-button link :loading="exportLoading" :disabled="loading || submitting" @click="emit('export')">{{ t('modernUi.clearFilesExport') }}</el-button>
          <div>
            <el-button v-if="error || !policy.can_clear" :disabled="loading || submitting" @click="loadPolicy">{{ t('modernUi.clearFilesRecheck') }}</el-button>
            <el-button :disabled="submitting" @click="visible=false">{{ t('common.actions.cancel') }}</el-button>
            <el-button type="danger" :disabled="!ready || exportLoading" :loading="submitting" @click="submit">{{ t('modernUi.clearFilesConfirm') }}</el-button>
          </div>
        </div>
      </template>
    </cl-window-dialog>
  </span>
</template>

<script setup lang="ts">
import {computed, onBeforeUnmount, ref, watch} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import {ElMessage} from 'element-plus';
import useRequest from '@/services/request';
import {canManageResource} from '@/utils/ownership';

type ClearPolicy = {can_clear:boolean; reason:string; confirm_name:string};
const props=defineProps<{spider?:Spider; disabled?:boolean; exportLoading?:boolean}>();
const emit=defineEmits<{(e:'cleared',id:string):void;(e:'busy-change',busy:boolean,id:string):void;(e:'export'):void}>();
const store=useStore(),{t}=useI18n(),{get,post}=useRequest();
const visible=ref(false),loading=ref(false),submitting=ref(false),confirmation=ref(''),error=ref('');
const emptyPolicy=():ClearPolicy=>({can_clear:false,reason:'',confirm_name:''});
const policy=ref<ClearPolicy>(emptyPolicy());
const validId=computed(()=>/^[a-f0-9]{24}$/i.test(props.spider?._id||'')&&!/^0{24}$/.test(props.spider?._id||''));
const canManage=computed(()=>validId.value&&canManageResource(store,props.spider,'spider'));
const inputId=computed(()=>`clear-project-${props.spider?._id||'new'}`);
const ready=computed(()=>canManage.value&&!loading.value&&!submitting.value&&policy.value.can_clear&&!!policy.value.confirm_name&&confirmation.value===policy.value.confirm_name);
let requestVersion=0;
watch(()=>props.spider?._id,()=>{requestVersion++;visible.value=false;loading.value=false;submitting.value=false;policy.value=emptyPolicy();confirmation.value='';error.value=''});
watch(visible,value=>{if(!value){requestVersion++;loading.value=false;confirmation.value=''}});
onBeforeUnmount(()=>{requestVersion++;visible.value=false});
async function open(){if(!canManage.value||props.disabled||submitting.value)return;visible.value=true;await loadPolicy()}
async function loadPolicy(){
  if(!visible.value||!canManage.value||loading.value||submitting.value)return;
  const id=props.spider!._id,version=++requestVersion;loading.value=true;policy.value=emptyPolicy();confirmation.value='';error.value='';
  try{
    const res=await get<ClearPolicy>(`/spiders/${id}/files/clear-policy`,undefined,{timeout:10000});
    if(version!==requestVersion||!visible.value||id!==props.spider?._id)return;
    policy.value=res.data;
  }catch(e:any){if(version===requestVersion)error.value=e?.response?.data?.error||t('modernUi.clearFilesCheckFailed')}
  finally{if(version===requestVersion)loading.value=false}
}
async function submit(){
  if(!visible.value||!ready.value||props.disabled||props.exportLoading)return;
  const id=props.spider!._id,version=++requestVersion;submitting.value=true;error.value='';emit('busy-change',true,id);
  try{
    await post(`/spiders/${id}/files/clear`,{confirm_name:confirmation.value},undefined,{timeout:120000});
    if(version!==requestVersion||id!==props.spider?._id)return;
    emit('cleared',id);ElMessage.success(t('modernUi.clearFilesSuccess'));visible.value=false;
  }catch(e:any){
    if(version===requestVersion){policy.value.can_clear=false;error.value=e?.response?.data?.error||t('modernUi.clearFilesUnknown')}
  }finally{
    if(version===requestVersion)submitting.value=false;
    emit('busy-change',false,id);
  }
}
</script>

<style scoped>
.spider-clear-files-button{display:inline-flex;align-items:center;margin-left:10px;flex-shrink:0}
.spider-clear-files-button>.el-button> :deep(span){gap:6px}
.clear-target{font-size:16px;font-weight:600;margin:0 0 16px;overflow-wrap:anywhere}
.clear-scope{font-size:12px;color:#7c8776;line-height:1.8;margin:12px 0 20px}
.clear-files-form label{display:block;font-size:12px;margin:18px 0 8px}
.clear-files-form .el-alert+.el-input{margin-top:14px}
.clear-progress,.clear-loading{font-size:12px;color:#7b896e;line-height:1.8}
.clear-files-footer{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}
.clear-files-footer>div{display:flex;gap:8px;margin-left:auto;flex-wrap:wrap;justify-content:flex-end}
.clear-files-footer .el-button+.el-button{margin-left:0}
</style>
