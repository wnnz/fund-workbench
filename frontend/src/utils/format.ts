export function percent(value?: number, digits = 2): string {
  if (value === undefined || value === null || Number.isNaN(value)) return '—'
  return `${value >= 0 ? '+' : ''}${(value * 100).toFixed(digits)}%`
}

export function plainPercent(value?: number, digits = 2): string {
  if (value === undefined || value === null || Number.isNaN(value)) return '—'
  return `${(value * 100).toFixed(digits)}%`
}

export function decimal(value?: number, digits = 2): string {
  if (value === undefined || value === null || Number.isNaN(value)) return '—'
  return value.toFixed(digits)
}

export function amount(value?: number, unit = ''): string {
  if (value === undefined || value === null || Number.isNaN(value)) return '—'
  return `${value.toLocaleString('zh-CN', { maximumFractionDigits: 2 })}${unit}`
}

export function date(value?: string): string {
  return value ? value.slice(0, 10) : '—'
}

export function dateTime(value?: string): string {
  if (!value) return '—'
  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) return '—'
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false,
  }).format(parsed)
}

export function returnClass(value?: number): string {
  if (value === undefined || value === 0) return ''
  return value > 0 ? 'positive' : 'negative'
}
