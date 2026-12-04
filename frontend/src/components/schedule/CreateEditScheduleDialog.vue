<template>
  <cl-window-dialog :model-value="visible" destroy-on-close :title="batch?text.batchEdit:editing?text.edit:text.create"
             width="660px" custom-class="schedule-plan-dialog" :busy="submitting" :dirty="dirty" :before-close="close">
    <p class="schedule-dialog-intro">{{batch?text.batchIntro:text.intro}}</p>
    <ScheduleForm v-if="visible" ref="editor" :key="context" :form="draft" :disabled="submitting"
                  :fields="batch?fields:undefined" @update:fields="fields=$event" @submit="save"/>
    <p v-if="error" class="schedule-dialog-error" role="alert">{{error}}</p>
    <template #footer="{dismiss}">
      <el-button :disabled="submitting" @click="dismiss(close)">{{text.cancel}}</el-button>
      <el-button type="primary" :loading="submitting" :disabled="submitting||(batch&&!fields.length)" @click="save">
        {{editing?text.save:text.submitCreate}}
      </el-button>
    </template>
  </cl-window-dialog>
</template>

<script setup lang="ts">
import {computed,onBeforeUnmount,ref,watch} from 'vue';
import {useStore} from 'vuex';
import {ElMessage} from 'element-plus';
import useRequest from '@/services/request';
import ScheduleForm from './ScheduleForm.vue';
import {useScheduleText} from './scheduleText';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';

const store=useStore();
const {request:send}=useRequest();
const text=useScheduleText();
const key=computed(()=>store.state.schedule.activeDialogKey);
const account=computed(()=>store.getters['user/me']?._id);
const visible=computed(()=>key.value==='create'||key.value==='edit');
const editing=computed(()=>key.value==='edit');
const batch=computed(()=>editing.value&&store.state.schedule.isSelectiveForm);
const draft=ref<Schedule>({});
const fields=ref<string[]>([]);
const editor=ref<InstanceType<typeof ScheduleForm>>();
const request=ref<string>();
const submitting=ref(false),error=ref(''),context=ref(0);
let alive=true;
watch([key,account,batch],([value,owner,selective],[_,previousOwner])=>{
  context.value++;
  submitting.value=false;
  error.value='';
  if(previousOwner&&previousOwner!==owner){
    store.commit('schedule/hideDialog');
    return;
  }
  const defaults:Schedule={enabled:true,mode:'',priority:5,node_ids:[]};
  const source=value==='edit'&&!selective?store.state.schedule.form:{};
  fields.value=[];
  draft.value={...defaults,name:'',spider_id:'',cron:'',cmd:'',param:'',description:'',...source,node_ids:[...(source?.node_ids||[])]};
  request.value=source?._id;
},{immediate:true});
const dirty=useDialogDirty(()=>visible.value,()=>({draft:draft.value,fields:fields.value}));
onBeforeUnmount(()=>{alive=false;context.value++;});
function close(){
  if(!submitting.value)store.commit('schedule/hideDialog');
}
async function save(){
  if(submitting.value||!visible.value||!editor.value||(batch.value&&!fields.value.length))return;
  const epoch=context.value,update=editing.value;
  if(!await editor.value.validate()||!alive||epoch!==context.value||submitting.value)return;
  const form={...draft.value,name:draft.value.name?.trim(),cron:draft.value.cron?.trim()};
  if(update&&!batch.value&&!request.value)return;
  submitting.value=true;
  error.value='';
  try{
    const reply=batch.value?await send({method:'PATCH',url:'/schedules',data:{ids:store.getters['schedule/formListIds'],
      update:Object.fromEntries(fields.value.map(field=>[field,form[field as keyof Schedule]]))}}):
      update?await store.dispatch('schedule/updateById',{id:request.value,form}):await store.dispatch('schedule/create',form);
    if(!alive||epoch!==context.value)return;
    if(reply?.error){error.value=reply.error;return;}
    store.commit('schedule/hideDialog');
    ElMessage.success(text.value.saved);
    void Promise.allSettled([store.dispatch('schedule/getList'),store.dispatch('schedule/getAllList')]);
  }catch(err:any){
    if(alive&&epoch===context.value)error.value=err?.response?.data?.error||text.value.writeError;
  }finally{
    if(alive&&epoch===context.value)submitting.value=false;
  }
}
</script>

<style>
.schedule-dialog-intro { margin:0 0 16px; color:var(--ui-secondary,#536274); font-size:13px; line-height:1.6; }
.schedule-dialog-error { color:var(--el-color-danger,#c24141); font-size:13px; overflow-wrap:anywhere; }
</style>
