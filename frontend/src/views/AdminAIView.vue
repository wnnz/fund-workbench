<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { CheckCircle2, FlaskConical, Gauge, KeyRound, Plus, RefreshCw, Save, Search, Star, Trash2, X } from '@lucide/vue'
import AppModal from '@/components/AppModal.vue'
import { ApiError, del, get, post, put } from '@/api/client'
import type { AIBlockedTerms, AIProtocol, AIProvider, AIProviderList, AIRateLimitSettings } from '@/types'

const providers = ref<AIProvider[]>([])
const encryptionAvailable = ref(true)
const loading = ref(true)
const saving = ref(false)
const savingBlockedTerms = ref(false)
const savingRateLimits = ref(false)
const testing = ref('')
const testingForm = ref(false)
const message = ref('')
const error = ref('')
const modalError = ref('')
const modalMessage = ref('')
const editingId = ref('')
const editorOpen = ref(false)
const providerForm = ref<HTMLFormElement | null>(null)
const blockedTerms = ref<string[]>([])
const savedBlockedTerms = ref<string[]>([])
const blockedTermDraft = ref('')
const blockedTermFilter = ref('')
const blockedLimits = reactive({ maxTerms: 1000, maxTermLength: 80, minTermLength: 2 })
const rateLimits = reactive<AIRateLimitSettings>({ windowMinutes: 60, maxMessages: 30, maxTokens: 200000 })
const savedRateLimits = ref<AIRateLimitSettings>({ ...rateLimits })

const form = reactive({
  name: '',
  protocol: 'openai_responses' as AIProtocol,
  baseUrl: 'https://api.openai.com',
  model: 'gpt-5-mini',
  reasoningEffort: '',
  apiKey: '',
  maxOutputTokens: 1200,
  enabled: true,
})
const title = computed(() => editingId.value ? '编辑 AI 配置' : '新增 AI 配置')
const blockedTermsDirty = computed(() => JSON.stringify(blockedTerms.value) !== JSON.stringify(savedBlockedTerms.value))
const rateLimitsDirty = computed(() => JSON.stringify(rateLimits) !== JSON.stringify(savedRateLimits.value))
const visibleBlockedTerms = computed(() => {
  const query = blockedTermFilter.value.trim().toLocaleLowerCase()
  return blockedTerms.value
    .map((term, index) => ({ term, index }))
    .filter((item) => !query || item.term.toLocaleLowerCase().includes(query))
})
const protocolLabels: Record<AIProtocol, string> = {
  openai_chat: 'OpenAI Chat Completions',
  openai_responses: 'OpenAI Responses',
  anthropic_messages: 'Claude Messages',
}
const defaults: Record<AIProtocol, { baseUrl: string; model: string }> = {
  openai_chat: { baseUrl: 'https://api.openai.com', model: 'gpt-5-mini' },
  openai_responses: { baseUrl: 'https://api.openai.com', model: 'gpt-5-mini' },
  anthropic_messages: { baseUrl: 'https://api.anthropic.com', model: 'claude-sonnet-4-5' },
}

async function loadProviders() {
  const payload = (await get<AIProviderList>('/api/admin/ai/providers')).data
  providers.value = payload.providers
  encryptionAvailable.value = payload.encryptionAvailable
}

async function loadBlockedTerms() {
  const payload = (await get<AIBlockedTerms>('/api/admin/ai/blocked-terms')).data
  blockedTerms.value = [...payload.terms]
  savedBlockedTerms.value = [...payload.terms]
  Object.assign(blockedLimits, {
    maxTerms: payload.maxTerms,
    maxTermLength: payload.maxTermLength,
    minTermLength: payload.minTermLength,
  })
}

async function loadRateLimits() {
  const payload = (await get<AIRateLimitSettings>('/api/admin/ai/rate-limits')).data
  Object.assign(rateLimits, payload)
  savedRateLimits.value = { ...payload }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    await Promise.all([loadProviders(), loadBlockedTerms(), loadRateLimits()])
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : 'AI 配置加载失败'
  } finally {
    loading.value = false
  }
}

