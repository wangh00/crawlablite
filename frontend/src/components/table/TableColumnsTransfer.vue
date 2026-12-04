<template>
  <cl-window-dialog
    :before-close="onClose"
    :model-value="visible"
    :dirty="dirty"
    width="720px"
    :title="t('components.table.columnsTransfer.title')">
    <div class="table-columns-transfer-content">
      <cl-transfer
        :data="computedData"
        :titles="[
          t('components.table.columnsTransfer.titles.left'),
          t('components.table.columnsTransfer.titles.right')
        ]"
        :value="internalSelectedColumnKeys"
        @change="onChange"
      />
    </div>
    <template #footer="{dismiss}">
      <cl-button plain type="info" @click="dismiss(onClose)">
        {{ t('common.actions.cancel') }}
      </cl-button>
      <cl-button @click="onConfirm">
        {{ t('common.actions.confirm') }}
      </cl-button>
    </template>
  </cl-window-dialog>
</template>

<script lang="ts">
import {computed, defineComponent, ref, watch} from 'vue';
import {DataItem} from 'element-plus';
import {useI18n} from 'vue-i18n';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';

export default defineComponent({
  name: 'TableColumnsTransfer',
  props: {
    visible: {
      type: Boolean,
      default: false,
    },
    columns: {
      type: Array,
      default: () => {
        return [];
      },
    },
    selectedColumnKeys: {
      type: Array,
      default: () => {
        return [];
      }
    },
  },
  emits: [
    'close',
    'change',
    'sort',
    'confirm',
  ],
  setup(props, {emit}) {
    // i18n
    const {t} = useI18n();

    const internalSelectedColumnKeys = ref<string[]>([]);

    const computedData = computed<DataItem[]>(() => {
      const {columns} = props as TableColumnsTransferProps;
      return columns.map(d => {
        const {key, label, disableTransfer} = d;
        return {
          key,
          label,
          disabled: disableTransfer || false,
        };
      });
    });

    const onClose = () => {
      emit('close');
    };

    const onChange = (value: string[]) => {
      internalSelectedColumnKeys.value = value;
    };

    const onConfirm = () => {
      emit('confirm', internalSelectedColumnKeys.value);
      emit('close');
    };

    watch(() => props.visible, open => {
      if (open) internalSelectedColumnKeys.value = [...(props.selectedColumnKeys || [])] as string[];
    }, {immediate: true});
    const dirty = useDialogDirty(() => props.visible, () => internalSelectedColumnKeys.value);

    return {
      internalSelectedColumnKeys,
      computedData,
      onClose,
      onChange,
      onConfirm,
      dirty,
      t,
    };
  },
});
</script>

<style lang="scss" scoped>
.table-columns-transfer-content {
  display: flex;
  justify-content: center;
  :deep(.transfer) { min-height: 0; min-width: 0; }
  :deep(.transfer-panel) { min-width: 0; }
  :deep(.check-list), :deep(.empty-wrapper) { height: clamp(112px, 35dvh, 280px); }
}
@media (max-width: 620px) {
  .table-columns-transfer-content {
    :deep(.transfer) { gap: 5px; }
    :deep(.transfer-panel) { padding-inline: 6px; }
    :deep(.transfer-panel-header) { flex-wrap: wrap; }
    :deep(.actions) { flex-direction: column; gap: 8px; }
    :deep(.actions .el-button) { margin: 0; padding-inline: 6px; }
    :deep(.check-item .el-checkbox) { max-width: 100%; }
    :deep(.el-checkbox__label) { padding-left: 5px; white-space: normal; overflow-wrap: anywhere; }
  }
}
</style>
