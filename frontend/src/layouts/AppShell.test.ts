import { defineComponent, nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it } from 'vitest'
import AppShell from './AppShell.vue'

const DiscoverView = defineComponent({
  name: 'DiscoverView',
  data: () => ({ query: '' }),
  template: '<input v-model="query" aria-label="基金搜索" />',
})

const FundDetailView = defineComponent({
  name: 'FundDetailView',
  template: '<div>基金详情</div>',
})

describe('AppShell', () => {
  it('keeps the fund discovery state when returning from a fund detail', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{
        path: '/',
        component: AppShell,
        children: [
          { path: 'discover', component: DiscoverView, meta: { aiEnabled: true } },
          { path: 'funds/:code', component: FundDetailView, meta: { aiEnabled: true } },
        ],
      }],
    })

    await router.push('/discover')
    await router.isReady()
    const wrapper = mount(defineComponent({ template: '<RouterView />' }), {
      global: {
        plugins: [pinia, router],
        stubs: {
          AIChatAssistant: true,
          ExplainSurface: { template: '<div><slot /></div>' },
        },
      },
    })

    await wrapper.get('[aria-label="基金搜索"]').setValue('990001')
    await router.push('/funds/990001')
    await nextTick()
    expect(wrapper.text()).toContain('基金详情')

    await router.push('/discover')
    await nextTick()
    expect(wrapper.get('[aria-label="基金搜索"]').element).toHaveProperty('value', '990001')
  })
})
