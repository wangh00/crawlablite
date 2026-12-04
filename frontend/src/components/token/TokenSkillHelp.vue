<template>
  <cl-window-dialog :model-value="modelValue" :title="text.connect" width="680px" custom-class="token-skill-dialog" @update:model-value="emit('update:modelValue',$event)">
    <div class="skill-help">
      <p class="skill-help-intro">{{text.helpIntro}}</p>
      <h3>{{text.step1}}</h3><p>{{text.step1Body}}</p>
      <el-button type="primary" :loading="busy" @click="download">{{text.download}}</el-button>
      <h3>{{text.step2}}</h3><label for="skill-base-url">{{text.base}}</label><input id="skill-base-url" :value="baseURL" readonly/>
      <p>{{text.envHint}}</p>
      <div class="skill-os-tabs"><button type="button" :aria-pressed="os==='windows'" @click="os='windows'">{{text.windows}}</button><button type="button" :aria-pressed="os==='unix'" @click="os='unix'">{{text.unix}}</button></div>
      <pre>{{environmentExample}}</pre>
      <h3>{{text.step3}}</h3><p>{{text.checkHint}}</p><pre>python scripts/client.py check</pre>
      <p v-if="failed" role="alert" class="skill-help-error">{{text.downloadError}}</p>
    </div>
    <template #footer><el-button @click="emit('update:modelValue',false)">{{text.close}}</el-button></template>
  </cl-window-dialog>
</template>
<script lang="ts" setup>
import {computed,ref} from 'vue';
import {useI18n} from 'vue-i18n';
import {useSkillDownload} from '@/services/skill';
import {getRequestBaseUrl} from '@/utils/request';
import {tokenZh,tokenEn} from '@/utils/tokenText';
const props=defineProps({modelValue:{type:Boolean,required:true}});const emit=defineEmits(['update:modelValue']);
const {locale}=useI18n();const text=computed(()=>locale.value==='en'?tokenEn:tokenZh);
const baseURL=new URL(getRequestBaseUrl(),window.location.origin).href.replace(/\/$/,'');
const {busy,failed,download}=useSkillDownload('crawlablite-control',()=>props.modelValue);
const os=ref('windows');
const environmentExample=computed(()=>os.value==='windows'?[
  "$env:CRAWLABLITE_BASE_URL = '"+baseURL.replace(/'/g,"''")+"'",
  "$secret = Read-Host 'Token' -AsSecureString",
  "$env:CRAWLABLITE_TOKEN = [Net.NetworkCredential]::new('', $secret).Password"
].join('\n'):[
  "export CRAWLABLITE_BASE_URL='"+baseURL.replace(/'/g,"'\\''")+"'",
  "read -rs -p 'Token: ' CRAWLABLITE_TOKEN; echo",
  "export CRAWLABLITE_TOKEN"
].join('\n'));
</script>
<style lang="scss" scoped>

:global(.el-dialog.token-skill-dialog){width:min(680px,calc(100vw - 32px))!important;max-height:calc(100vh - 32px);max-height:calc(100dvh - 32px);margin:16px auto!important;display:flex;flex-direction:column;overflow:hidden;border-radius:12px}
:global(.token-skill-dialog .el-dialog__body){min-height:0;flex:1;overflow-y:auto;padding:20px}
:global(.token-skill-dialog .el-dialog__header){flex-shrink:0;margin:0;padding:19px 20px;border-bottom:1px solid #e9ede3}
:global(.token-skill-dialog .el-dialog__footer){flex-shrink:0;padding:16px 20px;border-top:1px solid #e9ede3;background:#fbfcf9}

.skill-help{font-size:12px;color:#63725f;line-height:1.75;min-width:0}.skill-help-intro{margin:0 0 16px}.skill-help h3{font-size:13px;color:#345440;margin:22px 0 6px}.skill-help input{box-sizing:border-box;width:100%;border:1px solid #d9e2d6;border-radius:6px;padding:8px 10px;color:#365541;background:#fff;font:inherit}.skill-help label{display:block;margin-bottom:5px}.skill-help pre{background:#f4f7f0;border:1px solid #e2e8db;border-radius:6px;padding:12px;white-space:pre-wrap;overflow-wrap:anywhere;font-size:11px;line-height:1.8;color:#4a6554;margin:8px 0}.skill-os-tabs{display:flex;gap:8px;flex-wrap:wrap}.skill-os-tabs button{background:white;border:1px solid #d9e2d6;border-radius:5px;color:#597c63;padding:6px 9px;cursor:pointer}.skill-os-tabs button[aria-pressed=true]{background:#e9f2e8;border-color:#a9c2ac}.skill-help-error{color:#b34d4d}button:focus-visible,input:focus-visible{outline:2px solid #327355;outline-offset:2px}
</style>
