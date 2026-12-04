<template>
  <article class="collection-node" :class="[node.kind, {selected, ancestor, matched}]" :data-node-id="node.id" :style="{left:node.x+'px',top:node.y+'px',width:node.width+'px',height:node.height+'px'}" @click="selectBackground">
    <template v-if="node.kind==='more'">
      <UiIcon name="list-todo" :size="24"/>
      <span>{{ node.branch?.rows.length }} / {{ node.branch?.total }} {{ text.countTasks }}</span>
      <button v-if="(node.branch?.size||0)<MAX_TASKS" type="button" class="more-tasks" :disabled="node.branch?.loading" @click="$emit('more',node.spider?._id)">{{ node.branch?.loading?text.loading:text.moreTasks }}</button>
      <router-link v-else :to="`/spiders/${node.spider?._id}/tasks`">{{ text.allTasks }} <UiIcon name="external-link" :size="12"/></router-link>
      <small v-if="node.branch?.error" role="alert">{{ text.readFailed }}</small>
    </template>
    <template v-else>
      <div class="node-heading">
        <button type="button" class="node-grip" data-node-drag :aria-label="text.drag+' · '+node.title" :title="text.moveOnly" @keydown="moveKey"><UiIcon name="grip" :size="17"/></button>
        <button type="button" class="node-select" :aria-pressed="selected" :title="node.title" @click="$emit('select',node.id)"><UiIcon :name="icon" :size="21"/><strong>{{ node.kind==='task'?text.task+' ':'' }}{{ node.title }}</strong></button>
        <span class="node-type">{{ typeLabel }}</span>
        <button v-if="node.kind!=='task'&&!catalogOnly" class="node-toggle" type="button" :aria-label="toggleLabel+' · '+node.title" :title="toggleLabel" :aria-expanded="node.expanded" @click="$emit('toggle',node.id)"><UiIcon :name="node.expanded?'chevron-down':'chevron-right'" :size="15"/></button>
      </div>
      <div v-if="node.kind==='project'||node.kind==='independent'" class="node-root-count"><span v-if="partial">{{ text.loadedSpiders }} </span>{{ node.count }} {{ text.countSpiders }}</div>
      <template v-else-if="node.kind==='spider'">
        <div class="node-command" :title="catalogOnly?text.catalogOnly:node.spider?.cmd">{{ catalogOnly?text.catalogOnly:node.spider?.cmd || '—' }}</div>
        <div class="node-branch-state">
          <span v-if="catalogOnly">{{ text.managerOnly }}</span>
          <button v-else-if="node.branch?.error" type="button" class="read-retry" @click="$emit('retry',node.spider?._id)">{{ text.readFailed }}</button>
          <span v-else-if="node.branch?.loading&&!node.branch?.loaded">{{ text.loading }}</span>
          <span v-else-if="node.branch?.loaded">{{ node.branch.total?text.recent+' '+node.branch.rows.length+' / '+node.branch.total+' '+text.countTasks:text.noTasks }}</span>
          <span v-else>{{ text.expandTasks }}</span>
          <span v-if="active" class="node-live"><i/>{{ text.running }}</span>
        </div>
      </template>
      <template v-else-if="node.task">
        <div class="node-task-state" :class="node.task.status"><span><i/>{{ statusLabel }}</span></div>
        <TaskProgress :task="node.task" compact/>
        <div class="node-task-meta"><span :title="node.task.node_name||node.task.node_id">{{ node.task.node_name || node.task.node_id?.slice(-6) || '—' }}</span><span>{{ shortDuration(taskDuration(node.task,now)) }}</span></div>
      </template>
      <div v-if="selected" class="node-actions" @pointerdown.stop @click.stop><slot name="actions" :node="node"/></div>
    </template>
  </article>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import UiIcon from '@/components/icon/UiIcon.vue';
import TaskProgress from '@/components/task/TaskProgress.vue';
import {GraphNode} from '@/utils/collectionGraph';
import {MAX_TASKS} from '@/services/collectionView';
import {useCollectionViewText} from '@/utils/collectionViewText';
import {taskActive, taskStopping, taskDuration, shortDuration} from '@/utils/taskProgress';
import {useTaskClock} from '@/utils/visiblePoll';
const props = defineProps<{node: GraphNode; selected: boolean; ancestor: boolean; matched: boolean; partial: boolean}>();
const emit = defineEmits(['select','toggle','more','retry','move']);
const text = useCollectionViewText(), now = useTaskClock();
const catalogOnly = computed(() => props.node.spider?.can_manage === false);
const icon = computed(() => ({project: 'folder', independent: 'layers', spider: 'bot', task: 'file-text', more: 'list-todo'})[props.node.kind]);
const typeLabel = computed(() => ({project: text.value.project, independent: text.value.group, spider: text.value.spider, task: text.value.task, more: ''})[props.node.kind]);
const toggleLabel = computed(() => props.node.kind==='spider'
  ? (props.node.expanded?text.value.collapseTasks:text.value.expandTasks)
  : (props.node.expanded?text.value.collapseSpiders:text.value.expandSpiders));
