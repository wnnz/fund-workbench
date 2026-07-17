<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowLeft, BookmarkPlus, Check, RefreshCw } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { ApiError, get, post, put } from '@/api/client'
import ModelPanel from '@/components/ModelPanel.vue'
import NavChart from '@/components/NavChart.vue'
import type { AnalysisPayload, Fund, FundInsights, HoldingsPayload, NavPoint, SyncJob } from '@/types'
import { amount, date, decimal, percent, returnClass } from '@/utils/format'

const route = useRoute()
const code = computed(() => String(route.params.code))
const fund = ref<Fund | null>(null)
const nav = ref<NavPoint[]>([])
const analysis = ref<AnalysisPayload>({})
const holdings = ref<HoldingsPayload>({ holdings: [], industries: [] })
const insights = ref<FundInsights>({ holdingChanges: { periods: [], changes: [] }, modelHistory: [] })
const loading = ref(true)
const refreshing = ref(false)
const autoRefreshing = ref(false)
const error = ref('')

async function load() {
  loading.value = true; error.value = ''
  try {
    const [fundResponse, navResponse, analysisResponse, holdingsResponse, insightsResponse] = await Promise.all([
      get<Fund>(`/api/funds/${code.value}`), get<NavPoint[]>(`/api/funds/${code.value}/nav`), get<AnalysisPayload>(`/api/funds/${code.value}/analysis`), get<HoldingsPayload>(`/api/funds/${code.value}/holdings`), get<FundInsights>(`/api/funds/${code.value}/insights`),
    ])
    fund.value = fundResponse.data
    nav.value = navResponse.data ?? []
    analysis.value = analysisResponse.data ?? {}
    const holdingData = holdingsResponse.data
    holdings.value = { holdings: holdingData?.holdings ?? [], industries: holdingData?.industries ?? [] }
    const insightData = insightsResponse.data
    insights.value = {
      holdingChanges: { periods: insightData?.holdingChanges?.periods ?? [], changes: insightData?.holdingChanges?.changes ?? [] },
      modelHistory: insightData?.modelHistory ?? [],
    }
  } catch (reason) { error.value = reason instanceof ApiError ? reason.message : '基金详情加载失败' }
  finally { loading.value = false }
}

function needsAutoRefresh() {
  if (!fund.value || !analysis.value.analysis || nav.value.length === 0) return true
  const lastDate = analysis.value.analysis.metrics?.lastDate || analysis.value.analysis.asOf
  const timestamp = lastDate ? Date.parse(lastDate) : Number.NaN
  return !Number.isFinite(timestamp) || Date.now() - timestamp > 10 * 24 * 60 * 60 * 1000
}

async function initialize() {
  await load()
  if (!error.value && needsAutoRefresh()) {
    autoRefreshing.value = true
    try { await refresh() }
    finally { autoRefreshing.value = false }
  }
}
onMounted(initialize)

async function addWatchlist() {
  if (!fund.value) return
  await put(`/api/me/watchlist/${fund.value.code}`, { alipayConfirmed: true, note: '' })
  fund.value.watchlist = { alipayConfirmedAt: new Date().toISOString() }
}

async function refresh() {
  refreshing.value = true; error.value = ''
  try {
    const job = (await post<SyncJob>(`/api/funds/${code.value}/refresh`)).data
    for (let attempt = 0; attempt < 120; attempt++) {
      await new Promise((resolve) => setTimeout(resolve, 1500))
      const current = (await get<SyncJob>(`/api/jobs/${job.id}`)).data
      if (current.status === 'completed') { await load(); return }
      if (current.status === 'failed') throw new Error(current.message || '刷新失败')
    }
    throw new Error('刷新超时，请稍后再查看')
  } catch (reason) { error.value = reason instanceof Error ? reason.message : '刷新失败' }
  finally { refreshing.value = false }
}

const metrics = computed(() => analysis.value.analysis?.metrics)
</script>

