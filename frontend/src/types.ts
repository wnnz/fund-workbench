export type Role = 'admin' | 'member'
export type RiskProfile = 'cautious' | 'steady' | 'balanced' | 'growth' | 'aggressive'

export interface User {
  id: string
  username: string
  displayName: string
  role: Role
  active: boolean
  riskProfile: RiskProfile
  createdAt: string
	lastLoginAt?: string
	aiMessageCount?: number
	aiTotalTokens?: number
	aiUsageEstimated?: boolean
}

export interface ApiMeta {
  source?: string
  dataAsOf?: string
  freshness?: 'fresh' | 'delayed' | 'stale' | 'unknown'
  coverage?: string
  modelStatus?: string
}

export interface ApiResponse<T> { data: T; meta?: ApiMeta }

export interface RankingSnapshot {
  asOf: string
  unitNav?: number
  dailyReturn?: number
  return1w?: number
  return1m?: number
  return3m?: number
  return6m?: number
  return1y?: number
  return2y?: number
  return3y?: number
  returnYtd?: number
  returnSince?: number
  feeText?: string
}

export interface Metrics {
  return1m?: number
  return3m?: number
  return6m?: number
  return1y?: number
  return3y?: number
  annualizedReturn?: number
  annualizedVolatility?: number
  maxDrawdown?: number
  sharpe?: number
  sortino?: number
  calmar?: number
  positive90dRatio?: number
  currentDrawdown?: number
  longestDrawdownDays?: number
  rolling1yMin?: number
  rolling1yMedian?: number
  rolling1yMax?: number
  observationCount: number
  firstDate?: string
  lastDate?: string
}

export interface Analysis {
  asOf: string
  metrics: Metrics
  researchScore?: number
  scoreComponents?: Record<string, number>
  coverage: string
  source: string
}

export interface WatchlistMetadata { alipayConfirmedAt?: string; note?: string; groupName?: string; tags?: string[]; rating?: number; researchStatus?: string }

export interface Fund {
  id: number
  code: string
  name: string
  familyKey: string
  category: string
  pinyin?: string
  fundCompany?: string
  manager?: string
  establishedOn?: string
  latestSize?: number
  benchmark?: string
  fees?: Record<string, unknown>
  source: string
  dataAsOf?: string
  ranking?: RankingSnapshot
  analysis?: Analysis
  watchlist?: WatchlistMetadata
}

export interface FundPage { items: Fund[]; total: number; page: number; pageSize: number }

export interface NavPoint { date: string; unitNav?: number; accumNav?: number; dailyReturn?: number; drawdown?: number; source: string }
export interface Holding { reportPeriod: string; securityCode: string; securityName: string; positionRank: number; weight?: number; shares?: number; marketValue?: number; source: string }
export interface IndustryAllocation { asOf: string; industry: string; weight?: number; marketValue?: number; source: string }

export interface CostAdjustedOutcome {
  costRate: number
  upCount: number
  upProbability?: number
  probabilityLow?: number
  probabilityHigh?: number
  averageReturn?: number
  medianReturn?: number
  returnP10?: number
  returnP90?: number
}
export interface ConditionalOutcome {
  horizonDays: number
  sampleCount: number
  upCount: number
  upProbability?: number
  probabilityLow?: number
  probabilityHigh?: number
  averageReturn?: number
  medianReturn?: number
  returnP10?: number
  returnP90?: number
  averageGain?: number
  averageLoss?: number
  costScenarios: CostAdjustedOutcome[]
}
export interface ConsecutiveDownCondition { days: number; currentMatched: boolean; outcomes: ConditionalOutcome[] }
export interface DrawdownCondition { threshold: number; currentMatched: boolean; outcomes: ConditionalOutcome[] }
export interface ConditionalAnalysis {
  asOf?: string
  observationCount: number
  entryLagDays: number
  currentConsecutiveDownDays: number
  currentDrawdown?: number
  currentReturn5d?: number
  currentReturn20d?: number
  currentVolatility20d?: number
  currentStreakReturn?: number
  baseline: ConditionalOutcome[]
  similarRegimes: ConditionalOutcome[]
  consecutiveDown: ConsecutiveDownCondition[]
  drawdowns: DrawdownCondition[]
  benchmarkName?: string
  benchmarkHistoryStatus: string
}

