<template>
  <cl-tag
    class-name="task-status"
    :key="data"
    :icon="data.icon"
    :label="data.label"
    :spinning="data.spinning"
    :type="data.type"
    :size="size"
    @click="$emit('click')"
  >
    <template #tooltip>
      <div>{{ data.tooltip }}</div>
      <div v-if="error" class="status-error">{{ error }}</div>
    </template>
  </cl-tag>
</template>

<script lang="ts">
import {computed, defineComponent, PropType} from 'vue';
import {
  TASK_STATUS_ABNORMAL,
  TASK_STATUS_CANCELLED,
  TASK_STATUS_ERROR,
  TASK_STATUS_FINISHED,
  TASK_STATUS_PENDING,
  TASK_STATUS_RUNNING
} from '@/constants/task';
import {useI18n} from 'vue-i18n';
import {useTaskPanelText} from '@/utils/taskPanelText';

export default defineComponent({
  name: 'TaskStatus',
  props: {
    stopping: Boolean,
    status: {
      type: String as PropType<TaskStatus>,
      required: false,
    },
    size: {
      type: String as PropType<BasicSize>,
      required: false,
      default: 'default',
    },
    error: {
      type: String,
      required: false,
    }
  },
  emits: ['click'],
  setup(props, {emit}) {
    // i18n
    const {t} = useI18n();
    const text=useTaskPanelText();

    const data = computed<TagData>(() => {
      const {status, error} = props;
      if (props.stopping) return {label: text.value.stopping, tooltip: text.value.stopHint, type: 'warning', icon: ['fa','spinner'], spinning: true};
      switch (status) {
        case TASK_STATUS_PENDING:
          return {
            label: text.value.pending,
            tooltip: t('components.task.status.tooltip.pending'),
            type: '',
            icon: ['fa', 'hourglass-start'],
            spinning: true,
          };
        case TASK_STATUS_RUNNING:
          return {
            label: t('components.task.status.label.running'),
            tooltip: t('components.task.status.tooltip.running'),
            type: 'primary',
            icon: ['fa', 'spinner'],
            spinning: true,
          };
        case TASK_STATUS_FINISHED:
          return {
            label: t('components.task.status.label.finished'),
            tooltip: t('components.task.status.tooltip.finished'),
            type: 'success',
            icon: ['fa', 'check'],
          };
        case TASK_STATUS_ERROR:
          return {
            label: t('components.task.status.label.error'),
            tooltip: t('components.task.status.tooltip.error'),
            type: 'danger',
            icon: ['fa', 'times'],
          };
        case TASK_STATUS_CANCELLED:
          return {
            label: t('components.task.status.label.cancelled'),
            tooltip: t('components.task.status.tooltip.cancelled'),
            type: 'info',
            icon: ['fa', 'ban'],
          };
        case TASK_STATUS_ABNORMAL:
          return {
            label: t('components.task.status.label.abnormal'),
            tooltip: t('components.task.status.tooltip.abnormal'),
            type: 'info',
            icon: ['fa', 'exclamation'],
          };
        default:
          return {
            label: t('components.task.status.label.unknown'),
            tooltip: t('components.task.status.tooltip.unknown'),
            type: 'info',
            icon: ['fa', 'question'],
          };
      }
    });

    return {
      data,
    };
  },
});
</script>

<style lang="scss" scoped>
.status-error {max-width:360px;max-height:160px;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere;color:#efa6a0;}
</style>
