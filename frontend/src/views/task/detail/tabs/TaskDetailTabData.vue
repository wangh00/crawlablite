<template>
  <div class="task-detail-tab-data">
    <result-storage-notice v-if="storage" :key="form?._id" :target="`${storage.type} / ${storage.table}`" scope="task" :task-snapshot="!!form?.result_sink"/>
    <div v-if="storage && (storage.managed || form?.stat?.mysql_batches)" class="sink-info">
      <template v-if="storage.managed">
        <span>唯一字段：{{ storage.policy.unique_by?.join(', ') || '无' }}（同任务）</span>
        <span>普通索引：{{ storage.policy.index_fields?.join(', ') || '无' }}</span>
        <span>字段类型：{{ JSON.stringify(storage.policy.field_types || {}) }}</span>
      </template>
      <span v-if="form?.stat?.mysql_batches">SDK 提交 {{ form.stat.mysql_submitted }} · 新增 {{ form.stat.mysql_inserted }} · 跳过 {{ form.stat.mysql_skipped }}</span>
      <span>未确认批次以 SDK 异常为准，不自动重试。</span>
    </div>
    <cl-result-list
      :id="form?._id"
      scope="task"
      :filter="filter"
      :display-all-fields="displayAllFields"
      no-actions
      embedded
    />
  </div>
</template>
<script lang="ts">
import {computed, defineComponent, ref, watch} from 'vue';
import useRequest from '@/services/request';
import ResultStorageNotice from '@/components/spider/ResultStorageNotice.vue';
import {useStore} from 'vuex';
import useTask from "@/components/task/task";
import useTaskDetail from "@/views/task/detail/useTaskDetail";
import {FILTER_OP_EQUAL} from "@/constants";

export default defineComponent({
  name: 'TaskDetailTabOverview',
  components:{ResultStorageNotice},
  setup() {
    // store
    const store = useStore();
    const {
      task: state,
    } = store.state as RootStoreState;

    const {
      activeId,
    } = useTaskDetail();

    const storage = ref<any>(null);
    const {get} = useRequest();
    let requestSequence = 0;
    watch(activeId, async id => {
      const sequence = ++requestSequence; storage.value = null;
      if (!id) return;
      try {
        const res = await get<any, any>(`/tasks/${id}/result-policy`);
        if (sequence === requestSequence) storage.value = res.data;
      } catch { /* The data table handles connectivity errors separately. */ }
    }, {immediate: true});
    const filter = computed<FilterConditionData[]>(() => {
      return [
        {
          key: '_tid',
          op: FILTER_OP_EQUAL,
          value: activeId.value,
        },
      ];
    });

    const displayAllFields = computed<boolean>(() => state.dataDisplayAllFields);

    return {
      ...useTask(store),
      filter,
      storage,
      displayAllFields,
    };
  },
});
</script>
<style scoped>
.task-detail-tab-data>.result-storage-notice{margin:14px 16px}
.sink-info { display: flex; flex-wrap: wrap; gap: 8px 20px; padding: 12px 16px; font-size: 13px; color: var(--el-text-color-secondary); border-bottom: 1px solid var(--el-border-color-light); }
.task-detail-tab-data >>> .el-table {
  border: none;
}
</style>
