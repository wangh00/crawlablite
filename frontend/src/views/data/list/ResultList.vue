<template>
  <cursor-result-list v-if="scope === 'task' || scope === 'spider'" :id="id" :scope="scope" :filter="filter" :display-all-fields="displayAllFields"/>
  <legacy-result-list v-else v-bind="$props"/>
</template>
<script lang="ts" setup>
import {PropType} from 'vue';
import CursorResultList from './CursorResultList.vue';
import LegacyResultList from './LegacyResultList.vue';
defineProps({
  id:{type:String,required:true},scope:{type:String as PropType<'collection'|'spider'|'task'>,default:'collection'},
  dataSourceId:String,noActions:Boolean,embedded:Boolean,visibleButtons:Array as PropType<BuiltInTableActionButtonName[]>,
  filter:{type:[Array,Function] as PropType<FilterConditionData[]|(()=>FilterConditionData[])>,default:()=>[]},displayAllFields:Boolean,
});
</script>
