<template>
  <div class="spider-detail-tab-data">
    <result-storage-notice :key="form?._id" :target="resultTarget" :annotation="form?.storage_annotation" :annotation-stale="form?.storage_annotation_stale || form?.storage_scan?.stale"/>
    <cl-result-list
      :id="form?._id"
      :key="`${form?._id}-${form?.data_source_id}-${form?.col_name}`"
      scope="spider"
      :display-all-fields="displayAllFields"
      no-actions
      embedded
    />
  </div>
</template>
<script lang="ts" setup>
import {computed} from 'vue';
import {useI18n} from 'vue-i18n';
import ResultStorageNotice from '@/components/spider/ResultStorageNotice.vue';
import {platformResultTarget} from '@/utils/runResults';
import {useStore} from 'vuex';
import useSpider from '@/components/spider/spider';

// store
const store = useStore();
const {
  spider: state,
} = store.state;

const displayAllFields = computed<boolean>(() => state.dataDisplayAllFields);

const {
  form,
} = useSpider(store);
const {t}=useI18n();
const resultTarget=computed(()=>platformResultTarget(form.value,store.state.ds.allList,store.state.dataCollection.allList,t));
</script>

<style scoped>
.spider-detail-tab-data>.result-storage-notice{margin:14px 16px}
.spider-detail-tab-data >>> .el-table {
  border: none;
}
</style>
