<template>
  <cl-window-dialog
    :model-value="createEditDialogVisible"
    :title="title"
    :width="tabName === 'batch' && activeDialogKey === 'create' ? '920px' : '520px'"
    custom-class="project-editor-dialog"
    modal-class="project-editor-overlay"
   
   
    :busy="busy"
    :dirty="dirty"
    :before-close="closeDialog"
    @opened="focusForm"
  >
    <template #title><h2 ref="heading" class="project-dialog-title">{{ title }}</h2></template>
    <el-tabs v-if="activeDialogKey === 'create'" v-model="tabName" class="project-create-mode">
      <el-tab-pane :label="t('modernUi.projectSingle')" name="single" :disabled="busy"><cl-project-form compact/></el-tab-pane>
      <el-tab-pane :label="t('modernUi.projectBatch')" name="batch" :disabled="busy" lazy>
        <cl-create-dialog-content-batch :data="formList" :fields="batchFormFields"/>
      </el-tab-pane>
    </el-tabs>
    <cl-project-form v-else compact/>
    <p v-if="submitError" class="project-submit-error" role="alert">{{ t('modernUi.projectSubmitFailed') }}</p>
    <template #footer="{dismiss}">
      <el-button :disabled="busy" @click="dismiss(closeDialog)">{{ t('common.actions.cancel') }}</el-button>
      <el-button type="primary" :disabled="confirmDisabled || busy" :loading="busy" @click="confirm">
        {{ activeDialogKey === 'create' ? t('modernUi.projectCreate') : t('common.actions.save') }}
      </el-button>
    </template>
  </cl-window-dialog>
</template>

<script lang="ts">
import {computed, defineComponent, onBeforeUnmount, onMounted, provide, ref, watch} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import useProject from '@/components/project/project';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';

export default defineComponent({
  name: 'CreateEditProjectDialog',
  setup() {
    const store = useStore();
    const project = useProject(store), {t} = useI18n();
    const dirty = useDialogDirty(() => project.createEditDialogVisible.value, () => project.actionFunctions.getDialogDraft?.());
    const submitting = ref(false), submitError = ref(false);
    const busy = computed(() => submitting.value || project.confirmLoading.value);
    const heading = ref<HTMLElement>();
    const dialogElement = () => heading.value?.closest<HTMLElement>('[role="dialog"]');
    // Preserve the existing validation, batch editing and persistence contracts.
    provide('action-functions', project.actionFunctions);
    provide('form-rules', project.formRules);
    const tabName = computed({
      get: () => project.createEditDialogTabName.value,
      set: (value: CreateEditTabName) => {if (!busy.value) project.actionFunctions.onTabChange(value);},
    });
    const title = computed(() => t(project.activeDialogKey.value === 'edit'
      ? (project.isSelectiveForm.value ? 'modernUi.projectEditBatchTitle' : 'modernUi.projectEditTitle')
      : 'modernUi.projectCreateTitle'));
    const closeDialog = () => {if (!busy.value) project.actionFunctions.onClose();};
    const confirm = async () => {
      if (busy.value || project.confirmDisabled.value) return;
      submitting.value = true; submitError.value = false;
      try {await project.actionFunctions.onConfirm();}
      catch {submitError.value = true;}
      finally {submitting.value = false;}
    };
    watch(project.createEditDialogVisible, open => {if (open) submitError.value = false;});
    const focusForm = () => dialogElement()?.querySelector<HTMLInputElement>('input:not([disabled]),textarea:not([disabled])')?.focus();
    // Old Element Plus also traps hidden dialogs; keep Tab inside the visible editor.
    const onDialogKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Tab' || !project.createEditDialogVisible.value) return;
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
      ...project, t, tabName, title, closeDialog, focusForm, busy, dirty, confirm, heading, submitError,
    };
  },
});
</script>

<style lang="scss">
.el-overlay.project-editor-overlay .el-overlay-dialog {display:flex;align-items:center;justify-content:center;padding:24px;}
.project-editor-overlay .el-dialog.project-editor-dialog {
  display:flex;flex-direction:column;margin:auto;max-width:100%;max-height:calc(100vh - 48px);max-height:calc(100dvh - 48px);
  background:var(--ui-panel);color:var(--ui-text);border:1px solid var(--ui-border);border-radius:12px;overflow:hidden;
  .el-dialog__header {flex-shrink:0;padding:22px 24px 18px;}
  .project-dialog-title {margin:0;padding-right:28px;font:650 20px/1.4 var(--cl-ui-font);color:var(--ui-text);}
  .el-dialog__body {flex:1;min-height:0;overflow:auto;padding:0 24px 6px;}
  .el-dialog__footer {flex-shrink:0;padding:16px 24px;border-top:1px solid var(--ui-border);background:var(--ui-panel);}
  .el-dialog__footer .el-button + .el-button {margin-left:8px;}
  .el-tabs__header {margin:0 0 22px;}
  .el-tabs__item {font-size:13px;font-weight:500;color:var(--ui-muted);}
  .el-tabs__item.is-active {color:var(--ui-text);}
  .el-tabs__active-bar {background:var(--ui-text);}
  .el-tabs__nav-wrap::after {height:1px;background:var(--ui-border);}
  .create-dialog-content-batch {min-width:0;overflow-x:auto;padding-bottom:14px;}
  .project-submit-error {margin:0 0 16px;padding:10px 12px;border-radius:6px;background:var(--ui-raised);color:var(--ui-text);font-size:12px;line-height:1.7;}
}
@media(max-width:600px){
  .el-overlay.project-editor-overlay .el-overlay-dialog {padding:12px;}
  .project-editor-overlay .el-dialog.project-editor-dialog {max-height:calc(100vh - 24px);max-height:calc(100dvh - 24px);}
  .project-editor-overlay .project-editor-dialog {
    .el-dialog__header {padding:20px 18px 16px;}
    .el-dialog__body {padding:0 18px 2px;}
    .el-dialog__footer {padding:14px 18px;}
  }
}
</style>
