import type { AIExplainContext } from '@/types'

export interface AIExplainEventDetail { context:AIExplainContext;portfolioId?:string }

export function openAIExplain(context: AIExplainContext, portfolioId = '') {
  window.dispatchEvent(new CustomEvent<AIExplainEventDetail>('ai:explain', { detail: { context, portfolioId } }))
}
