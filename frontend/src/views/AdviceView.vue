<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { AlertTriangle, RefreshCw, ShieldCheck, Sparkles } from '@lucide/vue'
import { ApiError, get } from '@/api/client'
import type { AdviceAction, FundAdvice, InvestmentAdvice, Portfolio } from '@/types'
import { decimal, percent, plainPercent } from '@/utils/format'
import ExplainableValue from '@/components/ExplainableValue.vue'
import type { RiskProfile } from '@/types'

const portfolios=ref<Portfolio[]>([])
const selectedPortfolio=ref('')
const advice=ref<InvestmentAdvice|null>(null)
const view=ref<'opportunities'|'portfolio'>('opportunities')
const loading=ref(true)
const error=ref('')
const money=new Intl.NumberFormat('zh-CN',{style:'currency',currency:'CNY',maximumFractionDigits:0})
const actionLabels:Record<AdviceAction,string>={consider_buy:'考虑买入',watch:'继续观察',avoid:'暂不建议',data_insufficient:'数据不足',add:'加仓',hold:'持有',reduce:'减仓'}
const actionClass:Record<AdviceAction,string>={consider_buy:'positive',watch:'neutral',avoid:'negative',data_insufficient:'muted',add:'positive',hold:'neutral',reduce:'negative'}
const riskLabels:Record<RiskProfile,string>={cautious:'谨慎',steady:'稳健',balanced:'平衡',growth:'成长',aggressive:'进取'}
const activeItems=computed(()=>view.value==='opportunities'?advice.value?.opportunities||[]:advice.value?.portfolio?.items||[])
const actionableCount=computed(()=>activeItems.value.filter(item=>['consider_buy','add','reduce'].includes(item.action)).length)
const averageConfidence=computed(()=>activeItems.value.length?Math.round(activeItems.value.reduce((sum,item)=>sum+item.confidence,0)/activeItems.value.length):0)

async function initialize(){
  try{portfolios.value=(await get<Portfolio[]>('/api/me/portfolios')).data;if(portfolios.value.length)selectedPortfolio.value=portfolios.value[0]!.id;await load()}
  catch(reason){error.value=reason instanceof ApiError?reason.message:'投资建议加载失败';loading.value=false}
}
async function load(){
  loading.value=true;error.value=''
  try{const query=selectedPortfolio.value?`?portfolioId=${encodeURIComponent(selectedPortfolio.value)}`:'';advice.value=(await get<InvestmentAdvice>(`/api/me/investment-advice${query}`)).data}
  catch(reason){error.value=reason instanceof ApiError?reason.message:'投资建议加载失败'}finally{loading.value=false}
}
async function selectPortfolio(){view.value='portfolio';await load()}
function evidence(item:FundAdvice){return item.vetoes.length?item.vetoes:item.reasons.slice(0,2)}
function risks(item:FundAdvice){return item.counterEvidence.slice(0,2)}
onMounted(initialize)
</script>

