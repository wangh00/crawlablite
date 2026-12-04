import {RouteRecordRaw} from 'vue-router';
export default [{name:'NetworkMounts',path:'mounts',meta:{requiresAdmin:true},component:()=>import('@/views/mount/NetworkMounts.vue')}] as RouteRecordRaw[];
