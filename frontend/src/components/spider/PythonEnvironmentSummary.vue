<template><p v-if="nonzeroId(environmentId)" class="python-run-summary"><span>{{ text.current }}</span><strong>{{ environment?.name || environmentId }}</strong><span>{{ text.defaultNode }} · {{ nodeName }}</span><span v-if="environment && environment.status!=='ready'" class="warning">{{ text.notReady }}</span></p></template>
<script lang="ts" setup>
import {computed,ref,watch,onBeforeUnmount} from 'vue';import {useStore} from 'vuex';import useRequest from '@/services/request';import {usePythonEnvironmentText,nonzeroId,PythonEnvironment} from '@/utils/pythonEnvironment';
const props=defineProps<{environmentId?:string}>(),text=usePythonEnvironmentText(),store=useStore(),{get}=useRequest(),environment=ref<PythonEnvironment>();let rev=0,live=true;
const nodeName=computed(()=>(store.state as RootStoreState).node.allList?.find(n=>n._id===environment.value?.node_id)?.name||environment.value?.node_id||'—');
watch(()=>props.environmentId,async id=>{const current=++rev;environment.value=undefined;if(!nonzeroId(id))return;try{const r=await get(`/python-environments/${id}`);if(live&&current===rev)environment.value=r.data;}catch{}},{immediate:true});onBeforeUnmount(()=>{live=false;rev++;});
</script>
<style scoped>.python-run-summary{display:flex;flex-wrap:wrap;gap:5px 10px;font-size:10px;color:#829081;margin:12px 0 0;line-height:1.7;overflow-wrap:anywhere}.python-run-summary strong{font-weight:500;color:#4e7059}.python-run-summary .warning{color:#a5774f;flex-basis:100%}</style>
