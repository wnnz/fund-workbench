<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Edit3, Save, UserPlus, X } from '@lucide/vue'
import { ApiError, get, patch, post } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { Role, User } from '@/types'
import { date } from '@/utils/format'

const users = ref<User[]>([])
const error = ref('')
const creating = ref(false)
const editing = ref<User|null>(null)
const auth = useAuthStore()
const form = reactive({ username:'', displayName:'', password:'', role:'member' as Role })
const editForm = reactive({username:'',displayName:'',password:''})
async function load(){users.value=(await get<User[]>('/api/admin/users')).data}
async function create(){error.value='';try{await post('/api/admin/users',form);Object.assign(form,{username:'',displayName:'',password:'',role:'member'});creating.value=false;await load()}catch(reason){error.value=reason instanceof ApiError?reason.message:'账号创建失败'}}
async function toggle(user:User){if(user.id===auth.user?.id)return;await patch(`/api/admin/users/${user.id}`,{active:!user.active});user.active=!user.active}
function beginEdit(user:User){editing.value=user;Object.assign(editForm,{username:user.username,displayName:user.displayName,password:''});error.value=''}
async function saveEdit(){if(!editing.value)return;error.value='';const payload:Record<string,string>={username:editForm.username,displayName:editForm.displayName};if(editForm.password)payload.password=editForm.password;try{const updated=(await patch<User>(`/api/admin/users/${editing.value.id}`,payload)).data;Object.assign(editing.value,updated);editing.value=null}catch(reason){error.value=reason instanceof ApiError?reason.message:'用户信息修改失败'}}
onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header"><div><h1>用户管理</h1></div><div class="header-actions"><RouterLink class="button" to="/admin/settings">系统参数</RouterLink><button class="button primary" type="button" @click="creating=!creating"><UserPlus :size="16" />新建用户</button></div></header>
    <form v-if="creating" class="create-user-form" @submit.prevent="create">
      <div class="field"><label for="new-username">用户名</label><input id="new-username" v-model.trim="form.username" class="text-input" required /></div>
      <div class="field"><label for="new-display">显示名称</label><input id="new-display" v-model.trim="form.displayName" class="text-input" required /></div>
      <div class="field"><label for="new-password">初始密码</label><input id="new-password" v-model="form.password" class="text-input" type="password" required /></div>
      <div class="field"><label for="new-role">角色</label><select id="new-role" v-model="form.role" class="select-input"><option value="member">成员</option><option value="admin">管理员</option></select></div>
      <button class="button primary" type="submit">创建账号</button>
    </form>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <table class="data-table"><thead><tr><th>用户</th><th>角色</th><th>状态</th><th class="hide-mobile">创建日期</th><th>操作</th></tr></thead><tbody><tr v-for="user in users" :key="user.id"><td><strong>{{ user.displayName }}</strong><br><small class="muted">{{ user.username }}</small></td><td>{{ user.role==='admin'?'管理员':'成员' }}</td><td><span class="status-text"><i class="status-dot" :class="user.active?'fresh':'stale'" />{{ user.active?'启用':'停用' }}</span></td><td class="hide-mobile">{{ date(user.createdAt) }}</td><td><div class="row-actions"><button class="button compact" type="button" @click="beginEdit(user)"><Edit3 :size="14"/>编辑</button><button class="button compact" type="button" :disabled="user.id===auth.user?.id" @click="toggle(user)">{{ user.active?'停用':'启用' }}</button></div></td></tr></tbody></table>
    <div v-if="editing" class="modal-backdrop"><form class="edit-card" @submit.prevent="saveEdit"><div class="section-header"><div><h2>编辑用户</h2><span class="source-line">可修改用户名、显示名称并重置密码</span></div><button class="icon-button" type="button" aria-label="关闭编辑" @click="editing=null"><X :size="18"/></button></div><div class="field"><label for="edit-username">用户名</label><input id="edit-username" v-model.trim="editForm.username" class="text-input" minlength="3" maxlength="32" pattern="[A-Za-z0-9_]+" required/></div><div class="field"><label for="edit-display">显示名称</label><input id="edit-display" v-model.trim="editForm.displayName" class="text-input" maxlength="100" required/></div><div class="field"><label for="edit-password">重置密码</label><input id="edit-password" v-model="editForm.password" class="text-input" type="password" placeholder="留空则不修改"/><small>重置后，该用户已有登录会话会失效。</small></div><div class="form-actions"><button class="button" type="button" @click="editing=null">取消</button><button class="button primary" type="submit"><Save :size="16"/>保存修改</button></div></form></div>
  </div>
</template>

<style scoped>
.create-user-form { display: grid; grid-template-columns: repeat(4,minmax(150px,1fr)) auto; gap: 10px; align-items: end; padding: 16px 0; border-top: 1px solid var(--border); border-bottom: 1px solid var(--border); }
.row-actions{display:flex;gap:6px}.modal-backdrop{position:fixed;inset:0;z-index:20;display:grid;place-items:center;padding:20px;background:#25282d66}.edit-card{width:min(520px,100%);display:grid;gap:14px;padding:22px;background:var(--surface);border:1px solid var(--border);border-radius:8px;box-shadow:0 24px 70px #20232933}.edit-card .field{min-width:0}.edit-card small{color:var(--text-muted)}.form-actions{display:flex;justify-content:flex-end;gap:8px;margin-top:4px}
@media (max-width:1000px){.create-user-form{grid-template-columns:repeat(2,1fr)}}
@media (max-width:700px){.create-user-form{grid-template-columns:1fr}.create-user-form .button{width:100%}}
</style>
