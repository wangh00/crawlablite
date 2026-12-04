<template>
  <cl-window-dialog
    :custom-class="className"
    :modal-class="modalClass"
    :before-close="onClose"
    :model-value="visible"
    :title="title || t('components.dialog.dialog')"
    :width="width"
    :z-index="zIndex"
    :busy="confirmLoading || busy"
    :dirty="dirty"
  >
    <slot/>
    <template v-if="$slots.title" #title><slot name="title"/></template>
    <template #footer="{dismiss}">
      <slot name="prefix"/>
      <cl-button
        id="cancel-btn"
        class-name="cancel-btn"
        plain
        type="info"
        :disabled="confirmLoading || busy"
        @click="dismiss(onClose)"
      >
        {{ showConfirm ? t('common.actions.cancel') : t('components.dialog.close') }}
      </cl-button>
      <cl-button
        v-if="showConfirm"
        id="confirm-btn"
        class-name="confirm-btn"
        :disabled="confirmDisabled || confirmLoading || busy"
        :loading="confirmLoading"
        type="primary"
        @click="onConfirm"
      >
        {{ confirmLabel || t('common.actions.confirm') }}
      </cl-button>
      <slot name="suffix"/>
    </template>
  </cl-window-dialog>
</template>

<script lang="ts">
import {defineComponent} from 'vue';
import {useI18n} from 'vue-i18n';

export default defineComponent({
  name: 'Dialog',
  props: {
    visible: {
      type: Boolean,
      required: false,
      default: false,
    },
    modalClass: {
      type: String,
    },
    title: {
      type: String,
      required: false,
    },
    width: {
      type: String,
      required: false,
    },
    zIndex: {
      type: Number,
      required: false,
    },
    confirmDisabled: {
      type: Boolean,
      default: false,
    },
    confirmLoading: {
      type: Boolean,
      default: false,
    },
    busy: Boolean,
    dirty: Boolean,
    confirmLabel: String,
    showConfirm: {type: Boolean, default: true},
    className: {
      type: String,
    },
  },
  emits: [
    'close',
    'confirm',
  ],
  setup(props: DialogProps, {emit}) {
    // i18n
    const {t} = useI18n();

    const onClose = () => {
      emit('close');
    };

    const onConfirm = () => {
      emit('confirm');
    };

    return {
      onClose,
      onConfirm,
      t,
    };
  },
});
</script>

<style lang="scss" scoped>

</style>
