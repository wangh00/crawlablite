<template>
  <python-environment-manager embedded/>
</template>

<script lang="ts">
import {defineComponent} from 'vue';
import PythonEnvironmentManager from './PythonEnvironmentManager.vue';

export default defineComponent({
  name: 'DependencyPython',
  components:{PythonEnvironmentManager},
});
</script>

