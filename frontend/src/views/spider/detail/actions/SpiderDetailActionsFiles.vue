<template>
  <cl-nav-action-group>
    <cl-nav-action-fa-icon
      :icon="['fa', 'laptop-code']"
      :tooltip="t('components.spider.actions.files.tooltip.fileEditorActions')"
    />
    <cl-nav-action-item>
      <cl-fa-icon-button
        :disabled="filesBusy || !canManage"
        :icon="['fa', 'upload']"
        :tooltip="t('components.spider.actions.files.tooltip.uploadFiles')"
        type="primary"
        id="upload-btn"
        class-name="upload-btn"
        @click="onClickUpload"
      />
      <cl-fa-icon-button
        :spin="exportLoading"
        :disabled="exportLoading || filesBusy"
        :icon="['fa', exportLoading ? 'spinner' : 'download']"
        :tooltip="t('components.spider.actions.files.tooltip.export')"
        type="success"
        id="export-btn"
        class-name="export-btn"
        @click="onClickExport"
      />
      <cl-fa-icon-button
        :icon="['fa', 'cog']"
        :tooltip="t('components.spider.actions.files.tooltip.fileEditorSettings')"
        type="info"
        id="open-settings-btn"
        class-name="open-settings-btn"
        @click="onOpenFilesSettings"
      />
      <SpiderClearFilesButton :spider="spider" :disabled="filesBusy" :export-loading="exportLoading" @export="onClickExport" @busy-change="onClearBusy" @cleared="onFilesCleared"/>
	  <SpiderLocalSync :spider="spider" :disabled="filesBusy || !canManage" @updated="onFilesCleared"/>
    </cl-nav-action-item>
  </cl-nav-action-group>
</template>

<script lang="ts">
import {computed, defineComponent, onBeforeUnmount, ref} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import {sendEvent} from '@/admin/umeng';
import useSpiderDetail from "@/views/spider/detail/useSpiderDetail";
import {downloadData} from "@/utils";
import SpiderClearFilesButton from '@/components/spider/SpiderClearFilesButton.vue';
import SpiderLocalSync from '@/components/spider/SpiderLocalSync.vue';
import {canManageResource} from '@/utils/ownership';

export default defineComponent({
  name: 'SpiderDetailActionsFiles',
  components: {SpiderClearFilesButton,SpiderLocalSync},
  setup() {
    // i18n
    const {t} = useI18n();

    // store
    const ns = 'spider';
    const store = useStore();
    const spider=computed(()=>store.state.spider.form);
    const filesBusy=computed(()=>store.state.spider.fileClearing);
    const canManage=computed(()=>canManageResource(store,spider.value,'spider'));

    const {
      activeId,
    } = useSpiderDetail();

    const onClickUpload = () => {
      if(filesBusy.value || !canManage.value)return;
      store.commit(`spider/showDialog`, 'uploadFiles');

      sendEvent('click_spider_detail_actions_upload');
    };

    const onOpenFilesSettings = () => {
      store.commit(`file/setEditorSettingsDialogVisible`, true);

      sendEvent('click_spider_detail_actions_files_settings');
    };

    const exportLoading = ref(false);
    const onClickExport = async () => {
      if(exportLoading.value || filesBusy.value)return;
      exportLoading.value = true;
      try {
        const dataDownload = await store.dispatch(`${ns}/exportFiles`, {id: activeId.value})
        downloadData(dataDownload, `${activeId.value}.zip`, 'zip');
      } finally {
        exportLoading.value = false;
      }
      sendEvent('click_spider_detail_actions_files_export');
    };

    function onClearBusy(busy:boolean,id:string){if(id===activeId.value)store.commit('spider/setFileClearing',busy)}
    async function onFilesCleared(id:string){
      if(id!==activeId.value)return;
      store.commit('spider/resetProjectFiles');
      const form=store.state.spider.form;
      if(form?.storage_scan)form.storage_scan={...form.storage_scan,stale:true};
      if(['self_managed','not_self_managed'].includes(form?.storage_annotation))form.storage_annotation_stale=true;
      try{await store.dispatch('spider/listDir',{id,path:'/'});}catch{/* The emptied editor stays empty if refresh fails. */}
    }
    onBeforeUnmount(()=>store.commit('spider/setFileClearing',false));

    return {
      spider,filesBusy,canManage,onClearBusy,onFilesCleared,
      onClickUpload,
      onOpenFilesSettings,
      exportLoading,
      onClickExport,
      t,
    };
  },
});
</script>

<style lang="scss" scoped>

</style>
