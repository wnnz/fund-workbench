<script setup lang="ts">
import { useRouter } from 'vue-router'
import { BarChart3, Bell, BriefcaseBusiness, Database, FileText, GitCompareArrows, LogOut, Search, Star, Users } from '@lucide/vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

const mainNav = [
  { to: '/discover', label: '发现基金', icon: Search },
  { to: '/watchlist', label: '我的自选', icon: Star },
  { to: '/compare', label: '基金对比', icon: GitCompareArrows },
  { to: '/alerts', label: '研究提醒', icon: Bell },
  { to: '/portfolio', label: '模拟组合', icon: BriefcaseBusiness },
  { to: '/reports', label: '研究报告', icon: FileText },
]
const adminNav = [
  { to: '/admin/data', label: '数据状态', icon: Database },
  { to: '/admin/users', label: '成员管理', icon: Users },
]

async function logout() { await auth.logout(); await router.push('/login') }
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar" aria-label="主导航">
      <div class="brand"><BarChart3 :size="22" aria-hidden="true" /><span>基金分析系统</span></div>
      <nav>
        <RouterLink v-for="item in mainNav" :key="item.to" :to="item.to" class="nav-link">
          <component :is="item.icon" :size="18" aria-hidden="true" /><span>{{ item.label }}</span>
        </RouterLink>
        <div v-if="auth.isAdmin" class="nav-section">管理</div>
        <RouterLink v-for="item in auth.isAdmin ? adminNav : []" :key="item.to" :to="item.to" class="nav-link">
          <component :is="item.icon" :size="18" aria-hidden="true" /><span>{{ item.label }}</span>
        </RouterLink>
      </nav>
      <div class="account-block">
        <div><strong>{{ auth.user?.displayName }}</strong><small>{{ auth.user?.role === 'admin' ? '管理员' : '成员' }}</small></div>
        <button class="icon-button" type="button" aria-label="退出登录" @click="logout"><LogOut :size="18" /></button>
      </div>
    </aside>

    <main class="main-content"><RouterView /></main>

    <nav class="mobile-nav" :class="{ 'admin-mobile-nav': auth.isAdmin }" aria-label="移动端主导航">
      <RouterLink v-for="item in mainNav" :key="item.to" :to="item.to">
        <component :is="item.icon" :size="19" aria-hidden="true" /><span>{{ item.label }}</span>
      </RouterLink>
      <RouterLink v-for="item in auth.isAdmin ? adminNav.slice(0, 1) : []" :key="item.to" :to="item.to">
        <component :is="item.icon" :size="19" aria-hidden="true" /><span>{{ item.label }}</span>
      </RouterLink>
      <button type="button" aria-label="退出登录" @click="logout"><LogOut :size="19" aria-hidden="true" /><span>退出</span></button>
    </nav>
  </div>
</template>
