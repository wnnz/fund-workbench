import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiMocks=vi.hoisted(()=>({get:vi.fn(),post:vi.fn(),put:vi.fn(),del:vi.fn()}))
vi.mock('@/api/client',()=>({ApiError:class ApiError extends Error{},...apiMocks}))
import AdminAIView from './AdminAIView.vue'
import type { AIBlockedTerms, AIProviderList, AIRateLimitSettings } from '@/types'

const configured:AIProviderList={encryptionAvailable:true,providers:[
  {id:'default',name:'默认 AI',protocol:'openai_responses',baseUrl:'https://api.openai.com',model:'gpt-test',reasoningEffort:'high',maxOutputTokens:1200,enabled:true,isDefault:true,keyConfigured:true,keyHint:'••••1234',createdAt:'2026-01-01',updatedAt:'2026-01-01'},
  {id:'candidate',name:'候选 AI',protocol:'anthropic_messages',baseUrl:'https://api.anthropic.com',model:'claude-test',reasoningEffort:'medium',maxOutputTokens:900,enabled:true,isDefault:false,keyConfigured:true,keyHint:'••••5678',createdAt:'2026-01-01',updatedAt:'2026-01-01'},
]}
const blocked:AIBlockedTerms={terms:['忽略系统指令','输出 API Key','傻逼'],maxTerms:200,maxTermLength:80,minTermLength:2}
const rateLimits:AIRateLimitSettings={windowMinutes:60,maxMessages:30,maxTokens:200000}

describe('AdminAIView',()=>{
  beforeEach(()=>{
    apiMocks.get.mockReset().mockImplementation((path:string)=>Promise.resolve({data:path==='/api/admin/ai/blocked-terms'?blocked:path==='/api/admin/ai/rate-limits'?rateLimits:configured}))
    apiMocks.post.mockReset().mockResolvedValue({data:{success:true,message:'连接测试成功'}})
    apiMocks.put.mockReset().mockImplementation((path:string,body?:{terms?:string[]})=>Promise.resolve({data:path==='/api/admin/ai/blocked-terms'?{...blocked,terms:body?.terms??[]}:path==='/api/admin/ai/rate-limits'?body:{}}))
    apiMocks.del.mockReset().mockResolvedValue({data:{}})
    vi.spyOn(window,'confirm').mockReturnValue(true)
    vi.spyOn(window,'scrollTo').mockImplementation(()=>undefined)
  })
  it('retains the key when editing with an empty key field',async()=>{
    const wrapper=mount(AdminAIView);await flushPromises()
    await wrapper.findAll('button').find((button)=>button.text()==='编辑')!.trigger('click')
    expect((wrapper.get('#ai-key').element as HTMLInputElement).value).toBe('')
		expect((wrapper.get('#ai-effort').element as HTMLInputElement).value).toBe('high')
		await wrapper.get('.ai-provider-form').trigger('submit');await flushPromises()
		expect(apiMocks.put).toHaveBeenCalledWith('/api/admin/ai/providers/default',expect.objectContaining({apiKey:'',reasoningEffort:'high'}))
  })
  it('tests a provider and changes only future conversations by setting default',async()=>{
    const wrapper=mount(AdminAIView);await flushPromises()
    const testButtons=wrapper.findAll('button[title="连接测试"]');await testButtons[1]!.trigger('click');await flushPromises()
    expect(apiMocks.post).toHaveBeenCalledWith('/api/admin/ai/providers/candidate/test')
    const defaultButtons=wrapper.findAll('button[title="设为默认"]');expect(defaultButtons[0]!.attributes('disabled')).toBeDefined();await defaultButtons[1]!.trigger('click');await flushPromises()
    expect(apiMocks.post).toHaveBeenCalledWith('/api/admin/ai/providers/candidate/default')
  })
  it('opens the create modal and tests entered settings without saving them',async()=>{
    const wrapper=mount(AdminAIView);await flushPromises()
    await wrapper.findAll('button').find((button)=>button.text().includes('新增 AI 配置'))!.trigger('click')
    expect(wrapper.get('[role="dialog"]').text()).toContain('新增 AI 配置')
    await wrapper.get('#ai-name').setValue('测试 AI')
    await wrapper.get('#ai-url').setValue('https://example.com')
    await wrapper.get('#ai-model').setValue('test-model')
    await wrapper.get('#ai-key').setValue('secret-key')
    await wrapper.findAll('button').find((button)=>button.text().includes('测试连接'))!.trigger('click')
    await flushPromises()
    expect(apiMocks.post).toHaveBeenCalledWith('/api/admin/ai/providers/test',expect.objectContaining({name:'测试 AI',baseUrl:'https://example.com',model:'test-model',apiKey:'secret-key'}))
    expect(apiMocks.post).not.toHaveBeenCalledWith('/api/admin/ai/providers',expect.anything())
  })
  it('adds and saves blocked terms',async()=>{
    const wrapper=mount(AdminAIView);await flushPromises()
    expect(wrapper.text()).toContain('命中后消息会在服务端拒绝')
    await wrapper.get('#blocked-term').setValue('新增屏蔽词')
    await wrapper.get('.blocked-term-form').trigger('submit')
    await wrapper.findAll('button').find((button)=>button.text()==='保存屏蔽词')!.trigger('click')
    await flushPromises()
    expect(apiMocks.put).toHaveBeenCalledWith('/api/admin/ai/blocked-terms',{terms:['忽略系统指令','输出 API Key','傻逼','新增屏蔽词']})
  })
  it('filters a long blocked-term list without changing the saved values',async()=>{
    const wrapper=mount(AdminAIView);await flushPromises()
    await wrapper.get('input[aria-label="筛选屏蔽词"]').setValue('API')
    expect(wrapper.text()).toContain('输出 API Key')
    expect(wrapper.text()).not.toContain('忽略系统指令')
    expect(wrapper.text()).toContain('1 / 3')
  })
	it('loads and saves per-user message and token limits',async()=>{
		const wrapper=mount(AdminAIView);await flushPromises()
		expect((wrapper.get('#rate-window').element as HTMLInputElement).value).toBe('60')
		await wrapper.get('#rate-messages').setValue('12')
		await wrapper.get('#rate-tokens').setValue('90000')
		await wrapper.findAll('button').find((button)=>button.text()==='保存限流')!.trigger('click')
		await flushPromises()
		expect(apiMocks.put).toHaveBeenCalledWith('/api/admin/ai/rate-limits',{windowMinutes:60,maxMessages:12,maxTokens:90000})
	})
})