export interface FeatureContribution { feature: string; label: string; contribution: number }
export interface CalibrationBucket { from:number;to:number;predicted:number;observed:number;count:number }
export interface ModelResult {
  status: string
  reason?: string
  trainedThrough?: string
  sampleCount: number
  auc?: number
  brier?: number
  baselineBrier?: number
  probabilityUp?: number
  returnP10?: number
  returnP50?: number
  returnP90?: number
  featureContributions: FeatureContribution[]
  calibration?: CalibrationBucket[]
  realizedReturn?: number
  realizedUp?: boolean
  modelVersion: string
}

export interface AnalysisPayload { analysis?: Analysis; model?: ModelResult; status?: string }
export interface HoldingsPayload { holdings: Holding[]; industries: IndustryAllocation[] }
export interface CompareItem { fund: Fund; nav: NavPoint[]; analysis: Analysis }

export interface SyncJob {
  id: string
  jobType: string
  status: 'queued' | 'running' | 'completed' | 'failed'
  progress: number
  message?: string
  payload?: Record<string, unknown>
  createdAt: string
  startedAt?: string
  completedAt?: string
}

export interface SavedScreen { id: string; name: string; filters: Record<string, unknown>; createdAt: string }
export interface SystemSettings { registrationEnabled: boolean }
export interface RegistrationStatus { firstUser: boolean; registrationOpen: boolean }
export interface AlertRule { id: string; fundCode?: string; fundName?: string; name: string; metric: string; operator: string; threshold: number; enabled: boolean; triggered: boolean; value?: number; createdAt: string }
export interface HoldingChange { code: string; name: string; status: string; weight?: number; previousWeight?: number; delta: number }
export interface FundInsights { holdingChanges: { periods: string[]; changes: HoldingChange[] }; modelHistory: ModelResult[] }
export interface HoldingsOverlap { left: string; right: string; commonCount: number; unionCount: number; weightOverlap: number }
export interface BenchmarkStats { beta?: number; alpha?: number; correlation?: number; trackingError?: number; informationRatio?: number; upCapture?: number; downCapture?: number; observationCount: number }
export interface DataQuality { fundCount: number; staleFunds: number; missingProfile: number; analyzedFunds: number; holdingFunds: number; failedJobs: number; sources: { source: string; count: number; latest?: string }[] }
export interface Portfolio { id: string; name: string; description: string; benchmarkCode?: string; createdAt: string }
export interface PortfolioTransaction { id: string; portfolioId: string; fundCode: string; fundName: string; transactionType: string; transactionDate: string; units: number; amount: number; fee: number; note?: string }
export interface PortfolioPosition { fundCode: string; fundName: string; category: string; units: number; cost: number; nav: number; marketValue: number; profit: number; weight: number; volatility?: number; riskContribution?: number }
export interface PortfolioDetail { portfolio: Portfolio; transactions: PortfolioTransaction[]; positions: PortfolioPosition[]; categoryAllocation: {category:string;value:number;weight:number}[]; correlations:{left:string;right:string;correlation?:number}[]; summary: { netInvested: number; marketValue: number; profit: number; return: number; xirr?:number; concentration:number } }
export type AdviceAction = 'consider_buy'|'watch'|'avoid'|'data_insufficient'|'add'|'hold'|'reduce'
export interface AdviceMetrics { researchScore?:number;sharpe?:number;maxDrawdown?:number;rolling1yMedian?:number;positive90dRatio?:number }
export interface FundAdvice { fundCode:string;fundName:string;category:string;action:AdviceAction;score:number;confidence:number;currentWeight?:number;targetWeightMin?:number;targetWeightMax?:number;suggestedAmount?:number;reasons:string[];counterEvidence:string[];vetoes:string[];invalidConditions:string[];dataAsOf?:string;metrics:AdviceMetrics }
export interface RiskPolicy { riskProfile:RiskProfile;label:string;bandMultiplier:number;minimumUnallocated:number;fundCap:number;categoryCap:number;maxNewCandidates:number }
export interface AllocationItem { fundCode:string;fundName:string;category:string;existing:boolean;frozen:boolean;currentWeight:number;ruleWeightMin:number;ruleWeightMax:number;targetWeight:number;changeAmount:number;score:number;action:AdviceAction;evidence:string[];counterEvidence:string[];vetoes:string[];constraintConflicts:string[];dataAsOf?:string }
export interface AllocationPlan { riskProfile:RiskProfile;policy:RiskPolicy;marketValue:number;items:AllocationItem[];unallocatedWeight:number;unallocatedAmount:number;totalWeight:number;conflicts:string[] }
export interface InvestmentAdvice { generatedAt:string;methodVersion:string;riskProfile:RiskProfile;disclaimer:string;opportunities:FundAdvice[];portfolio?:{id:string;name:string;marketValue:number;items:FundAdvice[];allocationPlan:AllocationPlan};methodology:{qualityWeight:number;riskWeight:number;stabilityWeight:number;rules:string[]};coverage:{universeCount:number;analyzedCount:number} }

