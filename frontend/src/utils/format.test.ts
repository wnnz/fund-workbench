import { describe, expect, it } from 'vitest'
import { decimal, percent, returnClass } from './format'

describe('format helpers', () => {
  it('formats decimal returns as Chinese percentages', () => {
    expect(percent(0.1234)).toBe('+12.34%')
    expect(percent(-0.05)).toBe('-5.00%')
    expect(percent(undefined)).toBe('—')
  })
  it('formats metrics and return classes', () => {
    expect(decimal(1.234, 2)).toBe('1.23')
    expect(returnClass(0.01)).toBe('positive')
    expect(returnClass(-0.01)).toBe('negative')
  })
})
