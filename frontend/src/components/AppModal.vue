<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, useId } from 'vue'
import { X } from '@lucide/vue'

const props = withDefaults(defineProps<{ title: string; description?: string; width?: 'normal' | 'wide' }>(), { width: 'normal' })
const emit = defineEmits<{ close: [] }>()
const titleId = useId()
let previousOverflow = ''

function close() { emit('close') }
function keydown(event: KeyboardEvent) { if (event.key === 'Escape') close() }

onMounted(async () => {
  previousOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  document.addEventListener('keydown', keydown)
  await nextTick()
  document.querySelector<HTMLElement>(`[aria-labelledby="${titleId}"] input, [aria-labelledby="${titleId}"] select, [aria-labelledby="${titleId}"] textarea`)?.focus()
})

onBeforeUnmount(() => {
  document.body.style.overflow = previousOverflow
  document.removeEventListener('keydown', keydown)
})
</script>

<template>
  <div class="modal-backdrop" role="presentation" @mousedown.self="close">
    <section class="modal-panel" :class="{ wide: props.width === 'wide' }" role="dialog" aria-modal="true" :aria-labelledby="titleId">
      <header class="modal-header">
        <div><h2 :id="titleId">{{ title }}</h2><p v-if="description">{{ description }}</p></div>
        <button class="icon-button" type="button" aria-label="关闭弹框" @click="close"><X :size="18" /></button>
      </header>
      <slot />
    </section>
  </div>
</template>

<style scoped>
.modal-backdrop{position:fixed;inset:0;z-index:1200;display:grid;place-items:center;padding:20px;background:#25282d66}.modal-panel{width:min(520px,100%);max-height:calc(100vh - 40px);overflow:auto;padding:22px;background:var(--surface);border:1px solid var(--border);border-radius:8px;box-shadow:0 24px 70px #20232933}.modal-panel.wide{width:min(760px,100%)}.modal-header{display:flex;align-items:flex-start;justify-content:space-between;gap:16px;margin-bottom:18px}.modal-header h2{margin:0;font-size:20px}.modal-header p{margin:5px 0 0;color:var(--text-muted);font-size:13px;line-height:1.5}@media(max-width:600px){.modal-backdrop{align-items:end;padding:0}.modal-panel,.modal-panel.wide{width:100%;max-height:92vh;border-radius:8px 8px 0 0;padding:18px}}
</style>
