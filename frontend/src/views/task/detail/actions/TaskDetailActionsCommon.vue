<template><cl-nav-action-group class="task-detail-actions-common"><TaskRowActions v-if="state.form._id" :task="state.form" detail :show-delete="showDelete"/></cl-nav-action-group></template>
<script setup lang="ts">
import { useStore } from 'vuex';
import TaskRowActions from '@/components/task/TaskRowActions.vue';
withDefaults(defineProps<{showDelete?: boolean}>(), {showDelete: false});
const state = useStore<RootStoreState>().state.task;
</script>
<style scoped>.task-detail-actions-common{padding:0 12px}</style>