<template>
  <div class="page">
    <div v-if="loading" class="empty-state" role="status"><span class="spinner" />正在准备基金分析</div>
    <template v-else-if="fund">
      <header class="page-header fund-header">
        <div>
          <RouterLink class="back-link" to="/discover"><ArrowLeft :size="16" />返回基金列表</RouterLink>
          <h1>{{ fund.name }}</h1>
        </div>
        <div class="header-actions">
          <button class="button" type="button" :disabled="Boolean(fund.watchlist)" @click="addWatchlist"><Check v-if="fund.watchlist" :size="16" /><BookmarkPlus v-else :size="16" />{{ fund.watchlist ? '支付宝已确认' : '确认支付宝可买' }}</button>
          <button class="button primary" type="button" :disabled="refreshing" @click="refresh"><RefreshCw :size="16" :class="{ rotating: refreshing }" />{{ refreshing ? (autoRefreshing ? '自动分析中' : '分析更新中') : '刷新分析' }}</button>
        </div>
      </header>
      <div v-if="error" class="error-banner" role="alert">{{ error }}</div>

      <div class="metric-strip">
        <div class="metric"><label>近1年收益</label><strong :class="returnClass(metrics?.return1y)">{{ percent(metrics?.return1y) }}</strong></div>
        <div class="metric"><label>近3年收益</label><strong :class="returnClass(metrics?.return3y)">{{ percent(metrics?.return3y) }}</strong></div>
        <div class="metric"><label>最大回撤</label><strong class="negative">{{ percent(metrics?.maxDrawdown) }}</strong></div>
        <div class="metric"><label>年化波动</label><strong>{{ percent(metrics?.annualizedVolatility) }}</strong></div>
        <div class="metric"><label>Sharpe</label><strong>{{ decimal(metrics?.sharpe) }}</strong></div>
        <div class="metric"><label>同类研究分</label><strong>{{ metrics && analysis.analysis?.researchScore !== undefined ? decimal(analysis.analysis.researchScore, 1) : '—' }}</strong></div>
      </div>

      <section class="section">
        <div class="section-header"><div><h2>净值与回撤</h2><span class="source-line">数据源 {{ fund.source }} · 截止 {{ date(metrics?.lastDate || fund.dataAsOf) }}</span></div></div>
        <NavChart v-if="nav.length" :points="nav" :name="fund.name" />
        <div v-else class="empty-state">{{ refreshing ? '正在自动获取净值与分析数据' : '暂无净值数据' }}</div>
      </section>
      <section v-if="metrics" class="section"><div class="section-header"><div><h2>滚动收益与回撤周期</h2><span class="source-line">滚动1年收益用于观察不同买入时点的历史体验。</span></div></div><div class="metric-strip compact-metrics"><div class="metric"><label>滚动1年最差</label><strong>{{percent(metrics.rolling1yMin)}}</strong></div><div class="metric"><label>滚动1年中位</label><strong>{{percent(metrics.rolling1yMedian)}}</strong></div><div class="metric"><label>滚动1年最好</label><strong>{{percent(metrics.rolling1yMax)}}</strong></div><div class="metric"><label>当前回撤</label><strong>{{percent(metrics.currentDrawdown)}}</strong></div><div class="metric"><label>最长回撤周期</label><strong>{{metrics.longestDrawdownDays||0}} 天</strong></div><div class="metric"><label>90日正收益比例</label><strong>{{percent(metrics.positive90dRatio)}}</strong></div></div></section>
      <section class="section" v-if="insights.holdingChanges.changes.length">
        <div class="section-header"><div><h2>持仓变化</h2><span class="source-line">{{ insights.holdingChanges.periods.join(' → ') }}</span></div></div>
        <table class="data-table"><thead><tr><th>证券</th><th>变化</th><th>上期占比</th><th>本期占比</th><th>变动</th></tr></thead><tbody><tr v-for="item in insights.holdingChanges.changes.slice(0,15)" :key="item.code"><td><strong>{{item.name}}</strong><br><small class="muted">{{item.code}}</small></td><td><span class="change-badge" :class="item.status">{{({new:'新进',exited:'退出',increased:'增持',decreased:'减持',unchanged:'持平'} as Record<string,string>)[item.status]}}</span></td><td>{{percent(item.previousWeight)}}</td><td>{{percent(item.weight)}}</td><td :class="returnClass(item.delta)">{{percent(item.delta)}}</td></tr></tbody></table>
      </section>
      <section class="section" v-if="insights.modelHistory.length">
        <div class="section-header"><div><h2>模型历史与可信度</h2><span class="source-line">保留每次刷新后的验证结果，用于观察模型衰减。</span></div></div>
        <table class="data-table"><thead><tr><th>训练截止</th><th>状态</th><th>上涨概率</th><th>实际20日</th><th>AUC</th><th>Brier / 基线</th><th>样本数</th></tr></thead><tbody><tr v-for="(item,index) in insights.modelHistory.slice(0,12)" :key="`${item.trainedThrough}-${index}`"><td>{{date(item.trainedThrough)}}</td><td>{{item.status}}</td><td>{{percent(item.probabilityUp)}}</td><td>{{item.realizedReturn===undefined?'待验证':percent(item.realizedReturn)}}</td><td>{{decimal(item.auc,3)}}</td><td>{{decimal(item.brier,3)}} / {{decimal(item.baselineBrier,3)}}</td><td>{{item.sampleCount}}</td></tr></tbody></table>
      </section>

      <section class="section section-grid">
        <div>
          <div class="section-header"><h2>20日概率模型</h2><span class="source-line">{{ analysis.model?.trainedThrough ? `训练截止 ${analysis.model.trainedThrough}` : '' }}</span></div>
          <ModelPanel :model="analysis.model" />
        </div>
        <div>
          <div class="section-header"><h2>基金资料</h2></div>
          <dl class="definition-list">
            <div><dt>基金经理</dt><dd>{{ fund.manager || '待同步' }}</dd></div>
            <div><dt>成立日期</dt><dd>{{ date(fund.establishedOn) }}</dd></div>
            <div><dt>最新规模</dt><dd>{{ amount(fund.latestSize, '亿元') }}</dd></div>
            <div><dt>业绩基准</dt><dd>{{ fund.benchmark || '未披露或待同步' }}</dd></div>
            <div><dt>支付宝状态</dt><dd>{{ fund.watchlist?.alipayConfirmedAt ? `用户确认于 ${date(fund.watchlist.alipayConfirmedAt)}` : '未确认' }}</dd></div>
          </dl>
        </div>
      </section>

      <section class="section">
        <div class="section-header"><div><h2>定期报告持仓</h2><span class="source-line">披露持仓存在季度滞后，不代表当前实时仓位。</span></div></div>
        <div v-if="holdings.industries.length" class="industry-allocation">
          <h3>行业配置</h3>
          <div v-for="item in holdings.industries.slice(0, 8)" :key="`${item.asOf}-${item.industry}`" class="industry-row">
            <span>{{ item.industry }}</span><div><i :style="{ width: `${Math.min(100, (item.weight ?? 0) * 100)}%` }" /></div><strong>{{ percent(item.weight) }}</strong>
          </div>
        </div>
        <table v-if="holdings.holdings.length" class="data-table holdings-table">
          <thead><tr><th>排名</th><th>证券</th><th>报告期</th><th>占净值</th><th class="hide-mobile">持仓市值（万元）</th></tr></thead>
          <tbody><tr v-for="item in holdings.holdings.slice(0, 20)" :key="`${item.reportPeriod}-${item.securityCode}`"><td>{{ item.positionRank }}</td><td><strong>{{ item.securityName }}</strong><br><small class="muted">{{ item.securityCode }}</small></td><td>{{ item.reportPeriod }}</td><td>{{ percent(item.weight) }}</td><td class="hide-mobile number">{{ amount(item.marketValue) }}</td></tr></tbody>
        </table>
        <div v-else class="empty-state">当前没有可用的持仓披露数据</div>
      </section>
      <p class="research-disclaimer">所有分析仅用于基金研究。实验概率、历史排名和持仓披露均不构成投资建议或收益保证。</p>
    </template>
    <div v-else class="empty-state">{{ error || '未找到基金' }}</div>
  </div>
