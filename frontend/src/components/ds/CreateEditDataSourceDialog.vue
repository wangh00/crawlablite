<template>
  <cl-create-edit-dialog
    :action-functions="actionFunctions"
    :batch-form-data="formList"
    :batch-form-fields="batchFormFields"
    :confirm-disabled="confirmDisabled"
    :confirm-loading="confirmLoading"
    :tab-name="createEditDialogTabName"
    :type="activeDialogKey"
    :visible="createEditDialogVisible"
    :title="t(activeDialogKey === 'edit' ? 'components.ds.editor.edit' : 'components.ds.editor.create')"
    :confirm-label="t('common.actions.save')"
    :busy="testing"
    no-batch
  >
    <template #default>
      <cl-data-source-form v-if="createEditDialogVisible" compact @update:testing="testing = $event"/>
    </template>
  </cl-create-edit-dialog>
</template>

<script lang="ts">
import {defineComponent, ref} from 'vue';
import {useI18n} from 'vue-i18n';
import DataSourceForm from '@/components/ds/DataSourceForm.vue';
import useDataSource from '@/components/ds/useDataSource';
import {getStore} from "@/store";

export default defineComponent({
  name: 'CreateEditDataSourceDialog',
  setup() {
    // store
    const store = getStore();
    const {t} = useI18n();
    const testing = ref(false);

    return {
      ...useDataSource(store),
      t,
      testing,
    };
  },
});
</script>

<style lang="scss" scoped>

</style>
