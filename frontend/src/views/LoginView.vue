<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { BarChart3, LogIn } from '@lucide/vue'
import { ApiError } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const username = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(username.value, password.value)
    await router.replace(typeof route.query.next === 'string' ? route.query.next : '/discover')
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : '暂时无法连接服务'
  } finally { loading.value = false }
}
</script>

<template>
  <div class="login-page">
    <section class="login-panel">
      <div class="login-brand"><BarChart3 :size="24" aria-hidden="true" />基金分析系统</div>
      <h1>登录研究台</h1>
      <p>使用你的局域网研究账号访问。</p>
      <form class="login-form" @submit.prevent="submit">
        <div class="field"><label for="username">用户名</label><input id="username" v-model.trim="username" class="text-input" autocomplete="username" required /></div>
        <div class="field"><label for="password">密码</label><input id="password" v-model="password" class="text-input" type="password" autocomplete="current-password" required /></div>
        <div v-if="error" class="error-banner" role="alert">{{ error }}</div>
        <button class="button primary" type="submit" :disabled="loading"><LogIn :size="17" aria-hidden="true" />{{ loading ? '正在登录' : '登录' }}</button>
      </form>
      <p class="auth-switch">还没有账号？<RouterLink to="/register">注册新账号</RouterLink></p>
    </section>
    <aside class="login-context" aria-label="系统数据边界">
      <div class="context-lines">
        <div class="context-item"><strong>公开数据</strong><span>分析场外公募基金，不读取支付宝账户或交易记录。</span></div>
        <div class="context-item"><strong>用户确认</strong><span>支付宝可买状态由每位用户自行标记，并保留确认时间。</span></div>
        <div class="context-item"><strong>实验模型</strong><span>概率仅在历史验证通过时展示，不构成买卖建议。</span></div>
      </div>
    </aside>
  </div>
</template>
<style scoped>.auth-switch{margin-top:18px;color:var(--text-muted)}.auth-switch a{color:var(--primary);font-weight:600}</style>
