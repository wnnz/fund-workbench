<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Download, FileText, Printer } from '@lucide/vue'
import { get } from '@/api/client'
import type { FundPage } from '@/types'
import { date, decimal, percent } from '@/utils/format'
const page=ref<FundPage>({items:[],total:0,page:1,pageSize:100})
const generatedAt=ref(new Date())
async function load(){page.value=(await get<FundPage>('/api/me/watchlist')).data;generatedAt.value=new Date()}
function printReport(){window.print()}
onMounted(load)
</script>
<template><div class="page report-page">
  <header class="page-header no-print"><div><h1>研究报告</h1><p>汇总自选基金的收益、研究分和个人研究记录。</p></div><div class="header-actions"><a class="button" href="/api/me/reports/watchlist.csv"><Download :size="16"/>导出 CSV</a><button class="button primary" type="button" @click="printReport"><Printer :size="16"/>打印 / 保存 PDF</button></div></header>
  <section class="report-sheet"><div class="report-title"><FileText :size="24"/><div><h1>基金研究清单</h1><p>生成于 {{date(generatedAt.toISOString())}} · 共 {{page.total}} 只</p></div></div>
    <table class="data-table"><thead><tr><th>基金</th><th>分组</th><th>近1年</th><th>近3年</th><th>研究分</th><th>评级</th><th>笔记</th></tr></thead><tbody><tr v-for="fund in page.items" :key="fund.code"><td><strong>{{fund.name}}</strong><br><small>{{fund.code}} · {{fund.category}}</small></td><td>{{fund.watchlist?.groupName||'重点观察'}}</td><td>{{percent(fund.ranking?.return1y)}}</td><td>{{percent(fund.ranking?.return3y)}}</td><td>{{decimal(fund.analysis?.researchScore,1)}}</td><td>{{'★'.repeat(fund.watchlist?.rating||0)}}</td><td>{{fund.watchlist?.note||'—'}}</td></tr></tbody></table>
    <p class="disclaimer">本报告基于公开数据和用户研究记录自动生成，仅供研究，不构成投资建议。</p>
  </section>
</div></template>
<style scoped>.report-sheet{background:var(--surface);padding:28px;border:1px solid var(--border)}.report-title{display:flex;align-items:center;gap:12px;margin-bottom:24px}.report-title h1,.report-title p{margin:0}.report-title p{color:var(--text-muted);margin-top:5px}.disclaimer{margin-top:24px;color:var(--text-muted);font-size:12px}@media print{.no-print,.sidebar,.mobile-nav{display:none!important}.main-content{margin:0!important}.report-page{padding:0}.report-sheet{border:0;padding:0}.data-table{font-size:10px}}</style>