function clearForm() {
  editingId.value = ''
  Object.assign(form, {
    name: '', protocol: 'openai_responses', baseUrl: 'https://api.openai.com', model: 'gpt-5-mini',
    reasoningEffort: '', apiKey: '', maxOutputTokens: 1200, enabled: true,
  })
  modalMessage.value = ''
  modalError.value = ''
}

function openCreate() { clearForm(); editorOpen.value = true }
function closeEditor() { editorOpen.value = false; clearForm() }
function edit(item: AIProvider) {
  editingId.value = item.id
  Object.assign(form, {
    name: item.name, protocol: item.protocol, baseUrl: item.baseUrl, model: item.model,
    reasoningEffort: item.reasoningEffort || '', apiKey: '', maxOutputTokens: item.maxOutputTokens, enabled: item.enabled,
  })
  modalMessage.value = ''
  modalError.value = ''
  editorOpen.value = true
}
function protocolChanged() { const value = defaults[form.protocol]; form.baseUrl = value.baseUrl; form.model = value.model }
function resultText(result: { message: string; responsePreview?: string }) { return `${result.message}${result.responsePreview ? `，响应：${result.responsePreview}` : ''}` }

async function save() {
  saving.value = true
  modalMessage.value = ''
  modalError.value = ''
  const creating = !editingId.value
  try {
    const body = { ...form }
    if (editingId.value) await put(`/api/admin/ai/providers/${editingId.value}`, body)
    else await post('/api/admin/ai/providers', body)
    closeEditor()
    await loadProviders()
    message.value = creating ? 'AI 配置已创建' : 'AI 配置已更新；未填写 Key 时保留原值'
  } catch (reason) {
    modalError.value = reason instanceof ApiError ? reason.message : 'AI 配置保存失败'
  } finally {
    saving.value = false
  }
}

async function testForm() {
  if (!providerForm.value?.reportValidity()) return
  if (!form.apiKey && editingId.value) {
    const item = providers.value.find((value) => value.id === editingId.value)
    if (item) await testSaved(item, true)
    return
  }
  if (!window.confirm('连接测试会发起一次极小生成请求，供应商可能收取少量费用。是否继续？')) return
  testingForm.value = true
  modalMessage.value = ''
  modalError.value = ''
  try {
    const result = (await post<{ message: string; responsePreview?: string }>('/api/admin/ai/providers/test', { ...form })).data
    modalMessage.value = resultText(result)
  } catch (reason) {
    modalError.value = reason instanceof ApiError ? reason.message : '连接测试失败'
  } finally {
    testingForm.value = false
  }
}

async function makeDefault(item: AIProvider) {
  message.value = ''
  error.value = ''
  try {
    await post(`/api/admin/ai/providers/${item.id}/default`)
    message.value = `${item.name} 已设为默认，只影响新会话`
    await loadProviders()
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : '设置默认失败'
  }
}

async function testSaved(item: AIProvider, inModal = false) {
  if (!window.confirm('连接测试会发起一次极小生成请求，供应商可能收取少量费用。是否继续？')) return
  testing.value = item.id
  if (inModal) { modalMessage.value = ''; modalError.value = '' } else { message.value = ''; error.value = '' }
  try {
    const result = (await post<{ message: string; responsePreview?: string }>(`/api/admin/ai/providers/${item.id}/test`)).data
    if (inModal) modalMessage.value = resultText(result)
    else message.value = resultText(result)
  } catch (reason) {
    const text = reason instanceof ApiError ? reason.message : '连接测试失败'
    if (inModal) modalError.value = text
    else error.value = text
  } finally {
    testing.value = ''
  }
}

async function remove(item: AIProvider) {
  if (!window.confirm(`确定删除 AI 配置“${item.name}”吗？历史会话仍可查看，但不能继续提问。`)) return
  message.value = ''
  error.value = ''
  try {
    await del(`/api/admin/ai/providers/${item.id}`)
    message.value = 'AI 配置已删除'
    await loadProviders()
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : '删除失败'
  }
}

