<template>
  <cl-window-dialog :busy="submitting" :dirty="dirty" :model-value="visible" :title="t('components.spider.dialog.run.title')" custom-class="modern-run-dialog" modal-class="spider-run-overlay" width="700px" :before-close="onClose">
    <template #title><div class="run-dialog-title"><span class="run-title-icon" aria-hidden="true"><el-icon><VideoPlay/></el-icon></span><div class="run-title-copy"><span class="run-purpose">{{ t('modernUi.runPurpose') }}</span><h2>{{ t('components.spider.dialog.run.title') }}</h2></div></div><p class="run-target-name">{{ displayedSpider.name }}</p><cl-python-environment-summary :environment-id="displayedSpider.python_environment_id"/></template>
    <el-form v-if="options" ref="formRef" :model="options" label-position="top" class="modern-run-form" @submit.prevent="onConfirm">
      <el-form-item class="run-command-card" :label="t('modernUi.launchCommand')" prop="cmd" for="run-command" :rules="[{required:true,whitespace:true,message:t('modernUi.commandRequired'),trigger:'blur'}]">
        <div class="run-command-line"><span aria-hidden="true">›</span><input id="run-command" v-model="options.cmd" :aria-label="t('modernUi.launchCommand')" class="el-input__inner modern-command-input" :placeholder="t('modernUi.commandExample')" autocomplete="off" :spellcheck="false" @input="formRef?.clearValidate('cmd')"/></div>
        <p class="field-hint">{{ t('modernUi.commandHint') }}</p>
      </el-form-item>
      <section class="run-parameters" aria-labelledby="run-parameters-label">
      <div class="parameter-heading"><h3 id="run-parameters-label">{{ t('modernUi.currentParameters') }}</h3><div class="parameter-mode" role="group" :aria-label="t('modernUi.parameterMode')"><button type="button" :aria-pressed="!options.use_args" :class="{selected:!options.use_args}" @click="options.use_args=false">{{ t('modernUi.commandText') }}</button><button type="button" :aria-pressed="options.use_args" :class="{selected:options.use_args}" @click="options.use_args=true">{{ t('modernUi.argvMode') }}</button></div></div>
      <el-form-item v-if="!options.use_args" prop="param"><textarea rows="2" id="run-param" v-model="options.param" :aria-label="t('modernUi.currentParameters')" :placeholder="t('modernUi.paramExample')" class="el-textarea__inner modern-command-input run-param-input" autocomplete="off" :spellcheck="false"></textarea><p class="field-hint">{{ t('modernUi.paramHint') }}</p></el-form-item>
      <div v-else class="modern-argv-editor"><p class="field-hint">{{ t('modernUi.argvHint') }}</p><div v-for="(_,index) in options.args" :key="index" class="modern-argv-row"><span class="argv-index">{{ String(index+1).padStart(2,'0') }}</span><input v-model="options.args[index]" :aria-label="t('modernUi.argvItem',{index:index+1})" class="el-input__inner modern-argv-input" :placeholder="t('modernUi.argvPlaceholder')" autocomplete="off" :spellcheck="false"/><button type="button" class="modern-icon-button" :aria-label="t('modernUi.removeArgv',{index:index+1})" @click="options.args.splice(index,1)"><el-icon><Close/></el-icon></button></div><button type="button" class="modern-quiet-button add-argv" :disabled="options.args.length>=256" @click="options.args.push('')"><el-icon><Plus/></el-icon>{{ t('modernUi.addArgv') }}</button></div>
      <div class="run-parameter-tools">
        <details class="run-optional-tool"><summary><strong>{{ t('modernUi.presets') }}</strong><span>{{ t('modernUi.presetToolHint') }}</span></summary><run-preset-panel v-if="visible && spider?._id" :key="spider._id" :spider-id="spider._id" :options="options" :default-param="spider.param || ''" @apply="patchParameters"/></details>
        <details class="run-optional-tool"><summary><strong>{{ t('modernUi.parameterHelpTool') }}</strong><span>{{ t('modernUi.parameterHelpToolHint') }}</span></summary><argparse-hints-panel v-if="visible && spider?._id" :key="spider._id" :spider-id="spider._id" :command="options.cmd || ''" embedded/></details>
      </div>
      </section>
      <button type="button" class="advanced-toggle" :aria-expanded="advanced" aria-controls="run-advanced-options" @click="advanced=!advanced"><el-icon><Setting/></el-icon><strong>{{ t('modernUi.advanced') }}</strong><span>{{ executionLabel }}</span><el-icon class="advanced-arrow" :class="{expanded:advanced}"><ArrowDown/></el-icon></button>
      <div v-if="advanced" id="run-advanced-options" class="advanced-options">
        <p v-if="options.mode==='all-nodes'" class="run-all-warning" role="status">{{ t('modernUi.runAllWarning') }}</p>
        <div class="run-form-grid"><el-form-item :label="t('components.task.form.mode')" prop="mode" required><el-select v-model="options.mode" :aria-label="t('components.task.form.mode')"><el-option v-for="op in modeOptions" :key="op.value" :label="op.label" :value="op.value"/></el-select></el-form-item><el-form-item :label="t('components.task.form.priority')" prop="priority" required><el-select v-model="options.priority" :aria-label="t('components.task.form.priority')"><el-option v-for="op in priorityOptions" :key="op.value" :label="op.label" :value="op.value"/></el-select></el-form-item></div>
        <el-form-item v-if="options.mode===TASK_MODE_SELECTED_NODE_TAGS" :label="t('components.task.form.selectedTags')" prop="node_tags" :rules="[{type:'array',required:true,min:1,message:t('modernUi.tagsRequired'),trigger:'change'}]"><cl-check-tag-group v-model="options.node_tags" :options="allNodeTags"/></el-form-item>
        <el-form-item v-if="[TASK_MODE_SELECTED_NODES,TASK_MODE_SELECTED_NODE_TAGS].includes(options.mode)" :label="t('components.task.form.selectedNodes')" prop="node_ids" :rules="options.mode===TASK_MODE_SELECTED_NODES ? [{type:'array',required:true,min:1,message:t('modernUi.nodesRequired'),trigger:'change'}] : []"><el-select v-model="options.node_ids" multiple :placeholder="t('modernUi.chooseNodes')"><el-option v-for="node in allNodeSelectOptions" :key="node.value" :label="node.label" :value="node.value"/></el-select></el-form-item>
        <el-form-item :label="t('modernUi.timeout')" prop="timeout_seconds"><div class="timeout-control"><el-input-number v-model="options.timeout_seconds" :min="0" :max="604800" :step="60" :aria-label="t('modernUi.timeout')"/><span>{{ t('modernUi.seconds') }}</span></div><p class="field-hint">{{ t('modernUi.timeoutHint') }}</p></el-form-item>
      <result-storage-notice :key="displayedSpider._id" :target="resultTarget" :annotation="displayedSpider.storage_annotation" :annotation-stale="displayedSpider.storage_annotation_stale || displayedSpider.storage_scan?.stale" compact/>
      </div>
    </el-form>
    <template #footer="{dismiss}"><div class="modern-run-footer"><span class="run-footer-hint">{{ t('modernUi.runFooterHint') }}</span><div class="footer-buttons"><el-button :disabled="submitting" @click="dismiss(onClose)">{{ t('common.actions.cancel') }}</el-button><el-button type="primary" class="submit-run" :icon="VideoPlay" :loading="submitting" :disabled="submitting" @click="onConfirm">{{ t('modernUi.startRun') }}</el-button></div></div></template>
  </cl-window-dialog>
