<script setup lang="ts">
import { ref, watch } from 'vue'
import { GitCompareArrows, Plus, X } from '@lucide/vue'
import { ApiError, get } from '@/api/client'
import CompareChart from '@/components/CompareChart.vue'
import type { BenchmarkStats, CompareItem, Fund, FundPage, HoldingsOverlap } from '@/types'
import { decimal, percent, returnClass } from '@/utils/format'

const code = ref('')
const codes = ref<string[]>([])
const items = ref<CompareItem[]>([])
const loading = ref(false)
const error = ref('')
const suggestions = ref<Fund[]>([])
const overlaps = ref<HoldingsOverlap[]>([])
const benchmarkCode = ref('')
const benchmarkStats = ref<Record<string,BenchmarkStats>>({})
let searchTimer:ReturnType<typeof setTimeout>|undefined
watch(code,()=>{clearTimeout(searchTimer);const value=code.value.trim();if(value.length<2){suggestions.value=[];return}searchTimer=setTimeout(async()=>{suggestions.value=(await get<FundPage>(`/api/funds?query=${encodeURIComponent(value)}&page=1&pageSize=8`)).data.items},250)})
watch(benchmarkCode,()=>loadBenchmarkStats())

function addCode(){const value=code.value.trim();if(!/^\d{6}$/.test(value)){error.value='请输入6位基金代码';return};if(codes.value.includes(value)){error.value='该基金已经在对比列表中';return};if(codes.value.length>=4){error.value='最多对比4只基金';return};codes.value.push(value);code.value='';error.value=''}
function removeCode(value:string){codes.value=codes.value.filter((item)=>item!==value);items.value=[]}
function addFund(fund:Fund){code.value=fund.code;addCode();suggestions.value=[]}
async function loadBenchmarkStats(){if(!benchmarkCode.value||!items.value.length)return;benchmarkStats.value=(await get<Record<string,BenchmarkStats>>(`/api/compare/benchmark?codes=${codes.value.join(',')}&benchmark=${benchmarkCode.value}`)).data}
async function compare(){if(codes.value.length<2){error.value='至少选择2只基金';return};loading.value=true;error.value='';try{const [comparison,overlap]=(await Promise.all([get<CompareItem[]>(`/api/compare?codes=${codes.value.join(',')}`),get<HoldingsOverlap[]>(`/api/compare/holdings?codes=${codes.value.join(',')}`)]));items.value=comparison.data;overlaps.value=overlap.data;if(!benchmarkCode.value)benchmarkCode.value=items.value[0]?.fund.code||'';await loadBenchmarkStats();if(items.value.length<2)error.value='部分基金尚未同步，请先在基金详情页刷新分析'}catch(reason){error.value=reason instanceof ApiError?reason.message:'基金对比失败'}finally{loading.value=false}}
</script>

