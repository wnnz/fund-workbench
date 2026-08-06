<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { MessageCircleQuestion } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { useAIChatStore } from '@/stores/aiChat'
import type { AIExplainContext } from '@/types'
import type { AIExplainEventDetail } from '@/utils/aiExplain'

const route=useRoute();const chat=useAIChatStore();const surface=ref<HTMLElement|null>(null);const hovered=ref<HTMLElement|null>(null);const top=ref(0);const left=ref(0)
const label=computed(()=>hovered.value?targetFromElement(hovered.value).target?.label||'这个数据':'这个数据')

function eligible(target:EventTarget|null){
  if(!(target instanceof HTMLElement)||target.closest('.ai-cell-trigger'))return null
  const item=target.closest<HTMLElement>('[data-explain],.metric,.validation-grid>div,.allocation-row,.industry-row,.contribution-row,.probability,.method-metrics>span,.rule-list>span,.watch-summary,.rule-value,.quant-state>span,.quant-result-grid>div,.decision-summary,.definition-list>div,.data-table td')
  if(!item||!surface.value?.contains(item)||item.closest('form')||item.querySelector('.table-actions'))return null
  return item
}
function position(item:HTMLElement){const rect=item.getBoundingClientRect();top.value=Math.max(6,rect.top+5);left.value=Math.max(6,Math.min(window.innerWidth-38,rect.right-34))}
function onPointer(event:PointerEvent){const item=eligible(event.target);if(item){hovered.value=item;position(item)}}
function onFocus(event:FocusEvent){const item=eligible(event.target);if(item){hovered.value=item;position(item)}}
function ask(){if(!hovered.value)return;const context=targetFromElement(hovered.value);const portfolioId=document.querySelector<HTMLElement>('[data-ai-portfolio-id]')?.dataset.aiPortfolioId||'';chat.setTarget(context,portfolioId);hovered.value=null}
function external(event:Event){const detail=(event as CustomEvent<AIExplainEventDetail>).detail;if(detail?.context)chat.setTarget(detail.context,detail.portfolioId||'')}
function targetFromElement(item:HTMLElement):AIExplainContext{
  const pageTitle=surface.value?.querySelector('h1')?.textContent?.trim()||document.querySelector('.main-content h1')?.textContent?.trim()||String(route.name||'业务页面')
  let targetLabel=item.dataset.explainLabel||''
  const row:Record<string,string>={}
  if(item.tagName==='TD'){
    const cell=item as HTMLTableCellElement;const table=cell.closest('table');const headers=[...(table?.querySelectorAll('thead th')||[])];targetLabel=targetLabel||headers[cell.cellIndex]?.textContent?.trim()||'表格数据'
    const cells=[...(cell.parentElement?.querySelectorAll('td')||[])]
    cells.slice(0,16).forEach((value,index)=>{const key=headers[index]?.textContent?.trim()||`列${index+1}`;const text=value.textContent?.trim().replace(/\s+/g,' ')||'';if(text)row[key]=text.slice(0,300)})
  }
  if(!targetLabel)targetLabel=item.querySelector(':scope>label,:scope>small,:scope>dt,:scope>span:first-child')?.textContent?.trim()||item.querySelector('label,small,dt')?.textContent?.trim()||item.closest('section')?.querySelector('h2')?.textContent?.trim()||'页面数据'
  const displayValue=(item.dataset.explainValue||item.querySelector('strong')?.textContent||item.textContent||'').trim().replace(/\s+/g,' ').slice(0,500)
  const section=item.closest('section,.portfolio-header')
  const sourceText=section?.querySelector('.source-line')?.textContent?.trim()||surface.value?.querySelector('.source-line')?.textContent?.trim()||''
  const inferredAsOf=Object.entries(row).find(([key])=>/截止|日期|报告期/.test(key))?.[1]||sourceText.match(/\d{4}[-/.年]\d{1,2}(?:[-/.月]\d{1,2})?/)?.[0]||''
  const filters:Record<string,string>={}
  surface.value?.querySelectorAll<HTMLInputElement|HTMLSelectElement>('.toolbar input,.toolbar select,.filter-panel input,.filter-panel select,.assistant-toolbar select,.quant-toolbar select').forEach((control)=>{if(Object.keys(filters).length>=20||control.type==='password'||!control.value)return;const field=control.closest('.field,label');const key=field?.querySelector('label,span')?.textContent?.trim()||control.getAttribute('aria-label')||control.id;if(key)filters[key.slice(0,80)]=control instanceof HTMLSelectElement?control.selectedOptions[0]?.textContent?.trim()||control.value:control.value})
  return {pageTitle,route:route.fullPath,subject:section?.querySelector('h2')?.textContent?.trim()||undefined,target:{key:item.dataset.explainKey||targetLabel,label:targetLabel,displayValue,unit:item.dataset.explainUnit,dataAsOf:item.dataset.explainAsOf||inferredAsOf||undefined,source:item.dataset.explainSource||sourceText.slice(0,100)||undefined},row:Object.keys(row).length?row:undefined,filters:Object.keys(filters).length?filters:undefined}
}
onMounted(()=>window.addEventListener('ai:explain',external));onBeforeUnmount(()=>window.removeEventListener('ai:explain',external));watch(()=>route.fullPath,()=>hovered.value=null)
</script>
<template><div ref="surface" class="explain-surface" @pointerover="onPointer" @focusin="onFocus"><slot/><button v-if="hovered" type="button" class="ai-cell-trigger" :style="{top:`${top}px`,left:`${left}px`}" :aria-label="`询问 AI：${label}`" :title="`询问 AI：${label}`" @click.stop="ask"><MessageCircleQuestion :size="16"/></button></div></template>
<style scoped>.explain-surface{display:contents}.ai-cell-trigger{position:fixed;z-index:21;width:29px;height:29px;display:grid;place-items:center;padding:0;border:1px solid var(--border-strong);border-radius:50%;color:#fff;background:var(--primary);box-shadow:0 3px 12px #0003}.ai-cell-trigger:hover{transform:scale(1.04)}@media(pointer:coarse){.ai-cell-trigger{width:32px;height:32px}}</style>
