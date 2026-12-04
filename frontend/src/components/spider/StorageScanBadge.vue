<template>
 <el-tooltip :content="badge.tooltip" placement="top">
  <el-tag :type="badge.type" size="small">{{badge.label}}</el-tag>
 </el-tooltip>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {storageBadge} from '@/utils/storage-scan';
const props=defineProps<{spider?: any}>();
const badge=computed(()=>storageBadge(props.spider));
</script>
