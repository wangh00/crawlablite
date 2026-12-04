<template>
  <el-form ref="formRef" :model="form" :rules="rules" :disabled="disabled" label-position="top"
           class="schedule-editor" @submit.prevent="emit('submit')">
    <el-checkbox-group v-if="batch" :model-value="fields" class="schedule-batch-fields"
                       @update:model-value="emit('update:fields',$event as string[])">
      <el-checkbox v-for="[field,label] in choices" :key="field" :label="field" :value="field">{{label}}</el-checkbox>
    </el-checkbox-group>
    <div v-if="show('name')||show('spider_id')" class="schedule-fields">
      <el-form-item v-if="show('name')" :label="text.name" prop="name">
        <el-input v-model="form.name" maxlength="160" :placeholder="text.namePlaceholder" :label="text.name"/>
      </el-form-item>
      <el-form-item v-if="show('spider_id')" :label="text.spider" prop="spider_id">
        <el-select v-model="form.spider_id" filterable :placeholder="text.chooseSpider" :aria-label="text.spider">
          <el-option v-if="form.spider_id&&!spiders.some(option=>option.value===form.spider_id)" :value="form.spider_id"
                     :label="form.spider_name||form.spider_id"/>
          <el-option v-for="option in spiders" :key="option.value" :label="option.label" :value="option.value"/>
        </el-select>
      </el-form-item>
    </div>
    <section v-if="show('cron')" class="schedule-cadence" :aria-label="text.cadence">
      <h3>{{text.cadence}}</h3>
      <div class="schedule-presets">
        <button v-for="preset in presets" :key="preset.cron" type="button" :disabled="disabled"
                :aria-pressed="expression===preset.cron" @click="usePreset(preset.cron)">
          {{text[preset.label]}}
        </button>
      </div>
      <el-form-item :label="text.cron" prop="cron" class="schedule-cron-input">
        <el-input v-model="form.cron" maxlength="256" :placeholder="text.cronPlaceholder" :label="text.cron"
                  autocomplete="off" spellcheck="false" data-testid="schedule-cron"/>
      </el-form-item>
      <p class="schedule-hint">{{text.cronGuide}}</p>
      <div class="schedule-preview" :class="{'is-invalid':invalid}" role="status" aria-live="polite">
        <template v-if="clock">
          <span>{{text.validNext}}</span>
          <strong>{{clock.value}}</strong>
          <span>{{clock.offset}}<template v-if="result?.time_zone&&result.time_zone!=='Local'"> · {{result.time_zone}}</template></span>
        </template>
        <span v-else>{{previewState==='idle'?text.emptyCron:previewState==='pending'?text.checking:previewState==='error'?text.previewError:invalid?text.invalid:text.noMatch}}</span>
      </div>
    </section>
    <div v-if="show('enabled')" class="schedule-enabled">
      <el-switch v-model="form.enabled" :aria-label="text.enabled" data-testid="schedule-enabled"/>
      <div><strong>{{text.enabled}}</strong><p>{{text.enabledHint}}</p></div>
    </div>
    <details v-if="!batch||advancedFields.some(show)" class="schedule-advanced" :open="advancedOpen" @toggle="advancedOpen=($event.currentTarget as HTMLDetailsElement).open">
      <summary><strong>{{text.advanced}}</strong><span>{{text.advancedHint}}</span></summary>
      <div class="schedule-fields schedule-advanced-fields">
        <el-form-item v-if="show('cmd')" :label="text.cmd">
          <el-input v-model="form.cmd" :placeholder="text.override" :label="text.cmd"/>
        </el-form-item>
        <el-form-item v-if="show('param')" :label="text.param">
          <el-input v-model="form.param" :placeholder="text.override" :label="text.param"/>
        </el-form-item>
        <el-form-item v-if="show('mode')" :label="text.mode" prop="mode">
          <el-select v-model="form.mode" :aria-label="text.mode" :placeholder="text.inherit">
            <el-option v-for="option in modes" :key="option.value" :value="option.value" :label="option.label"/>
          </el-select>
        </el-form-item>
        <el-form-item v-if="show('priority')" :label="text.priority">
          <el-select v-model="form.priority" :aria-label="text.priority" :placeholder="text.inherit">
            <el-option v-for="option in priorities" :key="option.value" :value="option.value" :label="option.label"/>
          </el-select>
        </el-form-item>
        <el-form-item v-if="show('node_ids')&&(batch||form.mode===TASK_MODE_SELECTED_NODES)" :label="text.nodeIds" class="schedule-full">
          <el-select v-model="form.node_ids" multiple filterable :aria-label="text.nodeIds" :placeholder="text.nodeHint">
            <el-option v-for="option in nodes" :key="option.value" :value="option.value" :label="option.label"/>
          </el-select>
        </el-form-item>
        <el-form-item v-if="show('description')" :label="text.description" class="schedule-full">
          <el-input v-model="form.description" type="textarea" :rows="2" :label="text.description"/>
        </el-form-item>
      </div>
    </details>
  </el-form>
