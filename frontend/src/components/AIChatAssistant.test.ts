import { nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import AIChatAssistant from './AIChatAssistant.vue'
import { useAIChatStore } from '@/stores/aiChat'

async function mountAssistant() {
  const pinia=createPinia();setActivePinia(pinia)
  const router=createRouter({history:createMemoryHistory(),routes:[{path:'/',component:{template:'<div />'}}]})
  await router.push('/');await router.isReady()
  const chat=useAIChatStore();const now=new Date().toISOString()
  chat.initialized=true;chat.open=true;chat.status={available:true,providerName:'Test AI',model:'test-model'}
  chat.currentConversation={id:'conversation-1',providerName:'Test AI',protocol:'openai_responses',model:'test-model',riskProfile:'balanced',title:'测试',createdAt:now,updatedAt:now,lastMessageAt:now}
  chat.messages=[{id:'assistant-1',conversationId:'conversation-1',sequenceNumber:1,role:'assistant',content:'第一段',status:'streaming',providerName:'Test AI',model:'test-model',createdAt:now,updatedAt:now}]
  vi.spyOn(chat,'refreshStatus').mockResolvedValue()
  const wrapper=mount(AIChatAssistant,{global:{plugins:[pinia,router]}})
  await nextTick()
  return {wrapper,chat}
}

describe('AIChatAssistant scrolling',()=>{
  it('preserves the user position while a streamed answer grows',async()=>{
    const {wrapper,chat}=await mountAssistant();const list=wrapper.get('.ai-message-list').element as HTMLElement
    Object.defineProperties(list,{scrollHeight:{configurable:true,value:1000},clientHeight:{configurable:true,value:200}})
    list.scrollTop=300;await wrapper.get('.ai-message-list').trigger('scroll')

    chat.messages[0]!.content+='第二段';await nextTick();await nextTick()

    expect(list.scrollTop).toBe(300)
  })

  it('resumes following after the user scrolls back near the bottom',async()=>{
    const {wrapper,chat}=await mountAssistant();const list=wrapper.get('.ai-message-list').element as HTMLElement
    let scrollHeight=1000
    Object.defineProperties(list,{scrollHeight:{configurable:true,get:()=>scrollHeight},clientHeight:{configurable:true,value:200}})
    list.scrollTop=300;await wrapper.get('.ai-message-list').trigger('scroll')
    list.scrollTop=770;await wrapper.get('.ai-message-list').trigger('scroll')
    scrollHeight=1100;chat.messages[0]!.content+='第二段';await nextTick();await nextTick()

    expect(list.scrollTop).toBe(1100)
  })
})
