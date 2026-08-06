<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, type ECharts } from '@/charts/echarts'
import type { NavPoint } from '@/types'
import { openAIExplain } from '@/utils/aiExplain'

const props = defineProps<{ points: NavPoint[]; name: string }>()
const mode = ref<'nav' | 'drawdown'>('nav')
const container = ref<HTMLDivElement | null>(null)
let chart: ECharts | null = null
let observer: ResizeObserver | null = null

const values = computed(() => props.points.map((point) => mode.value === 'nav' ? (point.accumNav ?? point.unitNav ?? null) : point.drawdown ?? null))

function render() {
  if (!container.value) return
  if (!chart) { chart = init(container.value); chart.on('click', explainPoint) }
  const styles = getComputedStyle(document.documentElement)
  const line = mode.value === 'nav' ? styles.getPropertyValue('--series-primary').trim() : styles.getPropertyValue('--negative').trim()
  chart.setOption({
    animation: false,
    aria: { enabled: true, description: `${props.name}${mode.value === 'nav' ? '累计净值' : '历史回撤'}走势图` },
    grid: { left: 58, right: 18, top: 20, bottom: 44 },
    tooltip: { trigger: 'axis', valueFormatter: (value: unknown) => mode.value === 'drawdown' ? `${(Number(value) * 100).toFixed(2)}%` : Number(value).toFixed(4) },
    xAxis: { type: 'category', boundaryGap: false, data: props.points.map((point) => point.date.slice(0, 10)), axisLabel: { hideOverlap: true }, axisLine: { lineStyle: { color: styles.getPropertyValue('--border-strong').trim() } } },
    yAxis: { type: 'value', scale: mode.value === 'nav', axisLabel: { formatter: mode.value === 'drawdown' ? (value: number) => `${(value * 100).toFixed(0)}%` : (value: number) => value.toFixed(2) }, splitLine: { lineStyle: { color: styles.getPropertyValue('--border').trim() } } },
    dataZoom: [{ type: 'inside', minValueSpan: 30 }, { type: 'slider', height: 18, bottom: 4, borderColor: 'transparent', fillerColor: 'rgba(45,103,90,.12)' }],
    series: [{ name: mode.value === 'nav' ? '累计净值' : '回撤', type: 'line', data: values.value, showSymbol: false, connectNulls: true, lineStyle: { width: 2, color: line }, areaStyle: mode.value === 'drawdown' ? { color: 'rgba(24,128,94,.10)' } : undefined }],
  }, true)
}

function explainPoint(event:unknown){const value=event as {dataIndex?:number;seriesName?:string;value?:number};const index=value.dataIndex??-1;const point=props.points[index];if(!point)return;const label=value.seriesName|| (mode.value==='nav'?'累计净值':'历史回撤');const display=mode.value==='drawdown'?`${Number(value.value??point.drawdown??0)*100}%`:String(value.value??point.accumNav??point.unitNav??'—');openAIExplain({pageTitle:document.querySelector('.main-content h1')?.textContent?.trim()||props.name,route:location.pathname+location.search,subject:`${props.name}历史走势`,target:{key:mode.value,label,displayValue:display,dataAsOf:point.date.slice(0,10),source:point.source},row:{日期:point.date.slice(0,10),基金:props.name}})}

onMounted(async () => { await nextTick(); render(); if (container.value) { observer = new ResizeObserver(() => chart?.resize()); observer.observe(container.value) } })
watch([() => props.points, mode], () => nextTick(render), { deep: true })
onBeforeUnmount(() => { observer?.disconnect(); chart?.dispose() })
</script>

<template>
  <div>
    <div class="section-header">
      <span class="source-line">共 {{ points.length }} 个净值日，可拖动底部时间轴</span>
      <div class="segmented" aria-label="图表指标">
        <button type="button" :class="{ active: mode === 'nav' }" :aria-pressed="mode === 'nav'" @click="mode = 'nav'">累计净值</button>
        <button type="button" :class="{ active: mode === 'drawdown' }" :aria-pressed="mode === 'drawdown'" @click="mode = 'drawdown'">历史回撤</button>
      </div>
    </div>
    <div ref="container" class="chart" role="img" :aria-label="`${name}净值和回撤图`" />
  </div>
</template>
