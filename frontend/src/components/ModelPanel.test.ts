import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ModelPanel from './ModelPanel.vue'
import type { ModelResult } from '@/types'

const base: ModelResult = { status: 'validation_failed', reason: '模型未达到门槛', sampleCount: 180, auc: .51, brier: .25, baselineBrier: .24, featureContributions: [], modelVersion: 'test' }

describe('ModelPanel', () => {
  it('hides probability when validation fails', () => {
    const wrapper = mount(ModelPanel, { props: { model: base } })
    expect(wrapper.text()).toContain('模型未通过验证')
    expect(wrapper.text()).not.toContain('上涨概率')
  })
  it('shows probability only for validated models', () => {
    const wrapper = mount(ModelPanel, { props: { model: { ...base, status: 'validated', probabilityUp: .613, returnP10: -.04, returnP50: .02, returnP90: .09 } } })
    expect(wrapper.text()).toContain('61.3%')
    expect(wrapper.text()).toContain('未来20个净值日上涨概率')
  })
})

