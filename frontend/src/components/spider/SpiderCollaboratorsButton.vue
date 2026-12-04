<template>
  <span class="spider-collaborators-button" @click.stop>
    <el-tooltip :content="t('modernUi.sharingEntry', {count: count})" placement="top" :show-after="180">
      <el-button class="sharing-indicator" size="small" :aria-label="t('modernUi.sharingEntry', {count: count})" :disabled="!validId" @click.stop="open">
        <font-awesome-icon :icon="['fa','user-friends']" aria-hidden="true"/>
        <small v-if="count">{{ count }}</small>
      </el-button>
    </el-tooltip>
    <cl-window-dialog v-model="visible" :title="t('modernUi.sharingTitle')" width="600px" destroy-on-close :busy="submitting" :dirty="dirty">
      <div class="sharing-heading"><strong>{{ spider?.name }}</strong><p>{{ t('modernUi.sharingHint') }}</p></div>
      <el-alert v-if="error" :title="error" type="warning" :closable="false" show-icon/>
      <el-skeleton v-if="loading" :rows="3" animated/>
      <template v-else-if="loaded">
        <div class="sharing-creator"><span>{{ t('modernUi.sharingCreator') }}</span><strong>{{ state.creator?.missing ? t('modernUi.sharingDeletedUser') : state.creator?.username || t('modernUi.sharingAdminManaged') }}</strong></div>
        <label v-if="state.can_edit" :for="inputId" class="sharing-label">{{ t('modernUi.sharingMembers') }}</label>
        <el-select v-if="state.can_edit" v-model="selected" :id="inputId" multiple filterable :multiple-limit="100" :disabled="submitting" :placeholder="t('modernUi.sharingChooseMembers')" :aria-label="t('modernUi.sharingMembers')" class="sharing-member-select">
          <el-option v-for="user in options" :key="user._id" :value="user._id" :label="user.username || t('modernUi.sharingDeletedUser')"/>
        </el-select>
        <div v-else class="sharing-readonly-members"><span>{{ t('modernUi.sharingMembers') }}</span><ul v-if="state.members.length"><li v-for="user in state.members" :key="user._id">{{ user.username || t('modernUi.sharingDeletedUser') }}</li></ul><p v-else>{{ t('modernUi.sharingNobody') }}</p></div>
        <p v-if="state.can_edit && !state.candidates.length" class="sharing-note">{{ t('modernUi.sharingNoCandidates') }}</p>
        <p v-if="state.candidates_truncated" class="sharing-note">{{ t('modernUi.sharingCandidateLimit') }}</p>
        <p v-if="state.can_edit" class="sharing-note">{{ t('modernUi.sharingRemoveHint') }}</p>
        <p v-else class="sharing-note">{{ t('modernUi.sharingOwnerOnly') }}</p>
        <div class="sharing-permissions"><strong>{{ t('modernUi.sharingCapabilities') }}</strong><p>{{ t('modernUi.sharingPowerHint') }}</p><p>{{ t('modernUi.sharingProtectionHint') }}</p></div>
      </template>
      <template #footer="{dismiss}">
        <div class="sharing-footer">
          <el-button :disabled="loading || submitting" @click="load">{{ t('modernUi.sharingReload') }}</el-button>
          <div><el-button :disabled="submitting" @click="dismiss(close)">{{ t('common.actions.cancel') }}</el-button><el-button v-if="loaded && state.can_edit" type="primary" :disabled="loading || conflicted" :loading="submitting" @click="save">{{ t('modernUi.sharingSave') }}</el-button></div>
        </div>
      </template>
    </cl-window-dialog>
  </span>
</template>
<script setup lang="ts">
import {computed,onBeforeUnmount,ref,watch} from 'vue';
import {useI18n} from 'vue-i18n';
import {ElMessage} from 'element-plus';
import useRequest from '@/services/request';
const props=defineProps<{spider?:Spider}>();
const emit=defineEmits<{(e:'updated',fields:Pick<Spider,'collaborator_ids'|'sharing_revision'>):void}>();
const {t}=useI18n(),{get,put}=useRequest();
const visible=ref(false),loading=ref(false),submitting=ref(false),loaded=ref(false),conflicted=ref(false),error=ref('');
const state=ref<SpiderCollaborationState>({collaborator_ids:[],members:[],candidates:[],revision:0,can_edit:false,candidates_truncated:false});
const selected=ref<string[]>([]);
const dirty=computed(()=>loaded.value && state.value.can_edit
  && JSON.stringify([...selected.value].sort()) !== JSON.stringify([...state.value.collaborator_ids].sort()));
