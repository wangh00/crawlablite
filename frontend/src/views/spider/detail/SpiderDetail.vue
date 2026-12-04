<template>
  <cl-detail-layout store-namespace="spider">
    <template #actions>
      <cl-spider-detail-actions-common/>
      <cl-nav-action-group class="spider-metadata-actions">
        <cl-nav-action-item class="spider-metadata-items">
          <StorageScanButton :spider="storageSpider" @updated="updateStorageMetadata"/>
          <SpiderCollaboratorsButton :spider="storageSpider" @updated="updateStorageMetadata"/>
        </cl-nav-action-item>
      </cl-nav-action-group>
      <cl-spider-detail-actions-files v-if="activeTabName === 'files'"/>
      <cl-spider-detail-actions-git v-if="activeTabName === 'git'"/>
      <cl-spider-detail-actions-data v-if="activeTabName === 'data'"/>
      <cl-spider-detail-actions-data-source v-if="activeTabName === 'data'"/>
      <slot name="actions-suffix"/>
    </template>
  </cl-detail-layout>

  <!-- Dialogs (handled by store) -->
  <cl-upload-spider-files-dialog/>
  <cl-result-dedup-fields-dialog/>
  <!-- ./Dialogs -->
</template>
<script lang="ts">
import {computed, defineComponent, onBeforeMount, onBeforeUnmount} from 'vue';
import StorageScanButton from '@/components/spider/StorageScanButton.vue';
import SpiderCollaboratorsButton from '@/components/spider/SpiderCollaboratorsButton.vue';
import {useStore} from 'vuex';
import useSpiderDetail from '@/views/spider/detail/useSpiderDetail';

export default defineComponent({
  name: 'SpiderDetail',
  components:{StorageScanButton,SpiderCollaboratorsButton},
  setup() {
    const ns = 'spider';
    const nsGit = 'git';
    const store = useStore();

    const {
      saveFile,
      saveGit,
    } = useSpiderDetail();

    onBeforeMount(async () => {
      await Promise.all([
        store.dispatch(`project/getAllList`),
      ]);

      store.commit(`${ns}/setAfterSave`, [
        saveFile,
        saveGit,
      ]);
    });

    onBeforeUnmount(() => {
      store.commit(`${ns}/resetGitData`);
      store.commit(`${nsGit}/resetForm`);
    });

    const storageSpider=computed(()=>store.state.spider.form);
    function updateStorageMetadata(fields:any){if(storageSpider.value)Object.assign(storageSpider.value,fields)}
    return {
      storageSpider,updateStorageMetadata,
      ...useSpiderDetail(),
    };
  },
});
</script>
<style scoped lang="scss">
.spider-metadata-items { gap: 8px; }
.spider-metadata-items :deep(.indicator),
.spider-metadata-items :deep(.sharing-indicator) { height: 32px; min-width: 32px; }
</style>
