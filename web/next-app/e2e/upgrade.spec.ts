import { test, expect } from './fixtures'

const USER = {
  student_id: 's1',
  name: 'Ada',
  username: 'ada',
  concepts_mastered: 0,
  current_streak: 0,
  level: 'Novice',
  role: 'student',
}

async function signedIn(page: import('@playwright/test').Page) {
  await page.addInitScript((user) => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify(user))
  }, USER)
}

function billing(overrides: Record<string, unknown> = {}) {
  return {
    configured: false,
    checkout_available: false,
    prices_approved: false,
    provider: 'manual',
    plan: 'free',
    status: 'unknown',
    source: '',
    message: 'Billing is not open in this build.',
    ...overrides,
  }
}

test.use({ viewport: { width: 390, height: 844 } })

test('a free learner sees the boundary and no fake checkout or waitlist button', async ({ page }) => {
  await signedIn(page)
  await page.route('**/api/config**', (route) =>
    route.fulfill({
      json: {
        ai_enabled: false,
        checkout_available: false,
        plus_pricing: {
          currency: 'USD',
          monthly_minor: 1000,
          annual_minor: 8400,
          annual_monthly_equivalent_minor: 700,
          savings_percent: 30,
          annual_billed_upfront: true,
          trial_days: 0,
        },
      },
    }))
  await page.route('**/api/entitlements**', (route) =>
    route.fulfill({ json: { plan: 'free', status: 'active', premium: false, access_source: 'free', capabilities: ['core_learning'] } }))
  await page.route('**/api/billing/status**', (route) => route.fulfill({ json: billing() }))
  await page.goto('/upgrade')
  await expect(page.getByText('The learning loop')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Reasoning Lab' })).toBeVisible()
  await expect(page.getByRole('button', { name: /Register interest/i })).toHaveCount(0)
  await expect(page.getByText('Online checkout is not enabled on this server.')).toBeVisible()
  await expect(page.getByText('$6')).toHaveCount(0)
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
  expect(overflow).toBe(false)
})

test('an approved contributor sees access without a subscription', async ({ page }) => {
  await signedIn(page)
  await page.route('**/api/entitlements**', (route) =>
    route.fulfill({
      json: {
        plan: 'premium', status: 'contributor', premium: true, contributor: true,
        access_source: 'contributor', capabilities: ['core_learning', 'reasoning_lab', 'readiness_retention', 'course_mapper'],
      },
    }))
  await page.route('**/api/billing/status**', (route) =>
    route.fulfill({ json: billing({ plan: 'premium', status: 'contributor', source: 'contributor', message: 'Contributor access is active.' }) }))
  await page.goto('/upgrade')
  await expect(page.getByRole('heading', { name: 'Contributor access' })).toBeVisible()
  await expect(page.getByText(/There is no subscription and no charge/i)).toBeVisible()
  await expect(page.getByRole('link', { name: 'Open Reasoning Lab' })).toBeVisible()
  await expect(page.getByRole('button', { name: /Register interest/i })).toHaveCount(0)
})

test('a canceled subscription states the paid-through date', async ({ page }) => {
  await signedIn(page)
  await page.route('**/api/entitlements**', (route) =>
    route.fulfill({ json: { plan: 'premium', status: 'canceled', premium: true, access_source: 'subscription', capabilities: ['core_learning', 'course_mapper'] } }))
  await page.route('**/api/billing/status**', (route) =>
    route.fulfill({
      json: billing({
        plan: 'premium', status: 'canceled', source: 'subscription',
        current_period_end: '2026-12-28T10:00:00Z',
        cancel_at: '2026-12-28T10:00:00Z',
        message: 'Canceled. Access continues until the paid-through date.',
      }),
    }))
  await page.goto('/upgrade')
  await expect(page.getByText('Plus is active')).toBeVisible()
  await expect(page.getByText('Paid through')).toBeVisible()
  await expect(page.getByText('Canceled. Access continues until the paid-through date.')).toBeVisible()
})
