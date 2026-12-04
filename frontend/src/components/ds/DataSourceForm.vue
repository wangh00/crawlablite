<template>
  <cl-form v-if="form" ref="formRef" :model="form" :selective="isSelectiveForm" class="data-source-form"
           :class="{compact}" :inline="!compact" :label-width="compact ? '0px' : '150px'"
           :label-position="compact ? 'top' : 'right'" @submit.prevent>
    <p v-if="compact" class="sink-full sink-editor-note">{{ intro }}</p>
    <cl-form-item v-else :span="4" label="说明">
      <el-alert :title="intro" type="info" :closable="false"/>
    </cl-form-item>
    <cl-form-item :span="2" label="名称" prop="name" required><el-input v-model="form.name" label="名称" :disabled="disabled('name')"/></cl-form-item>
    <cl-form-item :span="2" label="数据库类型" prop="type" required>
      <el-select v-model="form.type" :disabled="disabled('type')" @change="onTypeChange"><el-option v-for="op in typeOptions" :key="op.value" :label="op.label" :value="op.value"/></el-select>
    </cl-form-item>
    <cl-form-item :span="2" label="主机 / IP" prop="host" required><el-input v-model="form.host" label="主机 / IP" :disabled="disabled('host')" placeholder="例如 db.example.internal"/></cl-form-item>
    <cl-form-item :span="2" label="端口" prop="port" required><el-input v-model="form.port" label="端口" :disabled="disabled('port')" :placeholder="form.type === 'mysql' ? '3306' : '5432'"/></cl-form-item>
    <cl-form-item :span="2" label="数据库名" prop="database" required><el-input v-model="form.database" label="数据库名" :disabled="disabled('database')" placeholder="已存在的目标数据库"/></cl-form-item>
    <cl-form-item :span="2" label="Schema" prop="schema" v-if="form.type === 'postgresql'"><el-input v-model="form.schema" label="Schema" :disabled="disabled('schema')" placeholder="public"/></cl-form-item>
    <cl-form-item :span="2" label="用户名" prop="username" required><el-input v-model="form.username" label="用户名" :disabled="disabled('username')"/></cl-form-item>
    <cl-form-item :span="2" label="密码" prop="password">
      <el-input v-if="!readonly || isSelectiveForm" v-model="form.password" type="password" label="密码" :disabled="isFormItemDisabled('password')" :placeholder="form._id ? '留空保留原密码' : '数据库密码'" autocomplete="new-password"/>
      <cl-label-button v-else :icon="['fa', 'lock']" label="修改密码" type="danger" @click="onChangePassword"/>
    </cl-form-item>
    <cl-form-item :span="2" label="TLS" prop="tls_mode">
      <el-select v-model="form.tls_mode" :disabled="disabled('tls_mode')">
        <el-option value="disable" label="不启用（仅可信局域网）"/>
        <el-option v-if="form.type === 'postgresql'" value="require" label="require（加密，不校验身份）"/>
        <el-option v-if="form.type === 'postgresql'" value="verify-ca" label="verify-ca（校验证书）"/>
        <el-option value="verify-full" label="verify-full（校验证书和主机名）"/>
      </el-select>
    </cl-form-item>
    <cl-form-item :span="2" label="自动建结果表" prop="auto_create_table">
      <el-switch v-model="form.auto_create_table" :disabled="disabled('auto_create_table')"/>
    </cl-form-item>
    <cl-form-item :span="4" class="sink-full" label="保存格式"><span class="sink-format-hint">结果表包含 _id、_tid、data（JSON/JSONB）、created_ts。不会自动修改已有业务表；字段映射尚未实现。</span></cl-form-item>
    <cl-form-item :span="4" class="sink-full" label="描述" prop="description"><el-input v-model="form.description" type="textarea" label="描述" :disabled="disabled('description')"/></cl-form-item>
    <cl-form-item :span="4" class="sink-full" label="连接测试">
      <el-button :type="compact ? 'default' : 'primary'" :loading="testLoading" @click="onTest">{{form._id ? '测试已保存连接' : '测试当前连接'}}</el-button>
      <span v-if="testMessage" class="sink-test-message" role="status" :class="testConnected ? 'ok' : 'error'">{{testMessage}}</span>
    </cl-form-item>
  </cl-form>
</template>
<script lang="ts" setup>
import {ref} from 'vue';
import {getStore} from '@/store';
import useDataSource from '@/components/ds/useDataSource';
import useRequest from '@/services/request';
const props = defineProps<{readonly?: boolean; compact?: boolean}>();
const emit = defineEmits<{(event: 'update:testing', value: boolean): void}>();
const intro = '外部数据源只保存爬取结果，平台管理数据仍使用默认 MongoDB。连接测试不会建表或写入数据。';
const store = getStore();
const {form, formRef, isSelectiveForm, isFormItemDisabled, typeOptions, onChangePasswordFunc} = useDataSource(store);
const {post} = useRequest();
const testLoading = ref(false), testMessage = ref(''), testConnected = ref(false);
const disabled = (key: string) => (!!props.readonly && !isSelectiveForm.value) || isFormItemDisabled(key);
const onChangePassword = () => onChangePasswordFunc(form.value?._id);
const onTypeChange = (type: string) => {form.value.port = type === 'mysql' ? '3306' : '5432'; form.value.tls_mode = 'disable';};
const onTest = async () => {
  if (testLoading.value) return;
  testLoading.value = true; testMessage.value = '';
  emit('update:testing', true);
  try {
    const res = await post(form.value._id ? `/data-sources/${form.value._id}/test` : '/data-sources/test', form.value._id ? {} : form.value);
    testConnected.value = !!res.data?.connected;
    testMessage.value = testConnected.value ? '连接成功（仅验证连接，不代表建表/写入权限）' : (res.data?.error || '连接失败');
  } catch (err: any) {testConnected.value = false; testMessage.value = err.response?.data?.error || '测试失败，请检查配置';}
  finally {testLoading.value = false; emit('update:testing', false);}
};
</script>
<style scoped>
.sink-format-hint {color: var(--ui-secondary, #606266); line-height: 1.6;}
.sink-test-message {margin-left: 12px; line-height: 1.6;}
.ok {color: #2b8b50;} .error {color: #c45656;}
.data-source-form.compact {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 18px;
}
.compact .sink-full { grid-column: 1 / -1; }
.sink-editor-note {
  margin: 0;
  padding: 10px 13px;
  border: 1px solid var(--ui-border);
  border-radius: 8px;
  background: var(--ui-raised);
  color: var(--ui-secondary);
  font-size: 13px;
  line-height: 1.65;
}
.compact :deep(.el-form-item) { margin: 0; }
.compact :deep(.el-form-item__label) { padding: 0; margin: 0 0 6px; text-align: left; line-height: 1.4; }
.compact :deep(.el-form-item__content) { width: 100% !important; min-width: 0; line-height: 1.55; }
.compact :deep(.el-form-item__error) { position: static; padding-block: 3px; }
@media (max-width: 600px) {
  .data-source-form.compact { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .compact .sink-test-message { display: block; margin: 6px 0 0; }
}
</style>
