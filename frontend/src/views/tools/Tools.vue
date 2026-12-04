<template>
  <main class="tools-page">
    <h1>{{ zh ? '工具' : 'Tools' }}</h1>
    <div class="tool-grid">
      <router-link to="/tools/yearbook" class="tool-card">
        <span class="tool-icon"><ui-icon name="spreadsheet" :size="25"/></span>
        <h2>{{ zh ? '年鉴解析' : 'Yearbook parser' }}</h2>
        <p>{{ zh ? '将排版式 XLS / XLSX 转为规范数据表，支持批量文件、文件夹和压缩包。' : 'Normalize XLS / XLSX tables. Supports files, folders and archives.' }}</p>
        <span class="tool-open">{{ zh ? '打开工具' : 'Open tool' }} <ui-icon name="chevron-right" :size="15"/></span>
      </router-link>
    </div>
  </main>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {useI18n} from 'vue-i18n';
import UiIcon from '@/components/icon/UiIcon.vue';
const {locale}=useI18n();const zh=computed(()=>String(locale.value).startsWith('zh'));
</script>
<style scoped>
.tools-page{padding:28px 32px;max-width:1200px;margin:auto;color:var(--ui-text,#17212f)}h1{margin:0 0 28px;font-size:26px;font-weight:650}.tool-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(280px,350px));gap:20px}.tool-card{display:flex;flex-direction:column;align-items:flex-start;padding:24px;border:1px solid var(--ui-border,#e2e8f0);border-radius:10px;background:var(--ui-panel,#fff);color:var(--ui-text,#17212f);text-decoration:none;transition:border-color .18s,transform .18s}.tool-card:hover{border-color:var(--ui-accent,#16a34a);transform:translateY(-2px)}.tool-icon{display:grid;place-items:center;width:48px;height:48px;border-radius:10px;background:var(--ui-raised,#f8fafc);color:var(--ui-accent,#16a34a)}h2{margin:20px 0 8px;font-size:18px;font-weight:650}.tool-card p{font-size:13px;line-height:1.9;color:var(--ui-secondary,#536274);margin:0 0 24px}.tool-open{display:flex;align-items:center;gap:7px;margin-top:auto;font-size:12px;font-weight:600}.tool-card:focus-visible{outline:2px solid var(--ui-accent,#16a34a);outline-offset:4px}@media(max-width:600px){.tools-page{padding:20px 16px}.tool-grid{grid-template-columns:1fr}}@media(prefers-reduced-motion:reduce){.tool-card{transition:none}.tool-card:hover{transform:none}}
</style>
