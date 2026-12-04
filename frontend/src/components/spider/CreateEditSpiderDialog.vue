<template>
  <el-drawer v-if="singleCreate" :model-value="createEditDialogVisible" :title="t('modernUi.createTitle')" custom-class="spider-create-drawer" size="min(860px, calc(100vw - 16px))" direction="rtl" append-to-body :close-on-click-modal="!creating" :show-close="!creating" :before-close="dismissCreate">
    <template #title>
      <div class="create-drawer-title"><span class="create-purpose">{{ t('modernUi.createPurpose') }}</span><h2>{{ t('modernUi.createTitle') }}</h2></div>
    </template>
    <div class="create-workspace">
      <aside class="create-guide" :aria-label="t('modernUi.createNextTitle')">
        <div class="create-project-icon" aria-hidden="true"><svg viewBox="0 0 32 32" fill="none"><path d="M4 10a3 3 0 0 1 3-3h7l3 4h8a3 3 0 0 1 3 3v11a3 3 0 0 1-3 3H7a3 3 0 0 1-3-3V10Z"/><path d="M16 16v8m-4-4h8"/></svg></div>
        <h3>{{ t('modernUi.createGuideTitle') }}</h3>
        <p class="create-guide-intro">{{ t('modernUi.createIntro') }}</p>
        <div class="create-no-run">{{ t('modernUi.createNoRun') }}</div>
        <div class="create-next"><h4>{{ t('modernUi.createNextTitle') }}</h4><ol>
          <li><strong>{{ t('modernUi.createNextCode') }}</strong><span>{{ t('modernUi.createNextCodeHint') }}</span></li>
          <li><strong>{{ t('modernUi.createNextEnvironment') }}</strong><span>{{ t('modernUi.createNextEnvironmentHint') }}</span></li>
          <li><strong>{{ t('modernUi.createNextRun') }}</strong><span>{{ t('modernUi.createNextRunHint') }}</span></li>
        </ol></div>
      </aside>
      <div class="create-form-scroll"><spider-create-form/></div>
    </div>
    <template #footer><div class="create-dialog-footer"><button type="button" class="create-batch-link" :disabled="creating" @click="actionFunctions.onTabChange('batch')">{{ t('modernUi.createBatch') }}</button><div class="create-footer-actions"><el-button :disabled="creating" @click="dismissCreate">{{ t('common.actions.cancel') }}</el-button><el-button type="primary" class="create-submit" :loading="creating || confirmLoading" :disabled="creating" @click="confirmCreate">{{ t('modernUi.createButton') }}</el-button></div></div></template>
  </el-drawer>
  <cl-create-edit-dialog v-else :type="activeDialogKey" :tab-name="createEditDialogTabName" :visible="createEditDialogVisible" :action-functions="actionFunctions" :batch-form-data="formList" :confirm-disabled="confirmDisabled" :confirm-loading="confirmLoading" :batch-form-fields="batchFormFields">
    <template #default><cl-spider-form v-if="activeDialogKey==='edit'"/></template>
  </cl-create-edit-dialog>
