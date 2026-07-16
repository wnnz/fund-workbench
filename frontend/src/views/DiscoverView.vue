<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { Filter, RefreshCw, Save, Search, Star, X } from '@lucide/vue'
import FundTable from '@/components/FundTable.vue'
import { ApiError, get, post, put } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { Fund, FundPage, SavedScreen, SyncJob } from '@/types'

const categories = ['', '股票型', '混合型', '债券型', '指数型', 'QDII', 'FOF', '货币型']
const query = ref('')
const category = ref('')
const page = ref(1)
const pageSize = 25
const result = ref<FundPage>({ items: [], total: 0, page: 1, pageSize })
const loading = ref(false)
const error = ref('')
const auth = useAuthStore()
const advanced = ref(false)
const filters = reactive({ manager: '', company: '', minReturn1y: '', maxDrawdown: '', minSharpe: '', minScore: '', minSize: '', maxSize: '', minAgeYears: '', sort: 'return1y_desc' })
const screens = ref<SavedScreen[]>([])
const screenName = ref('')
let timer: ReturnType<typeof setTimeout> | undefined

async function load() {
  loading.value = true; error.value = ''
  const params = new URLSearchParams({ query: query.value, category: category.value, page: String(page.value), pageSize: String(pageSize), sort: filters.sort })
  Object.entries(filters).forEach(([key,value]) => { if (value !== '' && key !== 'sort') params.set(key, ['minReturn1y','maxDrawdown'].includes(key) ? String(Number(value) / 100) : value) })
  try { result.value = (await get<FundPage>(`/api/funds?${params}`)).data }
  catch (reason) { error.value = reason instanceof ApiError ? reason.message : '基金数据加载失败' }
  finally { loading.value = false }
}

watch([query, category, filters], () => { page.value = 1; clearTimeout(timer); timer = setTimeout(load, 280) }, { deep: true })
watch(page, load)
async function loadScreens(){screens.value=(await get<SavedScreen[]>('/api/me/screens')).data}
async function saveScreen(){if(!screenName.value.trim())return;await post('/api/me/screens',{name:screenName.value.trim(),filters:{query:query.value,category:category.value,...filters}});screenName.value='';await loadScreens()}
function applyScreen(item:SavedScreen){const value=item.filters as Record<string,string>;query.value=value.query||'';category.value=value.category||'';Object.keys(filters).forEach((key)=>{(filters as Record<string,string>)[key]=value[key]|| (key==='sort'?'return1y_desc':'')});advanced.value=true}
function resetFilters(){Object.assign(filters,{manager:'',company:'',minReturn1y:'',maxDrawdown:'',minSharpe:'',minScore:'',minSize:'',maxSize:'',minAgeYears:'',sort:'return1y_desc'})}
onMounted(()=>{load();loadScreens()})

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
      <button class="button" type="button" @click="advanced=!advanced"><Filter :size="16" />高级筛选</button>
    </div>
    <section v-if="advanced" class="section filter-panel">
      <div class="section-header"><h2>高级筛选</h2><button class="icon-button" type="button" aria-label="关闭高级筛选" @click="advanced=false"><X :size="17" /></button></div>
      <div class="filter-grid">
        <div class="field"><label>基金经理</label><input v-model="filters.manager" class="text-input" /></div><div class="field"><label>基金公司</label><input v-model="filters.company" class="text-input" /></div>
        <div class="field"><label>近1年收益不低于（%）</label><input v-model="filters.minReturn1y" class="text-input" type="number" /></div><div class="field"><label>最大回撤不差于（%）</label><input v-model="filters.maxDrawdown" class="text-input" type="number" placeholder="例如 -20" /></div>
        <div class="field"><label>Sharpe 不低于</label><input v-model="filters.minSharpe" class="text-input" type="number" step="0.1" /></div><div class="field"><label>研究分不低于</label><input v-model="filters.minScore" class="text-input" type="number" /></div>
        <div class="field"><label>最小规模（亿元）</label><input v-model="filters.minSize" class="text-input" type="number" /></div><div class="field"><label>最大规模（亿元）</label><input v-model="filters.maxSize" class="text-input" type="number" /></div>
        <div class="field"><label>成立至少（年）</label><input v-model="filters.minAgeYears" class="text-input" type="number" /></div><div class="field"><label>排序</label><select v-model="filters.sort" class="select-input"><option value="return1y_desc">近1年收益从高到低</option><option value="return1y_asc">近1年收益从低到高</option><option value="drawdown_desc">最大回撤更优</option><option value="sharpe_desc">Sharpe 更高</option><option value="score_desc">研究分更高</option><option value="size_asc">规模从小到大</option><option value="size_desc">规模从大到小</option></select></div>
      </div>
      <div class="saved-screen-row"><input v-model="screenName" class="text-input" placeholder="筛选方案名称" /><button class="button" type="button" @click="saveScreen"><Save :size="16" />保存方案</button><button class="button" type="button" @click="resetFilters">重置</button><button v-for="item in screens" :key="item.id" class="tag-button" type="button" @click="applyScreen(item)">{{ item.name }}</button></div>
    </section>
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
.filter-panel { margin-bottom: 16px; }
.filter-grid { display:grid;grid-template-columns:repeat(5,minmax(140px,1fr));gap:12px; }
.saved-screen-row { display:flex;gap:8px;align-items:end;flex-wrap:wrap;margin-top:16px; }.saved-screen-row .text-input{max-width:220px}.tag-button{padding:7px 10px;border:1px solid var(--border);background:var(--surface);border-radius:16px;color:var(--text)}
@media(max-width:1000px){.filter-grid{grid-template-columns:repeat(2,1fr)}}@media(max-width:600px){.filter-grid{grid-template-columns:1fr}}
</style>
