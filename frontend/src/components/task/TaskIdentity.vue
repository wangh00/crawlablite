<template>
  <div class="task-identity-cell">
    <button type="button" class="task-identity-name" :title="name" @click="$emit('inspect',task)">{{ name }}</button>
    <div class="task-identity-meta">
      <router-link v-if="task.node_id" class="task-identity-node" :to="`/nodes/${task.node_id}`" :title="text.node+'：'+node" :aria-label="text.node+'：'+node">{{ node }}</router-link>
      <span v-else class="task-identity-node" :title="text.node+'：'+node">{{ node }}</span>
      <template v-if="task._id"><span class="meta-separator" aria-hidden="true">·</span><code :title="text.taskId+'：'+task._id">#{{ task._id.slice(-6) }}</code></template>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useTaskPanelText } from '@/utils/taskPanelText';
const props = defineProps<{
    task: Task;
    spiderName?: string;
    nodeName?: string;
}>();
defineEmits(['inspect']);
const text = useTaskPanelText();
const name = computed(() => props.task.spider?.name || props.spiderName || props.task.spider_name || text.value.title);
const node = computed(() => props.nodeName || props.task.node_name || (props.task.node_id ? '#' + props.task.node_id.slice(-6) : text.value.unassigned));
</script>
<style scoped>
.task-identity-cell{display:flex;flex-direction:column;gap:6px;min-width:0;max-width:100%;line-height:1.4}
.task-identity-name{display:block;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;border:0;background:none;padding:0;font:inherit;font-size:12px;text-align:left;color:var(--cl-primary-color,#2f6b50);cursor:pointer}
.task-identity-meta{display:flex;align-items:center;gap:5px;min-width:0;max-width:100%;color:var(--cl-info-medium-color,#70766f);font-size:10px}
.task-identity-node{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:inherit;text-decoration:none}
a.task-identity-node:hover{text-decoration:underline;color:var(--cl-primary-color,#2f6b50)}
.task-identity-meta code{flex-shrink:0;color:#8a958b;font:10px Consolas,monospace}.meta-separator{color:#a4ada4}
.task-identity-name:focus-visible,.task-identity-node:focus-visible{outline:2px solid #6b947e;outline-offset:2px;border-radius:2px}
@media(max-width:600px){.task-identity-name{font-size:13px;font-weight:500}}
</style>
