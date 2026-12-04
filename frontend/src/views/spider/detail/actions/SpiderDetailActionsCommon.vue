<template>
  <cl-nav-action-group>
    <cl-nav-action-fa-icon :icon="['fa', 'tools']"/>
    <cl-nav-action-item>
      <cl-fa-icon-button :disabled="!canManage" :icon="['fa', 'play']" :tooltip="t('common.actions.run')" type="success" @click="onRun"/>
    </cl-nav-action-item>
    <!--TODO: implement-->
    <cl-nav-action-item v-if="false">
      <cl-fa-icon-button :disabled="!canManage" :icon="['fa', 'clone']" :tooltip="t('common.actions.clone')" type="info"/>
    </cl-nav-action-item>
    <!--TODO: implement-->
    <cl-nav-action-item v-if="false">
      <cl-fa-icon-button :disabled="!canManage" :icon="['far', 'star']" plain :tooltip="t('common.actions.bookmark')" type="warning"/>
    </cl-nav-action-item>
  </cl-nav-action-group>

  <!-- Dialogs (handled by store) -->
  <!-- Keep mounted so the shared dialog can finish its leave transition. -->
  <cl-run-spider-dialog/>
  <!-- ./Dialogs -->
</template>

<script lang="ts">
import {computed, defineComponent} from 'vue';
import {useStore} from 'vuex';
import {canManageResource} from '@/utils/ownership';
import useSpider from '@/components/spider/spider';
import {useI18n} from 'vue-i18n';
import {sendEvent} from '@/admin/umeng';

export default defineComponent({
  name: 'SpiderDetailActionsCommon',
  setup() {
    // i18n
    const {t} = useI18n();

    // store
    const ns = 'spider';
    const store = useStore();
const canManage=computed(()=>canManageResource(store,store.state.spider.form,'spider'));

    const onRun = () => {
      store.commit(`${ns}/showDialog`, 'run');

      sendEvent('click_spider_detail_actions_run');
    };

    return {
      canManage,
      ...useSpider(store),
      onRun,
      t,
    };
  },
});
</script>

<style lang="scss" scoped>

</style>
