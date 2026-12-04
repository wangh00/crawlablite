<template>
  <section class="home home-dashboard" :aria-busy="loading">
    <header class="modern-list-heading home-heading">
      <div>
        <h1>{{ t('router.menuItems.home') }}</h1>
      </div>
      <div class="home-refresh-controls">
        <span v-if="updatedAt" class="home-updated">{{ t('modernUi.homeUpdated', {time: updatedAt}) }}</span>
        <el-button :loading="loading" :disabled="loading" @click="refresh">
          <font-awesome-icon v-if="!loading" :icon="['fa', 'sync-alt']" aria-hidden="true"/>
          <span>{{ t('modernUi.homeRefresh') }}</span>
        </el-button>
      </div>
    </header>

    <div v-if="loadError" class="home-load-error" role="alert">
      {{ t(hasData ? 'modernUi.homeStaleData' : 'modernUi.homeLoadFailed') }}
    </div>

    <div class="home-metrics-grid" :aria-label="t('modernUi.homeOverview')">
      <component
        :is="m.path ? 'button' : 'article'"
        v-for="m in metrics"
        :key="m.key"
        :type="m.path ? 'button' : undefined"
        class="home-metric"
        :class="{'is-link': !!m.path, 'has-errors': m.key === 'error_tasks' && Number(m.value) > 0}"
        v-track="{code: 'click_home', params: {metricName: m.name}}"
        @click="onMetricClick(m)"
      >
        <span class="home-metric-label">{{ t(m.key === 'results' ? 'modernUi.homeRecentResults' : m.name) }}</span>
        <span class="home-metric-icon" aria-hidden="true"><font-awesome-icon :icon="m.icon"/></span>
        <strong class="home-metric-value">{{ hasData ? formatCount(m.value, locale) : '—' }}</strong>
        <span class="home-metric-hint">{{ t(metricHint(m.key)) }}</span>
        <font-awesome-icon v-if="m.path" :icon="['fa', 'arrow-right']" class="home-metric-arrow" aria-hidden="true"/>
      </component>
    </div>

    <article class="home-panel home-trend-panel">
      <header class="home-panel-heading">
        <div><h2>{{ t('modernUi.homeTrend') }}</h2></div>
        <span class="home-period">{{ rangeLabel }}</span>
      </header>
      <div class="home-trend-body">
        <cl-line-chart v-if="hasData && hasTrendData" :config="chartConfig" is-time-series label-key="date"/>
        <div v-else class="home-empty" role="status">
          <font-awesome-icon :icon="['fa', 'chart-line']" aria-hidden="true"/>
          <p>{{ t(!hasData ? (loading ? 'modernUi.homeLoading' : 'modernUi.homeAwaitingData') : 'modernUi.homeNoActivity') }}</p>
        </div>
      </div>
    </article>

    <div class="home-distribution-grid">
      <article v-for="group in distributionGroups" :key="group.key" class="home-panel">
        <header class="home-panel-heading">
          <div><h2>{{ t(group.title) }}</h2></div>
          <router-link :to="group.path" class="home-panel-link" :aria-label="t(group.viewLabel)">
            {{ t('modernUi.homeViewAll') }}<font-awesome-icon :icon="['fa', 'arrow-right']" aria-hidden="true"/>
          </router-link>
        </header>
        <ul v-if="hasData && group.items.length" class="home-distribution-list">
          <li v-for="item in group.items" :key="item.key">
            <div class="home-distribution-label">
              <span class="home-distribution-name" :title="item.label">{{ item.label }}</span>
              <span class="home-distribution-count">{{ formatCount(item.count, locale) }}<small>{{ item.share.toFixed(1) }}%</small></span>
            </div>
            <div class="home-share-track" aria-hidden="true"><span :style="{width: item.share + '%', backgroundColor: item.color}"/></div>
          </li>
        </ul>
        <div v-else class="home-empty home-distribution-empty">
          <p>{{ t(!hasData ? (loading ? 'modernUi.homeLoading' : 'modernUi.homeAwaitingData') : 'modernUi.homeNoTasks') }}</p>
        </div>
      </article>
    </div>
  </section>
</template>

<script lang="ts">
import {computed, defineComponent, onBeforeUnmount, onMounted, ref} from 'vue';
import {useI18n} from 'vue-i18n';
import {useRouter} from 'vue-router';
import dayjs from 'dayjs';
import useRequest from '@/services/request';
import {spanDateRange} from '@/utils/stats';
import {formatCount, parseCount, taskDistribution, dashboardPalette, homeTrendOption} from './dashboard';
import {useTheme} from '@/utils/theme';