</template>

<script lang="ts">
import {computed, defineComponent, onBeforeMount, ref, watch, unref} from 'vue';
import {useStore} from 'vuex';
import useSpider from '@/components/spider/spider';
import useNode from '@/components/node/node';
import {TASK_MODE_RANDOM, TASK_MODE_SELECTED_NODE_TAGS, TASK_MODE_SELECTED_NODES} from '@/constants/task';
import useTask from '@/components/task/task';
import {ElMessage} from 'element-plus';
import {useI18n} from 'vue-i18n';
import {sendEvent} from '@/admin/umeng';
import RunPresetPanel from './RunPresetPanel.vue';
import ArgparseHintsPanel from './ArgparseHintsPanel.vue';
import {platformResultTarget,executionSummary} from '@/utils/runResults';
import ResultStorageNotice from './ResultStorageNotice.vue';
import {ArrowDown,Setting,Plus,Close,VideoPlay} from '@element-plus/icons';
import {useDialogDirty} from '@/components/dialog/useDialogDismiss';

export default defineComponent({
  name: 'RunSpiderDialog',
  components: {RunPresetPanel,ArgparseHintsPanel,ResultStorageNotice,ArrowDown,Setting,Plus,Close,VideoPlay},
  setup() {
    // i18n
    const {t} = useI18n();

    // store
    const ns = 'spider';
    const store = useStore();
    const {
      spider: state,
    } = store.state as RootStoreState;

    const {
      allListSelectOptions: allNodeSelectOptions,
      allTags: allNodeTags,
    } = useNode(store);

    const {
      modeOptions,
      form,
    } = useSpider(store);

    const {
      priorityOptions,
    } = useTask(store);

    // spider
    const spider = computed<Spider>(() => form.value);
    // Cache display text while the original store clears its form on close.
    const displayedSpider = ref<Spider>({});
    const resultTarget = computed(() => platformResultTarget(displayedSpider.value,
      (store.state as RootStoreState).ds.allList,(store.state as RootStoreState).dataCollection.allList,t));

    // form ref
    const formRef = ref();

    // get run options
    const getOptions = (): SpiderRunOptions => {
      return {
        mode: spider.value.mode || TASK_MODE_RANDOM,
        cmd: spider.value.cmd,
        param: spider.value.param,
        priority: spider.value.priority || 5,
        use_args: false, args: [], timeout_seconds: 0,
        node_ids: [...(spider.value.node_ids || [])], node_tags: [...(spider.value.node_tags || [])],
      };
    };

    // run options
    const options = ref<SpiderRunOptions>();

    // dialog visible
    const visible = computed<boolean>(() => state.activeDialogKey === 'run');

    // title
    const title = computed<string>(() => {
      if (!spider.value) return t('components.spider.dialog.run.title');
      const name = String(spider.value.name || '').replace(/[&<>"']/g, ch => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[ch] as string));
      return `${t('components.spider.dialog.run.title')} - ${name}`;
    });

    const onClose = () => {
      if (submitting.value) return;
      store.commit(`${ns}/hideDialog`);

      sendEvent('click_run_spider_dialog_close');
    };

    const submitting = ref(false);
    const advanced = ref(false);
    const executionLabel = computed(() => executionSummary(options.value,unref(modeOptions),t));
    const onConfirm = async () => {
      if (submitting.value) return;
      submitting.value = true;
      try {
      await formRef.value?.validate();
      await store.dispatch(`${ns}/runById`, {id: spider.value?._id, options: options.value});
      store.commit(`${ns}/hideDialog`);
      await ElMessage.success(t('components.spider.message.success.scheduleTask'));
      await store.dispatch(`${ns}/getList`);

      sendEvent('click_run_spider_dialog_confirm', {
        mode: options.value?.mode,
        priority: options.value?.priority,
      });
      } catch (error: any) {
        // Field validation stays inline; HTTP errors use the existing request notification.
        if (error instanceof Error && !(error as any).response) ElMessage.error(error.message);
      } finally { submitting.value = false; }
    };

    const patchParameters = (patch: Partial<SpiderRunOptions>) => {
      options.value = {...options.value, ...patch};
    };
    const updateOptions = () => {
      options.value = getOptions();
    };

    watch(() => spider.value, () => { if (visible.value) updateOptions(); });
    watch(visible, value => {
      if (value) {
        displayedSpider.value = {...spider.value};
        advanced.value = spider.value.mode !== undefined && spider.value.mode !== TASK_MODE_RANDOM;
        updateOptions();
      }
    });
    const dirty = useDialogDirty(() => visible.value, () => options.value);
    onBeforeMount(() => { displayedSpider.value = {...spider.value}; updateOptions(); });

    return {
      TASK_MODE_SELECTED_NODES,
      TASK_MODE_SELECTED_NODE_TAGS,
      spider, displayedSpider, resultTarget, executionLabel, advanced, VideoPlay,
      patchParameters,
      visible,
      title,
      formRef,
      submitting,
      dirty,
      options,
      modeOptions,
      allNodeSelectOptions,
      allNodeTags,
      priorityOptions,
      onClose,
      onConfirm,
      t,
    };
  },
});
</script>
<style lang="scss" scoped>
.run-parameters{margin-bottom:4px;min-width:0}
.run-parameters .parameter-heading{flex-wrap:wrap;margin-bottom:10px}
.parameter-heading h3{margin:0;font-size:12px;font-weight:600;color:#394d42}
.run-parameters .el-form-item,.run-parameters .modern-argv-editor{margin-bottom:10px}

:global(.el-dialog.modern-run-dialog .el-dialog__body){min-height:0;flex:1;overflow-y:auto;padding:16px 26px 18px}
:global(.el-dialog.modern-run-dialog .el-dialog__header){padding:20px 26px 16px}
:global(.el-dialog.modern-run-dialog .el-dialog__footer){padding:14px 26px}
:global(.el-dialog.modern-run-dialog .el-dialog__header),:global(.el-dialog.modern-run-dialog .el-dialog__footer){flex-shrink:0}
.modern-run-form>.el-form-item{margin-bottom:18px}
.run-dialog-title{display:flex;gap:12px;align-items:center;padding-right:20px}.run-title-icon{display:grid;place-items:center;width:42px;height:42px;flex-shrink:0;border:1px solid #d7e6dc;border-radius:50%;background:#eef5f0;color:#347452;font-size:25px}.run-title-copy .run-purpose{font-size:10px;color:#74917b;letter-spacing:1px;line-height:1.5}.run-title-copy h2{font-size:20px;margin:1px 0 0}.run-target-name{margin:14px 0 0;padding-left:12px;border-left:2px solid #b7d1be;color:#4b6552;font-size:12px;line-height:1.6;overflow-wrap:anywhere}
.modern-run-form .run-command-card{padding:13px 16px 12px;border-radius:9px;background:#233d34;min-width:0}.run-command-card :deep(.el-form-item__label){color:#c3d8cd;font-size:11px;padding:0 0 4px;height:auto;line-height:1.6}.run-command-card :deep(.el-form-item__label::before){color:#e5b5a4!important}.run-command-card :deep(.el-form-item__content){line-height:normal;min-width:0}.run-command-line{display:flex;gap:10px;align-items:center}.run-command-line>span{color:#89b89d;font-size:22px;font-family:Consolas,monospace}.modern-run-form .run-command-line .modern-command-input{background:transparent;border:1px solid transparent;border-radius:4px;color:#edf6f0;height:34px;font-size:13px;padding:5px 6px;min-width:0}.modern-run-form .run-command-line .modern-command-input:focus{border-color:#81ad93;outline-color:#81ad93}.modern-run-form .run-command-line .modern-command-input::placeholder{color:#8ba497}.run-command-card .field-hint{color:#9bb7a9;font-size:10px;margin:6px 0 0}.run-command-card :deep(.el-form-item__error){position:static;color:#ffcdc0;font-size:11px;padding-top:6px;line-height:1.5}
.run-parameters :deep(.run-preset-panel){padding:10px 0 4px;margin:0;background:transparent;border:0}
.advanced-toggle{align-items:flex-start;gap:8px;padding:12px 0;min-height:43px}
.advanced-toggle strong{flex-shrink:0}
.advanced-toggle>span{white-space:normal;text-align:right;line-height:1.6;overflow-wrap:anywhere}
.run-all-warning{font-size:11px;line-height:1.6;padding:9px 11px;border-radius:6px;background:#fff7e9;color:#876233;margin:0 0 12px}
.run-footer-hint{font-size:10px;line-height:1.6;color:#73806c;max-width:260px}
.modern-run-footer{justify-content:flex-end}
.run-footer-hint{margin-right:auto}
.advanced-options>.result-storage-notice{margin-top:8px}
.run-param-input{min-height:65px;resize:vertical;padding:9px 11px;line-height:1.65}
.run-parameter-tools{margin-top:12px}
.run-optional-tool{font-size:11px;color:#6f7e6b;border-top:1px solid #edf0e9}
.run-optional-tool>summary{padding:10px 0;cursor:pointer;color:#456d52;border-radius:3px}
.run-optional-tool>summary strong{font-weight:500}.run-optional-tool>summary span{font-size:10px;color:#8a9585;margin-left:10px}
.run-optional-tool>summary:focus-visible{outline:2px solid #327355;outline-offset:2px}
.run-optional-tool[open]{padding-bottom:10px}
@media(max-width:480px){.run-footer-hint{max-width:none;flex-basis:100%}.footer-buttons{width:100%;justify-content:flex-end}.advanced-toggle>span{font-size:10px}.modern-run-footer{gap:8px}}
@media(max-width:760px){:global(.el-dialog.modern-run-dialog .el-dialog__header){padding:18px 18px 14px}:global(.el-dialog.modern-run-dialog .el-dialog__body){padding:15px 18px}:global(.el-dialog.modern-run-dialog .el-dialog__footer){padding:12px 18px}}
</style>