</template>

<style scoped>
.fund-header h1 { margin-top: 10px; }
.back-link { display: inline-flex; align-items: center; gap: 5px; color: var(--text-muted); text-decoration: none; font-size: 13px; }
.back-link:hover { color: var(--primary); }
.definition-list { margin: 0; display: grid; }
.definition-list div { display: grid; grid-template-columns: 86px 1fr; gap: 12px; padding: 11px 0; border-bottom: 1px solid var(--border); }
.definition-list dt { color: var(--text-muted); }
.definition-list dd { margin: 0; overflow-wrap: anywhere; }
.research-disclaimer { margin: 16px 0 0; color: var(--text-muted); font-size: 12px; }
.rotating { animation: spin .8s linear infinite; }
.industry-allocation { max-width: 760px; margin-bottom: 22px; }
.industry-allocation h3 { margin: 0 0 12px; font-size: 14px; }
.industry-row { display: grid; grid-template-columns: minmax(130px, 220px) minmax(100px, 1fr) 64px; gap: 10px; align-items: center; min-height: 30px; font-size: 13px; }
.industry-row > div { height: 7px; background: #e4e5e7; }
.industry-row i { display: block; height: 100%; background: var(--series-third); }
.industry-row strong { text-align: right; font-variant-numeric: tabular-nums; }
.change-badge{display:inline-block;padding:3px 7px;border-radius:10px;background:var(--surface-muted);font-size:12px}.change-badge.new,.change-badge.increased{color:var(--positive);background:#fff1ef}.change-badge.exited,.change-badge.decreased{color:var(--primary);background:var(--primary-soft)}
.compact-metrics{border:1px solid var(--border)}
@media (max-width: 700px) { .industry-row { grid-template-columns: 110px minmax(80px,1fr) 58px; } }
</style>