</template>

<script setup lang="ts">
import {computed,ref} from 'vue';
import {useStore} from 'vuex';
import type {FormInstance,FormRules} from 'element-plus';
import {TASK_MODE_SELECTED_NODES} from '@/constants/task';
import {canManageSpider} from '@/utils/ownership';
import {getModeOptions,getPriorityLabel} from '@/utils/task';
import {schedulerClock,useScheduleText} from './scheduleText';
import {useSchedulePreview} from './useSchedulePreview';

// The caller owns the editable form object. No setting is written here.
const props=defineProps<{form:Schedule;disabled?:boolean;fields?:string[]}>();
const emit=defineEmits<{(event:'submit'):void;(event:'update:fields',value:string[]):void}>();
const store=useStore();
const text=useScheduleText();
const formRef=ref<FormInstance>();
const batch=computed(()=>props.fields!==undefined);
const show=(field:string)=>!batch.value||props.fields!.includes(field);
const advancedFields=['cmd','param','mode','priority','node_ids','description'];
const advancedOpen=ref(batch.value||props.form.mode===TASK_MODE_SELECTED_NODES);
const choices=computed(()=>Object.entries({name:text.value.name,spider_id:text.value.spider,cron:text.value.cron,enabled:text.value.enabled,
  cmd:text.value.cmd,param:text.value.param,mode:text.value.mode,priority:text.value.priority,node_ids:text.value.nodeIds,description:text.value.description}));
const presets=[{cron:'0 * * * *',label:'hourly'},{cron:'0 9 * * *',label:'daily'},{cron:'0 9 * * 1-5',label:'weekday'}] as const;
const expression=computed(()=>show('cron')?String(props.form.cron||'').trim().replace(/\s+/g,' '):'');
const {result,state:previewState}=useSchedulePreview(expression);
const invalid=computed(()=>previewState.value==='ready'&&result.value?.valid===false);
const clock=computed(()=>result.value?.valid?schedulerClock(result.value.next_run_at):undefined);
const spiders=computed(()=>(store.state.spider?.allList||[]).filter((row:Spider)=>canManageSpider(store,row))
  .map((row:Spider)=>({value:row._id,label:row.name})));
const nodes=computed<Array<{value:string;label:string}>>(()=>store.getters['node/allListSelectOptions']||[]);
const modes=computed(()=>[{value:'',label:text.value.inherit},...getModeOptions()]);
const priorities=computed(()=>[{value:0,label:text.value.inherit},...Array.from({length:10},(_,i)=>({value:i+1,label:getPriorityLabel(i+1)}))]);
const rules=computed<FormRules>(()=>({
  name:[{required:true,whitespace:true,message:text.value.requiredName,trigger:'blur'}],
  spider_id:[{required:true,message:text.value.requiredSpider,trigger:'change'}],
  cron:[{required:true,whitespace:true,message:text.value.requiredCron,trigger:'blur'}],
  mode:[{validator:(_rule,value,callback)=>modes.value.some(option=>option.value===(value||''))?callback():callback(new Error(text.value.requiredMode)),trigger:'change'}],
}));
function usePreset(value:string){
  props.form.cron=value;
  formRef.value?.clearValidate('cron');
}
async function validate(){
  if(!await formRef.value?.validate().catch(()=>false))return false;
  if(invalid.value)return false;
  return true;
}
defineExpose({validate});
</script>

