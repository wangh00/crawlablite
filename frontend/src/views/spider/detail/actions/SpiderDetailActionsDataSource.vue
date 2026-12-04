<template>
  <cl-nav-action-group>
    <cl-nav-action-fa-icon :icon="['fa', 'database']" label="结果保存"/>
    <cl-nav-action-item><el-tag type="info">{{sinkLabel}}</el-tag></cl-nav-action-item>
    <cl-nav-action-item><el-button size="small" type="primary" plain @click="openSettings" :disabled="!canManage">修改保存位置</el-button></cl-nav-action-item>
    <cl-window-dialog v-model="visible" title="平台结果保存位置" width="580px" :busy="saving" :dirty="dirty">
      <el-alert title="只对通过平台保存的数据生效，不改变爬虫自己写库或写文件的代码。新任务使用新位置，历史数据不会搬迁；未记录位置的旧任务按兼容规则查询。" type="info" :closable="false"/>
      <el-form label-width="120px" class="result-sink-form">
        <el-form-item label="数据源"><el-select v-model="selected" style="width:100%" filterable>
          <el-option :value="EMPTY_OBJECT_ID" label="默认 MongoDB"/>
          <el-option v-for="ds in sources" :key="ds._id" :value="ds._id" :label="`${ds.name} · ${ds.type} · ${ds.database}`"/>
        </el-select></el-form-item>
        <el-form-item :label="selected === EMPTY_OBJECT_ID ? '结果集名称' : '结果表名称'"><el-input v-model="tableName" placeholder="例如 results_news" maxlength="63"/></el-form-item>
      </el-form>
      <p v-if="selected !== EMPTY_OBJECT_ID" class="sink-hint">SQL 表按 _id / _tid / data（JSON/JSONB）/ created_ts 保存；业务字段位于 data 中。表名只允许英文、数字、下划线，不允许以数字开头。</p>
      <template #footer="{dismiss}"><el-button :disabled="saving" @click="dismiss(close)">取消</el-button><el-button type="primary" :loading="saving" @click="saveSettings">保存</el-button></template>
    </cl-window-dialog>
  </cl-nav-action-group>
</template>
<script lang="ts" setup>
import {computed, ref, watch} from 'vue';
import {getStore} from '@/store';
import {canManageResource} from '@/utils/ownership';
import useRequest from '@/services/request';
import {EMPTY_OBJECT_ID, isZeroObjectId} from '@/utils/mongo';
import {ElMessage} from 'element-plus';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';
const store = getStore();
const canManage=computed(()=>canManageResource(store,store.state.spider.form,'spider'));
const form = computed(() => store.state.spider.form);
const {get, getList, post} = useRequest();
const sources = ref<DataSource[]>([]), visible = ref(false), saving = ref(false);
const selected = ref(EMPTY_OBJECT_ID), tableName = ref(''), sinkName = ref('');
const dirty = useDialogDirty(() => visible.value, () => [selected.value, tableName.value]);
const close = () => {visible.value = false;};
const sinkLabel = computed(() => isZeroObjectId(form.value?.data_source_id) ? '默认 MongoDB' : (sinkName.value || '外部数据源'));
let labelSequence = 0;
watch(() => [form.value?._id, form.value?.data_source_id], async () => {
  const seq = ++labelSequence; sinkName.value = '';
  if (!form.value?._id || isZeroObjectId(form.value.data_source_id)) return;
  try {const res = await get(`/spiders/${form.value._id}/data-source`); if(seq===labelSequence) sinkName.value = res.data?.name || '外部数据源';} catch { /* keep explicit external label */ }
}, {immediate:true});
const openSettings = async () => {
  try {
    const res = await getList('/data-sources', {all:true}); sources.value = res.data || [];
    selected.value = form.value.data_source_id || EMPTY_OBJECT_ID;
    tableName.value = form.value.col_name || ''; visible.value = true;
  } catch {ElMessage.error('加载数据源失败');}
};
const saveSettings = async () => {
  const name = tableName.value.trim();
  if (!name) {ElMessage.warning('请填写结果集/表名称'); return;}
  if(selected.value !== EMPTY_OBJECT_ID && !/^[A-Za-z_][A-Za-z0-9_]{0,62}$/.test(name)) {ElMessage.warning('SQL 表名格式不正确'); return;}
  const id = form.value._id; if(!id || saving.value) return;
  saving.value = true;
  try {await post(`/spiders/${id}/data-source/${selected.value}`, {col_name:name}); await store.dispatch('spider/getById',id); visible.value=false; ElMessage.success('平台保存位置已更新，新任务将使用此配置');}
  catch(err: any) {ElMessage.error(err.response?.data?.error || '更新保存位置失败');}
  finally {saving.value=false;}
};
</script>
<style scoped>
.result-sink-form {margin-top:20px;}
.sink-hint {color:#606266; line-height:1.7;}
</style>
