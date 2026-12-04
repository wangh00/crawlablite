<template>
  <el-form v-if="form" ref="formRef" :model="form" label-position="top" class="spider-create-form" @submit.prevent>
    <p class="create-mobile-intro">{{ t('modernUi.createNoRun') }}<span>{{ t('modernUi.createIntro') }}</span></p>
    <section class="create-section" aria-labelledby="create-basic-title">
      <h3 id="create-basic-title">{{ t('modernUi.createBasic') }}</h3>
      <div class="create-two-columns">
        <el-form-item :label="t('modernUi.createName')" prop="name" for="create-spider-name" :rules="[{required:true,whitespace:true,message:t('modernUi.createNameRequired'),trigger:'blur'}]">
          <el-input id="create-spider-name" v-model="form.name" :aria-label="t('modernUi.createName')" :placeholder="t('modernUi.createNameExample')" maxlength="200"/>
        </el-form-item>
        <el-form-item :label="t('modernUi.createProject')" prop="project_id" for="create-spider-project">
          <el-select id="create-spider-project" v-model="form.project_id" :aria-label="t('modernUi.createProject')" :placeholder="t('modernUi.createProjectEmpty')" filterable clearable><el-option v-for="option in projects" :key="option.value" :label="option.label" :value="option.value"/></el-select>
        </el-form-item>
      </div>
      <el-form-item :label="t('modernUi.createDescription')" prop="description" for="create-spider-description"><el-input id="create-spider-description" v-model="form.description" :aria-label="t('modernUi.createDescription')" :placeholder="t('modernUi.createDescriptionHint')" type="textarea" :rows="2"/></el-form-item>
    </section>
    <section class="create-section" aria-labelledby="create-launch-title">
      <h3 id="create-launch-title">{{ t('modernUi.createLaunch') }}<span>{{ t('modernUi.createDefaultsHint') }}</span></h3>
      <cl-spider-python-environment v-model="form.python_environment_id"/>
      <el-form-item :label="t('modernUi.createDefaultCommand')" prop="cmd" for="create-spider-command" :rules="[{required:true,whitespace:true,message:t('modernUi.commandRequired'),trigger:'blur'}]">
        <el-input id="create-spider-command" v-model="form.cmd" :aria-label="t('modernUi.createDefaultCommand')" :placeholder="t('modernUi.commandExample')" class="create-code-input" :spellcheck="false"/>
        <p class="create-hint">{{ t('modernUi.createCommandHint') }}</p>
      </el-form-item>
      <el-form-item :label="t('modernUi.createDefaultParams')" prop="param" for="create-spider-param">
        <el-input id="create-spider-param" v-model="form.param" :aria-label="t('modernUi.createDefaultParams')" :placeholder="t('modernUi.paramExample')" class="create-code-input" :spellcheck="false"/>
        <p class="create-hint">{{ t('modernUi.createParamHint') }}</p>
      </el-form-item>
    </section>
    <section class="create-section create-results" aria-labelledby="create-results-title">
      <h3 id="create-results-title">{{ t('modernUi.createResults') }}<span>{{ t('modernUi.createResultsOptional') }}</span></h3>
      <p class="create-storage-explanation">{{ t('modernUi.createOwnStorage') }}</p>
      <details class="create-fold">
        <summary>{{ t('modernUi.createPlatformSettings') }}</summary>
        <div class="create-fold-content">
          <p class="create-hint">{{ t('modernUi.createPlatformHelp') }}</p>
          <el-form-item :label="t('modernUi.createCollection')" for="create-spider-collection">
            <div class="create-collection-input"><el-autocomplete id="create-spider-collection" :model-value="collectionInput" :aria-label="t('modernUi.createCollection')" :placeholder="generatedName" :fetch-suggestions="fetchDataCollectionSuggestions" maxlength="120" @input="onCollectionInput" @select="onCollectionSelect"/><button v-if="collectionInput" type="button" @click="useGeneratedName">{{ t('modernUi.createUseAutoName') }}</button></div>
            <p class="create-hint">{{ t('modernUi.createCollectionUsed') }} <code>{{ t('modernUi.defaultMongo') }} / {{ form.col_name }}</code></p>
          </el-form-item>
          <p class="create-hint">{{ t('modernUi.createNoCollection') }}</p>
        </div>
      </details>
    </section>
    <details class="create-fold create-more" :open="form.mode && form.mode!=='random'">
      <summary>{{ t('modernUi.createMore') }}</summary>
      <div class="create-fold-content">
        <div class="create-two-columns">
          <el-form-item :label="t('components.spider.form.defaultMode')" prop="mode" for="create-spider-mode" required><el-select id="create-spider-mode" v-model="form.mode" :aria-label="t('components.spider.form.defaultMode')"><el-option v-for="option in modeOptions" :key="option.value" :label="option.label" :value="option.value"/></el-select></el-form-item>
          <el-form-item :label="t('components.spider.form.priority')" prop="priority" for="create-spider-priority"><el-select id="create-spider-priority" v-model="form.priority" :aria-label="t('components.spider.form.priority')"><el-option v-for="option in priorityOptions" :key="option.value" :label="option.label" :value="option.value"/></el-select></el-form-item>
        </div>
        <p v-if="form.mode==='all-nodes'" class="create-hint create-warning">{{ t('modernUi.runAllWarning') }}</p>
        <el-form-item v-if="form.mode===TASK_MODE_SELECTED_NODES" :label="t('components.spider.form.selectedNodes')" prop="node_ids" :rules="[{type:'array',required:true,min:1,message:t('modernUi.nodesRequired'),trigger:'change'}]"><cl-check-tag-group v-model="form.node_ids" :options="nodes"/></el-form-item>
      </div>
    </details>
  </el-form>
