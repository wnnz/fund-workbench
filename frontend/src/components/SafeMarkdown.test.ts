import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SafeMarkdown from './SafeMarkdown.vue'

describe('SafeMarkdown', () => {
  it('renders inline emphasis, lists, line breaks, and tables', () => {
    const wrapper = mount(SafeMarkdown, {
      props: {
        content: `## 当前匹配

按 **0.5%成本** 计算。  
下一行

- 模型未通过验证

| 持有期 | 样本量 | 平均收益 |
| --- | ---: | ---: |
| 1日 | 125 | +0.20% |
| 20日 | 63 | +0.99% |`,
      },
    })

    expect(wrapper.get('h2').text()).toBe('当前匹配')
    expect(wrapper.get('strong').text()).toBe('0.5%成本')
    expect(wrapper.get('li').text()).toBe('模型未通过验证')
    expect(wrapper.find('br').exists()).toBe(true)
    expect(wrapper.find('.markdown-table-scroll').exists()).toBe(true)
    expect(wrapper.findAll('th').map((cell) => cell.text())).toEqual(['持有期', '样本量', '平均收益'])
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
  })

  it('escapes raw HTML, rejects unsafe links, and hardens external links', () => {
    const wrapper = mount(SafeMarkdown, {
      props: {
        content: '<img src=x onerror=alert(1)>\n\n![远程图片](https://tracking.example/pixel.png)\n\n[不安全](javascript:alert(1))\n\n[官方说明](https://example.com/docs)',
      },
    })

    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.text()).toContain('<img src=x onerror=alert(1)>')
    const links = wrapper.findAll('a')
    expect(links).toHaveLength(1)
    expect(links[0]!.attributes()).toMatchObject({
      href: 'https://example.com/docs',
      target: '_blank',
      rel: 'noopener noreferrer',
    })
  })
})
