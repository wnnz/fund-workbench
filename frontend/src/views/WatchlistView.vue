<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Search, Star } from '@lucide/vue'
import { del, get } from '@/api/client'
import FundTable from '@/components/FundTable.vue'
import type { Fund, FundPage } from '@/types'

const page = ref<FundPage>({ items: [], total: 0, page: 1, pageSize: 100 })
const loading = ref(true)
const error = ref('')
async function load(){loading.value=true;try{page.value=(await get<FundPage>('/api/me/watchlist')).data}catch{error.value='自选列表加载失败'}finally{loading.value=false}}
async function remove(fund:Fund){await del(`/api/me/watchlist/${fund.code}`);page.value.items=page.value.items.filter((item)=>item.code!==fund.code);page.value.total--}
onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header"><div><h1>我的支付宝自选</h1><p>这里的可买状态来自你的确认，不代表支付宝实时销售状态。</p></div><div class="header-actions"><RouterLink class="button" to="/discover"><Search :size="16" />继续找基金</RouterLink></div></header>
    <div class="watch-summary"><Star :size="19" aria-hidden="true" /><strong>{{ page.total }}</strong><span>只已确认或关注的基金</span></div>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <FundTable :items="page.items" :loading="loading" removable @remove="remove" @add="() => {}" />
  </div>
</template>

<style scoped>
.watch-summary { display: flex; align-items: baseline; gap: 8px; padding: 14px 2px; border-top: 1px solid var(--border); border-bottom: 1px solid var(--border); color: var(--text-muted); }
.watch-summary svg { color: var(--warning); align-self: center; }
.watch-summary strong { font-size: 24px; color: var(--text); }
</style>
