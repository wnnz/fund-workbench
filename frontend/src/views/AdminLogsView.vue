<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ChevronDown, RefreshCw, RotateCcw, Search } from '@lucide/vue'
import { ApiError, get } from '@/api/client'
import type { AdminLogEntry, AdminLogEventType, AdminLogPage, User } from '@/types'
import { dateTime } from '@/utils/format'

const emptyPage = (): AdminLogPage => ({ items: [], total: 0, page: 1, pageSize: 30 })
const page = ref<AdminLogPage>(emptyPage())
const users = ref<User[]>([])
const loading = ref(true)
const error = ref('')
const expanded = ref<string[]>([])
const filters = reactive({ query: '', userId: '', eventType: '', status: '', from: '', to: '' })

const eventTypeLabels: Record<AdminLogEventType, string> = {
  auth: '登录安全', user: '用户操作', ai_user_message: 'AI 提问', ai_assistant_message: 'AI 回答',
  ai_admin: 'AI 管理', system: '系统设置', sync_job: '同步任务', audit: '其他操作',
}
const statusLabels: Record<string, string> = {
  success: '成功', failed: '失败', complete: '完成', streaming: '生成中', cancelled: '已取消',
  error: '错误', queued: '排队中', running: '运行中', completed: '已完成',
}
const actionLabels: Record<string, string> = {
  'auth.login': '用户登录', 'auth.logout': '退出登录', 'user.register': '用户注册',
  'user.create': '创建用户', 'user.update': '修改用户', 'user.password.change': '修改密码',
  'user.preferences.update': '修改个人设置', 'settings.update': '修改系统参数',
  'ai.message.user': '用户提问', 'ai.message.assistant': 'AI 回答', 'ai.message.blocked': '提问被屏蔽',
  'ai.message.rate_limited': '提问被限流', 'ai.message.rejected': '提问被拒绝',
  'ai.provider.create': '新增 AI 配置', 'ai.provider.update': '修改 AI 配置',
  'ai.provider.delete': '删除 AI 配置', 'ai.provider.default': '设置默认 AI',
  'ai.provider.test': '测试 AI 配置', 'ai.provider.test_input': '测试未保存配置',
  'ai.blocked_terms.update': '修改屏蔽词', 'ai.rate_limits.update': '修改 AI 限流',
}

const pageStart = computed(() => page.value.total ? (page.value.page - 1) * page.value.pageSize + 1 : 0)
const pageEnd = computed(() => Math.min(page.value.page * page.value.pageSize, page.value.total))

function isoTime(value: string): string {
  if (!value) return ''
  const parsed = new Date(value)
  return Number.isNaN(parsed.getTime()) ? '' : parsed.toISOString()
}

function queryString(): string {
  const params = new URLSearchParams({ page: String(page.value.page), pageSize: String(page.value.pageSize) })
  if (filters.query.trim()) params.set('query', filters.query.trim())
  if (filters.userId) params.set('userId', filters.userId)
  if (filters.eventType) params.set('eventType', filters.eventType)
  if (filters.status) params.set('status', filters.status)
  if (isoTime(filters.from)) params.set('from', isoTime(filters.from))
  if (isoTime(filters.to)) params.set('to', isoTime(filters.to))
  return params.toString()
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    page.value = (await get<AdminLogPage>(`/api/admin/logs?${queryString()}`)).data
    expanded.value = expanded.value.filter((id) => page.value.items.some((item) => item.id === id))
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : '日志加载失败'
  } finally {
    loading.value = false
  }
}

async function initialize() {
  try {
    const response = await get<User[]>('/api/admin/users')
    users.value = response.data
  } catch { /* 日志列表仍可独立使用 */ }
  await load()
}

function applyFilters() {
  page.value.page = 1
  void load()
}

function resetFilters() {
  Object.assign(filters, { query: '', userId: '', eventType: '', status: '', from: '', to: '' })
  page.value.page = 1
  void load()
}

function changePage(next: number) {
  page.value.page = next
  void load()
}

function toggleDetails(id: string) {
  expanded.value = expanded.value.includes(id) ? expanded.value.filter((item) => item !== id) : [...expanded.value, id]
}

