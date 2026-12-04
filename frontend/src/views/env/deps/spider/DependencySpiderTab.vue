<template>
  <main class="dependency-spider-tab">
    <header class="dependency-heading">
      <h1>{{ text.dependencyTitle }}</h1>
      <details v-if="language==='python'" class="dependency-help">
        <summary>{{ text.usageHelp }}</summary>
        <ul><li>{{ text.helpSave }}</li><li>{{ text.scanHint }}</li><li>{{ text.helpShared }}</li><li>{{ text.projectConsoleScope }}</li><li>{{ text.dependencyScope }}</li></ul>
      </details>
    </header>
    <nav class="dependency-languages" :aria-label="runtimeText.title"><button type="button" :aria-pressed="language==='python'" @click="setLanguage('python')">Python</button><button type="button" :aria-pressed="language==='node'" @click="setLanguage('node')">Node.js / npm</button></nav>
    <section v-if="ready" class="dependency-body">
      <cl-spider-python-environment v-if="language==='python'" :key="spiderId" v-model="form.python_environment_id" :spider-id="spiderId" :disabled="form.can_manage===false" project-dependencies/>
      <node-project-dependencies v-else :key="spiderId" :spider-id="spiderId" :project-name="form.name" :initial-node-id="initialNode" :disabled="form.can_manage===false"/>
    </section>
    <p v-else class="loading" role="status">{{ text.loadingSpider }}</p>
  </main>
</template>
<script lang="ts" setup>
import {computed,onMounted} from 'vue';
import {useRoute,useRouter} from 'vue-router';
import {useStore} from 'vuex';
import {nonzeroId,usePythonEnvironmentText} from '@/utils/pythonEnvironment';
import {useRuntimeText,validRuntimeId} from '@/utils/runtimeEnvironment';
import NodeProjectDependencies from '@/components/spider/NodeProjectDependencies.vue';
const route=useRoute(),store=useStore(),text=usePythonEnvironmentText();
const router=useRouter(),runtimeText=useRuntimeText(),language=computed(()=>route.query.language==='node'?'node':'python'),initialNode=computed(()=>validRuntimeId(route.query.node_id)?route.query.node_id:undefined);
const setLanguage=(value:string)=>void router.replace({query:{...route.query,language:value}});
const spiderId=computed(()=>String(route.params.id||''));
const form=computed(()=>store.state.spider.form);
const ready=computed(()=>nonzeroId(spiderId.value)&&form.value?._id===spiderId.value);
onMounted(()=>store.dispatch('node/getAllList'));
</script>
<style scoped>
.dependency-languages{display:flex;gap:8px;margin-bottom:16px}.dependency-languages button{padding:8px 15px;border:1px solid #e0e7dc;border-radius:6px;background:#fff;color:#7d8d78;font:12px 'Segoe UI','Microsoft YaHei',sans-serif;cursor:pointer}.dependency-languages button[aria-pressed=true]{background:#eef5e9;border-color:#cddec7;color:#386847}.dependency-languages button:focus-visible{outline:2px solid #688774;outline-offset:2px}
.dependency-spider-tab{padding:24px 32px;box-sizing:border-box;max-width:1200px;color:#405448;font-size:13px;min-width:0}.dependency-heading{display:flex;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:16px}.dependency-heading h1{font-size:21px;font-weight:600;margin:0;color:#2e4637}.dependency-help{font-size:11px;line-height:1.8;color:#7a897c}.dependency-help summary{cursor:pointer;color:#5e7d68;list-style-position:inside}.dependency-help[open]{flex-basis:100%}.dependency-help ul{padding:12px 16px 12px 30px;margin:8px 0 0;background:#f7f9f5;border:1px solid #e4eadf;border-radius:6px;overflow-wrap:anywhere}.dependency-help li+li{margin-top:5px}.dependency-help summary:focus-visible{outline:2px solid #688774;outline-offset:3px}.dependency-body{border:1px solid #e0e7df;border-radius:9px;padding:20px 24px;background:#fff;min-width:0}.dependency-body :deep(.spider-python-environment){margin-bottom:0}.loading{font-size:11px;color:#899583;margin-top:16px}@media(max-width:700px){.dependency-spider-tab{padding:20px 16px}.dependency-body{padding:18px 14px}}
</style>
