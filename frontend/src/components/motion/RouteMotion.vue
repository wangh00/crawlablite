<template>
  <router-view v-slot="{Component, route}">
    <transition :name="variant === 'tab' ? 'cl-tab' : 'cl-page'" mode="out-in" :appear="appear">
      <div v-if="Component" :key="getRouteMotionKey(route, depth)" class="route-motion-shell">
        <component :is="Component"/>
      </div>
    </transition>
  </router-view>
</template>

<script lang="ts">
import {defineComponent} from 'vue';
import {getRouteMotionKey} from '@/utils/route-motion';

export default defineComponent({
  name: 'RouteMotion',
  props: {
    depth: {type: Number, default: 1},
    variant: {type: String, default: 'page'},
    appear: {type: Boolean, default: false},
  },
  setup() {
    return {getRouteMotionKey};
  },
});
</script>
