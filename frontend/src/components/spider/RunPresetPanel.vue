<template>
  <section class="run-preset-panel" :aria-label="text.title" :aria-busy="busy || loading">
    <div class="preset-toolbar">
      <label :for="selectId">{{ text.use }}</label>
      <select :id="selectId" v-model="selectedId" :aria-label="text.use" :disabled="loading || busy || !state.presets.length" @change="applySelected">
        <option value="">{{ loading?text.loading:state.presets.length?text.manual:text.empty }}</option><option v-for="p in state.presets" :key="p.id" :value="p.id">{{ p.name }}</option>
      </select>
      <button type="button" :disabled="!ready || busy || state.presets.length>=20" :aria-expanded="managerOpen" :aria-controls="managerId" @click="openSave">{{ text.saveAs }}</button>
      <button type="button" class="preset-manage-toggle" :aria-expanded="managerOpen" :aria-controls="managerId" @click="managerOpen=!managerOpen">{{ managerOpen?text.collapse:text.manage }}</button>
    </div>
    <p v-if="error" class="preset-error" role="alert">{{ error }}</p>
    <p v-else-if="selectedId" class="preset-applied">{{ text.applied }}</p>
    <div v-if="managerOpen" :id="managerId" class="preset-manager">
      <div class="preset-manager-heading"><strong>{{ text.manage }}</strong><span>{{ text.scope }}</span></div>
      <div class="preset-controls preset-save">
        <label :for="nameId">{{ text.name }}</label>
        <input :id="nameId" ref="nameInput" v-model="name" :aria-label="text.name" :placeholder="text.placeholder" maxlength="60" :disabled="!ready || busy" @keydown.enter.stop.prevent/>
        <button type="button" class="primary" :disabled="!ready || busy || !name.trim() || state.presets.length >= 20" @click="save(false)">{{ text.saveNew }}</button>
        <button v-if="selectedId" type="button" :disabled="!ready || busy || !name.trim()" @click="save(true)">{{ text.update }}</button>
      </div>
      <div class="preset-controls preset-maintenance">
        <button type="button" :disabled="busy" @click="restore">{{ text.restore }}</button>
        <button type="button" :disabled="loading || busy" @click="load">{{ text.reload }}</button>
        <button v-if="selectedId" type="button" class="danger" :disabled="!ready || busy" @click="remove">{{ text.remove }}</button>
      </div>
      <p class="preset-hint">{{ text.hint }}</p>
    </div>
  </section>
