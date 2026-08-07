import { expect, test } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.getByLabel('用户名').fill('admin')
  await page.getByLabel('密码').fill(process.env.E2E_ADMIN_PASSWORD ?? 'FundDemo!2026')
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page).toHaveURL(/\/discover/)
})

test('search, confirm and inspect a fund', async ({ page }, testInfo) => {
  await page.getByLabel('名称、代码或拼音').fill('990001')
  await expect(page.getByText('演示成长混合').first()).toBeVisible()
  const add = page.getByRole('button', { name: '加入支付宝自选' }).first()
  if (await add.count()) await add.click()
  await page.getByText('演示成长混合').first().click()
  await expect(page.getByRole('heading', { name: '净值与回撤' })).toBeVisible()
  await expect(page.locator('.chart canvas')).toHaveCount(1)
  const box = await page.locator('.chart canvas').boundingBox()
  expect(box?.width).toBeGreaterThan(200)
  expect(box?.height).toBeGreaterThan(180)
  await page.screenshot({ path: testInfo.outputPath('fund-detail.png'), fullPage: true })

  await page.goBack()
  await expect(page).toHaveURL(/\/discover/)
  await expect(page.getByLabel('名称、代码或拼音')).toHaveValue('990001')
  await expect(page.getByText('演示成长混合').first()).toBeVisible()
})

test('compare four seeded funds', async ({ page }) => {
  await page.goto('/compare')
  for (const code of ['990001', '990002', '990003', '990004']) {
    await page.getByRole('textbox', { name: '基金名称或代码' }).fill(code)
    await page.getByRole('button', { name: '加入' }).click()
  }
  await page.getByRole('button', { name: '开始比较' }).click()
  await expect(page.getByRole('heading', { name: '同期累计收益' })).toBeVisible()
  await expect(page.locator('.chart canvas')).toHaveCount(1)
})

test('AI target chat history allocation and responsive boundaries', async ({ page }, testInfo) => {
  test.skip(!process.env.E2E_AI_BASE_URL, 'set E2E_AI_BASE_URL to run the local mock AI flow')
  const providerName = `本地模拟 AI-${testInfo.project.name}`
  await page.goto('/admin/ai')
  await page.waitForLoadState('networkidle')
  const providerRow = page.locator('.ai-provider-table tbody tr').filter({ hasText: providerName })
  if (!await providerRow.count()) {
    await page.getByRole('button', { name: '新增 AI 配置' }).click()
    await page.getByLabel('名称').fill(providerName)
    await page.getByLabel('API 协议').selectOption('openai_chat')
    await page.getByLabel('基础 URL（系统会追加协议路径）').fill(process.env.E2E_AI_BASE_URL!)
    await page.getByLabel('模型').fill('mock-model')
    await page.getByLabel(/API Key/).fill('mock-secret-key')
    await page.getByLabel('最大输出 Token').fill('128')
    await page.getByRole('button', { name: '保存配置' }).click()
  }
  await expect(providerRow).toBeVisible()
  if (!await providerRow.getByText('默认', { exact: true }).count()) {
    await providerRow.getByRole('button', { name: `将 ${providerName} 设为默认` }).click()
    await expect(providerRow.getByText('默认', { exact: true })).toBeVisible()
  }

  await page.goto('/discover')
  const launcher = page.getByRole('button', { name: '打开 AI 数据助手' })
  await expect(launcher).toBeVisible()
  if (testInfo.project.name === 'mobile') {
    const launcherBox = await launcher.boundingBox()
    const navBox = await page.locator('.mobile-nav').boundingBox()
    expect((launcherBox?.y ?? 0) + (launcherBox?.height ?? 0)).toBeLessThanOrEqual((navBox?.y ?? 0) + 1)
  }
  const oneYearCell = page.locator('.data-table tbody tr').first().locator('td').nth(3)
  await oneYearCell.dispatchEvent('pointerover')
  await page.getByRole('button', { name: '询问 AI：近1年' }).click()
  const panel = page.locator('.ai-chat-panel')
  await expect(panel).toBeVisible()
  if (testInfo.project.name === 'mobile') {
    const panelBox = await panel.boundingBox()
    const navBox = await page.locator('.mobile-nav').boundingBox()
    expect((panelBox?.y ?? 0) + (panelBox?.height ?? 0)).toBeLessThanOrEqual((navBox?.y ?? 0) + 1)
  }
  const question = '请解释这个近一年收益是怎么得出的'
  await page.getByPlaceholder('询问含义、计算方式、证据或组合影响…').fill(question)
  await page.getByRole('button', { name: '发送问题' }).click()
  await expect(page.getByText('这是本地模拟 AI 对页面数据的解释。')).toBeVisible()
  await page.reload()
  await page.getByRole('button', { name: '打开 AI 数据助手' }).click()
  await page.getByRole('button', { name: '历史会话' }).click()
  await page.locator('.ai-history-row').filter({ hasText: question }).first().locator('button').first().click()
  await expect(page.getByText('这是本地模拟 AI 对页面数据的解释。')).toBeVisible()

  await page.goto('/portfolio')
  const portfolioName = `AI 验收组合-${testInfo.project.name}`
  await page.getByRole('button', { name: '新建组合' }).click()
  await page.getByLabel('组合名称').fill(portfolioName)
  await page.getByRole('button', { name: '创建组合' }).click()
  await page.getByRole('button', { name: '新增记录' }).click()
  await page.getByLabel('基金代码', { exact: true }).fill('990001')
  await page.getByLabel('份额').fill('1000')
  await page.getByLabel('金额').fill('1000')
  await page.getByRole('button', { name: '保存记录' }).click()
  const portfolioLauncher = page.getByRole('button', { name: '打开 AI 数据助手' })
  const hitTarget = await portfolioLauncher.evaluate((element) => {
    const rect = element.getBoundingClientRect()
    const hit = document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2)
    return { matches: hit === element || element.contains(hit), hit: hit?.tagName, hitClass: hit?.getAttribute('class'), position: getComputedStyle(element).position, zIndex: getComputedStyle(element).zIndex }
  })
  expect(hitTarget).toMatchObject({ matches: true, position: 'fixed', zIndex: '1000' })
  // Pixel emulation may scroll fixed elements during Playwright's actionability
  // check. The center-point assertion above verifies real hit testing first.
  await portfolioLauncher.click({ force: true })
  await expect(page.getByLabel('本次会话的模拟组合')).toHaveValue(await page.locator('[data-ai-portfolio-id]').getAttribute('data-ai-portfolio-id') ?? '')
  await page.getByRole('button', { name: '关闭聊天' }).click({ force: true })
  await page.goto('/advice')
  await page.getByRole('button', { name: '持仓诊断' }).click()
  await expect(page.getByRole('heading', { name: '完整 100% 配置方案' })).toBeVisible()
  await expect(page.locator('.allocation-table tfoot')).toContainText('100.0%')

  await page.goto('/settings')
  await expect(page.getByRole('button', { name: '打开 AI 数据助手' })).toHaveCount(0)
  await page.goto('/admin/ai')
  await expect(page.getByRole('button', { name: '打开 AI 数据助手' })).toHaveCount(0)
})
