<template>
  <div :class="(noSidebar || sidebarCollapsed) ? 'collapsed' : ''" class="detail-layout">
    <div class="sidebar">
      <cl-nav-sidebar
        v-if="!noSidebar"
        ref="navSidebar"
        :active-key="activeId"
        :collapsed="noSidebar || sidebarCollapsed"
        :items="computedNavItems"
        @select="onNavSidebarSelect"
        @toggle="onNavSidebarToggle"
      />
    </div>
    <div class="content">
      <cl-nav-tabs
        :active-key="activeTabName"
        :items="tabs"
        :collapsed="sidebarCollapsed"
        :toggle="!noSidebar"
        class="nav-tabs"
        @select="onNavTabsSelect"
        @toggle="onNavTabsToggle"
      >
        <template #extra>
          <div v-if="actionsInline" class="inline-detail-actions">
            <cl-nav-action-group-detail-common
              :show-back-button="showBackButton"
              :show-save-button="showSaveButton && canManage"
              @back="onBack"
              @save="onSave"
            />
            <slot name="actions"/>
          </div>
          <el-tooltip
            v-else
            v-model="showActionsToggleTooltip"
            :content="actionsCollapsed ? t('layouts.detailLayout.navTabs.toggle.tooltip.expand') : t('layouts.detailLayout.navTabs.toggle.tooltip.collapse')"
          >
            <div :class="actionsCollapsed ? 'collapsed' : ''" class="actions-toggle" @click="onActionsToggle">
              <font-awesome-icon :icon="['fa', 'angle-up']" class="icon"/>
            </div>
          </el-tooltip>
        </template>
      </cl-nav-tabs>
      <cl-nav-actions v-if="!actionsInline" ref="navActions" :collapsed="actionsCollapsed" class="nav-actions">
        <cl-nav-action-group-detail-common
          :show-back-button="showBackButton"
          :show-save-button="showSaveButton && canManage"
          @back="onBack"
          @save="onSave"
        />
        <slot name="actions"/>
      </cl-nav-actions>
      <div :style="contentContainerStyle" class="content-container">
        <RouteMotion :depth="2" variant="tab"/>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import {computed, defineComponent, onBeforeMount, onBeforeUnmount, onMounted, PropType} from 'vue';
import useDetail from '@/layouts/content/detail/useDetail';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import RouteMotion from '@/components/motion/RouteMotion.vue';
import {canManageResource} from '@/utils/ownership';

const IGNORE_GET_ALL_NS = [
  'task',
];

export default defineComponent({
  name: 'DetailLayout',
  components: {RouteMotion},
  props: {
    storeNamespace: {
      type: String as PropType<ListStoreNamespace>,
      required: true,
    },
    noSidebar: {
      type: Boolean,
      default: false,
    },
    navItemNameKey: {
      type: String,
      default: 'name',
    },
    showBackButton: {
      type: Boolean,
      default: true,
    },
    showSaveButton: {
      type: Boolean,
      default: true,
    },
    actionsInline: {
      type: Boolean,
      default: false,
    },
  },
  setup(props: DetailLayoutProps, {emit}) {
    const {t} = useI18n();
    const ns = computed(() => props.storeNamespace);
    const store = useStore();
    const state = store.state[ns.value] as BaseStoreState;
const canManage=computed(()=>canManageResource(store,state.form,ns.value));

    const computedNavItems = computed<NavItem[]>(() => state.allList.map((d: BaseModel) => {
      const {navItemNameKey} = props;
      return {
        id: d._id,
        title: d[navItemNameKey],
      } as NavItem;
    }));

    const {
      activeId,
      activeTabName,
      navSidebar,
      getForm,
    } = useDetail(ns.value);

    // get form before mount
    onBeforeMount(getForm);

    // get all list before mount
    onBeforeMount(async () => {
      if (IGNORE_GET_ALL_NS.includes(ns.value)) return;
      await store.dispatch(`${ns.value}/getAllList`);
    });

    // scroll nav sidebar after mounted
    onMounted(() => {
      if (!navSidebar.value) return;
      navSidebar.value.scroll(activeId.value);
    });

    // reset form before unmount
    onBeforeUnmount(() => {
      if (!activeTabName.value) {
        store.commit(`${ns.value}/resetForm`);
      }
    });

    return {
      canManage,
      ...useDetail(ns.value),
      computedNavItems,
      t,
    };
  },
});
</script>

<style lang="scss" scoped>
.detail-layout {
  display: flex;
  height: 100%;

  .inline-detail-actions {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 0 8px;
  }

  &.collapsed {
    .sidebar {
      flex: 0 0 0;
    }

    .content {
      flex: 1 0 100%;
      max-width: 100%;
    }
  }

  .sidebar {
    flex: 0 0 var(--cl-nav-sidebar-width);
    width: 0;
    transition: flex var(--cl-nav-sidebar-collapse-transition-duration);
    border-right: 1px solid var(--cl-info-plain-color);
    background-color: #ffffff;
  }

  .content {
    flex: 1 0 calc(100% - var(--cl-nav-sidebar-width));
    width: var(--cl-nav-sidebar-width);
    max-width: calc(100% - var(--cl-nav-sidebar-width));
    background-color: var(--cl-container-white-bg);
    display: flex;
    flex-direction: column;

    .nav-actions {
      height: fit-content;
    }

    .content-container {
      flex: 1;
    }
  }

  .actions-toggle {
    display: flex;
    align-items: center;
    height: var(--cl-nav-tabs-height);
    color: var(--cl-info-color);
    cursor: pointer;
    padding: 0 20px;
    border-left: 1px solid var(--cl-container-border-color);

    .icon {
      transition: all var(--cl-default-transition-duration);
    }

    &.collapsed {
      .icon {
        transform: rotate(180deg);
      }
    }
  }
}
</style>