function isExpanded(id: string): boolean { return expanded.value.includes(id) }
function eventTypeLabel(type: AdminLogEventType): string { return eventTypeLabels[type] || type }
function statusLabel(status: string): string { return statusLabels[status] || status }
function actionLabel(action: string): string { return actionLabels[action] || action }
function actorLabel(entry: AdminLogEntry): string { return entry.actorDisplayName || entry.actorUsername || '系统' }
function detailsText(entry: AdminLogEntry): string { return JSON.stringify(entry.details || {}, null, 2) }

onMounted(initialize)
</script>

<template>
  <div class="page admin-logs-page">
    <header class="page-header">
      <div><h1>系统日志</h1></div>
      <div class="header-actions"><button class="button" type="button" :disabled="loading" @click="load"><RefreshCw :size="16" />刷新</button></div>
    </header>

    <form class="toolbar log-filters" @submit.prevent="applyFilters">
      <div class="field grow"><label for="log-query">关键词</label><input id="log-query" v-model="filters.query" class="text-input" maxlength="200" placeholder="消息、操作、对象或详情" /></div>
      <div class="field"><label for="log-user">用户</label><select id="log-user" v-model="filters.userId" class="select-input"><option value="">全部用户</option><option v-for="user in users" :key="user.id" :value="user.id">{{ user.displayName }}（{{ user.username }}）</option></select></div>
      <div class="field"><label for="log-type">日志类型</label><select id="log-type" v-model="filters.eventType" class="select-input"><option value="">全部类型</option><option v-for="(label, value) in eventTypeLabels" :key="value" :value="value">{{ label }}</option></select></div>
      <div class="field"><label for="log-status">结果</label><select id="log-status" v-model="filters.status" class="select-input"><option value="">全部结果</option><option v-for="(label, value) in statusLabels" :key="value" :value="value">{{ label }}</option></select></div>
      <div class="field time-field"><label for="log-from">开始时间</label><input id="log-from" v-model="filters.from" class="text-input" type="datetime-local" /></div>
      <div class="field time-field"><label for="log-to">结束时间</label><input id="log-to" v-model="filters.to" class="text-input" type="datetime-local" /></div>
      <button class="button primary" type="submit"><Search :size="16" />筛选</button>
      <button class="icon-button filter-reset" type="button" title="清空筛选" aria-label="清空筛选" @click="resetFilters"><RotateCcw :size="17" /></button>
    </form>

    <div v-if="error" class="error-banner" role="alert">{{ error }}</div>
    <section class="section log-section">
      <div class="section-header"><h2>日志记录</h2><span class="source-line">{{ page.total.toLocaleString('zh-CN') }} 条</span></div>
      <div v-if="loading" class="empty-state">正在加载日志…</div>
      <div v-else-if="!page.items.length" class="empty-state">没有符合条件的日志</div>
      <div v-else class="log-table-scroll">
        <table class="data-table log-table">
          <thead><tr><th>时间</th><th>用户</th><th>类型</th><th>结果</th><th>操作与内容</th><th>对象</th><th aria-label="详情"></th></tr></thead>
          <tbody>
            <template v-for="entry in page.items" :key="entry.id">
              <tr>
                <td class="log-time number">{{ dateTime(entry.createdAt) }}</td>
                <td class="log-actor"><strong>{{ actorLabel(entry) }}</strong><small v-if="entry.actorUsername && entry.actorUsername !== entry.actorDisplayName">{{ entry.actorUsername }}</small></td>
                <td><span class="type-badge">{{ eventTypeLabel(entry.eventType) }}</span></td>
                <td><span class="status-text"><i class="status-dot" :class="entry.status" />{{ statusLabel(entry.status) }}</span></td>
                <td class="log-summary"><strong>{{ actionLabel(entry.action) }}</strong><span v-if="entry.message">{{ entry.message }}</span></td>
                <td class="log-target"><span>{{ entry.targetType || '—' }}</span><small v-if="entry.targetId">{{ entry.targetId }}</small></td>
                <td><button class="icon-button detail-toggle" type="button" :class="{ expanded: isExpanded(entry.id) }" :aria-expanded="isExpanded(entry.id)" aria-label="查看日志详情" title="查看详情" @click="toggleDetails(entry.id)"><ChevronDown :size="17" /></button></td>
              </tr>
              <tr v-if="isExpanded(entry.id)" class="log-detail-row">
                <td colspan="7"><div class="log-detail-grid"><div><label>消息内容</label><pre>{{ entry.message || '—' }}</pre></div><div><label>结构化详情</label><pre>{{ detailsText(entry) }}</pre></div></div></td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
      <div v-if="page.total" class="pagination"><span>第 {{ pageStart.toLocaleString('zh-CN') }}–{{ pageEnd.toLocaleString('zh-CN') }} 条，共 {{ page.total.toLocaleString('zh-CN') }} 条</span><div class="pagination-actions"><button class="button compact" type="button" :disabled="page.page <= 1 || loading" @click="changePage(page.page - 1)">上一页</button><button class="button compact" type="button" :disabled="page.page * page.pageSize >= page.total || loading" @click="changePage(page.page + 1)">下一页</button></div></div>
    </section>
  </div>