<template>
  <div class="page advice-page" :data-ai-portfolio-id="view==='portfolio'?selectedPortfolio:''">
    <header class="page-header"><div><h1>投资助手</h1></div><div class="header-actions"><button class="icon-button refresh-button" type="button" title="刷新建议" aria-label="刷新建议" :disabled="loading" @click="load"><RefreshCw :size="18" :class="{spinning:loading}"/></button></div></header>
    <div class="research-notice"><ShieldCheck :size="18"/><span>{{advice?.disclaimer||'研究建议仅用于辅助判断，不构成收益承诺或自动交易指令。'}}</span></div>
    <div class="assistant-toolbar">
      <div class="segmented" aria-label="建议视图"><button type="button" :class="{active:view==='opportunities'}" @click="view='opportunities'"><Sparkles :size="16"/>基金机会</button><button type="button" :class="{active:view==='portfolio'}" @click="view='portfolio'"><ShieldCheck :size="16"/>持仓诊断</button></div>
      <label v-if="view==='portfolio'" class="portfolio-picker"><span>模拟组合</span><select v-model="selectedPortfolio" class="select-input" @change="selectPortfolio"><option value="">请选择组合</option><option v-for="item in portfolios" :key="item.id" :value="item.id">{{item.name}}</option></select></label>
    </div>
    <div v-if="error" class="error-banner">{{error}}</div>
    <div class="metric-strip advice-summary">
      <div class="metric"><label>规则版本</label><strong>{{advice?.methodVersion||'—'}}</strong></div>
      <div class="metric"><label>{{view==='opportunities'?'候选基金':'持仓基金'}}</label><strong>{{activeItems.length}}</strong></div>
      <div class="metric"><label>需要关注</label><strong>{{actionableCount}}</strong></div>
      <div class="metric"><label>平均置信度</label><strong><ExplainableValue label="平均置信度" :value="`${averageConfidence}%`">{{averageConfidence}}%</ExplainableValue></strong></div>
      <div class="metric"><label>风险档位</label><strong>{{advice?riskLabels[advice.riskProfile]:'—'}}</strong></div>
    </div>

    <div v-if="loading" class="empty-state"><span class="spinner"/>正在计算建议</div>
    <template v-else-if="view==='portfolio'&&!selectedPortfolio"><div class="empty-state">尚未选择模拟组合</div></template>
    <template v-else-if="activeItems.length">
      <section class="section advice-section">
        <table class="data-table advice-table"><thead><tr><th>基金</th><th>建议</th><th>评分 / 置信度</th><th>主要依据</th><th>风险与反证</th><th v-if="view==='portfolio'">仓位建议</th><th>数据截止</th></tr></thead>
          <tbody><tr v-for="item in activeItems" :key="item.fundCode">
            <td><RouterLink class="fund-name" :to="`/funds/${item.fundCode}`"><strong>{{item.fundName}}</strong><small>{{item.fundCode}} · {{item.category}}</small></RouterLink></td>
            <td><span class="action-badge" :class="actionClass[item.action]">{{actionLabels[item.action]}}</span></td>
            <td><strong>{{item.score.toFixed(1)}}</strong><small class="block-muted">置信度 {{item.confidence}}%</small></td>
            <td><ul class="evidence-list"><li v-for="reason in evidence(item)" :key="reason">{{reason}}</li></ul></td>
            <td><ul v-if="risks(item).length" class="evidence-list risk-list"><li v-for="risk in risks(item)" :key="risk"><AlertTriangle :size="13"/>{{risk}}</li></ul><span v-else class="block-muted">未发现显著反证</span></td>
            <td v-if="view==='portfolio'" class="weight-cell"><span>{{percent(item.currentWeight)}} → {{percent(item.targetWeightMin)}}～{{percent(item.targetWeightMax)}}</span><strong v-if="item.suggestedAmount!==undefined" :class="item.suggestedAmount>=0?'positive-text':'negative-text'">{{item.suggestedAmount>=0?'增加 ':'减少 '}}{{money.format(Math.abs(item.suggestedAmount))}}</strong></td>
            <td>{{item.dataAsOf||'—'}}</td>
          </tr></tbody>
        </table>
      </section>
    </template>
    <div v-else class="empty-state">{{advice?.coverage.analyzedCount===0?'基金库尚未生成深度分析，暂不输出买入建议':'当前没有满足数据覆盖和评分条件的建议'}}</div>

    <section v-if="view==='portfolio'&&advice?.portfolio?.allocationPlan" class="section allocation-plan-section"><div class="section-header"><div><h2>完整 100% 配置方案</h2><span class="source-line">{{riskLabels[advice.portfolio.allocationPlan.riskProfile]}}档 · 待配置资金至少 {{plainPercent(advice.portfolio.allocationPlan.policy.minimumUnallocated,1)}} · 金额按当前模拟市值估算</span></div></div><div v-if="advice.portfolio.allocationPlan.conflicts.length" class="constraint-banner"><AlertTriangle :size="16"/><ul><li v-for="item in advice.portfolio.allocationPlan.conflicts" :key="item">{{item}}</li></ul></div><table class="data-table allocation-table"><thead><tr><th>方案项</th><th>当前权重</th><th>规则区间</th><th>完整方案目标</th><th>估算增减金额</th><th>证据 / 反证与冲突</th></tr></thead><tbody><tr v-for="item in advice.portfolio.allocationPlan.items" :key="item.fundCode"><td><RouterLink class="fund-name" :to="`/funds/${item.fundCode}`"><strong>{{item.fundName}}</strong><small>{{item.fundCode}} · {{item.category}} · {{item.existing?'当前持仓':'新候选'}}<span v-if="item.frozen"> · 已冻结</span></small></RouterLink></td><td>{{plainPercent(item.currentWeight,1)}}</td><td>{{plainPercent(item.ruleWeightMin,1)}}～{{plainPercent(item.ruleWeightMax,1)}}</td><td><strong>{{plainPercent(item.targetWeight,1)}}</strong></td><td :class="item.changeAmount>=0?'positive-text':'negative-text'">{{item.changeAmount>=0?'增加 ':'减少 '}}{{money.format(Math.abs(item.changeAmount))}}</td><td><ul class="evidence-list compact-list"><li v-for="text in [...item.evidence.slice(0,1),...item.counterEvidence.slice(0,1),...item.constraintConflicts]" :key="text">{{text}}</li></ul><span v-if="!item.evidence.length&&!item.counterEvidence.length&&!item.constraintConflicts.length" class="block-muted">无额外冲突</span></td></tr><tr class="unallocated-row"><td><strong>待配置资金</strong><small class="block-muted">无法安全分配或风险档位要求保留</small></td><td>—</td><td>至少 {{plainPercent(advice.portfolio.allocationPlan.policy.minimumUnallocated,1)}}</td><td><strong>{{plainPercent(advice.portfolio.allocationPlan.unallocatedWeight,1)}}</strong></td><td>{{money.format(advice.portfolio.allocationPlan.unallocatedAmount)}}</td><td>不创建订单，等待更多证据或后续配置</td></tr></tbody><tfoot><tr><th colspan="3">目标权重合计</th><th>{{plainPercent(advice.portfolio.allocationPlan.totalWeight,1)}}</th><th colspan="2">精确归一到 100%</th></tr></tfoot></table></section>

    <section v-if="advice" class="section methodology-section"><div class="section-header"><h2>规则摘要</h2><span class="source-line">质量 {{advice.methodology.qualityWeight}}% · 风险 {{advice.methodology.riskWeight}}% · 稳定性 {{advice.methodology.stabilityWeight}}%</span></div><div class="rule-list"><span v-for="rule in advice.methodology.rules" :key="rule">{{rule}}</span></div><div class="method-metrics"><span>Sharpe {{decimal(activeItems[0]?.metrics.sharpe)}}</span><span>最大回撤 {{percent(activeItems[0]?.metrics.maxDrawdown)}}</span><span>滚动一年中位数 {{percent(activeItems[0]?.metrics.rolling1yMedian)}}</span></div></section>
  </div>
