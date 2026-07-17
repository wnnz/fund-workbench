<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Database, ListRestart, RefreshCw, Sparkles, Star, Users } from '@lucide/vue'
import { ApiError, get, post } from '@/api/client'
import type { DataQuality, SyncJob } from '@/types'
import { date } from '@/utils/format'

const jobs = ref<SyncJob[]>([])
const error = ref('')
const running = ref('')
const quality=ref<DataQuality|null>(null)
let timer: ReturnType<typeof setInterval> | undefined
async function load(){try{const [jobData,qualityData]=await Promise.all([get<SyncJob[]>('/api/admin/jobs'),get<DataQuality>('/api/admin/data-quality')]);jobs.value=jobData.data;quality.value=qualityData.data}catch{error.value='数据状态加载失败'}}
async function start(type:string){running.value=type;error.value='';try{await post(`/api/admin/sync/${type}`);await load()}catch(reason){error.value=reason instanceof ApiError?reason.message:'无法启动任务'}finally{running.value=''}}
onMounted(()=>{load();timer=setInterval(load,3000)});onBeforeUnmount(()=>clearInterval(timer))
const labels:Record<string,string>={sync_universe:'基金全集',sync_rankings:'基金排行',refresh_watchlist:'自选分析',refresh_advice_candidates:'建议候选池',refresh_all_funds:'全量深度分析',refresh_fund:'单只基金'}
</script>

<template>
  <div class="page">
    <header class="page-header"><div><h1>数据状态</h1></div><div class="header-actions"><RouterLink class="button" to="/admin/users"><Users :size="16" />用户管理</RouterLink></div></header>
    <div class="admin-actions">
      <button class="sync-action" type="button" :disabled="Boolean(running)" @click="start('sync-universe')"><Database :size="20" /><span><strong>同步基金全集</strong><small>每周自动执行</small></span></button>
      <button class="sync-action" type="button" :disabled="Boolean(running)" @click="start('sync-rankings')"><ListRestart :size="20" /><span><strong>同步基金排行</strong><small>工作日 22:30</small></span></button>
      <button class="sync-action" type="button" :disabled="Boolean(running)" @click="start('refresh-watchlist')"><Star :size="20" /><span><strong>更新全部自选</strong><small>净值、持仓与模型</small></span></button>
      <button class="sync-action" type="button" :disabled="Boolean(running)" @click="start('refresh-advice-candidates')"><Sparkles :size="20" /><span><strong>构建建议池</strong><small>每类5只深度分析</small></span></button>
      <button class="sync-action" type="button" :disabled="Boolean(running)" @click="start('refresh-all-funds')"><RefreshCw :size="20" /><span><strong>深度分析全部</strong><small>断点续跑，跳过近期完成</small></span></button>
    </div>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <section v-if="quality" class="section"><div class="section-header"><div><h2>数据质量</h2><span class="source-line">快速识别过期数据和资料缺口</span></div></div><div class="quality-grid"><div><label>基金总数</label><strong>{{quality.fundCount.toLocaleString()}}</strong></div><div><label>深度分析</label><strong>{{quality.analyzedFunds.toLocaleString()}}</strong></div><div><label>包含持仓</label><strong>{{quality.holdingFunds.toLocaleString()}}</strong></div><div :class="{warning:quality.staleFunds}"><label>数据过期</label><strong>{{quality.staleFunds.toLocaleString()}}</strong></div><div :class="{warning:quality.missingProfile}"><label>资料不完整</label><strong>{{quality.missingProfile.toLocaleString()}}</strong></div><div :class="{warning:quality.failedJobs}"><label>30日失败任务</label><strong>{{quality.failedJobs}}</strong></div></div><table class="data-table"><thead><tr><th>数据源</th><th>基金数</th><th>最新数据日</th></tr></thead><tbody><tr v-for="source in quality.sources" :key="source.source"><td>{{source.source}}</td><td>{{source.count.toLocaleString()}}</td><td>{{date(source.latest)}}</td></tr></tbody></table></section>
    <section class="section"><div class="section-header"><h2>最近任务</h2><button class="icon-button table-icon" type="button" aria-label="刷新任务列表" @click="load"><RefreshCw :size="17" /></button></div>
      <table class="data-table"><thead><tr><th>任务</th><th>状态</th><th>进度</th><th class="hide-mobile">消息</th><th>创建时间</th></tr></thead><tbody><tr v-for="job in jobs" :key="job.id"><td>{{ labels[job.jobType] || job.jobType }}</td><td><span class="status-text"><i class="status-dot" :class="job.status" />{{ job.status }}</span></td><td class="number">{{ job.progress }}%</td><td class="hide-mobile muted">{{ job.message || '—' }}</td><td>{{ date(job.createdAt) }}</td></tr></tbody></table>
      <div v-if="!jobs.length" class="empty-state">暂无同步任务</div>
    </section>
  </div>
</template>

<style scoped>
.admin-actions { display: grid; grid-template-columns: repeat(5,1fr); gap: 12px; padding: 16px 0; border-top: 1px solid var(--border); border-bottom: 1px solid var(--border); }
.sync-action { min-height: 76px; display: flex; align-items: center; gap: 12px; padding: 14px; text-align: left; color: var(--text); background: var(--surface); border: 1px solid var(--border); border-radius: 6px; }
.sync-action:hover { border-color: var(--primary); }
.sync-action svg { color: var(--primary); }
.sync-action strong, .sync-action small { display: block; }
.quality-grid{display:grid;grid-template-columns:repeat(6,1fr);gap:1px;background:var(--border);border:1px solid var(--border);margin-bottom:18px}.quality-grid>div{background:var(--surface);padding:14px}.quality-grid label,.quality-grid strong{display:block}.quality-grid label{color:var(--text-muted);font-size:12px}.quality-grid strong{font-size:22px;margin-top:6px}.quality-grid .warning strong{color:var(--positive)}
.sync-action small { margin-top: 5px; color: var(--text-muted); }
@media (max-width:900px){.quality-grid{grid-template-columns:repeat(3,1fr)}}@media (max-width:700px){.admin-actions{grid-template-columns:1fr}.sync-action{min-height:62px}.quality-grid{grid-template-columns:repeat(2,1fr)}}
</style>
