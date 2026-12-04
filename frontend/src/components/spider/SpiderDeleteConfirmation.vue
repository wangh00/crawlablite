<template>
 <div class="spider-delete-confirmation">
  <p>确定删除爬虫 <strong>{{name}}</strong>？</p>
  <p class="scope-hint">同时清理 {{policy.tasks}} 个历史任务、{{policy.schedules}} 个定时计划及本节点代码/日志。</p>
  <label class="drop-option"><input type="checkbox" v-model="draft.deleteResultTable" :disabled="!policy.result_table?.can_drop"/><span>同时删除当前结果表（含全部数据、结构和索引）</span></label>
  <p v-if="!draft.deleteResultTable" class="retention-note">默认保留采集结果。删除爬虫后，原结果页面入口将消失。</p>
  <p v-if="!policy.result_table?.can_drop" class="restricted-note">{{policy.result_table?.reason || '暂不允许删除此结果表，可以只删除爬虫。'}}</p>
  <div v-if="draft.deleteResultTable" class="drop-details">
   <p>结果表：<code>{{policy.result_table.name}}</code></p>
   <p v-if="policy.result_table.affected_spiders>1" class="shared-warning">该表关联 {{policy.result_table.affected_spiders}} 个爬虫（含历史引用），删表会删除它们保存在此表中的数据。</p>
   <p class="permanent-warning">永久删除不可撤销。不受结果页面筛选条件限制；其他爬虫后续运行可能重新创建此表。</p>
   <label>请输入完整表名确认<input v-model="draft.confirmTable" class="confirm-table-input" type="text" autocomplete="off" :placeholder="policy.result_table.name" :aria-invalid="draft.confirmTable!==policy.result_table.name" maxlength="200"/></label>
  </div>
  <p class="history-note">只删除当前绑定的结果表，不删除整个数据库；曾使用过的其他结果表不会自动连带删除。</p>
 </div>
</template>
<script setup lang="ts">
import {PropType} from 'vue';
defineProps({name:{type:String,required:true},policy:{type:Object as PropType<any>,required:true},draft:{type:Object as PropType<{deleteResultTable:boolean;confirmTable:string}>,required:true}});
</script>
<style scoped>
.spider-delete-confirmation{font-size:13px;line-height:1.7;color:#42546e;max-width:100%;overflow-wrap:anywhere}.scope-hint,.history-note{color:#7c8a9e;font-size:12px}.drop-option{display:flex;align-items:flex-start;gap:9px;padding:12px;border:1px solid #e1e6ef;border-radius:10px;background:#f8fafc;cursor:pointer}.drop-option input{margin-top:5px;accent-color:#c64457;flex-shrink:0}.drop-option:has(input:disabled){opacity:.6;cursor:not-allowed}.retention-note{color:#527797}.restricted-note,.shared-warning,.permanent-warning{color:#b34b56;font-size:12px}.drop-details{padding:10px 12px;border:1px solid #f0dce0;border-radius:10px;background:#fff9fa}.drop-details p{margin:4px 0 8px}.drop-details code{font-family:Consolas,monospace}.confirm-table-input{display:block;margin-top:7px;width:100%;box-sizing:border-box;border:1px solid #e0d5d9;border-radius:8px;min-height:36px;padding:6px 10px;font:inherit;color:#42546e;background:white}.confirm-table-input:focus{outline:2px solid #c6445740;border-color:#c64457}.history-note{margin-bottom:0}
</style>
