<script setup lang="ts">
import { computed } from 'vue'
import MarkdownIt from 'markdown-it'

const markdown = new MarkdownIt({
  html: false,
  breaks: true,
  linkify: true,
  typographer: false,
})
markdown.renderer.rules.image = (tokens, index) => markdown.utils.escapeHtml(tokens[index]!.content)

const defaultLinkOpen = markdown.renderer.rules.link_open
markdown.renderer.rules.link_open = (tokens, index, options, env, self) => {
  const token = tokens[index]!
  token.attrSet('target', '_blank')
  token.attrSet('rel', 'noopener noreferrer')
  return defaultLinkOpen
    ? defaultLinkOpen(tokens, index, options, env, self)
    : self.renderToken(tokens, index, options)
}
markdown.renderer.rules.table_open = () => '<div class="markdown-table-scroll"><table>'
markdown.renderer.rules.table_close = () => '</table></div>'

const props = defineProps<{ content: string }>()
const rendered = computed(() => markdown.render(props.content))
</script>

<template>
  <div class="safe-markdown" v-html="rendered" />
</template>

<style scoped>
.safe-markdown{min-width:0;font-size:13.5px;line-height:1.65;overflow-wrap:anywhere}.safe-markdown :deep(p),.safe-markdown :deep(h1),.safe-markdown :deep(h2),.safe-markdown :deep(h3),.safe-markdown :deep(h4),.safe-markdown :deep(h5),.safe-markdown :deep(h6),.safe-markdown :deep(ul),.safe-markdown :deep(ol),.safe-markdown :deep(blockquote),.safe-markdown :deep(pre),.safe-markdown :deep(.markdown-table-scroll){margin:0 0 9px}.safe-markdown :deep(>:last-child){margin-bottom:0}.safe-markdown :deep(h1),.safe-markdown :deep(h2),.safe-markdown :deep(h3),.safe-markdown :deep(h4),.safe-markdown :deep(h5),.safe-markdown :deep(h6){font-size:14px;line-height:1.45}.safe-markdown :deep(ul),.safe-markdown :deep(ol){padding-left:20px}.safe-markdown :deep(blockquote){padding:6px 9px;border-left:3px solid var(--border-strong);background:var(--surface-soft);color:var(--text-muted)}.safe-markdown :deep(pre){overflow:auto;padding:9px;border:1px solid var(--border);border-radius:5px;background:#f0f1f2;white-space:pre-wrap}.safe-markdown :deep(code){font-family:ui-monospace,SFMono-Regular,Consolas,"Liberation Mono",monospace;font-size:.92em}.safe-markdown :deep(:not(pre)>code){padding:1px 4px;border-radius:3px;background:#f0f1f2}.safe-markdown :deep(a){color:var(--primary);text-decoration:underline;text-underline-offset:2px}.safe-markdown :deep(.markdown-table-scroll){max-width:100%;overflow-x:auto;border:1px solid var(--border);border-radius:5px}.safe-markdown :deep(table){width:100%;min-width:max-content;border-collapse:collapse;white-space:nowrap}.safe-markdown :deep(th),.safe-markdown :deep(td){padding:6px 8px;border-right:1px solid var(--border);border-bottom:1px solid var(--border);text-align:left;vertical-align:top}.safe-markdown :deep(th){background:var(--surface-soft);font-weight:650}.safe-markdown :deep(tr:last-child td){border-bottom:0}.safe-markdown :deep(th:last-child),.safe-markdown :deep(td:last-child){border-right:0}.safe-markdown :deep(hr){margin:10px 0;border:0;border-top:1px solid var(--border)}
</style>
