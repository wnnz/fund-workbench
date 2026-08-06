import { defineStore } from 'pinia'
import { ApiError, del, get, post, streamPost } from '@/api/client'
import type { AIConversation, AIConversationDetail, AIExplainContext, AIMessage, AIStatus, Portfolio } from '@/types'

interface StreamPayload { conversationId?:string;messageId?:string;userMessageId?:string;content?:string;status?:AIMessage['status'];code?:string;message?:string }

export const useAIChatStore = defineStore('aiChat', {
  state: () => ({
    initialized: false,
    open: false,
    loading: false,
    streaming: false,
    status: null as AIStatus | null,
    conversations: [] as AIConversation[],
    currentConversation: null as AIConversation | null,
    messages: [] as AIMessage[],
    portfolios: [] as Portfolio[],
    selectedPortfolioId: '',
    target: null as AIExplainContext | null,
    error: '',
    controller: null as AbortController | null,
  }),
  actions: {
    async initialize() {
      if (this.initialized) return
      this.loading = true
      try {
        const [status, conversations, portfolios] = await Promise.all([
          get<AIStatus>('/api/ai/status'),
          get<AIConversation[]>('/api/ai/conversations'),
          get<Portfolio[]>('/api/me/portfolios'),
        ])
        this.status = status.data
        this.conversations = conversations.data
        this.portfolios = portfolios.data
        if (this.portfolios.length === 1) this.selectedPortfolioId = this.portfolios[0]!.id
      } catch (reason) {
        this.status = { available: false, reason: reason instanceof ApiError ? reason.message : 'AI 助手暂不可用' }
      } finally {
        this.initialized = true
        this.loading = false
      }
    },
    async refreshStatus() {
      try { this.status = (await get<AIStatus>('/api/ai/status')).data }
      catch (reason) { this.status = { available: false, reason: reason instanceof ApiError ? reason.message : 'AI 助手暂不可用' } }
    },
    async refreshPortfolios() {
      try {
        this.portfolios = (await get<Portfolio[]>('/api/me/portfolios')).data
        if (!this.currentConversation && !this.selectedPortfolioId && this.portfolios.length === 1) this.selectedPortfolioId = this.portfolios[0]!.id
      } catch { /* retain the last successfully loaded portfolio list */ }
    },
    async createConversation(portfolioId?: string) {
      const selectedPortfolioId = portfolioId ?? this.selectedPortfolioId
      const conversation = (await post<AIConversation>('/api/ai/conversations', { portfolioId: selectedPortfolioId || '' })).data
      this.currentConversation = conversation
      this.messages = []
      this.conversations = [conversation, ...this.conversations.filter((item) => item.id !== conversation.id)]
      this.selectedPortfolioId = conversation.portfolioId ?? selectedPortfolioId
      return conversation
    },
    async loadConversation(id: string) {
      if (this.streaming) return
      this.loading = true
      this.error = ''
      try {
        const detail = (await get<AIConversationDetail>(`/api/ai/conversations/${id}`)).data
        this.currentConversation = detail.conversation
        this.messages = detail.messages
        this.selectedPortfolioId = detail.conversation.portfolioId ?? ''
      } catch (reason) {
        this.error = reason instanceof ApiError ? reason.message : '会话加载失败'
      } finally { this.loading = false }
    },
    async deleteConversation(id: string) {
      if (this.streaming && this.currentConversation?.id === id) this.stop()
      await del(`/api/ai/conversations/${id}`)
      this.conversations = this.conversations.filter((item) => item.id !== id)
      if (this.currentConversation?.id === id) {
        this.currentConversation = null
        this.messages = []
      }
    },
    setTarget(context: AIExplainContext, portfolioId = '') {
      this.target = context
      if (!this.currentConversation && portfolioId) this.selectedPortfolioId = portfolioId
      this.open = true
    },
    clearTarget() { this.target = null },
		async send(question: string, pageContext?: AIExplainContext) {
			const content = question.trim()
			if (!content || this.streaming) return
			this.error = ''
			const requestContext = this.target ?? pageContext ?? null
			let conversation = this.currentConversation
			if (!conversation) conversation = await this.createConversation()
			const createdAt = new Date().toISOString()
				const userDraft: AIMessage = { id:`local-user-${Date.now()}`,conversationId:conversation.id,sequenceNumber:Number.MAX_SAFE_INTEGER-1,role:'user',content,targetSnapshot:requestContext??undefined,status:'complete',createdAt,updatedAt:createdAt }
      const assistantDraft: AIMessage = { id:`local-assistant-${Date.now()}`,conversationId:conversation.id,sequenceNumber:Number.MAX_SAFE_INTEGER,role:'assistant',content:'',status:'streaming',providerName:conversation.providerName,model:conversation.model,createdAt,updatedAt:createdAt }
      this.messages.push(userDraft, assistantDraft)
      const localUser = this.messages[this.messages.length - 2]!
      const localAssistant = this.messages[this.messages.length - 1]!
      this.streaming = true
      this.controller = new AbortController()
      try {
				await streamPost<StreamPayload>(`/api/ai/conversations/${conversation.id}/messages`, { content, context: requestContext }, ({ event, data }) => {
          if (event === 'meta') {
            if (data.userMessageId) localUser.id = data.userMessageId
            if (data.messageId) localAssistant.id = data.messageId
          } else if (event === 'delta' && data.content) {
            localAssistant.content += data.content
          } else if (event === 'done') {
            localAssistant.status = data.status ?? 'complete'
          } else if (event === 'error') {
            localAssistant.status = 'error'
            localAssistant.errorCode = data.code
            localAssistant.content += `${localAssistant.content ? '\n\n' : ''}> 回答失败：${data.message ?? 'AI 供应商暂时不可用'}`
          }
        }, this.controller.signal)
        if (localAssistant.status === 'streaming') localAssistant.status = 'complete'
      } catch (reason) {
        if (reason instanceof DOMException && reason.name === 'AbortError') {
          localAssistant.status = 'cancelled'
        } else if (reason instanceof ApiError && reason.code === 'ai_message_blocked') {
          this.messages = this.messages.filter((item) => item.id !== localUser.id && item.id !== localAssistant.id)
          this.error = reason.message
        } else {
          localAssistant.status = 'error'
          localAssistant.content += `${localAssistant.content ? '\n\n' : ''}> 回答失败：${reason instanceof ApiError ? reason.message : '暂时无法生成回答'}`
        }
      } finally {
        this.streaming = false
        this.controller = null
        this.target = null
        try { this.conversations = (await get<AIConversation[]>('/api/ai/conversations')).data } catch { /* retain current list */ }
      }
    },
    stop() {
      this.controller?.abort()
      const active = [...this.messages].reverse().find((item) => item.role === 'assistant' && item.status === 'streaming')
      if (active) active.status = 'cancelled'
    },
  },
})
