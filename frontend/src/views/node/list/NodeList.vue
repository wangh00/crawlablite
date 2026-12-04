<template>
  <cl-list-layout
    class="node-list"
    :action-functions="actionFunctions"
    :nav-actions="navActions"
    :table-pagination="tablePagination"
    :table-columns="tableColumns"
    :table-data="tableData"
    :table-total="tableTotal"
    :visible-buttons="visibleButtons"
  >
    <template #nav-actions-prefix>
      <cl-nav-action-group>
        <cl-nav-action-item>
          <node-visibility-control
            :show-history="showOfflineNodes"
            :status="statusSelection"
            @visibility-change="onNodeVisibilityChange"
            @status-change="onNodeStatusChange"
          />
        </cl-nav-action-item>
      </cl-nav-action-group>
    </template>
    <template #extra>
      <!-- Dialogs (handled by store) -->
      <cl-create-edit-node-dialog/>
      <!-- ./Dialogs -->
    </template>
  </cl-list-layout>
</template>

<script lang="ts">
import {defineComponent} from 'vue';
import useNodeList from '@/views/node/list/useNodeList';
import NodeVisibilityControl from '@/components/node/NodeVisibilityControl.vue';

export default defineComponent({
  name: 'NodeList',
  components: {NodeVisibilityControl},
  setup() {
    return {
      ...useNodeList(),
    };
  }
});
</script>

<style lang="scss" scoped>

</style>
