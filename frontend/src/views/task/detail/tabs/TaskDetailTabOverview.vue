<template>
 <section v-if="task._id" class="task-overview">
  <div><h3>{{ text.config }}</h3><dl><dt>{{ text.command }}</dt><dd><code>{{ task.cmd || '—' }}</code></dd><dt>{{ text.arguments }}</dt><dd><code>{{ task.use_args?JSON.stringify(task.args||[]):task.param||text.noArgs }}</code></dd><dt>{{ t('components.task.form.mode') }}</dt><dd>{{ modeOptionsDict.get(task.mode)?.label || task.mode || '—' }}</dd><dt>{{ text.priority }}</dt><dd><cl-task-priority :priority="task.priority"/></dd><dt>{{ text.timeout }}</dt><dd>{{ task.timeout_seconds?task.timeout_seconds+'s':text.noTimeout }}</dd><dt>{{ text.taskId }}</dt><dd><code>{{ task._id }}</code></dd><dt>{{ t('components.task.form.spider') }}</dt><dd><router-link :to="`/spiders/${task.spider_id}`">{{ task.spider?.name||allSpiderDict.get(task.spider_id)?.name||task.spider_id }}</router-link></dd></dl></div>
  <div><h3>{{ t('common.tabs.overview') }}</h3><ol class="task-timeline"><li v-for="item in timeline" :key="item.label" :class="{recorded:item.time!=='—'}"><span>{{ item.label }}</span><time>{{ item.time }}</time></li></ol></div>
 </section>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useStore } from 'vuex';
import { useI18n } from 'vue-i18n';
import useTask from '@/components/task/task';
import { useTaskPanelText } from '@/utils/taskPanelText';
import { taskDate } from '@/utils/taskProgress';
const store = useStore<RootStoreState>(), task = computed(() => store.state.task.form), text = useTaskPanelText(), { t } = useI18n(), { modeOptionsDict, allSpiderDict } = useTask(store);
const timeline = computed(() => [{ label: text.value.created, time: taskDate(task.value.stat?.create_ts || task.value.created_ts) }, { label: text.value.start, time: taskDate(task.value.stat?.start_ts) }, { label: text.value.lastProgress, time: taskDate(task.value.progress?.received_ts || '') }, { label: text.value.end, time: taskDate(task.value.stat?.end_ts) }]);
</script>
<style scoped>
.task-overview{padding:22px 26px;display:grid;grid-template-columns:minmax(0,1.5fr) minmax(230px,1fr);gap:28px 48px;color:var(--cl-info-color)}.task-overview h3{font-size:13px;font-weight:500;margin:0 0 22px}.task-overview dl{display:grid;grid-template-columns:90px minmax(0,1fr);gap:18px 16px;font-size:12px;line-height:1.7;margin:0}.task-overview dt{color:var(--cl-info-medium-color,#70766f)}.task-overview dd{margin:0;min-width:0;overflow-wrap:anywhere}.task-overview code{font:12px/1.7 Consolas,'Microsoft YaHei',monospace;white-space:pre-wrap}.task-overview a{color:var(--cl-primary-color);text-decoration:underline}.task-timeline{list-style:none;margin:0;padding:0 0 0 12px}.task-timeline li{position:relative;border-left:1px solid #e3e9e1;padding:0 0 22px 22px;display:flex;flex-direction:column;gap:8px;font-size:12px}.task-timeline li:last-child{padding-bottom:0;border-left-color:transparent}.task-timeline li::before{content:'';position:absolute;left:-4px;top:4px;height:7px;width:7px;border:1px solid #cbd6c9;border-radius:50%;background:white}.task-timeline li.recorded::before{border-color:#60836a;background:#60836a}.task-timeline time{font-size:11px;color:var(--cl-info-medium-color,#70766f)}@media(max-width:700px){.task-overview{padding:20px 16px;grid-template-columns:minmax(0,1fr);gap:32px}.task-overview dl{grid-template-columns:76px minmax(0,1fr);gap:14px}}
</style>
