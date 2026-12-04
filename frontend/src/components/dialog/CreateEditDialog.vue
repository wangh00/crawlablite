<template>
  <cl-dialog
    class-name="create-edit-dialog"
    :title="computedTitle"
    :visible="visible"
    :width="width || (hasModeTabs && internalTabName === 'batch' ? '960px' : '720px')"
    :confirm-label="confirmLabel"
    :confirm-loading="pending"
    :confirm-disabled="confirmDisabled"
    :busy="busy"
    :dirty="dirty"
    @close="onClose"
    @confirm="onConfirm"
  >
    <el-tabs
      v-if="hasModeTabs"
      v-model="internalTabName"
      class="create-edit-dialog-tabs"
      @tab-click="onTabChange"
    >
      <el-tab-pane :label="t('components.dialog.type.single')" name="single">
        <div class="create-edit-dialog__single"><slot/></div>
      </el-tab-pane>
      <el-tab-pane :label="t('components.dialog.type.batch')" name="batch" lazy>
        <div class="create-edit-dialog__batch">
          <cl-create-dialog-content-batch :data="batchFormData" :fields="batchFormFields"/>
        </div>
      </el-tab-pane>
    </el-tabs>
    <div v-else class="create-edit-dialog__single"><slot/></div>
  </cl-dialog>
</template>

<script lang="ts">
import {computed, defineComponent, PropType, provide, ref, SetupContext, watch} from 'vue';
import CreateDialogContentBatch from '@/components/dialog/CreateDialogContentBatch.vue';
import {emptyArrayFunc, emptyObjectFunc} from '@/utils/func';
import {TabsPaneContext} from 'element-plus/lib/tokens/tabs.d';
import {useI18n} from 'vue-i18n';
import {sendEvent} from '@/admin/umeng';
import {useDialogDirty} from './useDialogDismiss';

export default defineComponent({
  name: 'CreateEditDialog',
  props: {
    visible: {
      type: Boolean,
      default: false,
    },
    type: {
      type: String as PropType<CreateEditDialogType>,
      default: 'create',
    },
    width: {
      type: String,
    },
    confirmLabel: String,
    busy: Boolean,
    batchFormData: {
      type: Array as PropType<TableData>,
      default: emptyArrayFunc,
    },
    batchFormFields: {
      type: Array as PropType<FormTableField[]>,
      default: emptyArrayFunc,
    },
    confirmDisabled: {
      type: Boolean,
      default: false,
    },
    confirmLoading: {
      type: Boolean,
      default: false,
    },
    actionFunctions: {
      type: Object as PropType<CreateEditDialogActionFunctions>,
      default: emptyObjectFunc,
    },
    tabName: {
      type: String as PropType<CreateEditTabName>,
      default: 'single',
    },
    title: {
      type: String,
      default: undefined,
    },
    noBatch: {
      type: Boolean,
      default: false,
    },
    formRules: {
      type: Array as PropType<FormRuleItem[]>,
      default: emptyArrayFunc,
    },
  },
  setup(props: CreateEditDialogProps, ctx: SetupContext) {
    // i18n
    const {t} = useI18n();
    const hasModeTabs = computed(() => props.type === 'create' && !props.noBatch);
    const dirty = useDialogDirty(() => props.visible, () => props.actionFunctions?.getDialogDraft?.());
    const submitting = ref(false);
    const pending = computed(() => submitting.value || !!props.confirmLoading);

    const computedTitle = computed<string>(() => {
      const {visible, type, title} = props;
      if (title) return title;
      if (!visible) return '';
      switch (type) {
        case 'create':
          return t('components.dialog.create');
        case 'edit':
          return t('components.dialog.edit');
        default:
          return t('components.dialog.dialog');
      }
    });

    const onClose = () => {
      const {actionFunctions} = props;
      actionFunctions?.onClose?.();

      sendEvent('click_create_edit_dialog_close');
    };

    const onConfirm = async () => {
      const {actionFunctions, tabName} = props;
      if (pending.value || props.busy || props.confirmDisabled || !actionFunctions?.onConfirm) return;
      submitting.value = true;
      try {
        await actionFunctions.onConfirm();
        sendEvent('click_create_edit_dialog_confirm', {tabName});
      } finally {
        submitting.value = false;
      }
    };

    const internalTabName = ref<CreateEditTabName>((props.tabName || 'single') as CreateEditTabName);
    const onTabChange = (tab: TabsPaneContext) => {
      const tabName = tab.paneName as CreateEditTabName;
      const {actionFunctions} = props;
      actionFunctions?.onTabChange?.(tabName);

      sendEvent('click_create_edit_dialog_tab_change', {tabName});
    };
    watch(() => props.tabName, () => {
      internalTabName.value = props.tabName as CreateEditTabName;
    });

    provide<CreateEditDialogActionFunctions | undefined>('action-functions', props.actionFunctions);
    provide<FormRuleItem[] | undefined>('form-rules', props.formRules);

    return {
      computedTitle,
      onClose,
      onConfirm,
      internalTabName,
      onTabChange,
      hasModeTabs,
      pending,
      dirty,
      t,
    };
  },
});
</script>

<style lang="scss">
.create-edit-dialog__batch {
  overflow-x: auto;
  .create-dialog-content-batch { min-width: 660px; }
}
.create-edit-dialog__single { min-width: 0; }
@media (max-width: 600px) {
  .create-edit-dialog__single .form {
    .form-item { flex-basis: 100% !important; margin-inline: 0 !important; min-width: 0; }
    .el-form-item { display: block; }
    .el-form-item__label { display: block; width: auto; text-align: left; padding: 0; }
    .el-form-item__content { display: block; width: 100% !important; margin-inline: 0 !important; min-width: 0; }
  }
}
</style>