</template>
<script lang="ts" setup>
import {computed, nextTick, onMounted, onBeforeUnmount, ref, PropType} from 'vue';
import {useI18n} from 'vue-i18n';
import {ElMessage, ElMessageBox} from 'element-plus';
import useRequest from '@/services/request';
import {parameterPatch, presetFromOptions} from '@/utils/runPreset';
const props = defineProps({spiderId:{type:String,required:true},options:{type:Object as PropType<SpiderRunOptions>,required:true},defaultParam:{type:String,default:''}});
const emit=defineEmits(['apply']); const {get,put}=useRequest(); const {locale}=useI18n();
const zh={title:'常用参数',use:'选择一组',manage:'管理已保存参数',saveAs:'保存当前参数',collapse:'收起管理',loading:'正在加载…',empty:'暂无预设',applied:'已填入“本次运行参数”，可继续修改。开始运行时以上面的当前内容为准。',scope:'保存在当前爬虫',manual:'手动填写',restore:'恢复爬虫默认参数',reload:'刷新列表',name:'这组参数的名称',placeholder:'例如：测试采集 / 每日增量',saveNew:'另存为新预设',update:'更新当前预设',remove:'删除当前预设',hint:'仅保存参数和超时，不保存命令、节点或结果目标。最多20个，请勿保存密码或Token；保存或选择预设不会启动任务。',loadError:'加载预设失败，请在管理预设中刷新；仍可手动运行。',saveError:'保存失败，请检查参数或网络。',conflict:'预设已被其他会话修改，列表已刷新；你正在编辑的运行参数仍保留，请核对后重新保存。',saved:'参数预设已保存',deleteConfirm:'只删除此参数预设，不删除爬虫、任务或数据。是否继续？',deleteTitle:'删除参数预设',cancel:'取消',confirm:'删除',deleted:'参数预设已删除',changed:'预设已不存在，请刷新后重试。'};
const en:typeof zh={title:'Saved arguments',use:'Choose a set',manage:'Manage saved sets',saveAs:'Save current arguments',collapse:'Close management',loading:'Loading…',empty:'No presets',applied:'Filled into Arguments for this run. You can edit them; launch uses the current contents.',scope:'Saved on this crawler',manual:'Manual input',restore:'Restore crawler defaults',reload:'Reload list',name:'Name for this argument set',placeholder:'e.g. Test run / Daily incremental',saveNew:'Save as new preset',update:'Update selected preset',remove:'Delete selected preset',hint:'Stores parameters and timeout only, not the command, nodes or destination. Maximum 20; do not store passwords or tokens. Saving or selecting a preset does not run a task.',loadError:'Could not load presets. Reload under Manage presets; manual running remains available.',saveError:'Save failed. Check parameters or connectivity.',conflict:'Another session changed these presets. The list was reloaded; your current parameters are intact. Review before saving again.',saved:'Preset saved',deleteConfirm:'Delete this parameter preset only? Crawlers, tasks and results are not deleted.',deleteTitle:'Delete preset',cancel:'Cancel',confirm:'Delete',deleted:'Preset deleted',changed:'Preset no longer exists. Reload to retry.'};
const text=computed(()=>locale.value==='en'?en:zh);
const state=ref<RunPresetState>({presets:[],revision:0}); const selectedId=ref(''); const name=ref(''); const loading=ref(false); const busy=ref(false); const ready=ref(false); const error=ref(''); let sequence=0; let alive=true;
const managerOpen=ref(false);const nameInput=ref<HTMLInputElement>();
const selectId=computed(()=>`run-preset-${props.spiderId}`);const managerId=computed(()=>`run-preset-manager-${props.spiderId}`);const nameId=computed(()=>`run-preset-name-${props.spiderId}`);
async function openSave(){managerOpen.value=true;await nextTick();if(alive)nameInput.value?.focus();}
onBeforeUnmount(()=>{alive=false;sequence++});
async function load(){const seq=++sequence;loading.value=true;ready.value=false;error.value='';try{const res=await get<any,ResponseWithData<RunPresetState>>(`/spiders/${props.spiderId}/run-presets`);if(!alive||seq!==sequence)return;if(!res?.data||!Array.isArray(res.data.presets))throw new Error('Invalid response');state.value=res.data;ready.value=true;if(!state.value.presets.some(p=>p.id===selectedId.value))selectedId.value='';}catch{if(alive&&seq===sequence)error.value=text.value.loadError;}finally{if(alive&&seq===sequence)loading.value=false;}}
function applySelected(){const p=state.value.presets.find(p=>p.id===selectedId.value);if(!p)return;name.value=p.name;emit('apply',parameterPatch(p));}
function restore(){selectedId.value='';name.value='';emit('apply',parameterPatch({param:props.defaultParam,use_args:false,args:[],timeout_seconds:0}));}
async function persist(presets:RunParameterPreset[]){const res=await put<any,ResponseWithData<RunPresetState>>(`/spiders/${props.spiderId}/run-presets`,{presets,revision:state.value.revision});if(!alive)return;state.value=res.data;ready.value=true;}
async function failed(e:any){if(!alive)return;if(e?.response?.status===409){await load();error.value=text.value.conflict;}else{error.value=e?.response?.data?.error || e?.response?.data?.message || text.value.saveError;}}
async function save(update:boolean){if(busy.value||!ready.value)return;if(update&&!state.value.presets.some(p=>p.id===selectedId.value)){error.value=text.value.changed;return;}busy.value=true;error.value='';try{const p=presetFromOptions(props.options,name.value,update?selectedId.value:'');const next=update?state.value.presets.map(old=>old.id===p.id?p:old):[...state.value.presets,p];await persist(next);if(!alive)return;const saved=state.value.presets.find(p=>p.name===name.value.trim());selectedId.value=saved?.id||'';ElMessage.success(text.value.saved);}catch(e){await failed(e)}finally{if(alive)busy.value=false;}}
async function remove(){if(busy.value||!ready.value)return;const id=selectedId.value;try{await ElMessageBox.confirm(text.value.deleteConfirm,text.value.deleteTitle,{type:'warning',confirmButtonText:text.value.confirm,cancelButtonText:text.value.cancel});}catch{return}if(!alive)return;busy.value=true;try{await persist(state.value.presets.filter(p=>p.id!==id));if(!alive)return;selectedId.value='';name.value='';ElMessage.success(text.value.deleted);}catch(e){await failed(e)}finally{if(alive)busy.value=false;}}
onMounted(load);
</script>
<style lang="scss" scoped>
.run-preset-panel{color:#526457;font-size:11px;min-width:0}
.preset-toolbar{display:flex;align-items:center;gap:8px;flex-wrap:wrap;label{flex-shrink:0;color:#7b877e}select{flex:1;min-width:120px;max-width:240px;height:30px;padding:0 8px;border:1px solid #dce5da;border-radius:6px;background:white;color:inherit;font:inherit;text-overflow:ellipsis}button{flex-shrink:0;border:0;background:transparent;color:#3a6c50;cursor:pointer;font:inherit;padding:5px 2px;white-space:nowrap}.preset-manage-toggle{margin-left:auto;color:#7b877e}}
.preset-toolbar button:disabled,.preset-controls button:disabled{opacity:.5;cursor:not-allowed}
button:focus-visible,input:focus-visible,select:focus-visible{outline:2px solid #2f6f53;outline-offset:2px;border-radius:4px}
.preset-manager{margin-top:10px;padding:12px;border:1px solid #e3e8df;border-radius:7px;background:#fafbf8}.preset-manager-heading{display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin-bottom:10px;strong{font-size:12px;font-weight:500}span{color:#8b958b}}
.preset-controls{display:flex;align-items:center;gap:8px;flex-wrap:wrap;input{height:32px;min-width:140px;flex:1;padding:0 8px;border:1px solid #dce5da;border-radius:6px;background:white;color:inherit;font:inherit}button{height:32px;padding:0 9px;border:1px solid #dce5da;border-radius:6px;background:white;color:#3a6c50;cursor:pointer;font:inherit;white-space:nowrap}button.primary{background:#2f6f53;border-color:#2f6f53;color:white}button.danger{color:#af5252}}
.preset-maintenance{margin-top:9px}.preset-hint{margin:10px 0 0;font-size:11px;line-height:1.65;color:#7b877e}.preset-error{font-size:11px;line-height:1.65;color:#b24747;margin:7px 0}.preset-applied{font-size:11px;line-height:1.65;color:#7b877e;margin:6px 0 0}
@media(max-width:480px){.preset-toolbar select{max-width:none}.preset-controls input{min-width:0;flex-basis:100%}.preset-controls label{flex-basis:100%}}
</style>