<template>
  <div class="page">
    <header class="page-header"><div><h1>基金对比</h1><p>最多选择四只基金，在相同起点比较累计收益和风险指标。</p></div></header>
    <div class="toolbar compare-toolbar">
      <div class="field grow search-field"><label for="compare-code">基金名称或代码</label><input id="compare-code" v-model="code" class="text-input" placeholder="输入名称或6位代码" @keyup.enter="addCode" /><div v-if="suggestions.length" class="suggestions"><button v-for="fund in suggestions" :key="fund.code" type="button" @click="addFund(fund)"><strong>{{fund.name}}</strong><span>{{fund.code}} · {{fund.category}}</span></button></div></div>
      <button class="button" type="button" :disabled="codes.length >= 4" @click="addCode"><Plus :size="16" />加入</button>
      <button class="button primary" type="button" :disabled="codes.length < 2 || loading" @click="compare"><GitCompareArrows :size="16" />{{ loading ? '正在比较' : '开始比较' }}</button>
    </div>
    <div class="selected-codes" aria-label="已选基金代码"><span v-for="item in codes" :key="item">{{ item }}<button type="button" :aria-label="`移除 ${item}`" @click="removeCode(item)"><X :size="14" /></button></span><small v-if="!codes.length">尚未选择基金</small></div>
    <div v-if="items.length" class="benchmark-row"><label for="benchmark">比较基准</label><select id="benchmark" v-model="benchmarkCode" class="select-input"><option v-for="item in items" :key="item.fund.code" :value="item.fund.code">{{item.fund.name}}（{{item.fund.code}}）</option></select><span>“相对基准”展示同期累计收益之差</span></div>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <template v-if="items.length">
      <section class="section"><div class="section-header"><h2>同期累计收益与超额收益</h2><span class="source-line">以各基金共同可用区间的首个净值为基准</span></div><CompareChart :items="items" :benchmark-code="benchmarkCode" /></section>
      <section class="section"><div class="section-header"><h2>风险指标</h2></div><table class="data-table"><thead><tr><th>基金</th><th>近1年</th><th>最大回撤</th><th class="hide-mobile">年化波动</th><th>Sharpe</th></tr></thead><tbody><tr v-for="item in items" :key="item.fund.code"><td><RouterLink class="fund-name" :to="`/funds/${item.fund.code}`"><strong>{{ item.fund.name }}</strong><small>{{ item.fund.code }}</small></RouterLink></td><td :class="returnClass(item.analysis?.metrics?.return1y)">{{ percent(item.analysis?.metrics?.return1y) }}</td><td class="negative">{{ percent(item.analysis?.metrics?.maxDrawdown) }}</td><td class="hide-mobile">{{ percent(item.analysis?.metrics?.annualizedVolatility) }}</td><td>{{ decimal(item.analysis?.metrics?.sharpe) }}</td></tr></tbody></table></section>
      <section class="section"><div class="section-header"><div><h2>基准分析</h2><span class="source-line">Alpha、Beta 和捕获率基于共同净值日期计算。</span></div></div><table class="data-table"><thead><tr><th>基金</th><th>Alpha</th><th>Beta</th><th>相关性</th><th>跟踪误差</th><th>信息比率</th><th>上涨 / 下跌捕获</th></tr></thead><tbody><tr v-for="item in items" :key="item.fund.code"><td>{{item.fund.name}}</td><td>{{percent(benchmarkStats[item.fund.code]?.alpha)}}</td><td>{{decimal(benchmarkStats[item.fund.code]?.beta)}}</td><td>{{decimal(benchmarkStats[item.fund.code]?.correlation)}}</td><td>{{percent(benchmarkStats[item.fund.code]?.trackingError)}}</td><td>{{decimal(benchmarkStats[item.fund.code]?.informationRatio)}}</td><td>{{percent(benchmarkStats[item.fund.code]?.upCapture)}} / {{percent(benchmarkStats[item.fund.code]?.downCapture)}}</td></tr></tbody></table></section>
      <section class="section"><div class="section-header"><div><h2>持仓重合度</h2><span class="source-line">基于各基金最新披露持仓，不能代表实时仓位。</span></div></div><table v-if="overlaps.length" class="data-table"><thead><tr><th>基金组合</th><th>共同持仓</th><th>合并持仓数</th><th>权重重合</th></tr></thead><tbody><tr v-for="row in overlaps" :key="`${row.left}-${row.right}`"><td>{{row.left}} / {{row.right}}</td><td>{{row.commonCount}}</td><td>{{row.unionCount}}</td><td>{{percent(row.weightOverlap)}}</td></tr></tbody></table><div v-else class="empty-state">暂无可比较的持仓披露</div></section>
    </template>
    <div v-else class="empty-state">选择基金代码后查看比较结果</div>
  </div>
</template>

<style scoped>
.compare-toolbar { align-items: end; }
.search-field{position:relative}.suggestions{position:absolute;z-index:5;top:64px;left:0;right:0;background:var(--surface);border:1px solid var(--border);box-shadow:0 10px 28px #0002}.suggestions button{width:100%;display:flex;justify-content:space-between;padding:10px;border:0;border-bottom:1px solid var(--border);background:transparent;text-align:left}.suggestions button:hover{background:var(--primary-soft)}.suggestions span{color:var(--text-muted)}
.selected-codes { min-height: 48px; display: flex; align-items: center; gap: 8px; flex-wrap: wrap; border-bottom: 1px solid var(--border); }
.selected-codes > span { display: inline-flex; align-items: center; gap: 5px; padding: 5px 8px 5px 10px; background: var(--surface); border: 1px solid var(--border); border-radius: 4px; font-variant-numeric: tabular-nums; }
.selected-codes button { display: inline-grid; place-items: center; padding: 0; border: 0; background: transparent; color: var(--text-muted); }
.benchmark-row{display:flex;align-items:center;gap:10px;padding:12px 0}.benchmark-row label{font-weight:600}.benchmark-row .select-input{width:auto;min-width:240px}.benchmark-row span{color:var(--text-muted);font-size:12px}
.selected-codes small { color: var(--text-muted); }
</style>
