<template>
  <cl-dialog
    :visible="dialogVisible"
    :title="dialogTitle"
    :show-confirm="false"
    @close="onClose"
  >
    <template #title><span class="el-dialog__title"><i :class="dialogIcon" aria-hidden="true"/> {{ dialogTitle }}</span></template>
    <p class="result-dialog-content" v-html="dialogContent"/>
  </cl-dialog>
</template>

<script lang="ts">
import {computed, defineComponent} from 'vue';
import {useStore} from 'vuex';
import {translate} from "@/utils";
import {getDataFieldIconClassNameByType} from "@/utils/dataFields";

const t = translate;

export default defineComponent({
  name: 'ResultCellDialog',
  setup(props: ResultCellDialogProps) {
    const ns = 'dataCollection';
    const store = useStore();
    const {
      dataCollection: state,
    } = store.state as RootStoreState;

    const dialogVisible = computed<boolean>(() => state.resultDialogVisible);
    const dialogContent = computed<string>(() => state.resultDialogContent);
    const dialogType = computed<DataFieldType>(() => state.resultDialogType);
    const dialogKey = computed<string>(() => state.resultDialogKey);

    const dialogIcon = computed(() => getDataFieldIconClassNameByType(dialogType.value));
    const dialogTitle = computed(() => `${dialogKey.value} (${t('components.result.types.' + dialogType.value)})`);

    const onClose = () => {
      store.commit(`${ns}/setResultDialogVisible`, false);
      store.commit(`${ns}/resetResultDialogContent`);
      store.commit(`${ns}/resetResultDialogType`);
      store.commit(`${ns}/resetResultDialogKey`);
    };

    return {
      dialogVisible,
      dialogContent,
      dialogType,
      dialogKey,
      dialogTitle,
      dialogIcon,
      onClose,
      t,
    };
  }
});
</script>

<style lang="scss" scoped>
.result-dialog-content {
  font-size: 14px;
  line-height: 1.6;
}
</style>
