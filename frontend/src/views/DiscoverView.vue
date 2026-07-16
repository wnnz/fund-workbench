<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { RefreshCw, Search, Star } from '@lucide/vue'
import FundTable from '@/components/FundTable.vue'
import { ApiError, get, post, put } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { Fund, FundPage, SyncJob } from '@/types'

const categories = ['', '股票型', '混合型', '债券型', '指数型', 'QDII', 'FOF', '货币型']
const query = ref('')
const category = ref('')
const page = ref(1)
const pageSize = 25
const result = ref<FundPage>({ items: [], total: 0, page: 1, pageSize })
const loading = ref(false)
const error = ref('')
const auth = useAuthStore()
let timer: ReturnType<typeof setTimeout> | undefined

async function load() {
  loading.value = true; error.value = ''
  const params = new URLSearchParams({ query: query.value, category: category.value, page: String(page.value), pageSize: String(pageSize) })
  try { result.value = (await get<FundPage>(`/api/funds?${params}`)).data }
  catch (reason) { error.value = reason instanceof ApiError ? reason.message : '基金数据加载失败' }
  finally { loading.value = false }
}

watch([query, category], () => { page.value = 1; clearTimeout(timer); timer = setTimeout(load, 280) })
watch(page, load)
onMounted(load)

async function add(fund: Fund) {
  try {
    await put(`/api/me/watchlist/${fund.code}`, { alipayConfirmed: true, note: '已在支付宝确认可买' })
    fund.watchlist = { alipayConfirmedAt: new Date().toISOString(), note: '已在支付宝确认可买' }
  } catch (reason) { error.value = reason instanceof ApiError ? reason.message : '加入自选失败' }
}

async function syncUniverse() {
  try { const job = (await post<SyncJob>('/api/admin/sync/sync-universe')).data; error.value = `同步任务已提交：${job.id.slice(0, 8)}` }
  catch (reason) { error.value = reason instanceof ApiError ? reason.message : '无法启动同步任务' }
}
</script>

<template>
  <div class="page">
    <header class="page-header">
      <div><h1>发现基金</h1><p>搜索公开场外基金，在同类范围内比较收益、风险与数据完整度。</p></div>
      <div v-if="auth.isAdmin" class="header-actions"><button class="button" type="button" @click="syncUniverse"><RefreshCw :size="16" />同步基金全集</button></div>
    </header>

    <div class="toolbar">
      <div class="field grow"><label for="fund-search">名称、代码或拼音</label><div class="input-with-icon"><Search :size="17" aria-hidden="true" /><input id="fund-search" v-model="query" class="text-input" placeholder="例如 000001 或 华夏成长" /></div></div>
      <div class="field"><label for="fund-category">基金类型</label><select id="fund-category" v-model="category" class="select-input"><option v-for="item in categories" :key="item" :value="item">{{ item || '全部类型' }}</option></select></div>
      <RouterLink class="button" to="/watchlist"><Star :size="16" />查看支付宝自选</RouterLink>
    </div>
    <div v-if="error" class="error-banner" role="status">{{ error }}</div>
    <FundTable :items="result.items" :loading="loading" @add="add" @remove="() => {}" />
    <div class="pagination">
      <span>共 {{ result.total.toLocaleString('zh-CN') }} 只基金 · 第 {{ page }} 页</span>
      <div class="pagination-actions"><button class="button compact" type="button" :disabled="page <= 1" @click="page--">上一页</button><button class="button compact" type="button" :disabled="page * pageSize >= result.total" @click="page++">下一页</button></div>
    </div>
  </div>
</template>

<style scoped>
.input-with-icon { position: relative; }
.input-with-icon > svg { position: absolute; z-index: 1; left: 11px; top: 10px; color: var(--text-muted); }
.input-with-icon .text-input { padding-left: 36px; }
</style>
