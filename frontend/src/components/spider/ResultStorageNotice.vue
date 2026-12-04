<template>
  <section class="result-storage-notice" :class="{compact}" :aria-label="scope==='task'?text.taskTitle:text.title">
    <div class="result-target-heading"><span>{{ scope==='task'?text.taskTitle:text.title }}</span><span class="result-config-badge">{{ scope==='task'?(taskSnapshot?text.snapshot:text.resolved):text.configured }}</span></div>
    <code class="result-target-value">{{ target }}</code>
    <p v-if="!compact" class="result-storage-summary">{{ text.summary }}</p>
    <details class="result-storage-help"><summary>{{ text.help }}</summary><div>
      <p>{{ text.sdkOnly }}</p><p>{{ text.nameOnly }}</p>
      <p v-if="annotation==='self_managed'" class="result-storage-annotation">{{ annotationStale?text.staleAnnotation:text.selfAnnotation }}</p>
      <p v-if="scope==='task'">{{ taskSnapshot?text.history:text.legacyHistory }}</p><p v-else>{{ text.newTasks }}</p>
    </div></details>
  </section>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {useI18n} from 'vue-i18n';
defineProps({target:{type:String,required:true},scope:{type:String,default:'spider'},taskSnapshot:Boolean,compact:Boolean,annotation:String,annotationStale:Boolean});
const {locale}=useI18n();
const zh={"title": "平台结果保存位置", "taskTitle": "这次任务的结果保存位置", "configured": "仅通过平台保存时使用", "snapshot": "创建任务时记录", "resolved": "当前兼容查询位置", "legacyHistory": "这条旧任务没有记录原来的保存位置，现在按兼容规则查询，不能保证就是当时使用的位置。", "summary": "爬虫自己写库或写文件，仍由原代码处理，不会自动显示在这里。", "help": "我需要设置这个吗？", "sdkOnly": "如果希望在平台查看采集结果，需要在代码里调用平台提供的保存方法（SDK）。只填写保存位置，不会自动接管或上传原项目的数据。", "nameOnly": "这只是保存位置的名称。创建爬虫不会因此创建 MongoDB 结果集合；首次提交平台结果时才按配置准备存储。", "selfAnnotation": "你已确认爬虫有自己的保存逻辑。此提示不会改变代码；原有存储与平台保存可以同时使用。", "staleAnnotation": "原有保存逻辑的标记需要复核；该标记不会切换存储方式，也不能证明这次代码如何保存。", "history": "这里是创建本任务时记录的位置，不会被爬虫后来修改的位置替换。", "newTasks": "新任务使用新位置；已记录的任务位置和历史数据不会被搬迁。未记录位置的旧任务按兼容规则查询。"};
const en={"title": "Platform result location", "taskTitle": "Result location for this task", "configured": "Only for platform saves", "snapshot": "Recorded at task creation", "resolved": "Current compatibility query", "legacyHistory": "This legacy task did not record its original location. The compatibility query is not proof of where it originally saved results.", "summary": "Data saved directly to your database or files stays under your code’s control and does not appear here automatically.", "help": "Do I need to set this up?", "sdkOnly": "To view collected results here, call the platform saving methods (SDK) in your code. Entering a location does not intercept or upload your existing data.", "nameOnly": "This is a location name, not proof that a table exists. Creating a crawler does not create a MongoDB result collection; platform submissions prepare the configured storage.", "selfAnnotation": "You marked this crawler as having its own save logic. This note changes no code; original storage and platform saves can both be used.", "staleAnnotation": "The original-storage note needs review. It does not switch storage or prove how this code saves data.", "history": "This location was recorded when the task was created. Later crawler edits do not replace it.", "newTasks": "New tasks use the new location. Recorded task locations and historical data are not moved; legacy tasks without a recorded location use the compatibility query."};
const text=computed(()=>locale.value==='en'?en:zh);
</script>
<style scoped>
.result-storage-notice{box-sizing:border-box;margin:0;padding:14px 16px;background:#f7faf6;border:1px solid #e1e9df;border-radius:8px;color:#566852;min-width:0;font-size:12px;line-height:1.65}
.result-target-heading{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;color:#344c3d;font-weight:600}
.result-config-badge{color:#738071;font-size:10px;font-weight:400}
.result-target-value{display:block;margin-top:4px;font:12px/1.65 Consolas,monospace;color:#315844;overflow-wrap:anywhere;white-space:pre-wrap}
.result-storage-summary{margin:5px 0 0;font-size:11px;color:#687664}
.result-storage-help{margin-top:7px;font-size:11px;color:#687664}
.result-storage-help summary{cursor:pointer;color:#446a52;width:fit-content;border-radius:3px}
.result-storage-help summary:focus-visible{outline:2px solid #327355;outline-offset:3px}
.result-storage-help p{margin:7px 0 0;overflow-wrap:anywhere}
.result-storage-annotation{padding:6px 8px;border-left:2px solid #c4d1bd;background:#eef3ea}
.compact{padding:10px 12px;font-size:11px}
.compact .result-target-value{font-size:11px;margin-top:2px}
.compact .result-storage-help{margin-top:4px}
@media(max-width:480px){.result-storage-notice{padding:11px 12px}.result-target-heading{align-items:flex-start}.result-config-badge{font-size:9px}}
</style>
