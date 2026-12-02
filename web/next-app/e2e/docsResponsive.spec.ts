import { test, expect } from './fixtures'

// The docs pages share DocPage/DocsMarkdown, so one table fix covers every
// generated page. This guard checks the shell (no horizontal page scroll), the
// table wrapper (the page must scroll, not the body), and that the table keeps
// normal table layout instead of becoming a block-level scroll box.
const ROUTES = ['/docs', '/docs/system-design', '/docs/architecture', '/docs/administration', '/docs/contributing', '/docs/efficacy', '/docs/math-input', '/how-it-works', '/licenses']

for (const width of [320, 390, 768]) {
  test.describe(`docs responsive at ${width}px`, () => {
    test.use({ viewport: { width, height: 900 } })

    test('routes reflow without page overflow and tables stay wrappers', async ({ page }) => {
      for (const route of ROUTES) {
        await page.goto(route)
        await expect(page.locator('main')).toBeVisible()

        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - window.innerWidth,
        )
        expect(overflow, `${route} overflows the viewport by ${overflow}px`).toBeLessThanOrEqual(1)

        const tables = page.locator('.docs-prose table')
        const count = await tables.count()
        if (count === 0) continue

        const unwrapped = await tables.evaluateAll(nodes =>
          nodes.filter(node => !node.closest('.docs-table-wrap')).length,
        )
        expect(unwrapped, `${route} has ${unwrapped} unwrapped tables`).toBe(0)

        const display = await tables.first().evaluate(node => getComputedStyle(node).display)
        expect(display, `${route} table lost table layout`).toBe('table')

        const wrapperOverflow = await page
          .locator('.docs-table-wrap')
          .first()
          .evaluate(node => getComputedStyle(node).overflowX)
        expect(wrapperOverflow).toBe('auto')
      }
    })
  })
}
