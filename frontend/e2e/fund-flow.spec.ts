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
})

test('compare four seeded funds', async ({ page }) => {
  await page.goto('/compare')
  for (const code of ['990001', '990002', '990003', '990004']) {
    await page.getByRole('textbox', { name: '基金代码' }).fill(code)
    await page.getByRole('button', { name: '加入' }).click()
  }
  await page.getByRole('button', { name: '开始比较' }).click()
  await expect(page.getByRole('heading', { name: '同期累计收益' })).toBeVisible()
  await expect(page.locator('.chart canvas')).toHaveCount(1)
})
