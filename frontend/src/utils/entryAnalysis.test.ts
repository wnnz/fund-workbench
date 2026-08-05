import { describe, expect, it } from 'vitest'
import type { CostAdjustedOutcome } from '@/types'
import { assessEntryEvidence } from './entryAnalysis'

const baseline: CostAdjustedOutcome = { costRate: .005, upCount: 58, upProbability: .587 }

describe('assessEntryEvidence', () => {
  it('does not treat an old condition as a current signal', () => {
    expect(assessEntryEvidence({ baseline, sampleCount: 64, requiresCurrentSignal: true, currentSignal: false }).level).toBe('neutral')
  })

  it('keeps an overlapping confidence interval at watch level', () => {
    const outcome: CostAdjustedOutcome = { costRate: .005, upCount: 43, upProbability: .672, probabilityLow: .55, averageReturn: .014, returnP10: -.05 }
    expect(assessEntryEvidence({ outcome, baseline, sampleCount: 64, requiresCurrentSignal: false, currentSignal: true }).level).toBe('watch')
  })

  it('blocks high downside even when the win rate is favorable', () => {
    const outcome: CostAdjustedOutcome = { costRate: .005, upCount: 30, upProbability: .75, probabilityLow: .63, averageReturn: .02, returnP10: -.12 }
    expect(assessEntryEvidence({ outcome, baseline, sampleCount: 40, requiresCurrentSignal: false, currentSignal: true }).level).toBe('caution')
  })

  it('requires enough samples and a confidence bound above baseline', () => {
    const outcome: CostAdjustedOutcome = { costRate: .005, upCount: 32, upProbability: .80, probabilityLow: .64, averageReturn: .02, returnP10: -.04 }
    expect(assessEntryEvidence({ outcome, baseline, sampleCount: 40, requiresCurrentSignal: false, currentSignal: true }).level).toBe('supported')
    expect(assessEntryEvidence({ outcome, baseline, sampleCount: 19, requiresCurrentSignal: false, currentSignal: true }).level).toBe('insufficient')
  })
})
