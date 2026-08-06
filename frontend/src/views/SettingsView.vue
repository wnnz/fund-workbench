<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { KeyRound, Save, ShieldCheck } from '@lucide/vue'
import { ApiError, get, put } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { RiskProfile } from '@/types'

const auth=useAuthStore();const riskProfile=ref<RiskProfile>('balanced');const savingRisk=ref(false);const riskMessage=ref('');const riskError=ref('')
const password=reactive({currentPassword:'',newPassword:'',confirmPassword:''});const savingPassword=ref(false);const passwordMessage=ref('');const passwordError=ref('')
const profiles:{value:RiskProfile;label:string;description:string;band:string;reserve:string}[]=[
  {value:'cautious',label:'谨慎',description:'强调留存资金和分散，减少单一基金暴露。',band:'区间 × 0.70',reserve:'至少 30% 待配置'},
  {value:'steady',label:'稳健',description:'优先控制回撤，同时保留有限候选空间。',band:'区间 × 0.85',reserve:'至少 20% 待配置'},
  {value:'balanced',label:'平衡',description:'使用规则基准区间，兼顾质量与分散。',band:'区间 × 1.00',reserve:'至少 10% 待配置'},
  {value:'growth',label:'成长',description:'提高高评分基金的配置空间。',band:'区间 × 1.20',reserve:'至少 5% 待配置'},
  {value:'aggressive',label:'进取',description:'接受更高集中度，不强制保留待配置资金。',band:'区间 × 1.40',reserve:'最低 0% 待配置'},
]
async function load(){try{riskProfile.value=(await get<{riskProfile:RiskProfile}>('/api/me/preferences')).data.riskProfile}catch(reason){riskError.value=reason instanceof ApiError?reason.message:'风险偏好加载失败'}}
async function saveRisk(){savingRisk.value=true;riskMessage.value='';riskError.value='';try{await put('/api/me/preferences',{riskProfile:riskProfile.value});await auth.refresh();riskMessage.value='风险偏好已保存，新建 AI 会话和投资方案将使用该档位'}catch(reason){riskError.value=reason instanceof ApiError?reason.message:'风险偏好保存失败'}finally{savingRisk.value=false}}
async function changePassword(){passwordError.value='';passwordMessage.value='';if(password.newPassword!==password.confirmPassword){passwordError.value='两次输入的新密码不一致';return}savingPassword.value=true;try{await put('/api/me/password',{currentPassword:password.currentPassword,newPassword:password.newPassword});passwordMessage.value='密码修改成功，其他设备上的登录已退出';Object.assign(password,{currentPassword:'',newPassword:'',confirmPassword:''})}catch(reason){passwordError.value=reason instanceof ApiError?reason.message:'密码修改失败'}finally{savingPassword.value=false}}
onMounted(load)
</script>

<template><div class="page settings-page"><header class="page-header"><div><h1>个人设置</h1><p class="page-description">管理投资方案的风险约束和登录密码。此页面不启用 AI 聊天。</p></div></header>
  <section class="section preference-section"><div class="section-header"><div><h2><ShieldCheck :size="18"/>风险偏好</h2><span class="source-line">只影响确定性仓位分配，不改变基金研究事实或证据不足结论。</span></div></div><div class="risk-options"><label v-for="item in profiles" :key="item.value" :class="['risk-option',{selected:riskProfile===item.value}]"><input v-model="riskProfile" type="radio" :value="item.value"/><div><strong>{{item.label}}</strong><span>{{item.description}}</span><small>{{item.band}} · {{item.reserve}}</small></div></label></div><div v-if="riskError" class="error-banner">{{riskError}}</div><div v-if="riskMessage" class="success-banner">{{riskMessage}}</div><div class="settings-actions"><button class="button primary" type="button" :disabled="savingRisk" @click="saveRisk"><Save :size="16"/>{{savingRisk?'正在保存':'保存风险偏好'}}</button></div></section>
  <section class="section password-section"><div class="section-header"><div><h2><KeyRound :size="18"/>修改密码</h2><span class="source-line">修改后保留当前登录，其他会话将退出。</span></div></div><form class="password-form" @submit.prevent="changePassword"><div class="field"><label for="current-password">当前密码</label><input id="current-password" v-model="password.currentPassword" class="text-input" type="password" autocomplete="current-password" required/></div><div class="field"><label for="new-password">新密码</label><input id="new-password" v-model="password.newPassword" class="text-input" type="password" autocomplete="new-password" required/></div><div class="field"><label for="confirm-new-password">确认新密码</label><input id="confirm-new-password" v-model="password.confirmPassword" class="text-input" type="password" autocomplete="new-password" required/></div><div v-if="passwordError" class="error-banner">{{passwordError}}</div><div v-if="passwordMessage" class="success-banner">{{passwordMessage}}</div><div class="settings-actions"><button class="button primary" type="submit" :disabled="savingPassword"><KeyRound :size="16"/>{{savingPassword?'正在修改':'确认修改'}}</button></div></form></section>
</div></template>

<style scoped>
.page-description{margin:7px 0 0;color:var(--text-muted)}.preference-section,.password-section{max-width:900px}.section-header h2{display:flex;align-items:center;gap:8px}.risk-options{display:grid;grid-template-columns:repeat(5,1fr);gap:8px}.risk-option{display:flex;gap:9px;padding:13px;border:1px solid var(--border);border-radius:7px;background:var(--surface);cursor:pointer}.risk-option.selected{border-color:var(--primary);background:var(--primary-soft)}.risk-option input{margin-top:3px;accent-color:var(--primary)}.risk-option strong,.risk-option span,.risk-option small{display:block}.risk-option span{margin-top:5px;color:var(--text-muted);font-size:12px;line-height:1.5}.risk-option small{margin-top:8px;color:var(--primary);font-size:10.5px}.settings-actions{display:flex;justify-content:flex-end;margin-top:14px}.success-banner{margin:12px 0;padding:10px 12px;border-left:3px solid var(--primary);background:var(--primary-soft);color:var(--primary)}.password-form{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}.password-form .error-banner,.password-form .success-banner,.password-form .settings-actions{grid-column:1/-1}@media(max-width:850px){.risk-options{grid-template-columns:1fr 1fr}.password-form{grid-template-columns:1fr}}@media(max-width:520px){.risk-options{grid-template-columns:1fr}}
</style>
