import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiMocks = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ ApiError: class ApiError extends Error {}, ...apiMocks }))
import AdminLogsView from './AdminLogsView.vue'

const logPage = {
  items: [{
    id: 'ai:message-1', eventType: 'ai_user_message', action: 'ai.message.user', status: 'complete',
    actorUserId: '11111111-1111-4111-8111-111111111111', actorUsername: 'member', actorDisplayName: '普通用户',
    targetType: 'ai_conversation', targetId: 'conversation-1', message: '这个基金值得投资吗？',
    details: { conversationTitle: '基金研究', providerName: 'Mossdeck', model: 'gpt-5.6-sol' }, createdAt: '2026-08-06T08:30:25Z',
  }],
  total: 1, page: 1, pageSize: 30,
}

describe('AdminLogsView', () => {
  beforeEach(() => {
    apiMocks.get.mockReset().mockImplementation((path: string) => path === '/api/admin/users'
      ? Promise.resolve({ data: [{ id: '11111111-1111-4111-8111-111111111111', username: 'member', displayName: '普通用户' }] })
      : Promise.resolve({ data: logPage }))
  })

  it('shows AI questions and expands full structured details', async () => {
    const wrapper = mount(AdminLogsView)
    await flushPromises()
    expect(wrapper.text()).toContain('AI 提问')
    expect(wrapper.text()).toContain('这个基金值得投资吗？')
    await wrapper.get('[aria-label="查看日志详情"]').trigger('click')
    expect(wrapper.text()).toContain('结构化详情')
    expect(wrapper.text()).toContain('gpt-5.6-sol')
  })

  it('sends keyword, user, type, status and time filters', async () => {
    const wrapper = mount(AdminLogsView)
    await flushPromises()
    await wrapper.get('#log-query').setValue('值得投资')
    await wrapper.get('#log-user').setValue('11111111-1111-4111-8111-111111111111')
    await wrapper.get('#log-type').setValue('ai_user_message')
    await wrapper.get('#log-status').setValue('complete')
    await wrapper.get('#log-from').setValue('2026-08-01T08:00')
    await wrapper.get('#log-to').setValue('2026-08-06T18:00')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const call = apiMocks.get.mock.calls.map(([path]) => String(path)).find((path) => path.startsWith('/api/admin/logs?') && path.includes('query='))
    expect(call).toContain('query=%E5%80%BC%E5%BE%97%E6%8A%95%E8%B5%84')
    expect(call).toContain('userId=11111111-1111-4111-8111-111111111111')
    expect(call).toContain('eventType=ai_user_message')
    expect(call).toContain('status=complete')
    expect(call).toContain('from=')
    expect(call).toContain('to=')
  })
})