function addBlockedTerm() {
  const term = blockedTermDraft.value.trim()
  const length = Array.from(term).length
  error.value = ''
  if (length < blockedLimits.minTermLength || length > blockedLimits.maxTermLength) {
    error.value = `屏蔽词需为 ${blockedLimits.minTermLength} 至 ${blockedLimits.maxTermLength} 个字符`
    return
  }
  if (blockedTerms.value.length >= blockedLimits.maxTerms) {
    error.value = `屏蔽词最多可设置 ${blockedLimits.maxTerms} 项`
    return
  }
  if (blockedTerms.value.some((item) => item.toLocaleLowerCase() === term.toLocaleLowerCase())) {
    error.value = '该屏蔽词已存在'
    return
  }
  blockedTerms.value.push(term)
  blockedTermDraft.value = ''
}

function removeBlockedTerm(index: number) {
  blockedTerms.value.splice(index, 1)
}

async function saveBlockedTerms() {
  savingBlockedTerms.value = true
  message.value = ''
  error.value = ''
  try {
    const payload = (await put<AIBlockedTerms>('/api/admin/ai/blocked-terms', { terms: blockedTerms.value })).data
    blockedTerms.value = [...payload.terms]
    savedBlockedTerms.value = [...payload.terms]
    message.value = `消息屏蔽词已保存，共 ${payload.terms.length} 项`
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : '屏蔽词保存失败'
  } finally {
    savingBlockedTerms.value = false
  }
}

