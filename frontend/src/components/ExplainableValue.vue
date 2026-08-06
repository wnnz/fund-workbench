<script setup lang="ts">
import { CircleHelp } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { openAIExplain } from '@/utils/aiExplain'

const props=defineProps<{label:string;value:string;keyName?:string;unit?:string;subject?:string;dataAsOf?:string;source?:string;row?:Record<string,string>;portfolioId?:string}>()
const route=useRoute()
function explain(){openAIExplain({pageTitle:document.querySelector('h1')?.textContent?.trim()||String(route.name||''),route:route.fullPath,subject:props.subject,target:{key:props.keyName||props.label,label:props.label,displayValue:props.value,unit:props.unit,dataAsOf:props.dataAsOf,source:props.source},row:props.row},props.portfolioId)}
</script>
<template><span class="explainable-value" :data-explain-label="label" :data-explain-value="value"><slot>{{value}}</slot><button type="button" class="explain-inline-button" :aria-label="`询问 AI：${label}`" @click.stop="explain"><CircleHelp :size="14"/></button></span></template>
<style scoped>.explainable-value{display:inline-flex;align-items:center;gap:5px}.explain-inline-button{width:22px;height:22px;display:inline-grid;place-items:center;padding:0;border:0;border-radius:50%;color:var(--text-muted);background:transparent;opacity:.25}.explainable-value:hover .explain-inline-button,.explain-inline-button:focus-visible{opacity:1;color:var(--primary);background:var(--primary-soft)}@media(pointer:coarse){.explain-inline-button{opacity:.8}}</style>
