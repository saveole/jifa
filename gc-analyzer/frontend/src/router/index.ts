import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { title: 'Dashboard' },
  },
  {
    path: '/files',
    name: 'Files',
    component: () => import('@/views/Files.vue'),
    meta: { title: 'Files' },
  },
  {
    path: '/files/:id',
    name: 'FileDetail',
    component: () => import('@/views/FileDetail.vue'),
    meta: { title: 'File Details' },
  },
  {
    path: '/files/:id/events',
    name: 'Events',
    component: () => import('@/views/Events.vue'),
    meta: { title: 'GC Events' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  const title = to.meta.title as string
  if (title) {
    document.title = `${title} | GC Analyzer`
  }
  next()
})

export default router
