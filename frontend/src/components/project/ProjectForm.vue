<template>
  <cl-form
    v-if="form"
    ref="formRef"
    :model="form"
    :rules="formRules"
    :selective="isSelectiveForm"
    :inline="!compact"
    :grid="compact ? 1 : 4"
    :label-width="compact ? '0px' : '150px'"
    :label-position="compact ? 'top' : 'right'"
    :class="{compact}"
    class="project-form"
    @submit.prevent
  >
    <cl-form-item
      :span="compact ? 1 : 2"
      :offset="compact ? 0 : 2"
      :label="t('components.project.form.name')"
      not-editable
      prop="name"
      required
    >
      <el-input
        v-locate="'name'"
        v-model="form.name"
        :disabled="isFormItemDisabled('name')"
        :placeholder="t('components.project.form.name')"
      />
    </cl-form-item>
    <cl-form-item
      v-if="false"
      :span="2"
      :label="t('components.project.form.tags')"
      prop="tags"
    >
      <cl-tag-input v-model="form.tags" :disabled="isFormItemDisabled('tags')"/>
    </cl-form-item>
    <cl-form-item
      :span="compact ? 1 : 4"
      :label="t('components.project.form.description')"
      prop="description"
    >
      <el-input
        v-locate="'description'"
        v-model="form.description"
        :disabled="isFormItemDisabled('description')"
        :placeholder="t('components.project.form.description')"
        type="textarea"
        :rows="compact ? 3 : 2"
      />
    </cl-form-item>
  </cl-form>
</template>

<script lang="ts">
import {defineComponent} from 'vue';
import {useStore} from 'vuex';
import useProject from '@/components/project/project';
import {useI18n} from 'vue-i18n';

export default defineComponent({
  name: 'ProjectForm',
  props: {compact: {type: Boolean, default: false}},
  setup() {
    // i18n
    const {t} = useI18n();

    // store
    const store = useStore();

    return {
      ...useProject(store),
      t,
    };
  },
});
</script>

<style scoped>
.project-form.compact {display:block;width:100%;}
.project-form.compact :deep(.form-item) {width:100%;margin:0;}
.project-form.compact :deep(.el-form-item) {display:block;margin:0 0 22px;}
.project-form.compact :deep(.el-form-item__label) {display:block;float:none;width:100%;padding:0;margin-bottom:8px;font:500 13px/20px var(--cl-ui-font);text-align:left;color:var(--ui-secondary);}
.project-form.compact :deep(.el-form-item__content) {display:block;margin-left:0!important;width:100%!important;line-height:40px;}
.project-form.compact :deep(.el-input__inner) {height:40px;line-height:40px;}
.project-form.compact :deep(.el-input__inner),.project-form.compact :deep(.el-textarea__inner) {background:var(--ui-panel);color:var(--ui-text);border-color:var(--ui-border);font-size:14px;}
.project-form.compact :deep(.el-textarea__inner) {line-height:1.6;resize:vertical;min-height:86px;padding:10px 12px;}
.project-form.compact :deep(.el-input__inner:focus),.project-form.compact :deep(.el-textarea__inner:focus) {border-color:var(--ui-accent);outline:2px solid var(--ui-border);outline-offset:2px;}
</style>
