import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import LoginView from '@/views/LoginView.vue'
import RegisterView from '@/views/RegisterView.vue'
import AppShell from '@/layouts/AppShell.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
    { path: '/register', name: 'register', component: RegisterView, meta: { public: true } },
    {
      path: '/', component: AppShell,
      children: [
        { path: '', redirect: '/discover' },
        { path: 'discover', name: 'discover', component: () => import('@/views/DiscoverView.vue'), meta: { aiEnabled: true } },
        { path: 'funds/:code', name: 'fund-detail', component: () => import('@/views/FundDetailView.vue'), meta: { aiEnabled: true } },
        { path: 'watchlist', name: 'watchlist', component: () => import('@/views/WatchlistView.vue'), meta: { aiEnabled: true } },
        { path: 'compare', name: 'compare', component: () => import('@/views/CompareView.vue'), meta: { aiEnabled: true } },
        { path: 'alerts', name: 'alerts', component: () => import('@/views/AlertsView.vue'), meta: { aiEnabled: true } },
        { path: 'portfolio', name: 'portfolio', component: () => import('@/views/PortfolioView.vue'), meta: { aiEnabled: true } },
        { path: 'advice', name: 'advice', component: () => import('@/views/AdviceView.vue'), meta: { aiEnabled: true } },
        { path: 'reports', name: 'reports', component: () => import('@/views/ReportsView.vue'), meta: { aiEnabled: true } },
        { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
        { path: 'admin/data', name: 'admin-data', component: () => import('@/views/AdminDataView.vue'), meta: { admin: true } },
        { path: 'admin/users', name: 'admin-users', component: () => import('@/views/AdminUsersView.vue'), meta: { admin: true } },
        { path: 'admin/logs', name: 'admin-logs', component: () => import('@/views/AdminLogsView.vue'), meta: { admin: true } },
        { path: 'admin/settings', name: 'admin-settings', component: () => import('@/views/AdminSettingsView.vue'), meta: { admin: true } },
        { path: 'admin/ai', name: 'admin-ai', component: () => import('@/views/AdminAIView.vue'), meta: { admin: true } },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.initialized) await auth.bootstrap()
  if (!to.meta.public && !auth.user) return { name: 'login', query: { next: to.fullPath } }
  if ((to.name === 'login' || to.name === 'register') && auth.user) return { name: 'discover' }
  if (to.meta.admin && !auth.isAdmin) return { name: 'discover' }
})

export default router
