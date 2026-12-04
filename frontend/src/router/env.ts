import {RouteRecordRaw} from 'vue-router';

const endpoint = 'env';

export default [
  {
    name:'RuntimeEnvironments',path:'runtime-environments',
    component:()=>import('@/views/env/RuntimeEnvironments.vue'),
    redirect:to=>({path:'/runtime-environments/python',query:to.query}),
    children:[
      {name:'RuntimeEnvironmentsPython',path:'python',component:()=>import('@/views/env/deps/python/DependencyPython.vue')},
      {name:'RuntimeEnvironmentsNode',path:'node',component:()=>import('@/views/env/deps/node/DependencyNode.vue')},
    ],
  },
  {
    name: 'EnvDeps',
    path: `${endpoint}/deps`,
    redirect: to => {
      return {path:'/runtime-environments/python',query:to.query};
    }
  },
  {
    name: 'EnvDepsSettings',
    path: `${endpoint}/deps/settings`,
    redirect:to=>({path:'/runtime-environments/python',query:to.query}),
  },
  {
    name: 'EnvDepsPython',
    path: `${endpoint}/deps/python`,
    redirect:to=>({path:'/runtime-environments/python',query:to.query}),
  },
  {
    name: 'EnvDepsNode',
    path: `${endpoint}/deps/node`,
    redirect:to=>({path:'/runtime-environments/node',query:to.query}),
  }
] as Array<RouteRecordRaw>;