const count=computed(()=>props.spider?.collaborator_ids?.length || 0);
const validId=computed(()=>/^[a-f0-9]{24}$/i.test(props.spider?._id || '')&&!/^0{24}$/.test(props.spider?._id || ''));
const inputId=computed(()=>`sharing-members-${props.spider?._id || 'new'}`);
const options=computed(()=>{const dict=new Map(state.value.members.map(u=>[u._id,u]));state.value.candidates.forEach(u=>dict.set(u._id,u));return [...dict.values()]});
let requestVersion=0;
watch(()=>props.spider?._id,()=>{requestVersion++;visible.value=false;loading.value=false;loaded.value=false;error.value=''});
watch(visible,value=>{if(!value){requestVersion++;loading.value=false;loaded.value=false}});
onBeforeUnmount(()=>{requestVersion++;visible.value=false;});
function close(){visible.value=false;}
function apply(data:SpiderCollaborationState){state.value=data;selected.value=[...data.collaborator_ids];conflicted.value=false;emit('updated',{collaborator_ids:[...data.collaborator_ids],sharing_revision:data.revision});loaded.value=true;}
async function open(){if(!validId.value)return;visible.value=true;await load();}
async function load(){
 if(!validId.value||!visible.value||loading.value||submitting.value)return;
 const id=props.spider!._id,version=++requestVersion;loading.value=true;loaded.value=false;error.value='';
 try{const res=await get<SpiderCollaborationState>(`/spiders/${id}/collaborators`,undefined,{timeout:10000});if(version!==requestVersion||!visible.value||id!==props.spider?._id)return;apply(res.data);}
 catch(e:any){if(version===requestVersion)error.value=e?.response?.data?.error || t('modernUi.sharingLoadFailed');}
 finally{if(version===requestVersion)loading.value=false;}
}
async function save(){
 if(!validId.value||!visible.value||!loaded.value||!state.value.can_edit||loading.value||submitting.value||conflicted.value)return;
 const id=props.spider!._id,version=++requestVersion;submitting.value=true;error.value='';
 try{
  const res=await put<{collaborator_ids:string[];revision:number},ResponseWithData<SpiderCollaborationState>>(`/spiders/${id}/collaborators`,{collaborator_ids:[...selected.value],revision:state.value.revision},undefined,{timeout:10000});
  if(version!==requestVersion||!visible.value||id!==props.spider?._id)return;
  apply(res.data);ElMessage.success(t('modernUi.sharingSaved'));visible.value=false;
 }catch(e:any){if(version===requestVersion){conflicted.value=e?.response?.status===409;error.value=conflicted.value?t('modernUi.sharingConflict'):(e?.response?.data?.error||t('modernUi.sharingSaveFailed'));if(e?.response?.status===403)state.value.can_edit=false;}}
 finally{submitting.value=false;}
}
</script>
<style scoped>
.spider-collaborators-button{display:inline-flex;align-items:center;vertical-align:middle;flex-shrink:0}
.sharing-indicator{display:inline-flex;align-items:center;gap:4px;min-width:28px;height:28px;padding:5px 7px;color:#6a7c65;border-color:#dce3d7;background:#fff;border-radius:7px}
.sharing-indicator small{font-size:10px}
.sharing-heading strong{font-size:17px;font-weight:650;color:#293229;overflow-wrap:anywhere}
.sharing-heading p,.sharing-note{font-size:12px;color:#717b6b;line-height:1.75;margin:8px 0 18px}
.sharing-creator{display:flex;justify-content:space-between;gap:14px;align-items:center;font-size:13px;border-bottom:1px solid #e6ebdf;padding:10px 0 16px;margin:14px 0 18px}
.sharing-creator strong{font-weight:500;overflow-wrap:anywhere;text-align:right}
.sharing-label{display:block;font-size:13px;color:#56624e;margin-bottom:10px}.sharing-member-select{width:100%}
.sharing-note{margin:10px 0 0}.sharing-permissions{margin-top:20px;background:#f8faf5;padding:14px 16px;border:1px solid #e4e9de;border-radius:8px}
.sharing-permissions strong{font-size:12px;font-weight:600}.sharing-permissions p{font-size:12px;color:#737d6c;line-height:1.75;margin:7px 0 0}
.sharing-readonly-members{font-size:13px;line-height:1.7}.sharing-readonly-members ul{padding-left:18px}.sharing-readonly-members p{color:#7b8573;font-size:12px}
.sharing-footer{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap}.sharing-footer>div{margin-left:auto;display:flex;gap:10px}
.sharing-heading+.el-alert{margin-bottom:16px}
</style>
