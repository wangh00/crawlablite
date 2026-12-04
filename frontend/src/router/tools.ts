import {RouteRecordRaw} from 'vue-router';
export default [
  {name:'Tools',path:'tools',component:()=>import('@/views/tools/Tools.vue')},
  {name:'YearbookTool',path:'tools/yearbook',component:()=>import('@/views/tools/Yearbook.vue')},
] as RouteRecordRaw[];
