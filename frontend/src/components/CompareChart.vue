<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, type ECharts } from '@/charts/echarts'
import type { CompareItem } from '@/types'

const props = defineProps<{ items: CompareItem[] }>()
const container = ref<HTMLDivElement | null>(null)
let chart: ECharts | null = null
let observer: ResizeObserver | null = null

function normalized(item: CompareItem): Array<[string, number]> {
  const valid = item.nav.filter((point) => (point.accumNav ?? point.unitNav) !== undefined)
  if (!valid.length) return []
  const first = valid[0]!
  const base = first.accumNav ?? first.unitNav ?? 1
  return valid.map((point) => [point.date.slice(0, 10), ((point.accumNav ?? point.unitNav ?? base) / base - 1) * 100])
}

function render() {
  if (!container.value) return
  if (!chart) chart = init(container.value)
  const styles = getComputedStyle(document.documentElement)
  const colors = ['--series-primary', '--series-secondary', '--series-third', '--series-fourth'].map((key) => styles.getPropertyValue(key).trim())
  chart.setOption({
    animation: false,
    color: colors,
    aria: { enabled: true, description: '所选基金同期累计收益对比图' },
    grid: { left: 60, right: 20, top: 32, bottom: 48 },
    legend: { top: 0, type: 'scroll' },
    tooltip: { trigger: 'axis', valueFormatter: (value: unknown) => `${Number(value).toFixed(2)}%` },
    xAxis: { type: 'time', axisLabel: { hideOverlap: true }, axisLine: { lineStyle: { color: styles.getPropertyValue('--border-strong').trim() } } },
    yAxis: { type: 'value', axisLabel: { formatter: '{value}%' }, splitLine: { lineStyle: { color: styles.getPropertyValue('--border').trim() } } },
    dataZoom: [{ type: 'inside' }, { type: 'slider', height: 18, bottom: 4, borderColor: 'transparent' }],
    series: props.items.map((item) => ({ name: item.fund.name, type: 'line', showSymbol: false, data: normalized(item), lineStyle: { width: 2 } })),
  }, true)
}

onMounted(async () => { await nextTick(); render(); if (container.value) { observer = new ResizeObserver(() => chart?.resize()); observer.observe(container.value) } })
watch(() => props.items, () => nextTick(render), { deep: true })
onBeforeUnmount(() => { observer?.disconnect(); chart?.dispose() })
</script>

<template><div ref="container" class="chart" role="img" aria-label="基金累计收益比较图" /></template>
