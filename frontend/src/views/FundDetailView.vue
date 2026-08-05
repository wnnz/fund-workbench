<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowLeft, BookmarkPlus, Check, RefreshCw } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { ApiError, get, post, put } from '@/api/client'
import ModelPanel from '@/components/ModelPanel.vue'
import NavChart from '@/components/NavChart.vue'
import type { AnalysisPayload, ConditionalAnalysis, ConditionalOutcome, CostAdjustedOutcome, Fund, HoldingsPayload, NavPoint, SyncJob } from '@/types'
import { assessEntryEvidence, findCostScenario } from '@/utils/entryAnalysis'
import { amount, date, decimal, percent, plainPercent, returnClass } from '@/utils/format'

const route = useRoute()
const code = computed(() => String(route.params.code))
const fund = ref<Fund | null>(null)
const nav = ref<NavPoint[]>([])
const analysis = ref<AnalysisPayload>({})
const holdings = ref<HoldingsPayload>({ holdings: [], industries: [] })
const conditional = ref<ConditionalAnalysis | null>(null)
const loading = ref(true)
const refreshing = ref(false)
const autoRefreshing = ref(false)
const error = ref('')
const conditionMode = ref<'regime' | 'streak' | 'drawdown'>('regime')
const selectedStreakDays = ref(3)
const selectedDrawdownThreshold = ref(.05)
const selectedHorizon = ref(5)
const selectedCostRate = ref(.005)

interface ConditionRow {
  key: string
  value: number
  label: string
  currentMatched: boolean
  outcomes: ConditionalOutcome[]
}

async function load() {
  loading.value = true; error.value = ''
  try {
    const [fundResponse, navResponse, analysisResponse, holdingsResponse, conditionalResponse] = await Promise.all([
      get<Fund>(`/api/funds/${code.value}`), get<NavPoint[]>(`/api/funds/${code.value}/nav`), get<AnalysisPayload>(`/api/funds/${code.value}/analysis`), get<HoldingsPayload>(`/api/funds/${code.value}/holdings`), get<ConditionalAnalysis>(`/api/funds/${code.value}/conditional-analysis`),
    ])
    fund.value = fundResponse.data
    nav.value = navResponse.data ?? []
    analysis.value = analysisResponse.data ?? {}
    const holdingData = holdingsResponse.data
    holdings.value = { holdings: holdingData?.holdings ?? [], industries: holdingData?.industries ?? [] }
    conditional.value = conditionalResponse.data
  } catch (reason) { error.value = reason instanceof ApiError ? reason.message : '基金详情加载失败' }
  finally { loading.value = false }
}

