<template>
  <span class="storage-scan-button" @click.stop>
    <el-tooltip :content="badge.label + '；点击查看识别详情'" placement="top">
      <el-button
        class="indicator" size="small" circle :disabled="!validId"
        :aria-label="'入库识别：' + badge.label + '，点击查看详情'" @click.stop="open"
      >
        <font-awesome-icon :icon="['fa', 'database']"/>
        <span class="status-dot" :class="{'warning':badge.type==='warning', 'review':needsReview}" aria-hidden="true"/>
      </el-button>
    </el-tooltip>
    <cl-window-dialog v-model="visible" :title="'入库识别 · ' + (spider?.name || '爬虫')" width="min(880px, 92vw)" destroy-on-close>
      <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon/>
      <el-skeleton v-if="loading" :rows="3" animated/>
      <StorageScanPanel v-else-if="visible" :spider="currentSpider" @updated="updateMetadata"/>
    </cl-window-dialog>
  </span>
</template>
<script setup lang="ts">
import {computed, ref, watch} from 'vue';
import useRequest from '@/services/request';
import {storageBadge} from '@/utils/storage-scan';
import StorageScanPanel from './StorageScanPanel.vue';
const props=defineProps<{spider?:any}>();
const emit=defineEmits<{(e:'updated',fields:any):void}>();
const {get}=useRequest();
const visible=ref(false),loading=ref(false),error=ref(''),metadata=ref<Record<string,any>>({});
const currentSpider=computed(()=>({...props.spider,...metadata.value}));
const badge=computed(()=>storageBadge(currentSpider.value));
const needsReview=computed(()=>currentSpider.value.storage_scan?.stale || currentSpider.value.storage_annotation_stale);
const validId=computed(()=>/^[a-f0-9]{24}$/i.test(props.spider?._id || '') && !/^0{24}$/.test(props.spider?._id || ''));
let requestVersion=0;
watch(()=>props.spider?._id,()=>{requestVersion++;visible.value=false;loading.value=false;error.value='';metadata.value={}});
watch(visible,value=>{if(!value){requestVersion++;loading.value=false}});
watch(()=>[props.spider?.storage_scan,props.spider?.storage_annotation,props.spider?.storage_annotation_ts,props.spider?.storage_annotation_stale],()=>{metadata.value={}}, {deep:true});
function updateMetadata(fields:any,id?:string){if(id && id!==props.spider?._id)return;metadata.value={...metadata.value,...fields};emit('updated',fields)}
async function open(){
  if(!validId.value)return;
  const id=props.spider._id,version=++requestVersion;
  visible.value=true;loading.value=true;error.value='';
  try{
    // Read the latest metadata only on click. Opening details does not rescan code.
    const res=await get(`/spiders/${id}`,undefined,{timeout:10000});
    if(version!==requestVersion || id!==props.spider?._id || !visible.value)return;
    const fields:Record<string,any>={};
    for(const key of ['storage_scan','storage_annotation','storage_annotation_ts','storage_annotation_stale'])fields[key]=res.data?.[key];
    updateMetadata(fields);
  }catch(e:any){
    if(version===requestVersion)error.value=e?.response?.data?.error || e?.message || String(e);
  }finally{if(version===requestVersion)loading.value=false}
}
</script>
<style scoped>
.storage-scan-button{display:inline-flex;align-items:center;vertical-align:middle;flex-shrink:0}
.indicator{position:relative;width:28px;height:28px;padding:0;color:#909399}
.indicator:hover,.indicator:focus{color:#409eff}
.status-dot{position:absolute;right:1px;bottom:1px;width:7px;height:7px;border-radius:50%;background:#909399;border:1px solid white}
.status-dot.warning{background:#e6a23c}.status-dot.review{background:#f56c6c}
</style>
