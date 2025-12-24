import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: '/material'
    },
    {
      path: '/material',
      name: 'material',
      component: () => import('../views/MaterialManagement.vue'),
      meta: { title: '物料管理' }
    },
    {
      path: '/bom',
      name: 'bom',
      component: () => import('../views/BomManagement.vue'),
      meta: { title: '产品BOM管理' }
    },
    {
      path: '/produce',
      name: 'produce',
      component: () => import('../views/ProduceTaskManagement.vue'),
      meta: { title: '生产任务管理' }
    }
  ],
})

export default router