export default defineComponent({
  name: 'Home',
  setup() {
    const {t, locale} = useI18n();
    const router = useRouter();
    const {isDark} = useTheme();
    const {get} = useRequest();
    const loading = ref(false), hasData = ref(false), loadError = ref(false), updatedAt = ref('');
    let disposed = false;
    const dateRange = ref({start: dayjs().subtract(30, 'day'), end: dayjs()});
    const rangeLabel = computed(() => dateRange.value.start.format('MM.DD') + ' — ' + dateRange.value.end.format('MM.DD'));
    const metrics = ref<MetricMeta[]>([
      {key: 'nodes', name: 'views.home.metrics.nodes', icon: ['fa', 'server'], value: 0, path: '/nodes'},
      {key: 'projects', name: 'views.home.metrics.projects', icon: ['fa', 'project-diagram'], value: 0, path: '/projects'},
      {key: 'spiders', name: 'views.home.metrics.spiders', icon: ['fa', 'spider'], value: 0, path: '/spiders'},
      {key: 'schedules', name: 'views.home.metrics.schedules', icon: ['fa', 'clock'], value: 0, path: '/schedules'},
      {key: 'tasks', name: 'views.home.metrics.tasks', icon: ['fa', 'tasks'], value: 0, path: '/tasks'},
      {key: 'error_tasks', name: 'views.home.metrics.error_tasks', icon: ['fa', 'exclamation-triangle'], value: 0, path: '/tasks'},
      {key: 'results', name: 'views.home.metrics.results', icon: ['fa', 'table'], value: 0},
      {key: 'users', name: 'views.home.metrics.users', icon: ['fa', 'users'], value: 0, path: '/users'},
    ]);
    const metricHint = (key: string) => key === 'nodes' ? 'modernUi.homeActiveNodes'
      : key === 'error_tasks' ? 'modernUi.homeErrorTasks' : key === 'results' ? 'modernUi.homeRegisteredResults' : 'modernUi.homeAllTime';
    const dailyConfig = ref<EChartsConfig>({
      dataMetas: [
        {key: 'tasks', name: 'modernUi.homeTaskCount', yAxisIndex: 0},
        {key: 'results', name: 'modernUi.homeResultCount', yAxisIndex: 1},
      ],
      data: [],
    });
    const palette = computed(() => dashboardPalette(isDark.value));
    const chartConfig = computed(() => ({...dailyConfig.value, option: homeTrendOption(isDark.value)}));
    const hasTrendData = computed(() => dailyConfig.value.data.some(row => Number(row.tasks) > 0 || Number(row.results) > 0));
    const groupedTasks = ref({by_status: [] as StatsResult[], by_node: [] as StatsResult[], by_spider: [] as StatsResult[]});
    const statusLabel = (status: string) => status in palette.value.status ? t('components.task.status.label.' + status) : status;
    const distributionGroups = computed(() => [
      {key: 'status', title: 'modernUi.homeStatus', path: '/tasks', viewLabel: 'modernUi.homeViewTasks',
        items: taskDistribution(groupedTasks.value.by_status, 'status', t('components.task.status.label.unknown'), palette.value.text, statusLabel, palette.value.status)},
      {key: 'node', title: 'modernUi.homeNodes', path: '/nodes', viewLabel: 'modernUi.homeViewNodes',
        items: taskDistribution(groupedTasks.value.by_node, 'node_name', t('modernUi.homeUnknownNode'), palette.value.results)},
      {key: 'spider', title: 'modernUi.homeSpiders', path: '/spiders', viewLabel: 'modernUi.homeViewSpiders',
        items: taskDistribution(groupedTasks.value.by_spider, 'spider_name', t('modernUi.homeUnknownSpider'), palette.value.spider)},
    ]);
    // Keep the original three read-only statistics endpoints and their server-defined scope.
    // Publish a complete snapshot only after all reads succeed; never replace failed reads with zero.
    const refresh = async () => {
      if (loading.value || disposed) return;
      loading.value = true;
      loadError.value = false;
      try {
        const [overview, daily, tasks] = await Promise.allSettled([
          get('/stats/overview'), get('/stats/daily'), get('/stats/tasks'),
        ]);
        if (disposed) return;
        if (overview.status !== 'fulfilled' || daily.status !== 'fulfilled' || tasks.status !== 'fulfilled') {
          loadError.value = true;
          return;
        }
        const overviewData = overview.value?.data, dailyData = daily.value?.data, taskData = tasks.value?.data;
        if (!overviewData || typeof overviewData !== 'object' || Array.isArray(overviewData)
          || (dailyData != null && !Array.isArray(dailyData)) || !taskData || typeof taskData !== 'object' || Array.isArray(taskData)) {
          loadError.value = true;
          return;
        }
        const now = dayjs();
        const nextDaily = spanDateRange(now.subtract(30, 'day'), now, dailyData || [], 'date');
        metrics.value.forEach(m => { m.value = parseCount(overviewData[m.key]) ?? '—'; });
        dailyConfig.value.data = nextDaily;
        groupedTasks.value = {by_status: taskData.by_status || [], by_node: taskData.by_node || [], by_spider: taskData.by_spider || []};
        dateRange.value = {start: now.subtract(30, 'day'), end: now};
        updatedAt.value = now.format('MM-DD HH:mm:ss');
        hasData.value = true;
      } catch {
        if (!disposed) loadError.value = true;
      } finally {
        if (!disposed) loading.value = false;
      }
    };
    const onMetricClick = (m: MetricMeta) => { if (m.path) router.push(m.path); };
    onMounted(refresh);
    onBeforeUnmount(() => { disposed = true; });
    return {t, locale, metrics, metricHint, formatCount, dailyConfig, chartConfig, hasTrendData, distributionGroups,
      loading, hasData, loadError, updatedAt, rangeLabel, refresh, onMetricClick};
  },
});
</script>