</template>
<script lang="ts">
import {computed,defineComponent,ref} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import {ElMessage} from 'element-plus';
import useSpider from '@/components/spider/spider';
import {useDialogDirty,useDialogDismiss} from '@/components/dialog/useDialogDismiss';
import {editableSpiderCreateDraft} from '@/utils/spiderCreate';
import SpiderCreateForm from './SpiderCreateForm.vue';
export default defineComponent({
  name:'CreateSpiderDialog',components:{SpiderCreateForm},
  setup(){
    const store=useStore(),{t}=useI18n(),spider=useSpider(store),creating=ref(false);
    const singleCreate=computed(()=>spider.activeDialogKey.value==='create' && spider.createEditDialogTabName.value==='single');
    const closeCreate=()=>{if(!creating.value)spider.actionFunctions.onClose?.();};
    const dirty=useDialogDirty(()=>singleCreate.value,()=>editableSpiderCreateDraft(spider.form?.value));
    const dismiss=useDialogDismiss(()=>singleCreate.value,()=>creating.value,()=>dirty.value);
    const dismissCreate=()=>{void dismiss(closeCreate);};
    const confirmCreate=async()=>{if(creating.value)return;creating.value=true;try{await spider.actionFunctions.onConfirm?.();}catch{ElMessage.error(t('modernUi.createFailed'));}finally{creating.value=false;}};
    return {...spider,t,creating,singleCreate,dismissCreate,confirmCreate};
  },
});
</script>
<style scoped>
:global(.el-drawer.spider-create-drawer){max-width:100vw;color:#35465a;background:#fff}
:global(.el-drawer.spider-create-drawer .el-drawer__header){padding:24px 28px 20px;margin:0;border-bottom:1px solid #e3e8ef;flex-shrink:0;color:#485b72}
:global(.el-drawer.spider-create-drawer .el-drawer__body){padding:0;overflow:hidden;min-height:0;display:flex}
:global(.el-drawer.spider-create-drawer .el-drawer__footer){padding:16px 28px;border-top:1px solid #e3e8ef;background:#fff;flex-shrink:0}
:global(.el-drawer.spider-create-drawer .el-drawer__close-btn:focus-visible){outline:2px solid #536d97;outline-offset:4px;border-radius:4px}
.create-drawer-title h2{font-size:22px;font-weight:600;color:#293d57;line-height:1.4;margin:4px 0 0}.create-purpose{font-size:11px;font-weight:500;color:#6a7f9a;letter-spacing:1px}
.create-workspace{display:flex;flex:1;min-height:0;min-width:0}.create-guide{box-sizing:border-box;width:222px;flex-shrink:0;padding:28px 24px;background:#f3f6fa;border-right:1px solid #e5eaf1;overflow-y:auto}.create-project-icon{width:44px;height:44px;display:grid;place-items:center;border:1px solid #d7e1ef;background:#eaf0f8;border-radius:12px;color:#5876a1;margin-bottom:19px}.create-project-icon svg{width:28px;height:28px;stroke:currentColor;stroke-width:1.6;stroke-linecap:round;stroke-linejoin:round}.create-guide h3{font-size:17px;font-weight:600;line-height:1.6;color:#344b6a;margin:0 0 10px}.create-guide-intro{font-size:12px;color:#6c7d91;line-height:1.9;margin:0}.create-no-run{display:inline-block;margin-top:16px;padding:5px 9px;background:#e9eff7;color:#4b6488;border-radius:5px;font-size:11px;line-height:1.6}.create-next{border-top:1px solid #dce4ee;margin-top:28px;padding-top:20px}.create-next h4{font-size:11px;color:#78889b;font-weight:500;margin:0 0 16px}.create-next ol{list-style:none;counter-reset:create-next;margin:0;padding:0}.create-next li{position:relative;counter-increment:create-next;padding-left:28px;margin-bottom:20px}.create-next li::before{content:counter(create-next);position:absolute;left:0;top:0;width:18px;height:18px;border:1px solid #d6dfeb;border-radius:50%;text-align:center;font-size:10px;line-height:18px;color:#7486a0}.create-next strong{display:block;font-size:12px;color:#4a607d;font-weight:500;line-height:1.6}.create-next li span{display:block;margin-top:3px;font-size:11px;color:#7b8a9d;line-height:1.7}.create-form-scroll{flex:1;min-width:0;min-height:0;overflow-y:auto;padding:26px 30px 20px;overscroll-behavior:contain}
.create-dialog-footer{display:flex;align-items:center;justify-content:space-between;gap:14px}.create-footer-actions{display:flex;gap:10px}.create-footer-actions :deep(.el-button+.el-button){margin-left:0}.create-batch-link{font:inherit;font-size:12px;border:0;color:#667e9f;background:transparent;cursor:pointer;padding:6px 0}.create-batch-link:focus-visible{outline:2px solid #536d97;outline-offset:3px}.create-batch-link:disabled{opacity:.5;cursor:default}
:global(.el-drawer.spider-create-drawer .el-button.create-submit){background:#48678f;border-color:#48678f;color:#fff}:global(.el-drawer.spider-create-drawer .el-button.create-submit:not(:disabled):hover){background:#3b577d;border-color:#3b577d}
@media(max-width:700px){.create-guide{display:none}.create-form-scroll{padding:22px 24px}.create-purpose{letter-spacing:0}.create-purpose::after{content:' · ';white-space:pre}.create-drawer-title h2{display:inline;font-size:20px;margin-left:4px}:global(.el-drawer.spider-create-drawer .el-drawer__header){padding:20px 24px}:global(.el-drawer.spider-create-drawer .el-drawer__footer){padding:14px 24px}}
@media(max-width:480px){.create-form-scroll{padding:20px 18px}:global(.el-drawer.spider-create-drawer .el-drawer__header){padding:20px 18px}:global(.el-drawer.spider-create-drawer .el-drawer__footer){padding:12px 18px}}
</style>
