<template>
  <main class="runtime-environments">
    <header class="runtime-heading"><div><span class="eyebrow">RUNTIME</span><h1>{{ text.title }}</h1></div><span class="runtime-separation">{{ python?text.pythonTag:text.fixed }}</span></header>
    <nav class="runtime-tabs" :aria-label="text.title"><router-link to="/runtime-environments/python" :aria-current="python?'page':undefined"><span class="language-icon">Py</span><strong>{{ text.python }}</strong><small>{{ text.pythonTag }}</small></router-link><router-link to="/runtime-environments/node" :aria-current="!python?'page':undefined"><span class="language-icon node-icon">JS</span><strong>{{ text.node }}</strong><small>{{ text.nodeTag }}</small></router-link></nav>
    <router-view/>
  </main>
</template>
<script lang="ts" setup>
import {computed} from 'vue';
import {useRoute} from 'vue-router';
import {useRuntimeText} from '@/utils/runtimeEnvironment';
const route=useRoute(),text=useRuntimeText(),python=computed(()=>!route.path.endsWith('/node'));
</script>
<style scoped>
.runtime-environments{padding:28px 32px;box-sizing:border-box;min-width:0;color:#3d5448}.runtime-heading{display:flex;justify-content:space-between;gap:24px;align-items:center;margin-bottom:24px}.eyebrow{font:10px/1.6 Consolas,monospace;letter-spacing:2px;color:#7d9788}.runtime-heading h1{font-size:25px;font-weight:600;color:#293e33;margin:4px 0 8px}.runtime-heading p{font-size:12px;line-height:1.8;color:#7c8c82;margin:0}.runtime-separation{font-size:11px;color:#64826e;background:#edf3ec;border:1px solid #dfe8dc;border-radius:20px;padding:7px 12px;white-space:nowrap}.runtime-tabs{display:flex;gap:8px;border-bottom:1px solid #dfe7df;padding-bottom:12px;margin-bottom:24px}.runtime-tabs a{display:flex;align-items:center;gap:9px;padding:10px 16px;border:1px solid transparent;border-radius:8px;text-decoration:none;color:#7e8b81;font-size:13px}.runtime-tabs a[aria-current=page]{color:#2b674c;background:#f0f6ed;border-color:#d4e3d0}.runtime-tabs strong{font-weight:600}.runtime-tabs small{font-size:11px;color:#8a9788}.language-icon{display:grid;place-items:center;width:25px;height:25px;background:#edf1f5;color:#5e7d93;border-radius:6px;font:12px/1.2 Consolas,monospace}.node-icon{background:#eef3df;color:#788444}.runtime-tabs a:focus-visible{outline:2px solid #688774;outline-offset:3px}@media(max-width:700px){.runtime-environments{padding:20px 16px}.runtime-heading{align-items:flex-start;gap:12px;flex-wrap:wrap}.runtime-separation{display:none}.runtime-tabs{gap:4px}.runtime-tabs a{padding:9px 10px;gap:7px}.runtime-tabs small{display:none}}
</style>
