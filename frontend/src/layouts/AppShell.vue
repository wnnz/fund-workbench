<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { BarChart3, Bell, BriefcaseBusiness, ChevronUp, Database, FileText, GitCompareArrows, KeyRound, LogOut, Search, Settings, Sparkles, Star, Users, X } from '@lucide/vue'
import { useAuthStore } from '@/stores/auth'
import { ApiError, put } from '@/api/client'

const auth = useAuthStore()
const router = useRouter()
const accountMenuOpen=ref(false);const passwordDialog=ref(false);const passwordSaving=ref(false);const passwordError=ref('');const passwordMessage=ref('');const passwordForm=reactive({currentPassword:'',newPassword:'',confirmPassword:''})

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
  { to: '/admin/settings', label: '系统参数', icon: Settings },
]

async function logout() { await auth.logout(); await router.push('/login') }
function openPassword(){accountMenuOpen.value=false;passwordDialog.value=true;passwordError.value='';passwordMessage.value='';Object.assign(passwordForm,{currentPassword:'',newPassword:'',confirmPassword:''})}
async function changePassword(){passwordError.value='';passwordMessage.value='';if(passwordForm.newPassword!==passwordForm.confirmPassword){passwordError.value='两次输入的新密码不一致';return}passwordSaving.value=true;try{await put('/api/me/password',{currentPassword:passwordForm.currentPassword,newPassword:passwordForm.newPassword});passwordMessage.value='密码修改成功，其他设备上的登录已退出';Object.assign(passwordForm,{currentPassword:'',newPassword:'',confirmPassword:''})}catch(reason){passwordError.value=reason instanceof ApiError?reason.message:'密码修改失败'}finally{passwordSaving.value=false}}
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
        <div v-if="accountMenuOpen" class="account-menu"><button type="button" @click="openPassword"><KeyRound :size="16"/>修改密码</button><button type="button" @click="logout"><LogOut :size="16"/>退出登录</button></div>
        <button class="account-block" type="button" :aria-expanded="accountMenuOpen" @click="accountMenuOpen=!accountMenuOpen"><div><strong>{{ auth.user?.displayName }}</strong><small>{{ auth.user?.role === 'admin' ? '管理员' : '成员' }}</small></div><ChevronUp :size="18" :class="{rotated:!accountMenuOpen}"/></button>
      </div>
    </aside>

    <main class="main-content"><RouterView /></main>
    <div v-if="passwordDialog" class="modal-backdrop account-modal"><form class="password-card" @submit.prevent="changePassword"><div class="section-header"><div><h2>修改密码</h2><span class="source-line">修改后保留当前登录，其他会话将退出。</span></div><button class="icon-button" type="button" aria-label="关闭修改密码" @click="passwordDialog=false"><X :size="18"/></button></div><div class="field"><label for="current-password">当前密码</label><input id="current-password" v-model="passwordForm.currentPassword" class="text-input" type="password" autocomplete="current-password" required/></div><div class="field"><label for="new-password">新密码</label><input id="new-password" v-model="passwordForm.newPassword" class="text-input" type="password" autocomplete="new-password" required/></div><div class="field"><label for="confirm-new-password">确认新密码</label><input id="confirm-new-password" v-model="passwordForm.confirmPassword" class="text-input" type="password" autocomplete="new-password" required/></div><div v-if="passwordError" class="error-banner">{{passwordError}}</div><div v-if="passwordMessage" class="success-banner">{{passwordMessage}}</div><div class="form-actions"><button class="button" type="button" @click="passwordDialog=false">取消</button><button class="button primary" type="submit" :disabled="passwordSaving">{{passwordSaving?'正在修改':'确认修改'}}</button></div></form></div>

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
