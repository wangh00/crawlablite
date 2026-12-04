<template>
 <div class="storage-scan-panel">
  <div class="scan-actions">
   <StorageScanBadge :spider="spider"/>
   <el-button :disabled="!validId" :loading="scanning" size="small" @click="scan">{{report ? '重新扫描代码' : '扫描代码'}}</el-button>
  </div>
  <p class="hint">上传文件完成后自动扫描 Python / JS / TS 及依赖清单；不会执行爬虫或连接目标数据库。导入库可能只用于读取，动态封装可能漏检；标记不会改变原代码或选择结果存储模式。</p>
  <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon/>
  <template v-if="report">
   <p class="hint">扫描时间：{{report.scanned_ts || '—'}} · 已扫描 {{report.scanned_files || 0}} 个文件 · 跳过 {{report.skipped_files || 0}} 个文件</p>
   <p v-if="report.libraries?.length" class="hint">数据库依赖 / 类型：{{report.libraries.join('、')}}</p>
   <el-alert v-if="report.stale || spider?.storage_annotation_stale" title="代码已修改或扫描期间有变化：请重新扫描；原人工确认也需要复核。" type="warning" :closable="false"/>
   <el-alert v-if="report.partial" title="扫描不完整：存在超限、解析失败或跳过文件，不能据此排除自主入库。" type="warning" :closable="false"/>
   <el-table v-if="report.findings?.length" :data="report.findings" max-height="260" size="small">
    <el-table-column prop="path" label="文件" min-width="190"/>
    <el-table-column prop="line" label="行号" width="70"/>
    <el-table-column label="证据类型" width="135"><template #default="{row}">{{kindLabel(row.kind)}}</template></el-table-column>
    <el-table-column prop="library" label="库 / 类型" width="140"/>
    <el-table-column prop="operation" label="调用特征（不含凭据）" min-width="180"/>
   </el-table>
   <details v-if="report.warnings?.length"><summary>扫描限制 / 警告（{{report.warnings.length}}）</summary><ul><li v-for="(w,i) in report.warnings" :key="i">{{w}}</li></ul></details>
  </template>
  <div class="scan-review">
   <span>人工标记：</span>
   <el-select v-model="annotation" :disabled="!validId || saving" size="small">
    <el-option label="依据自动扫描" value="auto"/>
    <el-option label="确认项目自带入库" value="self_managed"/>
    <el-option label="确认项目无自主入库" value="not_self_managed"/>
   </el-select>
   <el-button size="small" :disabled="!validId" :loading="saving" @click="saveAnnotation">保存标记</el-button>
  </div>
 </div>
</template>
<script setup lang="ts">
import {computed, ref, watch} from 'vue';
import {ElMessage} from 'element-plus';
import useRequest from '@/services/request';
import StorageScanBadge from './StorageScanBadge.vue';
const props=defineProps<{spider?: any}>();
const emit=defineEmits<{(e:'updated', fields:any, spiderId:string):void}>();
const {post,put}=useRequest();
const report=computed(()=>props.spider?.storage_scan);
const validId=computed(()=>/^[a-f0-9]{24}$/i.test(props.spider?._id || '') && !/^0{24}$/.test(props.spider?._id || ''));
const scanning=ref(false),saving=ref(false),annotation=ref('auto'),error=ref('');
watch(()=>[props.spider?._id,props.spider?.storage_annotation],()=>{annotation.value=props.spider?.storage_annotation || 'auto';error.value=''}, {immediate:true});
function fail(e:any){error.value=e?.response?.data?.error || e?.message || String(e)}
function kindLabel(kind:string){return ({dependency:'依赖清单',import:'导入数据库库',write_call:'写入相关调用',possible_write:'疑似写入调用'} as Record<string,string>)[kind] || kind}
async function scan(){
 const id=props.spider?._id;scanning.value=true;error.value='';
 try{const res=await post(`/spiders/${id}/storage/scan`,undefined,undefined,{timeout:20000});
  if(id!==props.spider?._id)return;emit('updated',{storage_scan:res.data},id);ElMessage.success(res.data?.stale?'扫描期间代码有变化，请重扫':'静态扫描完成');
 }catch(e){if(id===props.spider?._id)fail(e)}finally{scanning.value=false}
}
async function saveAnnotation(){
 const id=props.spider?._id,value=annotation.value;saving.value=true;error.value='';
 try{await put(`/spiders/${id}/storage/annotation`,{value});
  if(id!==props.spider?._id)return;emit('updated',{storage_annotation:value,storage_annotation_stale:false},id);ElMessage.success('标记已保存；入库行为未改变');
 }catch(e){if(id===props.spider?._id)fail(e)}finally{saving.value=false}
}
</script>
<style scoped>
.storage-scan-panel{margin:0}.scan-actions,.scan-review{display:flex;align-items:center;flex-wrap:wrap;gap:12px}.scan-review{margin-top:16px}.hint{font-size:13px;color:#606266;line-height:1.7}details{margin-top:12px;font-size:13px}
</style>