</template>
<script lang="ts" setup>
import {computed} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import useSpider from '@/components/spider/spider';
import useProject from '@/components/project/project';
import useNode from '@/components/node/node';
import useTask from '@/components/task/task';
import {TASK_MODE_SELECTED_NODES} from '@/constants/task';
import {useSpiderCreateDraft} from '@/utils/spiderCreate';
const store=useStore(),{t}=useI18n();
const {form,formRef,modeOptions,fetchDataCollectionSuggestions,activeDialogKey}=useSpider(store);
const {allListSelectOptionsWithEmpty:projects}=useProject(store);
const {allListSelectOptions:nodes}=useNode(store);
const {priorityOptions}=useTask(store);
const enabled=computed(()=>activeDialogKey.value==='create');
const {collectionInput,generatedName,onCollectionInput,onCollectionSelect,useGeneratedName}=useSpiderCreateDraft(form,enabled);
</script>
<style scoped>
.spider-create-form{color:#42546c;font-size:12px;min-width:0}.create-mobile-intro{display:none}.create-section{margin:0 0 24px}.create-section+.create-section{border-top:1px solid #e7ecf2;padding-top:22px}.create-section h3{display:flex;align-items:center;gap:10px;flex-wrap:wrap;font-size:14px;font-weight:600;color:#344c6d;margin:0 0 15px}.create-section h3 span{font-size:11px;color:#8190a2;font-weight:400}.create-two-columns{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:16px}.spider-create-form :deep(.el-form-item){margin-bottom:16px}.spider-create-form :deep(.el-form-item__label){height:auto;padding-bottom:6px;font-size:12px;line-height:1.65;color:#53667f}.spider-create-form :deep(.el-select),.spider-create-form :deep(.el-autocomplete){width:100%}.spider-create-form :deep(.el-input__inner:focus),.spider-create-form :deep(.el-textarea__inner:focus){border-color:#6884a8}.create-code-input :deep(input){font-family:Consolas,monospace;font-size:12px}.create-hint{width:100%;font-size:11px;line-height:1.75;color:#7d8a9c;margin:6px 0 0;overflow-wrap:anywhere}.create-hint code{font-family:Consolas,monospace;white-space:pre-wrap;overflow-wrap:anywhere}.create-storage-explanation{font-size:12px;line-height:1.8;margin:0;color:#6d7e92}.create-results h3{margin-bottom:7px}.create-fold{font-size:11px;line-height:1.7;color:#6c7f96}.create-fold summary{cursor:pointer;color:#526e94;padding:9px 0;border-radius:3px}.create-fold summary:focus-visible{outline:2px solid #536d97;outline-offset:2px}.create-fold-content{padding-top:4px}.create-collection-input{display:flex;gap:10px;width:100%;min-width:0;align-items:center}.create-collection-input button{flex-shrink:0;background:transparent;border:0;color:#526e94;cursor:pointer;font:inherit;font-size:11px}.create-more{border-top:1px solid #e7ecf2;padding-top:0}.create-more summary{font-size:12px}.create-warning{color:#8e6934;margin:0 0 12px}
@media(max-width:700px){.create-mobile-intro{display:block;margin:0 0 22px;padding:10px 12px;background:#f2f5f9;border-radius:6px;font-size:12px;line-height:1.7;color:#516c90}.create-mobile-intro span{display:block;margin-top:4px;font-size:11px;color:#7a8a9f}}
@media(max-width:520px){.create-two-columns{grid-template-columns:1fr;gap:0}.create-results{padding:12px}.create-collection-input{flex-wrap:wrap}.create-collection-input :deep(.el-autocomplete){flex-basis:100%}}
</style>
