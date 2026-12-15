import { test, expect } from './fixtures'

test('graph controls are desktop-sized and minimap is readable at 1280px', async ({ page }) => {
  await page.goto('/graph?domain=abstract_algebra')
  await expect(page.locator('[data-testid="graph-wrapper"]')).toBeVisible({ timeout: 45_000 })
  await expect(page.locator('.react-flow__node').first()).toBeVisible({ timeout: 45_000 })

  const ctrl = page.locator('.react-flow__controls-button').first()
  const ctrlBox = await ctrl.boundingBox()
  expect(ctrlBox).toBeTruthy()
  expect(ctrlBox!.width).toBeLessThanOrEqual(30)
  expect(ctrlBox!.height).toBeLessThanOrEqual(30)

  const mm = page.locator('.react-flow__minimap')
  const mmBox = await mm.boundingBox()
  expect(mmBox).toBeTruthy()
  expect(mmBox!.width).toBeGreaterThanOrEqual(140)
  expect(mmBox!.height).toBeGreaterThanOrEqual(90)

  // the app shell is on the sidebar; the public header nav is gone and the
  // mobile tab bar stays hidden at this width
  await expect(page.getByTestId('profile-sidebar')).toBeVisible()
  await expect(page.locator('nav.lg\\:hidden')).not.toBeVisible()

  // no horizontal overflow
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(1)
})

test('stacked table cards hidden on desktop, real table shown', async ({ page }) => {
  for (const path of ['/docs/contributing', '/how-it-works']) {
    await page.goto(path)
    // Pages may carry several card/table pairs (one per section): every
    // mobile-only stack stays hidden, every real table stays visible.
    for (const stack of await page.locator('div.sm\\:hidden.space-y-2').all()) {
      await expect(stack).not.toBeVisible()
    }
    const tables = page.locator('table')
    expect(await tables.count()).toBeGreaterThan(0)
    for (const table of await tables.all()) {
      await expect(table).toBeVisible()
    }
  }
})
