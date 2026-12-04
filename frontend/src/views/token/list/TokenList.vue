<template>
  <cl-list-layout class="token-list" :action-functions="actionFunctions" :nav-actions="navActions"
    :table-pagination="tablePagination" :table-columns="tableColumns" :table-data="tableData"
    :table-total="tableTotal" :no-actions="noActions" :embedded="embedded" :table-fit="true" :visible-buttons="['customize-columns']">
    <template #nav-actions-extra>
      <button type="button" class="token-help-button" @click="helpOpen=true">{{text.connect}}</button>
      <span class="token-intro">{{text.intro}}</span>
    </template>
    <template #extra>
      <token-create-dialog v-model="createOpen" :is-admin="isAdmin" @created="refresh"/>
      <token-skill-help v-model="helpOpen"/>
    </template>
  </cl-list-layout>
</template>
<script lang="ts">
import {defineComponent} from 'vue';
import useTokenList from '@/views/token/list/useTokenList';
import TokenCreateDialog from '@/components/token/TokenCreateDialog.vue';
import TokenSkillHelp from '@/components/token/TokenSkillHelp.vue';
export default defineComponent({name:'TokenList',components:{TokenCreateDialog,TokenSkillHelp},props:{noActions:{type:Boolean,default:false},embedded:{type:Boolean,default:false}},setup(){return {...useTokenList()}}});
</script>
<style lang="scss" scoped>
.token-help-button{align-self:center;height:34px;flex-shrink:0;border:1px solid #cdded2;background:#f7faf6;border-radius:6px;color:#316b50;padding:7px 12px;cursor:pointer;white-space:nowrap}.token-intro{align-self:center;font-size:11px;color:#7b877e;line-height:1.6;margin-left:12px;max-width:420px}.token-help-button:focus-visible{outline:2px solid #327355;outline-offset:2px}
@media(max-width:760px){.token-intro{display:none}}
</style>