<style scoped>
.schedule-editor :deep(.el-form-item) { margin-bottom: 16px; }
.schedule-editor :deep(.el-form-item__label) { font-weight: 600; color: var(--ui-text,#17212f); }
.schedule-editor :deep(.el-select) { width: 100%; }
.schedule-batch-fields {display:flex;flex-wrap:wrap;gap:0 14px;margin-bottom:12px}
.schedule-batch-fields :deep(.el-checkbox) {margin:0}
.schedule-fields { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:0 16px; }
.schedule-full { grid-column:1/-1; }
.schedule-cadence { border:1px solid var(--ui-border,#e2e8f0); border-radius:10px; padding:14px 16px; min-width:0; }
.schedule-cadence h3 { margin:0 0 10px; font-size:15px; color:var(--ui-text,#17212f); }
.schedule-presets { display:flex; flex-wrap:wrap; gap:6px; margin-bottom:12px; }
.schedule-presets button { border:1px solid var(--ui-border,#e2e8f0); background:var(--ui-panel,#fff); color:var(--ui-text,#17212f); border-radius:6px; min-height:32px; padding:4px 10px; font:inherit; font-size:12px; cursor:pointer; }
.schedule-presets button[aria-pressed=true] { --cl-action-bg:var(--ui-selection,#e9edf1); --cl-action-ink:var(--ui-selection-text,#18181b); background:var(--ui-selection,#e9edf1); color:var(--ui-selection-text,#18181b); }
.schedule-presets button:disabled { cursor:default; }
.schedule-presets button:focus-visible,.schedule-advanced summary:focus-visible { outline:2px solid var(--ui-text,#17212f); outline-offset:2px; }
.schedule-editor .schedule-cron-input { margin-bottom:3px; }
.schedule-cron-input :deep(input) { font-family:Consolas,monospace; }
.schedule-hint,.schedule-enabled p { color:var(--ui-secondary,#536274); font-size:12px; line-height:1.6; margin:4px 0 0; }
.schedule-preview { display:flex; flex-wrap:wrap; align-items:baseline; gap:3px 9px; background:var(--ui-raised,#f8fafc); border-radius:6px; margin-top:10px; padding:8px 10px; color:var(--ui-secondary,#536274); font-size:12px; line-height:1.55; overflow-wrap:anywhere; }
.schedule-preview strong { color:var(--ui-text,#17212f); font-variant-numeric:tabular-nums; }
.schedule-preview.is-invalid { color:var(--el-color-danger,#c24141); }
.schedule-enabled { display:flex; align-items:flex-start; gap:12px; margin:16px 0; }
.schedule-enabled strong { color:var(--ui-text,#17212f); font-size:13px; }
.schedule-enabled p { margin:1px 0 0; }
.schedule-advanced { border-top:1px solid var(--ui-border,#e2e8f0); padding-top:10px; }
.schedule-advanced summary { font-size:13px; padding:6px 0; cursor:pointer; }
.schedule-advanced summary span { color:var(--ui-secondary,#536274); margin-inline-start:8px; font-size:12px; }
.schedule-advanced-fields { margin-top:12px; }
@media(max-width:620px){ .schedule-fields {grid-template-columns:minmax(0,1fr)} .schedule-cadence {padding:12px} .schedule-advanced summary span {display:inline-block;margin-inline-start:4px} }
</style>
