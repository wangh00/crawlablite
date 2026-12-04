import {RouteRecordRaw} from 'vue-router';

export default [
  {
    name: 'UsageGuide',
    path: 'guide',
    component: () => import('@/views/guide/UsageGuide.vue'),
  },
] as Array<RouteRecordRaw>;
