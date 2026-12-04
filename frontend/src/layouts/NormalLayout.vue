<template>
  <el-container class="basic-layout" :class="{'refined-layout': refined}" @keydown.esc="refined && mobile && !sidebarCollapsed && toggleSidebar()">
    <button v-if="refined && mobile && !sidebarCollapsed" class="refined-sidebar-backdrop" type="button" :aria-label="zh ? '收起导航' : 'Close navigation'" @click="toggleSidebar"/>
    <cl-sidebar :refined="refined"/>
    <el-container :class="sidebarCollapsed ? 'collapsed' : ''" class="container">
      <cl-header/>
      <button v-if="refined" class="refined-sidebar-trigger" type="button" :aria-label="zh ? (sidebarCollapsed ? '展开导航' : '收起导航') : (sidebarCollapsed ? 'Expand navigation' : 'Collapse navigation')" :aria-expanded="!sidebarCollapsed" aria-controls="refined-sidebar-navigation" @click="toggleSidebar"><UiIcon name="panel-left" :size="18"/></button>
      <cl-tabs-view/>
      <div class="container-body">
        <RouteMotion :depth="1" appear/>
      </div>
    </el-container>
  </el-container>
</template>

<script lang="ts">
import {computed, defineComponent, onBeforeUnmount, onMounted, provide, ref, watch} from 'vue';
import {useStore} from 'vuex';
import {useRoute} from 'vue-router';
import {useI18n} from 'vue-i18n';
import RouteMotion from '@/components/motion/RouteMotion.vue';
import UiIcon from '@/components/icon/UiIcon.vue';
import {startThemeSync} from '@/utils/theme';

export default defineComponent({
  name: 'NormalLayout',
  components: {RouteMotion, UiIcon},
  // Explicit route opt-in; keep the reusable layout backward compatible.
  props: {refined: {type: Boolean, default: false}},
  setup(props) {
    const store = useStore();
    const route = useRoute();
    const {locale} = useI18n();
    const zh = computed(() => String(locale.value).startsWith('zh'));
    provide('crawlablite-refined', props.refined);
    document.documentElement.classList.add('crawlablite-modern');
    if (props.refined) document.documentElement.classList.add('crawlablite-refined');
    const mobile = ref(false);
    const media = props.refined ? window.matchMedia('(max-width: 900px)') : undefined;
    let stopThemeSync: (() => void) | undefined;
    const syncViewport = () => {
      if (!media) return;
      mobile.value = media.matches;
      store.commit('layout/setSideBarCollapsed', media.matches);
    };
    onMounted(() => {syncViewport(); media?.addEventListener('change', syncViewport); stopThemeSync = startThemeSync();});
    onBeforeUnmount(() => {
      stopThemeSync?.();
      media?.removeEventListener('change', syncViewport);
      document.documentElement.classList.remove('crawlablite-modern', 'crawlablite-refined');
    });
    const {layout} = store.state as RootStoreState;

    const sidebarCollapsed = computed<boolean>(() => layout.sidebarCollapsed);
    const toggleSidebar = () => store.commit('layout/setSideBarCollapsed', !sidebarCollapsed.value);
    watch(() => route.path, () => {if (props.refined && mobile.value) store.commit('layout/setSideBarCollapsed', true);});

    return {
      sidebarCollapsed,
      refined: props.refined, mobile, zh, toggleSidebar,
    };
  }
});
</script>

<style lang="scss" scoped>
.basic-layout {
  height: 100vh;

  .container {
    position: fixed;
    top: 0;
    left: var(--cl-sidebar-width);
    display: block;
    width: calc(100vw - var(--cl-sidebar-width));
    height: 100vh;
    transition: left var(--cl-sidebar-collapse-transition-duration) var(--cl-motion-ease),
      width var(--cl-sidebar-collapse-transition-duration) var(--cl-motion-ease);
    z-index: 2;

    &.collapsed {
      left: var(--cl-sidebar-width-collapsed);
      width: calc(100vw - var(--cl-sidebar-width-collapsed));
    }

    .container-body {
      background-color: var(--cl-container-bg);
      height: calc(100vh - var(--cl-header-height) - var(--cl-tabs-view-height));
      overflow: auto;
    }
  }
}
</style>