</template>

<style scoped>
.log-filters { align-items: end; }
.log-filters .field { min-width: 150px; }
.log-filters .field.grow { min-width: 260px; }
.time-field { min-width: 190px !important; }
.filter-reset { width: 38px; height: 38px; border: 1px solid var(--border-strong); background: var(--surface); }
.filter-reset:hover { background: var(--surface-soft); }
.log-section { padding-top: 20px; }
.log-table-scroll { overflow-x: auto; }
.log-table { min-width: 1060px; table-layout: fixed; }
.log-table th:nth-child(1) { width: 150px; }
.log-table th:nth-child(2) { width: 140px; }
.log-table th:nth-child(3) { width: 112px; }
.log-table th:nth-child(4) { width: 98px; }
.log-table th:nth-child(6) { width: 150px; }
.log-table th:nth-child(7) { width: 48px; }
.log-time { color: var(--text-muted); font-size: 13px; }
.log-actor strong, .log-actor small, .log-summary strong, .log-summary span, .log-target span, .log-target small { display: block; }
.log-actor strong, .log-summary strong { font-size: 13px; }
.log-actor small, .log-target small { margin-top: 3px; color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.log-summary span { margin-top: 4px; color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.log-target { overflow: hidden; font-size: 12px; }
.type-badge { display: inline-flex; min-height: 24px; align-items: center; padding: 2px 7px; border: 1px solid var(--border); border-radius: 4px; background: var(--surface-soft); color: var(--text-muted); font-size: 12px; white-space: nowrap; }
.status-dot.success, .status-dot.complete, .status-dot.completed { background: var(--negative); }
.status-dot.error, .status-dot.failed, .status-dot.cancelled { background: var(--positive); }
.status-dot.queued, .status-dot.streaming, .status-dot.running { background: var(--warning); }
.detail-toggle svg { transition: transform .16s ease; }
.detail-toggle.expanded svg { transform: rotate(180deg); }
.log-detail-row td { height: auto; padding: 0; background: #f7f7f8; }
.log-detail-row:hover { background: #f7f7f8 !important; }
.log-detail-grid { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(0, .85fr); gap: 0; border-bottom: 1px solid var(--border); }
.log-detail-grid > div { min-width: 0; padding: 14px 16px 16px; }
.log-detail-grid > div + div { border-left: 1px solid var(--border); }
.log-detail-grid label { display: block; margin-bottom: 8px; color: var(--text-muted); font-size: 12px; }
.log-detail-grid pre { max-height: 420px; margin: 0; padding: 12px; overflow: auto; border: 1px solid var(--border); background: var(--surface); color: var(--text); font: 12px/1.65 ui-monospace, SFMono-Regular, Consolas, monospace; white-space: pre-wrap; overflow-wrap: anywhere; }
@media (max-width: 700px) {
  .log-detail-grid { grid-template-columns: 1fr; }
  .log-detail-grid > div + div { border-top: 1px solid var(--border); border-left: 0; }
}
</style>
