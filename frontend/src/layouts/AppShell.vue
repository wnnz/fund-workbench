<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { BarChart3, Bell, BriefcaseBusiness, ChevronUp, Database, FileText, GitCompareArrows, KeyRound, LogOut, ScrollText, Search, Settings, Sparkles, Star, Users } from '@lucide/vue'
import { useAuthStore } from '@/stores/auth'
import AIChatAssistant from '@/components/AIChatAssistant.vue'
import ExplainSurface from '@/components/ExplainSurface.vue'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const accountMenuOpen=ref(false)

const mainNav = [
  { to: '/discover', label: '发现基金', icon: Search },
  { to: '/watchlist', label: '我的自选', icon: Star },
  { to: '/compare', label: '基金对比', icon: GitCompareArrows },
  { to: '/alerts', label: '研究提醒', icon: Bell },
  { to: '/portfolio', label: '模拟组合', icon: BriefcaseBusiness },
  { to: '/advice', label: '投资助手', icon: Sparkles },
  { to: '/reports', label: '研究报告', icon: FileText },
]
const adminNav = [
  { to: '/admin/data', label: '数据状态', icon: Database },
]
const systemNav = [
  { to: '/admin/users', label: '用户管理', icon: Users },
  { to: '/admin/logs', label: '系统日志', icon: ScrollText },
  { to: '/admin/settings', label: '系统参数', icon: Settings },
  { to: '/admin/ai', label: 'AI 管理', icon: Sparkles },
]

async function logout() { await auth.logout(); await router.push('/login') }
async function openSettings(){accountMenuOpen.value=false;await router.push('/settings')}
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar" aria-label="主导航">
      <div class="brand"><BarChart3 :size="22" aria-hidden="true" /><span>基金分析系统</span></div>
      <nav>
        <RouterLink v-for="item in mainNav" :key="item.to" :to="item.to" class="nav-link">
          <component :is="item.icon" :size="18" aria-hidden="true" /><span>{{ item.label }}</span>
        </RouterLink>
        <div v-if="auth.isAdmin" class="nav-section">数据管理</div>
        <RouterLink v-for="item in auth.isAdmin ? adminNav : []" :key="item.to" :to="item.to" class="nav-link">
          <component :is="item.icon" :size="18" aria-hidden="true" /><span>{{ item.label }}</span>
        </RouterLink>
        <div v-if="auth.isAdmin" class="nav-section">系统管理</div>
        <RouterLink v-for="item in auth.isAdmin ? systemNav : []" :key="item.to" :to="item.to" class="nav-link">
          <component :is="item.icon" :size="18" aria-hidden="true" /><span>{{ item.label }}</span>
        </RouterLink>
      </nav>
      <div class="account-area">
        <div v-if="accountMenuOpen" class="account-menu"><button type="button" @click="openSettings"><KeyRound :size="16"/>个人设置</button><button type="button" @click="logout"><LogOut :size="16"/>退出登录</button></div>
        <button class="account-block" type="button" :aria-expanded="accountMenuOpen" @click="accountMenuOpen=!accountMenuOpen"><div><strong>{{ auth.user?.displayName }}</strong><small>{{ auth.user?.role === 'admin' ? '管理员' : '成员' }}</small></div><ChevronUp :size="18" :class="{rotated:!accountMenuOpen}"/></button>
      </div>
    </aside>

	    <main class="main-content">
	      <ExplainSurface v-if="route.meta.aiEnabled">
	        <RouterView v-slot="{ Component }">
	          <KeepAlive include="DiscoverView">
	            <component :is="Component" />
	          </KeepAlive>
	        </RouterView>
	      </ExplainSurface>
	      <RouterView v-else />
	    </main>
    <AIChatAssistant v-if="route.meta.aiEnabled" />

    <nav class="mobile-nav" :class="{ 'admin-mobile-nav': auth.isAdmin }" aria-label="移动端主导航">
      <RouterLink v-for="item in mainNav" :key="item.to" :to="item.to">
        <component :is="item.icon" :size="19" aria-hidden="true" /><span>{{ item.label }}</span>
      </RouterLink>
      <RouterLink v-for="item in auth.isAdmin ? adminNav.slice(0, 1) : []" :key="item.to" :to="item.to">
        <component :is="item.icon" :size="19" aria-hidden="true" /><span>{{ item.label }}</span>
      </RouterLink>
      <RouterLink v-for="item in auth.isAdmin ? systemNav : []" :key="item.to" :to="item.to">
        <component :is="item.icon" :size="19" aria-hidden="true" /><span>{{ item.label }}</span>
      </RouterLink>
      <RouterLink to="/settings"><KeyRound :size="19" aria-hidden="true" /><span>个人设置</span></RouterLink>
      <button type="button" aria-label="退出登录" @click="logout"><LogOut :size="19" aria-hidden="true" /><span>退出</span></button>
    </nav>
  </div>
</template>
