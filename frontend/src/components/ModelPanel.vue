<script setup lang="ts">
import type { ModelResult } from '@/types'
import { decimal, plainPercent } from '@/utils/format'

defineProps<{ model?: ModelResult }>()

function contributionWidth(value: number): string { return `${Math.min(100, Math.abs(value) * 60)}%` }
</script>

<template>
  <div v-if="!model" class="empty-state compact-empty">尚未训练模型</div>
  <div v-else-if="model.status !== 'validated'" class="model-unavailable">
    <strong>模型未通过验证</strong>
    <p>{{ model.reason || '当前数据不足以形成可信概率。' }}</p>
    <div v-if="model.sampleCount > 0 || model.auc !== undefined || model.brier !== undefined" class="validation-grid">
      <div><small>样本数</small><strong>{{ model.sampleCount }}</strong></div>
      <div><small>AUC</small><strong>{{ decimal(model.auc, 3) }}</strong></div>
      <div><small>Brier</small><strong>{{ decimal(model.brier, 3) }}</strong></div>
    </div>
  </div>
  <div v-else>
    <small class="muted">未来20个净值日上涨概率</small>
    <div class="probability">{{ plainPercent(model.probabilityUp, 1) }}</div>
    <div class="probability-track" aria-hidden="true"><span :style="{ width: `${(model.probabilityUp ?? 0) * 100}%` }" /></div>
    <p class="muted">仅在时间序列样本外验证通过时展示。</p>
    <div class="validation-grid">
      <div><small>AUC</small><strong>{{ decimal(model.auc, 3) }}</strong></div>
      <div><small>Brier / 基准</small><strong>{{ decimal(model.brier, 3) }} / {{ decimal(model.baselineBrier, 3) }}</strong></div>
      <div><small>样本数</small><strong>{{ model.sampleCount }}</strong></div>
    </div>
    <h3 v-if="model.featureContributions.length">主要影响因素</h3>
    <div class="contribution-list">
      <div v-for="item in model.featureContributions.slice(0, 3)" :key="item.feature" class="contribution-row">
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
h3 { margin: 16px 0 12px; font-size: 14px; }
</style>
