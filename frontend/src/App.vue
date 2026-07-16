<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterView } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
onMounted(() => auth.bootstrap())
</script>

<template>
  <div v-if="!auth.initialized" class="app-loading" role="status">
    <span class="spinner" aria-hidden="true" />
    正在连接基金分析服务
  </div>
  <RouterView v-else />
</template>