const active = computed(() => props.node.branch?.rows.some(task => task.status==='running'));
const statusLabel = computed(() => taskStopping(props.node.task) || taskActive(props.node.task)&&!['running','pending'].includes(props.node.task?.status||'') ? text.value.stopping : (text.value as any)[props.node.task?.status||'unknown'] || text.value.unknown);
const selectBackground = (e: MouseEvent) => {if (!(e.target as HTMLElement).closest('button,a,input')) emit('select',props.node.id);};
const moveKey = (e: KeyboardEvent) => {
  const delta = ({ArrowLeft: [-1,0], ArrowRight: [1,0], ArrowUp: [0,-1], ArrowDown: [0,1]} as Record<string, number[]>)[e.key];
  if (!delta) return; e.preventDefault(); e.stopPropagation();
  const step = e.shiftKey ? 40 : 10; emit('move',props.node.id,{x:props.node.x+delta[0]*step,y:props.node.y+delta[1]*step});
};
</script>
<style scoped lang="scss">
.collection-node{position:absolute;box-sizing:border-box;display:flex;flex-direction:column;padding:15px 14px 12px;border:1px solid var(--graph-node-border);border-radius:10px;background:var(--ui-panel);color:var(--ui-text);box-shadow:0 3px 12px #00000008;cursor:default;user-select:none;transition:border-color .16s,box-shadow .16s}
.collection-node.selected,.collection-node.ancestor{border-color:var(--ui-accent)}
.collection-node.selected{z-index:4;box-shadow:0 0 0 1px var(--ui-accent),0 6px 22px #00000012;background:var(--graph-selected)}
.collection-node.matched:not(.selected){outline:2px solid var(--ui-accent);outline-offset:3px}
.node-heading{display:flex;align-items:center;gap:6px;min-width:0;height:25px;flex-shrink:0}
.node-heading button{font:inherit;line-height:1.3;display:inline-flex;align-items:center;padding:0;border:0;cursor:pointer}
.node-grip{width:13px;flex-shrink:0;cursor:grab!important;opacity:.65}
.node-grip:active{cursor:grabbing!important}
.node-select{min-width:0;gap:8px;flex:1;text-align:left;--cl-action-ink:var(--ui-text);--cl-action-bg:transparent}
.node-select:hover,.node-select[aria-pressed=true]{--cl-action-ink:var(--ui-text);--cl-action-bg:transparent}
.node-select strong{font-weight:650;font-size:17px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.project .node-select strong,.independent .node-select strong{font-size:19px}
.node-select .ui-icon{color:var(--ui-secondary)}.spider .node-select .ui-icon{color:#73a9dd}
.node-type{font-size:11px;white-space:nowrap;border-radius:10px;background:var(--ui-raised);color:var(--ui-muted);padding:2px 7px;line-height:1.3;flex-shrink:0}
.project .node-type{color:var(--ui-accent);background:var(--graph-green-soft)}
.node-heading .node-toggle{border:1px solid var(--graph-node-border);border-radius:5px;justify-content:center;width:21px;height:21px;flex-shrink:0}
.node-root-count,.node-command{font-size:14px;margin:10px 0 0 28px;color:var(--ui-secondary);line-height:1.4;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.node-command{font-family:var(--cl-code-font,Consolas,monospace);font-size:13px}
.node-branch-state{display:flex;align-items:center;justify-content:space-between;gap:6px;margin:8px 0 0 28px;font-size:11px;color:var(--ui-muted);white-space:nowrap}
.node-live{color:var(--ui-accent);display:inline-flex;align-items:center;gap:4px}
.node-live i,.node-task-state i{width:7px;height:7px;display:inline-block;border-radius:50%;background:currentColor}
.node-task-state{display:flex;align-items:center;justify-content:space-between;margin:10px 0 5px;font-size:14px;color:var(--ui-muted)}
.node-task-state span{display:inline-flex;align-items:center;gap:7px}
.node-task-state.running,.node-task-state.finished{color:var(--ui-accent)}
.node-task-state.error,.node-task-state.abnormal{color:#e47e79}
.node-task-state.pending{color:#c39136}
.node-task-meta{display:flex;gap:8px;justify-content:space-between;margin-top:auto;color:var(--ui-muted);font-size:12px;font-variant-numeric:tabular-nums}
.node-task-meta span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.node-actions{position:absolute;top:calc(100% + 11px);left:0;display:flex;align-items:center;flex-wrap:wrap;gap:7px;min-width:100%;max-width:400px;width:max-content;box-sizing:border-box;padding:7px;border:1px solid var(--graph-node-border);border-radius:8px;background:var(--ui-panel);box-shadow:0 6px 18px #00000012;cursor:default}
.node-actions:empty{display:none}
.more{align-items:center;justify-content:center;gap:12px;background:var(--ui-page);border-style:dashed;color:var(--ui-muted);font-size:12px}
.more button,.read-retry{padding:4px 7px;border:0;border-radius:4px;font:inherit;cursor:pointer;--cl-action-ink:var(--ui-accent)}
.more a{color:var(--ui-accent);display:flex;gap:4px;align-items:center}.more small{font-size:10px;color:#d6786f}
.node-branch-state .read-retry{font-size:10px;padding:0;--cl-action-ink:#d6786f;white-space:normal;text-align:left}
.task :deep(.task-progress),.task :deep(.phase-name){font-size:12px}.task :deep(.phase-line){margin-bottom:3px}.task :deep(.phase-line strong){font-size:17px}.task :deep(.progress-meta){font-size:12px}
@media(prefers-reduced-motion:reduce){.collection-node{transition:none}}
</style>
