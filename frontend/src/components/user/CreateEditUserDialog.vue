<template>
  <cl-window-dialog
    :model-value="createEditDialogVisible"
    :title="title"
    :width="tabName === 'batch' && activeDialogKey === 'create' ? '920px' : '520px'"
    custom-class="user-editor-dialog"
    modal-class="user-editor-overlay"
   
   
    :busy="busy"
    :dirty="dirty"
    :before-close="closeDialog"
    @opened="focusForm"
  >
    <template #title><h2 ref="heading" class="user-dialog-title">{{ title }}</h2></template>
    <el-tabs v-if="activeDialogKey === 'create'" v-model="tabName" class="user-create-mode">
      <el-tab-pane :label="t('modernUi.userSingle')" name="single"><cl-user-form compact/></el-tab-pane>
      <el-tab-pane :label="t('modernUi.userBatch')" name="batch" lazy>
        <cl-create-dialog-content-batch :data="formList" :fields="batchFormFields"/>
      </el-tab-pane>
    </el-tabs>
    <cl-user-form v-else compact/>
    <p v-if="submitError" class="user-submit-error" role="alert">{{ t('modernUi.userSubmitFailed') }}</p>
    <template #footer="{dismiss}">
      <el-button :disabled="busy" @click="dismiss(closeDialog)">{{ t('common.actions.cancel') }}</el-button>
      <el-button type="primary" :disabled="confirmDisabled || busy" :loading="busy" @click="confirm">
        {{ activeDialogKey === 'create' ? t('modernUi.userCreate') : t('common.actions.save') }}
      </el-button>
    </template>
  </cl-window-dialog>
</template>

<script lang="ts">
import {computed, defineComponent, onMounted, onBeforeUnmount, provide, ref, watch} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import useUser from '@/components/user/user';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';

export default defineComponent({
  name: 'CreateEditUserDialog',
  setup() {
    const store = useStore();
    const user = useUser(store), {t} = useI18n();
    const dirty = useDialogDirty(() => user.createEditDialogVisible.value, () => user.actionFunctions.getDialogDraft?.());
    const submitting = ref(false), submitError = ref(false), busy = computed(() => submitting.value || user.confirmLoading.value);
    const heading = ref<HTMLElement>();
    const dialogElement = () => heading.value?.closest<HTMLElement>('[role="dialog"]');
    // Keep the existing single/batch validation and submission contract.
    provide('action-functions', user.actionFunctions);
    provide('form-rules', user.formRules);
    const tabName = computed({
      get: () => user.createEditDialogTabName.value,
      set: (value: CreateEditTabName) => user.actionFunctions.onTabChange(value),
    });
    const title = computed(() => t(user.activeDialogKey.value === 'edit'
      ? (user.isSelectiveForm.value ? 'modernUi.userEditBatchTitle' : 'modernUi.userEditTitle')
      : 'modernUi.userCreateTitle'));
    const closeDialog = () => {if (!busy.value) user.actionFunctions.onClose();};
    const confirm = async () => {
      if (busy.value || user.confirmDisabled.value) return;
      submitting.value = true; submitError.value = false;
      try {await user.actionFunctions.onConfirm();}
      catch {submitError.value = true;}
      finally {submitting.value = false;}
    };
    watch(user.createEditDialogVisible, open => {if (open) submitError.value = false;});
    const focusForm = () => {
      dialogElement()?.querySelector<HTMLInputElement>('input:not([disabled])')?.focus();
    };
    // Element Plus 1.3 also registers hidden table dialogs as focus traps. Own
    // Tab navigation while this panel is open, without patching other dialogs.
    const onDialogKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Tab' || !user.createEditDialogVisible.value) return;
      const dialog = dialogElement();
      if (!dialog?.contains(event.target as Node)) return;
      event.stopImmediatePropagation();
      const fields = Array.from(dialog.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), a[href], [tabindex="0"]')).filter(el => el.getClientRects().length);
      const first = fields[0], last = fields[fields.length - 1];
      if (event.shiftKey && document.activeElement === first) {last?.focus(); event.preventDefault();}
      else if (!event.shiftKey && document.activeElement === last) {first?.focus(); event.preventDefault();}
    };
    onMounted(() => document.addEventListener('keydown', onDialogKeyDown, true));
    onBeforeUnmount(() => document.removeEventListener('keydown', onDialogKeyDown, true));

    return {
      ...user, t, tabName, title, closeDialog, focusForm, busy, dirty, confirm, heading, submitError,
    };
  },
});
</script>

<style lang="scss">
// Teleport the overlay out of route/sidebar stacking contexts; center the panel,
// not its text. Restrict these rules to user dialogs, including narrow screens.
.el-overlay.user-editor-overlay .el-overlay-dialog {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}
.user-editor-overlay .el-dialog.user-editor-dialog {
  display: flex;
  flex-direction: column;
  margin: auto;
  max-width: 100%;
  max-height: calc(100vh - 48px);
  max-height: calc(100dvh - 48px);
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  overflow: hidden;
  .el-dialog__header {flex-shrink: 0; padding: 22px 24px 18px;}
  .user-dialog-title {margin: 0; padding-right: 28px; font-size: 20px; font-weight: 650; line-height: 1.4; color: #18181b;}
  .el-dialog__body {flex: 1; min-height: 0; overflow: auto; padding: 20px 24px 6px;}
  .el-dialog__footer {flex-shrink: 0; padding: 16px 24px; border-top: 1px solid #e5e7eb; background: #fafafa;}
  .el-tabs__header {margin-bottom: 22px;}
  .el-tabs__item {font-size: 13px; font-weight: 500;}
  .el-tabs__item.is-active {color: #18181b;}
  .el-tabs__active-bar {background: #18181b;}
  .el-tabs__nav-wrap::after {height: 1px; background: #e5e7eb;}
  .create-dialog-content-batch {min-width: 0; overflow-x: auto; padding-bottom: 14px;}
  .user-submit-error {padding: 10px 12px; margin: 0 0 16px; border: 1px solid #fed7aa; border-radius: 6px; background: #fff7ed; color: #9a3412; font-size: 12px; line-height: 1.7;}
}
@media (max-width: 600px) {
  .el-overlay.user-editor-overlay .el-overlay-dialog {padding: 12px;}
  .user-editor-overlay .el-dialog.user-editor-dialog {max-height: calc(100vh - 24px); max-height: calc(100dvh - 24px);}
  .user-editor-overlay .user-editor-dialog {
    .el-dialog__header {padding: 20px 18px 16px;}
    .el-dialog__body {padding: 16px 18px 2px;}
    .el-dialog__footer {padding: 14px 18px;}
  }
}
</style>
