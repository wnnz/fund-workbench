<script setup lang="ts">
import { BookmarkPlus, Check, Eye, Trash2 } from '@lucide/vue'
import type { Fund } from '@/types'
import { date, percent, returnClass } from '@/utils/format'

defineProps<{ items: Fund[]; loading?: boolean; removable?: boolean }>()
const emit = defineEmits<{ add: [fund: Fund]; remove: [fund: Fund] }>()
</script>

<template>
  <div v-if="loading" class="empty-state" role="status"><span class="spinner" aria-hidden="true" />正在读取基金数据</div>
  <div v-else-if="items.length === 0" class="empty-state">没有符合条件的基金</div>
  <table v-else class="data-table">
    <thead><tr><th>基金</th><th>类型</th><th>日涨跌</th><th>近1年</th><th class="hide-mobile">近3年</th><th class="hide-mobile">数据截止</th><th>操作</th></tr></thead>
    <tbody>
      <tr v-for="fund in items" :key="fund.code">
        <td><RouterLink class="fund-name" :to="`/funds/${fund.code}`"><strong>{{ fund.name }}</strong><small>{{ fund.code }} · {{ fund.fundCompany || fund.source }}</small></RouterLink></td>
        <td>{{ fund.category }}</td>
        <td class="number" :class="returnClass(fund.ranking?.dailyReturn)">{{ percent(fund.ranking?.dailyReturn) }}</td>
        <td class="number" :class="returnClass(fund.ranking?.return1y)">{{ percent(fund.ranking?.return1y) }}</td>
        <td class="number hide-mobile" :class="returnClass(fund.ranking?.return3y)">{{ percent(fund.ranking?.return3y) }}</td>
        <td class="hide-mobile"><span class="muted">{{ date(fund.ranking?.asOf || fund.dataAsOf) }}</span></td>
        <td>
          <div class="table-actions">
            <RouterLink class="icon-button table-icon" :to="`/funds/${fund.code}`" aria-label="查看基金"><Eye :size="17" /></RouterLink>
            <button v-if="!removable" class="icon-button table-icon" type="button" :aria-label="fund.watchlist ? '已在自选' : '加入支付宝自选'" :disabled="Boolean(fund.watchlist)" @click="emit('add', fund)">
              <Check v-if="fund.watchlist" :size="17" /><BookmarkPlus v-else :size="17" />
            </button>
            <button v-else class="icon-button table-icon danger" type="button" aria-label="移出自选" @click="emit('remove', fund)"><Trash2 :size="17" /></button>
          </div>
        </td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.table-actions { display: flex; align-items: center; gap: 2px; }
.table-icon { color: var(--text-muted); text-decoration: none; }
.table-icon:hover { background: var(--primary-soft); color: var(--primary); }
.table-icon.danger:hover { background: #fff1ef; color: var(--positive); }
</style>
