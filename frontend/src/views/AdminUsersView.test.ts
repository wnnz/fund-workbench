import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMocks=vi.hoisted(()=>({get:vi.fn(),post:vi.fn(),patch:vi.fn()}))
vi.mock('@/api/client',()=>({ApiError:class ApiError extends Error{},...apiMocks}))
import AdminUsersView from './AdminUsersView.vue'

describe('AdminUsersView',()=>{
	beforeEach(()=>{
		setActivePinia(createPinia())
		apiMocks.get.mockReset().mockResolvedValue({data:[{
			id:'user-1',username:'member',displayName:'普通用户',role:'member',active:true,riskProfile:'balanced',
			createdAt:'2026-08-01T00:00:00Z',lastLoginAt:'2026-08-06T08:30:00Z',aiMessageCount:17,aiTotalTokens:45678,aiUsageEstimated:true,
		}]})
		apiMocks.post.mockReset().mockResolvedValue({data:{}})
		apiMocks.patch.mockReset().mockResolvedValue({data:{}})
	})

	it('shows last login and cumulative AI usage',async()=>{
		const wrapper=mount(AdminUsersView,{global:{stubs:{RouterLink:true}}})
		await flushPromises()
		expect(wrapper.text()).toContain('上次登录')
		expect(wrapper.text()).toContain('AI 消息')
		expect(wrapper.text()).toContain('17')
		expect(wrapper.text()).toContain('≈ 45,678')
		expect(wrapper.get('.login-cell').text()).not.toBe('—')
	})
})
