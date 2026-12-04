<template>
  <node-runtime-manager/>
</template>

<script lang="ts">
import {defineComponent} from 'vue';
import NodeRuntimeManager from './NodeRuntimeManager.vue';

export default defineComponent({
  name: 'DependencyNode',
  components:{NodeRuntimeManager},
});
</script>

