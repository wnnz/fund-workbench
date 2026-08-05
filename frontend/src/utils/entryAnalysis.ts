import type { ConditionalOutcome, CostAdjustedOutcome } from '@/types'

export interface EntryEvidence {
  level: 'neutral' | 'insufficient' | 'caution' | 'watch' | 'supported'
  label: string
  detail: string
}

export function findCostScenario(outcome: ConditionalOutcome | undefined, costRate: number): CostAdjustedOutcome | undefined {
  return outcome?.costScenarios?.find((item) => Math.abs(item.costRate - costRate) < 1e-9)
}

export function assessEntryEvidence(input: {
  outcome?: CostAdjustedOutcome
  baseline?: CostAdjustedOutcome
  sampleCount: number
  requiresCurrentSignal: boolean
  currentSignal: boolean
}): EntryEvidence {
  const { outcome, baseline, sampleCount, requiresCurrentSignal, currentSignal } = input
  if (requiresCurrentSignal && !currentSignal) {
    return { level: 'neutral', label: '当前未触发', detail: '以下结果仅用于历史研究，不构成当前入场信号。' }
  }
  if (sampleCount < 20 || !outcome || outcome.upProbability === undefined) {
    return { level: 'insufficient', label: '证据不足', detail: `互不重叠的有效样本仅 ${sampleCount} 次，暂不支持入场判断。` }
  }
  if ((outcome.returnP10 ?? 0) <= -.10) {
    return { level: 'caution', label: '下行风险偏高', detail: '历史较差情形的亏损超过10%，当前不宜仅凭反弹概率入场。' }
  }
  if ((outcome.probabilityLow ?? 0) > (baseline?.upProbability ?? 1) && (outcome.averageReturn ?? 0) > 0 && sampleCount >= 30) {
    return { level: 'supported', label: '历史证据较强', detail: '置信区间下限仍高于无条件基准，可结合仓位限制分批验证。' }
  }
  if ((outcome.upProbability ?? 0) > (baseline?.upProbability ?? 1) && (outcome.averageReturn ?? 0) > 0) {
    return { level: 'watch', label: '有倾向，未证实', detail: '点估计优于基准，但置信区间仍与基准重叠。' }
  }
  return { level: 'caution', label: '暂不支持入场', detail: '扣除假设成本后，当前历史证据没有优于无条件基准。' }
}