export type AIProtocol = 'openai_chat'|'openai_responses'|'anthropic_messages'
export interface AIProvider { id:string;name:string;protocol:AIProtocol;baseUrl:string;model:string;reasoningEffort?:string;maxOutputTokens:number;enabled:boolean;isDefault:boolean;keyConfigured:boolean;keyHint?:string;createdAt:string;updatedAt:string }
export interface AIProviderList { providers:AIProvider[];encryptionAvailable:boolean }
export interface AIBlockedTerms { terms:string[];maxTerms:number;maxTermLength:number;minTermLength:number }
export interface AIRateLimitSettings { windowMinutes:number;maxMessages:number;maxTokens:number }
export type AdminLogEventType = 'auth'|'user'|'ai_user_message'|'ai_assistant_message'|'ai_admin'|'system'|'sync_job'|'audit'
export interface AdminLogEntry { id:string;eventType:AdminLogEventType;action:string;status:string;actorUserId?:string;actorUsername?:string;actorDisplayName?:string;targetType?:string;targetId?:string;message?:string;details:Record<string,unknown>;createdAt:string }
export interface AdminLogPage { items:AdminLogEntry[];total:number;page:number;pageSize:number }
export interface AIStatus { available:boolean;reason?:string;providerName?:string;model?:string;protocol?:AIProtocol }
export interface AIConversation { id:string;providerId?:string;providerName:string;protocol:AIProtocol;model:string;portfolioId?:string;portfolioName?:string;riskProfile:RiskProfile;title:string;createdAt:string;updatedAt:string;lastMessageAt:string }
export interface AIExplainTarget { key:string;label:string;displayValue:string;unit?:string;dataAsOf?:string;source?:string }
export interface AIExplainContext { pageTitle:string;route:string;subject?:string;target?:AIExplainTarget;row?:Record<string,string>;filters?:Record<string,string>;portfolioSummary?:Record<string,string> }
export interface AIMessage { id:string;conversationId:string;sequenceNumber:number;role:'user'|'assistant';content:string;targetSnapshot?:AIExplainContext;status:'streaming'|'complete'|'cancelled'|'error';providerName?:string;model?:string;errorCode?:string;inputTokens?:number;outputTokens?:number;totalTokens?:number;tokenUsageEstimated?:boolean;createdAt:string;updatedAt:string }
export interface AIConversationDetail { conversation:AIConversation;messages:AIMessage[] }
