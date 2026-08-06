<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, type ECharts } from '@/charts/echarts'
import type { CompareItem } from '@/types'
import { openAIExplain } from '@/utils/aiExplain'

const props = defineProps<{ items: CompareItem[]; benchmarkCode?: string }>()
const container = ref<HTMLDivElement | null>(null)
const mode = ref<'return'|'excess'>('return')
let chart: ECharts | null = null
let observer: ResizeObserver | null = null

function normalized(item: CompareItem): Array<[string, number]> {
  const valid = (item.nav ?? []).filter((point) => (point.accumNav ?? point.unitNav) !== undefined)
  if (!valid.length) return []
  const first = valid[0]!
  const base = first.accumNav ?? first.unitNav ?? 1
  return valid.map((point) => [point.date.slice(0, 10), ((point.accumNav ?? point.unitNav ?? base) / base - 1) * 100])
}

function render() {
  if (!container.value) return
  if (!chart) { chart = init(container.value); chart.on('click', explainPoint) }
  const styles = getComputedStyle(document.documentElement)
  const colors = ['--series-primary', '--series-secondary', '--series-third', '--series-fourth'].map((key) => styles.getPropertyValue(key).trim())
  const benchmark = props.items.find((item)=>item.fund.code===props.benchmarkCode)
  const benchmarkMap = new Map((benchmark ? normalized(benchmark) : []).map(([date,value])=>[date,value]))
  chart.setOption({
    animation: false,
    color: colors,
    aria: { enabled: true, description: mode.value==='excess'?'相对基准超额收益图':'所选基金同期累计收益对比图' },
    grid: { left: 60, right: 20, top: 32, bottom: 48 },
    legend: { top: 0, type: 'scroll' },
    tooltip: { trigger: 'axis', valueFormatter: (value: unknown) => `${Number(value).toFixed(2)}%` },
    xAxis: { type: 'time', axisLabel: { hideOverlap: true }, axisLine: { lineStyle: { color: styles.getPropertyValue('--border-strong').trim() } } },
    yAxis: { type: 'value', axisLabel: { formatter: '{value}%' }, splitLine: { lineStyle: { color: styles.getPropertyValue('--border').trim() } } },
    dataZoom: [{ type: 'inside' }, { type: 'slider', height: 18, bottom: 4, borderColor: 'transparent' }],
    series: props.items.map((item) => ({ name: item.fund.name, type: 'line', showSymbol: false, data: mode.value==='excess'?normalized(item).filter(([date])=>benchmarkMap.has(date)).map(([date,value])=>[date,value-(benchmarkMap.get(date)??0)]):normalized(item), lineStyle: { width: 2 } })),
  }, true)
}

function explainPoint(event:unknown){const value=event as {seriesName?:string;value?:[string|number,number]};if(!value.seriesName||!Array.isArray(value.value))return;const date=String(value.value[0]).slice(0,10);const metric=mode.value==='excess'?'相对基准收益':'同期累计收益';openAIExplain({pageTitle:document.querySelector('.main-content h1')?.textContent?.trim()||'基金对比',route:location.pathname+location.search,subject:'基金走势对比',target:{key:mode.value,label:`${value.seriesName}${metric}`,displayValue:`${Number(value.value[1]).toFixed(2)}%`,dataAsOf:date},row:{基金:value.seriesName,日期:date,指标:metric}})}

onMounted(async () => { await nextTick(); render(); if (container.value) { observer = new ResizeObserver(() => chart?.resize()); observer.observe(container.value) } })
watch(() => props.items, () => nextTick(render), { deep: true })
watch([()=>props.benchmarkCode,mode],()=>nextTick(render))
onBeforeUnmount(() => { observer?.disconnect(); chart?.dispose() })
</script>

<template><div class="compare-chart"><div v-if="benchmarkCode" class="segmented"><button type="button" :class="{active:mode==='return'}" @click="mode='return'">累计收益</button><button type="button" :class="{active:mode==='excess'}" @click="mode='excess'">相对基准</button></div><div ref="container" class="chart" role="img" aria-label="基金累计收益比较图" /></div></template>
<style scoped>.compare-chart{position:relative}.segmented{position:absolute;right:0;top:-42px;z-index:2;display:flex;background:var(--surface-muted);padding:3px}.segmented button{border:0;background:transparent;padding:5px 9px;color:var(--text-muted)}.segmented button.active{background:var(--surface);color:var(--text);box-shadow:0 1px 3px #0002}</style>
