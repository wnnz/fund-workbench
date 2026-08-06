import { defineStore } from 'pinia'
import { get, post } from '@/api/client'
import type { User } from '@/types'

export const useAuthStore = defineStore('auth', {
  state: () => ({ user: null as User | null, initialized: false }),
  getters: { isAdmin: (state) => state.user?.role === 'admin' },
  actions: {
    async bootstrap() {
      try { this.user = (await get<User>('/api/auth/me')).data }
      catch { this.user = null }
      finally { this.initialized = true }
    },
    async login(username: string, password: string) {
	  this.user = (await post<User>('/api/auth/login', { username, password })).data
    },
    async register(username: string, displayName: string, password: string) {
	  this.user = (await post<User>('/api/auth/register', { username, displayName, password })).data
    },
    async logout() {
      try { await post('/api/auth/logout') } finally { this.user = null }
    },
	async refresh() { this.user = (await get<User>('/api/auth/me')).data },
  },
})
