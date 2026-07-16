<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { UserPlus } from '@lucide/vue'
import { ApiError, get, patch, post } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { Role, User } from '@/types'
import { date } from '@/utils/format'

const users = ref<User[]>([])
const error = ref('')
const creating = ref(false)
const auth = useAuthStore()
const form = reactive({ username:'', displayName:'', password:'', role:'member' as Role })
async function load(){users.value=(await get<User[]>('/api/admin/users')).data}
async function create(){error.value='';try{await post('/api/admin/users',form);Object.assign(form,{username:'',displayName:'',password:'',role:'member'});creating.value=false;await load()}catch(reason){error.value=reason instanceof ApiError?reason.message:'账号创建失败'}}
async function toggle(user:User){if(user.id===auth.user?.id)return;await patch(`/api/admin/users/${user.id}`,{active:!user.active});user.active=!user.active}
onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header"><div><h1>成员管理</h1><p>管理员创建局域网账号；系统不开放自助注册。</p></div><div class="header-actions"><button class="button primary" type="button" @click="creating=!creating"><UserPlus :size="16" />新建成员</button></div></header>
    <form v-if="creating" class="create-user-form" @submit.prevent="create">
      <div class="field"><label for="new-username">用户名</label><input id="new-username" v-model.trim="form.username" class="text-input" required /></div>
      <div class="field"><label for="new-display">显示名称</label><input id="new-display" v-model.trim="form.displayName" class="text-input" required /></div>
      <div class="field"><label for="new-password">初始密码（至少10位）</label><input id="new-password" v-model="form.password" class="text-input" type="password" minlength="10" required /></div>
      <div class="field"><label for="new-role">角色</label><select id="new-role" v-model="form.role" class="select-input"><option value="member">成员</option><option value="admin">管理员</option></select></div>
      <button class="button primary" type="submit">创建账号</button>
    </form>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <table class="data-table"><thead><tr><th>成员</th><th>角色</th><th>状态</th><th class="hide-mobile">创建日期</th><th>操作</th></tr></thead><tbody><tr v-for="user in users" :key="user.id"><td><strong>{{ user.displayName }}</strong><br><small class="muted">{{ user.username }}</small></td><td>{{ user.role==='admin'?'管理员':'成员' }}</td><td><span class="status-text"><i class="status-dot" :class="user.active?'fresh':'stale'" />{{ user.active?'启用':'停用' }}</span></td><td class="hide-mobile">{{ date(user.createdAt) }}</td><td><button class="button compact" type="button" :disabled="user.id===auth.user?.id" @click="toggle(user)">{{ user.active?'停用':'启用' }}</button></td></tr></tbody></table>
  </div>
</template>

<style scoped>
.create-user-form { display: grid; grid-template-columns: repeat(4,minmax(150px,1fr)) auto; gap: 10px; align-items: end; padding: 16px 0; border-top: 1px solid var(--border); border-bottom: 1px solid var(--border); }
@media (max-width:1000px){.create-user-form{grid-template-columns:repeat(2,1fr)}}
@media (max-width:700px){.create-user-form{grid-template-columns:1fr}.create-user-form .button{width:100%}}
</style>
