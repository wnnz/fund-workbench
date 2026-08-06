import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import ExplainSurface from './ExplainSurface.vue'
import { useAIChatStore } from '@/stores/aiChat'

describe('ExplainSurface',()=>{
  afterEach(()=>{document.body.innerHTML=''})
  it('extracts the selected table cell and necessary row context',async()=>{
    const pinia=createPinia();setActivePinia(pinia)
    const router=createRouter({history:createMemoryHistory(),routes:[{path:'/',component:{template:'<div />'}}]})
    await router.push('/');await router.isReady()
    const wrapper=mount(ExplainSurface,{attachTo:document.body,global:{plugins:[pinia,router]},slots:{default:'<div class="page"><h1>发现基金</h1><table class="data-table"><thead><tr><th>基金</th><th>近1年</th></tr></thead><tbody><tr><td>示例基金 000001</td><td>12.34%</td></tr></tbody></table></div>'}})
    await wrapper.findAll('td')[1]!.trigger('pointerover')
    const trigger=wrapper.find('.ai-cell-trigger')
    expect(trigger.exists()).toBe(true)
    await trigger.trigger('click')
    const chat=useAIChatStore()
    expect(chat.open).toBe(true)
    expect(chat.target?.pageTitle).toBe('发现基金')
    expect(chat.target?.target).toMatchObject({label:'近1年',displayValue:'12.34%'})
    expect(chat.target?.row).toEqual({基金:'示例基金 000001','近1年':'12.34%'})
  })
})