</template>

<style scoped>
.research-notice{display:flex;align-items:center;gap:9px;padding:11px 12px;border-block:1px solid var(--border);background:var(--surface-muted);color:var(--text-muted);font-size:13px}.research-notice svg{flex:0 0 auto;color:var(--primary)}
.assistant-toolbar{display:flex;align-items:end;justify-content:space-between;gap:16px;padding:16px 0}.segmented{display:inline-flex;border:1px solid var(--border);background:var(--surface)}.segmented button{min-height:38px;display:flex;align-items:center;gap:7px;padding:0 13px;border:0;border-right:1px solid var(--border);background:transparent;color:var(--text-muted)}.segmented button:last-child{border-right:0}.segmented button.active{background:var(--primary-soft);color:var(--primary);font-weight:600}.portfolio-picker{display:flex;align-items:center;gap:9px;font-size:13px;color:var(--text-muted)}.portfolio-picker .select-input{min-width:220px}.refresh-button{border:1px solid var(--border);background:var(--surface)}
.advice-summary{margin-top:0}.advice-section{overflow-x:auto}.advice-table{min-width:1040px}.advice-table td{vertical-align:top}.block-muted{display:block;margin-top:4px;color:var(--text-muted);font-size:12px}.action-badge{display:inline-flex;align-items:center;min-width:72px;justify-content:center;padding:4px 7px;border-radius:4px;font-size:12px;font-weight:600}.action-badge.positive{background:#e5e7ea;color:#30353c}.action-badge.neutral{background:#f0f1f2;color:#5b6169}.action-badge.negative{background:#f6e9e6;color:#9a3c2f}.action-badge.muted{background:var(--surface-muted);color:var(--text-muted)}
.evidence-list{margin:0;padding:0;list-style:none;max-width:240px}.evidence-list li{margin-bottom:5px;line-height:1.45}.risk-list li{display:flex;gap:5px;color:#8a5940}.risk-list svg{flex:0 0 auto;margin-top:3px}.weight-cell span,.weight-cell strong{display:block;white-space:nowrap}.weight-cell strong{margin-top:5px}.positive-text{color:var(--positive)}.negative-text{color:var(--negative)}
.methodology-section{margin-top:20px}.rule-list{display:flex;flex-wrap:wrap;gap:8px}.rule-list span{padding:5px 8px;border:1px solid var(--border);background:var(--surface-muted);font-size:12px;color:var(--text-muted)}.method-metrics{display:none}.spinning{animation:spin 1s linear infinite}@keyframes spin{to{transform:rotate(360deg)}}
.allocation-plan-section{overflow-x:auto}.constraint-banner{display:flex;align-items:flex-start;gap:8px;padding:10px 12px;margin-bottom:10px;border-left:3px solid var(--warning);background:#fff8eb;color:#79501b}.constraint-banner ul{margin:0;padding-left:17px}.allocation-table{min-width:980px}.allocation-table tfoot th{padding:10px 12px;border-top:1px solid var(--border);background:var(--surface-soft)}.compact-list{margin:0}.unallocated-row{background:var(--surface-soft)}
@media(max-width:700px){.assistant-toolbar{align-items:stretch;flex-direction:column}.segmented{width:100%}.segmented button{flex:1;justify-content:center}.portfolio-picker{align-items:stretch;flex-direction:column}.portfolio-picker .select-input{width:100%}.advice-summary{grid-template-columns:1fr 1fr}}
</style>
