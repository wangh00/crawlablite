<template>
  <div class="node-visibility-control">
    <label class="history-toggle" :title="text.hint"><input type="checkbox" name="show-offline-nodes" :checked="showHistory" @change="$emit('visibility-change',($event.target as HTMLInputElement).checked)"/><span>{{text.toggle}}</span></label>
    <select v-if="showHistory" class="node-status-filter" :value="status" :aria-label="text.status" @change="$emit('status-change',($event.target as HTMLSelectElement).value)">
   <option value="">{{text.all}}</option><option value="on">{{text.online}}</option><option value="off">{{text.offline}}</option><option value="r">{{text.registered}}</option><option value="u">{{text.unregistered}}</option><option v-if="status==='custom'" value="custom" disabled>{{text.custom}}</option>
    </select>
    <span class="scope-note" :title="text.hint">{{showHistory?text.history:text.current}}</span>
  </div>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {useI18n} from 'vue-i18n';

defineProps({showHistory: Boolean, status: {type: String, default: ''}});
defineEmits(['visibility-change', 'status-change']);
const {locale} = useI18n();

const text=computed(()=>String(locale.value).startsWith('zh')?{toggle:'显示离线/历史节点',hint:'仅切换显示范围，不删除节点或历史任务。列表每5秒刷新，远程节点在线后也会显示。',status:'节点状态',all:'全部状态',online:'在线',offline:'离线',registered:'已注册',unregistered:'未注册',custom:'自定义状态筛选',history:'全部注册记录',current:'当前在线节点'}:{toggle:'Show offline / historical nodes',hint:'Changes visibility only; node records and historical tasks are retained. Refreshes every 5 seconds and includes online remote nodes.',status:'Node status',all:'All statuses',online:'Online',offline:'Offline',registered:'Registered',unregistered:'Unregistered',custom:'Custom status filter',history:'All registered records',current:'Currently online'});
</script>
<style scoped>
.node-visibility-control{display:flex;align-items:center;flex-wrap:nowrap;gap:8px 10px;margin-right:12px;max-width:none;font-size:12px;color:#526982}.history-toggle{display:flex;align-items:center;gap:7px;cursor:pointer;white-space:nowrap;min-height:32px}.history-toggle input{accent-color:#2878ed;cursor:pointer}.history-toggle:focus-within{outline:2px solid #2878ed40;outline-offset:3px;border-radius:5px}.scope-note{font-size:11px;color:#8493a7;white-space:nowrap}.node-status-filter{font:inherit;color:inherit;border:1px solid #dae2ed;background:white;border-radius:9px;min-height:32px;padding:0 8px;max-width:180px}
</style>