function needsAutoRefresh() {
  if (!fund.value || !analysis.value.analysis || nav.value.length === 0) return true
  if (!analysis.value.model || analysis.value.model.modelVersion !== 'logistic-20d-v2') return true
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
const latestIndustries = computed(() => {
  const latestDate = holdings.value.industries.reduce((latest, item) => item.asOf > latest ? item.asOf : latest, '')
  return holdings.value.industries.filter((item) => item.asOf === latestDate).slice(0, 8)
})
const latestHoldings = computed(() => {
  const latestPeriod = holdings.value.holdings.reduce((latest, item) => item.reportPeriod > latest ? item.reportPeriod : latest, '')
  return holdings.value.holdings.filter((item) => item.reportPeriod === latestPeriod).slice(0, 10)
})
const conditionRows = computed<ConditionRow[]>(() => {
  if (!conditional.value) return []
  if (conditionMode.value === 'streak') {
    return conditional.value.consecutiveDown.map((item) => ({ key: `streak-${item.days}`, value: item.days, label: `连跌 ${item.days} 日`, currentMatched: item.currentMatched, outcomes: item.outcomes }))
  }
  return conditional.value.drawdowns.map((item) => ({ key: `drawdown-${item.threshold}`, value: item.threshold, label: `回撤 ${plainPercent(item.threshold, 0)}`, currentMatched: item.currentMatched, outcomes: item.outcomes }))
})
const selectedConditionValue = computed(() => conditionMode.value === 'streak' ? selectedStreakDays.value : selectedDrawdownThreshold.value)
const selectedCondition = computed(() => conditionRows.value.find((item) => item.value === selectedConditionValue.value))
const selectedOutcome = computed(() => conditionMode.value === 'regime'
  ? conditional.value?.similarRegimes.find((item) => item.horizonDays === selectedHorizon.value)
  : selectedCondition.value?.outcomes.find((item) => item.horizonDays === selectedHorizon.value))
const baselineOutcome = computed(() => conditional.value?.baseline.find((item) => item.horizonDays === selectedHorizon.value))

function costScenario(outcome?: ConditionalOutcome): CostAdjustedOutcome | undefined {
  return findCostScenario(outcome, selectedCostRate.value)
}

const adjustedOutcome = computed(() => costScenario(selectedOutcome.value))
const adjustedBaseline = computed(() => costScenario(baselineOutcome.value))
const probabilityUplift = computed(() => {
  const conditionalProbability = adjustedOutcome.value?.upProbability
  const baselineProbability = adjustedBaseline.value?.upProbability
  return conditionalProbability === undefined || baselineProbability === undefined ? undefined : conditionalProbability - baselineProbability
})

function percentagePoints(value?: number): string {
  if (value === undefined || Number.isNaN(value)) return '—'
  const points = value * 100
  return `${points >= 0 ? '+' : ''}${points.toFixed(1)} 个百分点`
}

function probabilityRange(outcome?: CostAdjustedOutcome): string {
  if (outcome?.probabilityLow === undefined || outcome.probabilityHigh === undefined) return '—'
  return `${plainPercent(outcome.probabilityLow, 0)} – ${plainPercent(outcome.probabilityHigh, 0)}`
}

const evidence = computed(() => {
  return assessEntryEvidence({
    outcome: adjustedOutcome.value,
    baseline: adjustedBaseline.value,
    sampleCount: selectedOutcome.value?.sampleCount ?? 0,
    requiresCurrentSignal: conditionMode.value !== 'regime',
    currentSignal: Boolean(selectedCondition.value?.currentMatched),
  })
})
</script>

<template>
  <div class="page">
    <div v-if="loading" class="empty-state" role="status"><span class="spinner" />正在准备基金分析</div>
    <template v-else-if="fund">
      <header class="page-header fund-header">
        <div>
          <RouterLink class="back-link" to="/discover"><ArrowLeft :size="16" />返回基金列表</RouterLink>
          <h1>{{ fund.name }} <span class="fund-code">{{ fund.code }}</span></h1>
        </div>
        <div class="header-actions">
          <button class="button" type="button" :disabled="Boolean(fund.watchlist)" @click="addWatchlist"><Check v-if="fund.watchlist" :size="16" /><BookmarkPlus v-else :size="16" />{{ fund.watchlist ? '支付宝已确认' : '确认支付宝可买' }}</button>
          <button class="button primary" type="button" :disabled="refreshing" @click="refresh"><RefreshCw :size="16" :class="{ rotating: refreshing }" />{{ refreshing ? (autoRefreshing ? '自动分析中' : '分析更新中') : '刷新分析' }}</button>
        </div>
      </header>
      <div v-if="error" class="error-banner" role="alert">{{ error }}</div>

      <div class="metric-strip key-metrics">
        <div class="metric"><label>近1月收益</label><strong :class="returnClass(metrics?.return1m)">{{ percent(metrics?.return1m) }}</strong></div>
        <div class="metric"><label>近1年收益</label><strong :class="returnClass(metrics?.return1y)">{{ percent(metrics?.return1y) }}</strong></div>
        <div class="metric"><label>当前回撤</label><strong class="negative">{{ percent(metrics?.currentDrawdown) }}</strong></div>
        <div class="metric"><label>年化波动</label><strong>{{ percent(metrics?.annualizedVolatility) }}</strong></div>
        <div class="metric"><label>Sharpe</label><strong>{{ decimal(metrics?.sharpe) }}</strong></div>
      </div>

      <section class="section">
        <div class="section-header"><div><h2>净值与回撤</h2><span class="source-line">数据源 {{ fund.source }} · 截止 {{ date(metrics?.lastDate || fund.dataAsOf) }}</span></div></div>
        <NavChart v-if="nav.length" :points="nav" :name="fund.name" />
        <div v-else class="empty-state">{{ refreshing ? '正在自动获取净值与分析数据' : '暂无净值数据' }}</div>
      </section>
      <section v-if="conditional && conditional.observationCount > 1" class="section quant-section">
        <div class="section-header quant-heading">
          <div><h2>入场研究</h2><span class="source-line">{{ conditional.observationCount }} 个净值日 · 截止 {{ date(conditional.asOf) }}</span></div>
          <div class="segmented" aria-label="条件类型">
            <button type="button" :class="{ active: conditionMode === 'regime' }" @click="conditionMode = 'regime'">相似状态</button>
            <button type="button" :class="{ active: conditionMode === 'streak' }" @click="conditionMode = 'streak'">连续下跌</button>
            <button type="button" :class="{ active: conditionMode === 'drawdown' }" @click="conditionMode = 'drawdown'">高点回撤</button>
          </div>
        </div>
        <div class="quant-state">
          <span>近5日 <strong :class="returnClass(conditional.currentReturn5d)">{{ percent(conditional.currentReturn5d) }}</strong></span>
          <span>近20日 <strong :class="returnClass(conditional.currentReturn20d)">{{ percent(conditional.currentReturn20d) }}</strong></span>
          <span>20日波动 <strong>{{ percent(conditional.currentVolatility20d) }}</strong></span>
          <span>当前回撤 <strong :class="returnClass(conditional.currentDrawdown)">{{ percent(conditional.currentDrawdown) }}</strong></span>
          <span>连续下跌 <strong>{{ conditional.currentConsecutiveDownDays }} 日</strong></span>
        </div>
        <div class="quant-toolbar">
          <label v-if="conditionMode !== 'regime'" class="quant-select"><span>触发条件</span>
            <select v-if="conditionMode === 'streak'" v-model.number="selectedStreakDays" class="select-input">
              <option v-for="item in conditional.consecutiveDown" :key="item.days" :value="item.days">连跌 {{ item.days }} 日</option>
            </select>
            <select v-else v-model.number="selectedDrawdownThreshold" class="select-input">
              <option v-for="item in conditional.drawdowns" :key="item.threshold" :value="item.threshold">回撤 {{ plainPercent(item.threshold, 0) }}</option>
            </select>
          </label>
          <div class="quant-horizon"><span>观察周期</span><div class="segmented" aria-label="观察周期">
            <button v-for="horizon in [1, 5, 20]" :key="horizon" type="button" :class="{ active: selectedHorizon === horizon }" @click="selectedHorizon = horizon">{{ horizon }} 日</button>
          </div></div>
          <div class="quant-horizon"><span>交易成本假设</span><div class="segmented" aria-label="交易成本假设">
            <button v-for="cost in [0, .005, .015]" :key="cost" type="button" :class="{ active: selectedCostRate === cost }" @click="selectedCostRate = cost">{{ plainPercent(cost, 1) }}</button>
          </div></div>
          <span v-if="conditionMode !== 'regime'" class="condition-status" :class="{ matched: selectedCondition?.currentMatched }">{{ selectedCondition?.currentMatched ? '今日刚触发' : '今日未触发' }}</span>
        </div>
        <div class="decision-summary" :class="evidence.level">
          <div><small>研究结论</small><strong>{{ evidence.label }}</strong></div>
          <p>{{ evidence.detail }}</p>
        </div>
        <div class="quant-result-grid">
          <div><label>成本后上涨频率</label><strong class="quant-probability">{{ plainPercent(adjustedOutcome?.upProbability, 1) }}</strong></div>
          <div><label>95% 置信区间</label><strong>{{ probabilityRange(adjustedOutcome) }}</strong></div>
          <div><label>无条件基准</label><strong>{{ plainPercent(adjustedBaseline?.upProbability, 1) }}</strong></div>
          <div><label>相对基准</label><strong :class="returnClass(probabilityUplift)">{{ percentagePoints(probabilityUplift) }}</strong></div>
          <div><label>平均 / 中位收益</label><strong>{{ percent(adjustedOutcome?.averageReturn) }} / {{ percent(adjustedOutcome?.medianReturn) }}</strong></div>
          <div><label>P10 / P90 收益</label><strong>{{ percent(adjustedOutcome?.returnP10) }} / {{ percent(adjustedOutcome?.returnP90) }}</strong></div>
          <div><label>有效样本</label><strong>{{ adjustedOutcome?.upCount ?? 0 }} / {{ selectedOutcome?.sampleCount ?? 0 }}</strong><small>上涨 / 样本</small></div>
        </div>
        <p class="quant-method">信号在净值公布后确认，统一按下一净值日入场；相似状态按近5日、近20日、20日波动和回撤位置匹配，同一观察周期的样本窗口互不重叠。成本为压力测试假设，请以基金实际费率为准。</p>
        <p v-if="conditional.benchmarkHistoryStatus !== 'available'" class="coverage-note">当前仅使用本基金净值历史；跟踪指数的长周期序列尚未接入，结论已按有限覆盖处理。</p>
      </section>

      <section class="section section-grid">
        <div>
          <div class="section-header"><h2>20 日模型验证</h2><span class="source-line">{{ analysis.model?.trainedThrough ? `训练截止 ${analysis.model.trainedThrough}` : '' }}</span></div>
          <ModelPanel :model="analysis.model" />
        </div>
        <div>
          <div class="section-header"><h2>基金资料</h2></div>
          <dl class="definition-list">
            <div><dt>基金经理</dt><dd>{{ fund.manager || '待同步' }}</dd></div>
            <div><dt>成立日期</dt><dd>{{ date(fund.establishedOn) }}</dd></div>
            <div><dt>最新规模</dt><dd>{{ amount(fund.latestSize, '亿元') }}</dd></div>
            <div><dt>业绩基准</dt><dd>{{ fund.benchmark || '未披露或待同步' }}</dd></div>
          </dl>
        </div>
      </section>

      <section class="section">
        <div class="section-header"><div><h2>风险来源</h2><span class="source-line">持仓来自定期报告，存在季度滞后。</span></div></div>
        <div v-if="latestIndustries.length" class="industry-allocation">
          <h3>行业配置</h3>
          <div v-for="item in latestIndustries" :key="`${item.asOf}-${item.industry}`" class="industry-row">
            <span>{{ item.industry }}</span><div><i :style="{ width: `${Math.min(100, (item.weight ?? 0) * 100)}%` }" /></div><strong>{{ plainPercent(item.weight, 2) }}</strong>
          </div>
        </div>
        <details v-if="latestHoldings.length" class="holdings-disclosure">
          <summary>查看前十大披露持仓</summary>
          <div class="table-scroll"><table class="data-table holdings-table">
            <thead><tr><th>排名</th><th>证券</th><th>报告期</th><th>占净值</th><th class="hide-mobile">持仓市值（万元）</th></tr></thead>
            <tbody><tr v-for="item in latestHoldings" :key="`${item.reportPeriod}-${item.securityCode}`"><td>{{ item.positionRank }}</td><td><strong>{{ item.securityName }}</strong><br><small class="muted">{{ item.securityCode }}</small></td><td>{{ item.reportPeriod }}</td><td>{{ plainPercent(item.weight, 2) }}</td><td class="hide-mobile number">{{ amount(item.marketValue) }}</td></tr></tbody>
          </table></div>
        </details>
        <div v-else class="empty-state">当前没有可用的持仓披露数据</div>
      </section>
      <p class="research-disclaimer">所有分析仅用于基金研究。实验概率、历史排名和持仓披露均不构成投资建议或收益保证。</p>
    </template>
    <div v-else class="empty-state">{{ error || '未找到基金' }}</div>
  </div>
</template>

<style scoped>
.fund-header h1 { margin-top: 10px; }
.fund-code { color: var(--text-muted); font-size: .58em; font-weight: 500; font-variant-numeric: tabular-nums; white-space: nowrap; }
.back-link { display: inline-flex; align-items: center; gap: 5px; color: var(--text-muted); text-decoration: none; font-size: 13px; }
.back-link:hover { color: var(--primary); }
.definition-list { margin: 0; display: grid; }
.definition-list div { display: grid; grid-template-columns: 86px 1fr; gap: 12px; padding: 11px 0; border-bottom: 1px solid var(--border); }
.definition-list dt { color: var(--text-muted); }
.definition-list dd { margin: 0; overflow-wrap: anywhere; }
.research-disclaimer { margin: 16px 0 0; color: var(--text-muted); font-size: 12px; }
.rotating { animation: spin .8s linear infinite; }
.key-metrics { grid-template-columns: repeat(5, minmax(105px, 1fr)); }
.industry-allocation { max-width: 760px; margin-bottom: 22px; }
.industry-allocation h3 { margin: 0 0 12px; font-size: 14px; }
.industry-row { display: grid; grid-template-columns: minmax(130px, 220px) minmax(100px, 1fr) 64px; gap: 10px; align-items: center; min-height: 30px; font-size: 13px; }
.industry-row > div { height: 7px; background: #e4e5e7; }
.industry-row i { display: block; height: 100%; background: var(--series-third); }
.industry-row strong { text-align: right; font-variant-numeric: tabular-nums; }
.quant-heading { align-items: flex-start; }
.quant-state { display: flex; flex-wrap: wrap; gap: 10px 26px; padding: 11px 0; color: var(--text-muted); font-size: 13px; border-top: 1px solid var(--border); border-bottom: 1px solid var(--border); }
.quant-state strong { color: var(--text); font-variant-numeric: tabular-nums; }
.quant-toolbar { display: flex; align-items: end; gap: 18px; padding: 16px 0; flex-wrap: wrap; }
.quant-select, .quant-horizon { display: grid; gap: 6px; color: var(--text-muted); font-size: 12px; }
.quant-select .select-input { min-width: 160px; }
.condition-status { margin-left: auto; padding: 5px 8px; color: var(--text-muted); background: var(--surface-soft); border: 1px solid var(--border); border-radius: 4px; font-size: 12px; }
.condition-status.matched { color: var(--positive); border-color: color-mix(in srgb, var(--positive) 35%, var(--border)); background: color-mix(in srgb, var(--positive) 6%, white); }
.decision-summary { display: grid; grid-template-columns: minmax(145px, 190px) 1fr; gap: 18px; align-items: center; min-height: 74px; padding: 14px 16px; border-left: 3px solid var(--text-muted); background: var(--surface-soft); }
.decision-summary small { display: block; margin-bottom: 4px; color: var(--text-muted); }
.decision-summary strong { font-size: 18px; }
.decision-summary p { margin: 0; color: var(--text-muted); line-height: 1.55; }
.decision-summary.supported { border-color: var(--positive); background: color-mix(in srgb, var(--positive) 6%, white); }
.decision-summary.watch { border-color: #a87719; background: #fffbf2; }
.decision-summary.caution, .decision-summary.insufficient { border-color: var(--negative); background: color-mix(in srgb, var(--negative) 5%, white); }
.quant-result-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); border-bottom: 1px solid var(--border); }
.quant-result-grid > div { min-width: 0; min-height: 92px; padding: 16px; border-right: 1px solid var(--border); }
.quant-result-grid > div:nth-child(4n) { border-right: 0; }
.quant-result-grid label, .quant-result-grid small { display: block; color: var(--text-muted); font-size: 12px; }
.quant-result-grid strong { display: block; margin-top: 8px; font-size: 16px; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.quant-result-grid .quant-probability { font-size: 28px; line-height: 1; }
.table-scroll { overflow-x: auto; }
.quant-method { margin: 12px 0 0; color: var(--text-muted); font-size: 12px; line-height: 1.7; }
.coverage-note { margin: 8px 0 0; padding-left: 10px; color: #7b5b18; border-left: 2px solid #c49735; font-size: 12px; line-height: 1.6; }
.holdings-disclosure { border-top: 1px solid var(--border); }
.holdings-disclosure summary { width: fit-content; padding: 13px 0; color: var(--primary); cursor: pointer; font-weight: 600; }
.holdings-table { min-width: 680px; }
@media (max-width: 900px) { .key-metrics { grid-template-columns: repeat(3, 1fr); } .quant-result-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .quant-result-grid > div { border-bottom: 1px solid var(--border); } .quant-result-grid > div:nth-child(2n) { border-right: 0; } }
@media (max-width: 700px) { .fund-header h1 { font-size: 22px; line-height: 1.25; } .key-metrics { grid-template-columns: repeat(2, 1fr); } .industry-row { grid-template-columns: 110px minmax(80px,1fr) 58px; } .quant-heading { gap: 12px; flex-direction: column; } .quant-state { display: grid; gap: 6px; } .quant-toolbar { align-items: stretch; } .quant-select, .quant-horizon { width: 100%; } .quant-select .select-input { width: 100%; } .condition-status { margin-left: 0; width: fit-content; } .decision-summary { grid-template-columns: 1fr; gap: 6px; } .quant-result-grid { grid-template-columns: 1fr; } .quant-result-grid > div { min-height: 76px; border-right: 0; } }
</style>
