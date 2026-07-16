<script setup lang="ts">
import { ref } from 'vue'
import { GitCompareArrows, Plus, X } from '@lucide/vue'
import { ApiError, get } from '@/api/client'
import CompareChart from '@/components/CompareChart.vue'
import type { CompareItem } from '@/types'
import { decimal, percent, returnClass } from '@/utils/format'

const code = ref('')
const codes = ref<string[]>([])
const items = ref<CompareItem[]>([])
const loading = ref(false)
const error = ref('')

function addCode(){const value=code.value.trim();if(!/^\d{6}$/.test(value)){error.value='请输入6位基金代码';return};if(codes.value.includes(value)){error.value='该基金已经在对比列表中';return};if(codes.value.length>=4){error.value='最多对比4只基金';return};codes.value.push(value);code.value='';error.value=''}
function removeCode(value:string){codes.value=codes.value.filter((item)=>item!==value);items.value=[]}
async function compare(){if(codes.value.length<2){error.value='至少选择2只基金';return};loading.value=true;error.value='';try{items.value=(await get<CompareItem[]>(`/api/compare?codes=${codes.value.join(',')}`)).data;if(items.value.length<2)error.value='部分基金尚未同步，请先在基金详情页刷新分析'}catch(reason){error.value=reason instanceof ApiError?reason.message:'基金对比失败'}finally{loading.value=false}}
</script>

<template>
  <div class="page">
    <header class="page-header"><div><h1>基金对比</h1><p>最多选择四只基金，在相同起点比较累计收益和风险指标。</p></div></header>
    <div class="toolbar compare-toolbar">
      <div class="field grow"><label for="compare-code">基金代码</label><input id="compare-code" v-model="code" class="text-input" maxlength="6" inputmode="numeric" placeholder="输入6位基金代码" @keyup.enter="addCode" /></div>
      <button class="button" type="button" :disabled="codes.length >= 4" @click="addCode"><Plus :size="16" />加入</button>
      <button class="button primary" type="button" :disabled="codes.length < 2 || loading" @click="compare"><GitCompareArrows :size="16" />{{ loading ? '正在比较' : '开始比较' }}</button>
    </div>
    <div class="selected-codes" aria-label="已选基金代码"><span v-for="item in codes" :key="item">{{ item }}<button type="button" :aria-label="`移除 ${item}`" @click="removeCode(item)"><X :size="14" /></button></span><small v-if="!codes.length">尚未选择基金</small></div>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <template v-if="items.length">
      <section class="section"><div class="section-header"><h2>同期累计收益</h2><span class="source-line">以各基金共同可用区间的首个净值为基准</span></div><CompareChart :items="items" /></section>
      <section class="section"><div class="section-header"><h2>风险指标</h2></div><table class="data-table"><thead><tr><th>基金</th><th>近1年</th><th>最大回撤</th><th class="hide-mobile">年化波动</th><th>Sharpe</th></tr></thead><tbody><tr v-for="item in items" :key="item.fund.code"><td><RouterLink class="fund-name" :to="`/funds/${item.fund.code}`"><strong>{{ item.fund.name }}</strong><small>{{ item.fund.code }}</small></RouterLink></td><td :class="returnClass(item.analysis?.metrics?.return1y)">{{ percent(item.analysis?.metrics?.return1y) }}</td><td class="negative">{{ percent(item.analysis?.metrics?.maxDrawdown) }}</td><td class="hide-mobile">{{ percent(item.analysis?.metrics?.annualizedVolatility) }}</td><td>{{ decimal(item.analysis?.metrics?.sharpe) }}</td></tr></tbody></table></section>
    </template>
    <div v-else class="empty-state">选择基金代码后查看比较结果</div>
  </div>
</template>

<style scoped>
.compare-toolbar { align-items: end; }
.selected-codes { min-height: 48px; display: flex; align-items: center; gap: 8px; flex-wrap: wrap; border-bottom: 1px solid var(--border); }
.selected-codes > span { display: inline-flex; align-items: center; gap: 5px; padding: 5px 8px 5px 10px; background: var(--surface); border: 1px solid var(--border); border-radius: 4px; font-variant-numeric: tabular-nums; }
.selected-codes button { display: inline-grid; place-items: center; padding: 0; border: 0; background: transparent; color: var(--text-muted); }
.selected-codes small { color: var(--text-muted); }
</style>
