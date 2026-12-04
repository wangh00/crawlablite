<template>
  <section class="spider-list-page" :class="{embedded}">
    <header v-if="!embedded" class="modern-list-heading">
      <div><h1>{{ t('router.menuItems.spiders') }}<span class="heading-count">{{ tableTotal }}</span></h1></div>
      <cl-nav-action-button v-if="!noActions && createAction" v-auth="ACTION_ADD" class="modern-new-spider" :id="createAction.id" :class-name="createAction.className" :button-type="createAction.buttonType" :icon="createAction.icon" :label="createAction.label" :tooltip="createAction.tooltip" :type="createAction.type" @click="createAction.onClick"/>
    </header>
  <cl-list-layout
    class="spider-list"
    :action-functions="actionFunctions"
    :nav-actions="embedded ? navActions : filterActions"
    :table-pagination="tablePagination"
    :table-columns="tableColumns"
    :table-fit="true"
    :table-data="tableData"
    :table-total="tableTotal"
    :table-filter="tableListFilter"
    :table-sort="tableListSort"
    :table-actions-prefix="tableActionsPrefix"
    :selectable-function="canManage"
    :no-actions="noActions"
    :embedded="embedded"
  >
    <template #nav-actions-extra>
      <div class="spider-management-filter">
        <label for="spider-management-scope">{{ t('modernUi.spiderManagementScope') }}</label>
        <el-select id="spider-management-scope" :model-value="managementScope"
                   :aria-label="t('modernUi.spiderManagementScope')" @change="changeManagementScope">
          <el-option value="all" :label="t('common.mode.all')"/>
          <el-option value="managed" :label="t('modernUi.spiderManaged')"/>
          <el-option value="unmanaged" :label="t('modernUi.spiderUnmanaged')"/>
        </el-select>
      </div>
    </template>
    <template #extra>
      <!-- Dialogs (handled by store) -->
      <cl-create-edit-spider-dialog/>
      <cl-run-spider-dialog/>
      <cl-upload-spider-files-dialog/>
      <!-- ./Dialogs -->
    </template>
  </cl-list-layout>
  </section>
</template>

<script lang="ts">
import {computed, defineComponent} from 'vue';
import {useI18n} from 'vue-i18n';
import {ACTION_ADD} from '@/constants/action';
import useSpiderList from '@/views/spider/list/useSpiderList';

export default defineComponent({
  name: 'SpiderList',
  props: {
    noActions: {
      type: Boolean,
      required: false
    },
    embedded: {
      type: Boolean,
      required: false
    }
  },
  setup() {
    const {t} = useI18n();
    const {
      navActions,
      tableColumns,
      tableData,
      tableTotal,
      tablePagination,
      tableListFilter,
      tableListSort,
      actionFunctions,
      tableActionsPrefix,
      activeDialogKey,
      canManage, managementScope, changeManagementScope,
    } = useSpiderList();

    const filterActions = computed(() => navActions.value.filter(group => group.name !== 'common'));
    const createAction = computed(() => navActions.value.find(group => group.name === 'common')?.children?.find(item => item.action === ACTION_ADD));
    return {
      t, ACTION_ADD, filterActions, createAction,
      canManage, managementScope, changeManagementScope,
      navActions,
      tableColumns,
      tableData,
      tableTotal,
      tablePagination,
      tableListFilter,
      tableListSort,
      actionFunctions,
      tableActionsPrefix,
      activeDialogKey,
    };
  },
});
</script>

<style lang="scss" scoped>
.spider-management-filter {display:flex;align-items:center;gap:10px;font-size:13px;color:var(--ui-secondary);white-space:nowrap;}
.spider-management-filter .el-select {width:168px;}
.spider-list :deep(.spider-manage-dot) {display:inline-block;width:8px;height:8px;border-radius:50%;flex-shrink:0;background:#9ca3af;box-shadow:0 0 0 3px rgba(156,163,175,.08);}
.spider-list :deep(.spider-manage-dot.is-manageable) {background:#22c55e;box-shadow:0 0 0 3px rgba(34,197,94,.12),0 0 7px rgba(34,197,94,.2);}
.spider-list :deep(.spider-catalog-name) {font-weight:600;color:var(--ui-text);}
.spider-list {
  .nav-actions {
    border-bottom: none;
  }

  .content {
    background-color: var(--cl-container-white-bg);
  }
}
</style>
