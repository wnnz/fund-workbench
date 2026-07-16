<script setup lang="ts">
import type { ModelResult } from '@/types'
import { decimal, percent, plainPercent } from '@/utils/format'

defineProps<{ model?: ModelResult }>()

function contributionWidth(value: number): string { return `${Math.min(100, Math.abs(value) * 60)}%` }
</script>

<template>
  <div v-if="!model" class="empty-state compact-empty">尚未训练模型</div>
  <div v-else-if="model.status !== 'validated'" class="model-unavailable">
    <strong>模型未通过验证</strong>
    <p>{{ model.reason || '当前数据不足以形成可信概率。' }}</p>
    <div class="validation-grid">
      <div><small>样本数</small><strong>{{ model.sampleCount }}</strong></div>
      <div><small>AUC</small><strong>{{ decimal(model.auc, 3) }}</strong></div>
      <div><small>Brier</small><strong>{{ decimal(model.brier, 3) }}</strong></div>
    </div>
  </div>
  <div v-else>
    <small class="muted">未来20个净值日上涨概率</small>
    <div class="probability">{{ plainPercent(model.probabilityUp, 1) }}</div>
    <div class="probability-track" aria-hidden="true"><span :style="{ width: `${(model.probabilityUp ?? 0) * 100}%` }" /></div>
    <p class="muted">实验模型通过历史时间序列验证，但不代表未来收益承诺。</p>
    <div class="validation-grid">
      <div><small>AUC</small><strong>{{ decimal(model.auc, 3) }}</strong></div>
      <div><small>Brier / 基准</small><strong>{{ decimal(model.brier, 3) }} / {{ decimal(model.baselineBrier, 3) }}</strong></div>
      <div><small>样本数</small><strong>{{ model.sampleCount }}</strong></div>
    </div>
    <div class="scenario-line"><span>P10 {{ percent(model.returnP10) }}</span><span>中位 {{ percent(model.returnP50) }}</span><span>P90 {{ percent(model.returnP90) }}</span></div>
    <template v-if="model.calibration?.length"><h3>概率校准</h3><div class="calibration-list"><div v-for="bucket in model.calibration" :key="bucket.from" class="calibration-row"><span>{{plainPercent(bucket.from,0)}}–{{plainPercent(bucket.to,0)}}</span><div><i class="predicted" :style="{width:`${bucket.predicted*100}%`}"/><i class="observed" :style="{width:`${bucket.observed*100}%`}"/></div><strong>{{plainPercent(bucket.predicted,0)}} / {{plainPercent(bucket.observed,0)}}</strong><small>n={{bucket.count}}</small></div><p class="calibration-note">预测概率 / 实际上涨率；两者越接近，概率越可信。</p></div></template>
    <h3>主要影响因素</h3>
    <div class="contribution-list">
      <div v-for="item in model.featureContributions" :key="item.feature" class="contribution-row">
        <span>{{ item.label }}</span>
        <div class="contribution-bar"><span :class="item.contribution >= 0 ? 'up' : 'down'" :style="{ width: contributionWidth(item.contribution) }" /></div>
        <span class="number" :class="item.contribution >= 0 ? 'positive' : 'negative'">{{ item.contribution >= 0 ? '正向' : '负向' }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.compact-empty { min-height: 180px; }
.model-unavailable { padding: 18px 0; }
.model-unavailable strong { font-size: 18px; }
.model-unavailable p { color: var(--text-muted); }
.scenario-line { display: flex; justify-content: space-between; gap: 8px; padding: 10px 0 14px; color: var(--text-muted); border-bottom: 1px solid var(--border); font-size: 13px; }
h3 { margin: 16px 0 12px; font-size: 14px; }
.calibration-row{display:grid;grid-template-columns:70px 1fr 90px 42px;gap:8px;align-items:center;font-size:12px;margin:7px 0}.calibration-row>div{position:relative;height:10px;background:var(--surface-muted)}.calibration-row i{position:absolute;left:0;height:4px}.calibration-row .predicted{top:0;background:var(--series-primary)}.calibration-row .observed{bottom:0;background:var(--series-secondary)}.calibration-row strong{text-align:right}.calibration-row small{color:var(--text-muted)}.calibration-note{font-size:11px;color:var(--text-muted)}
</style>