async function saveRateLimits() {
  savingRateLimits.value = true
  message.value = ''
  error.value = ''
  try {
    const payload = (await put<AIRateLimitSettings>('/api/admin/ai/rate-limits', { ...rateLimits })).data
    Object.assign(rateLimits, payload)
    savedRateLimits.value = { ...payload }
    message.value = 'AI 用户限流已保存'
  } catch (reason) {
    error.value = reason instanceof ApiError ? reason.message : 'AI 用户限流保存失败'
  } finally {
    savingRateLimits.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page admin-ai-page">
    <header class="page-header">
      <div>
        <h1>AI 管理</h1>
        <p class="page-description">维护全站数据解释助手。API Key 仅以 AES-256-GCM 密文保存。</p>
      </div>
      <div class="header-actions">
        <button class="button" type="button" :disabled="loading" @click="load"><RefreshCw :size="16" />刷新</button>
        <button class="button primary" type="button" :disabled="!encryptionAvailable" @click="openCreate"><Plus :size="16" />新增 AI 配置</button>
      </div>
    </header>

    <div v-if="!encryptionAvailable" class="error-banner"><KeyRound :size="16" />未配置有效的 AI_CONFIG_ENCRYPTION_KEY。系统仍可正常使用，但 AI 配置写入、测试和聊天均不可用。</div>
    <div v-if="error" class="error-banner" role="alert">{{ error }}</div>
    <div v-if="message" class="success-banner" role="status">{{ message }}</div>

    <section class="section">
      <div class="section-header">
        <h2>已配置 AI</h2>
        <span class="source-line">切换默认项只影响之后创建的会话。</span>
      </div>
      <div v-if="loading" class="empty-state"><span class="spinner" />正在加载</div>
      <table v-else-if="providers.length" class="data-table ai-provider-table">
        <thead><tr><th>名称 / 状态</th><th>协议</th><th>模型</th><th>思考</th><th>基础 URL</th><th>Key</th><th>Token</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="item in providers" :key="item.id">
            <td><strong>{{ item.name }}</strong><div class="provider-badges"><span v-if="item.isDefault" class="default-badge"><Star :size="12" />默认</span><span :class="item.enabled ? 'enabled-badge' : 'disabled-badge'">{{ item.enabled ? '已启用' : '已停用' }}</span></div></td>
            <td>{{ protocolLabels[item.protocol] }}</td>
            <td>{{ item.model }}</td>
            <td>{{ item.reasoningEffort || '默认' }}</td>
            <td class="url-cell">{{ item.baseUrl }}</td>
            <td><span v-if="item.keyConfigured"><CheckCircle2 :size="14" />已配置 {{ item.keyHint }}</span><span v-else class="negative">未配置</span></td>
            <td>{{ item.maxOutputTokens }}</td>
            <td>
              <div class="table-actions">
                <button class="button compact" type="button" @click="edit(item)">编辑</button>
                <button class="icon-button" type="button" :disabled="testing === item.id || !item.keyConfigured || !encryptionAvailable" title="连接测试" :aria-label="`测试 ${item.name}`" @click="testSaved(item)"><FlaskConical :size="16" /></button>
                <button class="icon-button" type="button" :disabled="item.isDefault || !item.enabled || !encryptionAvailable" title="设为默认" :aria-label="`将 ${item.name} 设为默认`" @click="makeDefault(item)"><Star :size="16" /></button>
                <button class="icon-button danger" type="button" :disabled="item.isDefault || !encryptionAvailable" title="删除" :aria-label="`删除 ${item.name}`" @click="remove(item)"><Trash2 :size="16" /></button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty-state"><Plus :size="22" />尚未配置 AI，请先创建第一项。</div>
    </section>

    <section class="section rate-limit-section">
      <div class="section-header rate-limit-header">
        <div>
          <h2><Gauge :size="18" />用户限流</h2>
          <span class="source-line">按登录用户统计滑动时间窗口；消息数或 Token 任一达到上限后拒绝新请求。</span>
        </div>
        <button class="button primary" type="button" :disabled="loading || savingRateLimits || !rateLimitsDirty" @click="saveRateLimits">
          <Save :size="16" />{{ savingRateLimits ? '正在保存' : '保存限流' }}
        </button>
      </div>
      <div class="rate-limit-grid">
        <div class="field"><label for="rate-window">统计窗口（分钟）</label><input id="rate-window" v-model.number="rateLimits.windowMinutes" class="text-input" type="number" min="1" max="10080" required /></div>
        <div class="field"><label for="rate-messages">最多消息数</label><input id="rate-messages" v-model.number="rateLimits.maxMessages" class="text-input" type="number" min="0" max="10000" required /><small>填 0 关闭消息数限制</small></div>
        <div class="field"><label for="rate-tokens">最多 Token</label><input id="rate-tokens" v-model.number="rateLimits.maxTokens" class="text-input" type="number" min="0" max="1000000000" step="1000" required /><small>填 0 关闭 Token 限制</small></div>
      </div>
    </section>

    <section class="section blocked-terms-section">
      <div class="section-header blocked-terms-header">
        <div>
          <h2>消息屏蔽词</h2>
          <span class="source-line">命中后消息会在服务端拒绝，不会保存或发送给 AI。匹配不区分大小写，并忽略空格和标点。</span>
        </div>
        <button class="button primary" type="button" :disabled="loading || savingBlockedTerms || !blockedTermsDirty" @click="saveBlockedTerms">
          <Save :size="16" />{{ savingBlockedTerms ? '正在保存' : '保存屏蔽词' }}
        </button>
      </div>
      <form class="blocked-term-form" @submit.prevent="addBlockedTerm">
        <label for="blocked-term">新增屏蔽词</label>
        <div class="blocked-term-input-row">
          <input id="blocked-term" v-model="blockedTermDraft" class="text-input" :maxlength="blockedLimits.maxTermLength" placeholder="输入词语或短句" />
          <button class="button" type="submit" :disabled="loading || blockedTerms.length >= blockedLimits.maxTerms"><Plus :size="16" />添加</button>
        </div>
        <span class="source-line">已设置 {{ blockedTerms.length }} / {{ blockedLimits.maxTerms }} 项，每项 {{ blockedLimits.minTermLength }} 至 {{ blockedLimits.maxTermLength }} 个字符。</span>
      </form>
      <label v-if="blockedTerms.length" class="blocked-term-filter">
        <Search :size="16" />
        <input v-model="blockedTermFilter" type="search" placeholder="筛选屏蔽词" aria-label="筛选屏蔽词" />
        <span>{{ visibleBlockedTerms.length }} / {{ blockedTerms.length }}</span>
      </label>
      <div v-if="visibleBlockedTerms.length" class="blocked-term-list" role="list" aria-label="消息屏蔽词列表">
        <div v-for="item in visibleBlockedTerms" :key="`${item.term}-${item.index}`" class="blocked-term-chip" role="listitem">
          <span>{{ item.term }}</span>
          <button class="blocked-term-remove" type="button" title="移除" :aria-label="`移除屏蔽词 ${item.term}`" @click="removeBlockedTerm(item.index)"><X :size="14" /></button>
        </div>
      </div>
      <div v-else-if="blockedTerms.length" class="empty-state compact-empty">没有匹配的屏蔽词。</div>
      <div v-else-if="!loading" class="empty-state">当前没有屏蔽词。</div>
    </section>

    <AppModal v-if="editorOpen" :title="title" description="测试连接不会保存配置；测试会发起极小生成请求，供应商可能收取少量费用。" width="wide" @close="closeEditor">
      <form ref="providerForm" class="ai-provider-form" @submit.prevent="save">
        <div class="field"><label for="ai-name">名称</label><input id="ai-name" v-model.trim="form.name" class="text-input" maxlength="100" required placeholder="例如：公司 OpenAI" /></div>
        <div class="field"><label for="ai-protocol">API 协议</label><select id="ai-protocol" v-model="form.protocol" class="select-input" @change="protocolChanged"><option v-for="(label, value) in protocolLabels" :key="value" :value="value">{{ label }}</option></select></div>
        <div class="field full"><label for="ai-url">基础 URL（系统会追加协议路径）</label><input id="ai-url" v-model.trim="form.baseUrl" class="text-input" type="url" required /></div>
        <div class="field"><label for="ai-model">模型</label><input id="ai-model" v-model.trim="form.model" class="text-input" maxlength="120" required /></div>
        <div class="field"><label for="ai-effort">思考深度（可选）</label><input id="ai-effort" v-model.trim="form.reasoningEffort" class="text-input" maxlength="32" list="ai-effort-values" placeholder="留空使用模型默认" /><datalist id="ai-effort-values"><option value="none" /><option value="minimal" /><option value="low" /><option value="medium" /><option value="high" /><option value="xhigh" /><option value="max" /></datalist></div>
        <div class="field"><label for="ai-tokens">最大输出 Token</label><input id="ai-tokens" v-model.number="form.maxOutputTokens" class="text-input" type="number" min="64" max="8192" required /></div>
        <div class="field full"><label for="ai-key">API Key <span v-if="editingId">（留空则测试并保留已保存 Key）</span></label><input id="ai-key" v-model="form.apiKey" class="text-input" type="password" autocomplete="new-password" :required="!editingId" /></div>
        <label class="enabled-field full"><input v-model="form.enabled" type="checkbox" />启用</label>
        <div v-if="modalError" class="error-banner full">{{ modalError }}</div>
        <div v-if="modalMessage" class="success-banner full">{{ modalMessage }}</div>
        <div class="form-actions full">
          <button class="button" type="button" @click="closeEditor">取消</button>
          <button class="button" type="button" :disabled="testingForm || !!testing || !encryptionAvailable" @click="testForm"><FlaskConical :size="16" />{{ testingForm || testing ? '正在测试' : '测试连接' }}</button>
          <button class="button primary" type="submit" :disabled="saving || testingForm || !!testing || !encryptionAvailable"><Save :size="16" />{{ saving ? '正在保存' : '保存配置' }}</button>
        </div>
      </form>
    </AppModal>
  </div>
</template>

<style scoped>
.page-description { margin: 7px 0 0; color: var(--text-muted); }
.error-banner { display: flex; align-items: center; gap: 7px; }
.success-banner { margin: 12px 0; padding: 10px 12px; border-left: 3px solid var(--primary); background: var(--primary-soft); color: var(--primary); }
.ai-provider-form { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
.ai-provider-form .full { grid-column: 1 / -1; }
.enabled-field { display: flex; align-items: center; gap: 7px; color: var(--text-muted); font-size: 13px; }
.enabled-field input { accent-color: var(--primary); }
.form-actions { display: flex; justify-content: flex-end; gap: 8px; }
.provider-badges { display: flex; gap: 5px; margin-top: 5px; }
.provider-badges span { display: inline-flex; align-items: center; gap: 3px; padding: 2px 6px; border-radius: 8px; font-size: 10px; }
.default-badge { color: #74501c; background: #f4ead6; }
.enabled-badge { color: var(--primary); background: var(--primary-soft); }
.disabled-badge { color: var(--text-muted); background: var(--surface-soft); }
.url-cell { max-width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ai-provider-table td:nth-child(6) span { display: inline-flex; align-items: center; gap: 4px; }
.table-actions { display: flex; align-items: center; gap: 3px; white-space: nowrap; }
.icon-button.danger { color: var(--positive); }
.rate-limit-section { padding-bottom: 22px; }
.rate-limit-header { align-items: flex-start; gap: 16px; }
.rate-limit-header h2 { display: flex; align-items: center; gap: 7px; }
.rate-limit-header .source-line { display: block; margin-top: 5px; line-height: 1.5; }
.rate-limit-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 220px)); gap: 14px; margin-top: 16px; }
.rate-limit-grid small { display: block; margin-top: 5px; color: var(--text-muted); }
.blocked-terms-section { padding-bottom: 22px; }
.blocked-terms-header { align-items: flex-start; gap: 16px; }
.blocked-terms-header > div { min-width: 0; }
.blocked-terms-header .source-line { display: block; margin-top: 5px; line-height: 1.5; }
.blocked-term-form { display: grid; gap: 7px; width: min(720px, 100%); margin: 16px 0; }
.blocked-term-form > label { font-size: 13px; font-weight: 600; }
.blocked-term-input-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 8px; }
.blocked-term-filter { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 8px; width: min(520px, 100%); margin: 8px 0 12px; padding: 0 10px; border: 1px solid var(--border); border-radius: 6px; background: var(--surface); color: var(--text-muted); }
.blocked-term-filter:focus-within { border-color: var(--primary); }
.blocked-term-filter input { width: 100%; min-height: 36px; border: 0; outline: 0; background: transparent; color: var(--text); }
.blocked-term-filter span { font-size: 12px; white-space: nowrap; }
.blocked-term-list { display: flex; max-height: 420px; padding: 1px 5px 1px 1px; overflow-y: auto; align-content: flex-start; flex-wrap: wrap; gap: 7px; }
.blocked-term-chip { display: inline-flex; align-items: center; min-height: 30px; max-width: 100%; border: 1px solid var(--border); border-radius: 6px; background: var(--surface-soft); color: var(--text); }
.blocked-term-chip > span { min-width: 0; padding: 5px 4px 5px 9px; overflow-wrap: anywhere; }
.blocked-term-remove { display: inline-grid; width: 28px; height: 28px; padding: 0; border: 0; background: transparent; color: var(--text-muted); place-items: center; cursor: pointer; }
.blocked-term-remove:hover { color: var(--positive); }
.compact-empty { min-height: 90px; }

@media (max-width: 900px) {
  .ai-provider-table { display: block; overflow-x: auto; }
}

@media (max-width: 600px) {
  .ai-provider-form { grid-template-columns: 1fr; }
  .ai-provider-form .full { grid-column: auto; }
  .form-actions { flex-wrap: wrap; }
  .form-actions .button { flex: 1; white-space: nowrap; }
  .blocked-terms-header { align-items: stretch; }
  .blocked-terms-header .button { width: 100%; }
  .blocked-term-input-row { grid-template-columns: 1fr; }
	.rate-limit-header { align-items: stretch; }
	.rate-limit-header .button { width: 100%; }
	.rate-limit-grid { grid-template-columns: 1fr; }
}
</style>
