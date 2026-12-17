import { test, expect, type Page } from './fixtures'

// The account badge is the visible end of a billing entitlement. The server
// decides premium, contributor and staff precedence in `resolveAccountBadge`
// and `publicBadgeFor`; these specs prove the client renders the Infinity mark
// for a Plus learner, honours the show_badges opt-out and stays empty for a
// free account. A free default keeps the negative control honest.

const PLUS_ENTITLEMENT = {
  plan: 'premium',
  status: 'active',
  premium: true,
  contributor: false,
  access_source: 'subscription',
  capabilities: [
    'core_learning',
    'reasoning_lab',
    'readiness_retention',
    'course_mapper',
    'integrations',
  ],
}

const FREE_ENTITLEMENT = {
  plan: 'free',
  status: 'unknown',
  premium: false,
  contributor: false,
  access_source: 'free',
  capabilities: ['core_learning'],
}

const CONTRIBUTOR_ENTITLEMENT = {
  plan: 'premium',
  status: 'contributor',
  premium: true,
  contributor: true,
  access_source: 'contributor',
  capabilities: [
    'core_learning',
    'reasoning_lab',
    'readiness_retention',
    'course_mapper',
    'integrations',
  ],
}

const USER = {
  student_id: 's1',
  name: 'Ada',
  username: 'ada',
  concepts_mastered: 1,
  current_streak: 2,
  level: 'Novice',
  diagnostic_completed: true,
}

const SCORES = {
  lifetime_points: 100,
  weekly_score: 10,
  speed_bonus: 0,
  concepts_mastered: 1,
  current_streak: 2,
  level: 'Novice',
  xp_total: 10,
  xp_today: 10,
  daily_xp_goal: 30,
}

const MY_LEAGUE = {
  week: '2026-10-19',
  week_start: '2026-10-19T00:00:00Z',
  week_end: '2026-10-26T00:00:00Z',
  tier: 'bronze',
  league_no: 1,
  size: 6,
  promote: 2,
  demote: 2,
  members: [
    {
      rank: 1,
      id: 'ada',
      name: 'Ada',
      avatar: { kind: 'generated', style: 'bottts' },
      xp: 120,
      badge: 'plus',
      is_me: true,
    },
    { rank: 2, id: 'bob', name: 'Bob', xp: 90 },
  ],
  me: { rank: 1, xp: 120 },
}

async function signedIn(page: Page) {
  await page.addInitScript((user) => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify(user))
  }, USER)
}

async function stubEntitlement(page: Page, entitlement: Record<string, unknown>) {
  await page.route('**/api/entitlements**', (route) => route.fulfill({ json: entitlement }))
}

async function stubProfile(page: Page, settings: Record<string, unknown>) {
  await page.route('**/api/auth/me**', (route) =>
    route.fulfill({
      json: { student_id: 's1', name: 'Ada', diagnostic_completed: true },
    }),
  )
  await page.route('**/api/settings**', (route) => {
    if (route.request().method() === 'PUT') return route.fulfill({ json: {} })
    return route.fulfill({ json: settings })
  })
  await page.route('**/api/scores/**', (route) => route.fulfill({ json: SCORES }))
  await page.route('**/api/progress/**', (route) => route.fulfill({ json: {} }))
  await page.route('**/api/activity**', (route) => route.fulfill({ json: [] }))
  await page.route('**/api/weaknesses**', (route) =>
    route.fulfill({ json: { by_domain: {} } }),
  )
  await page.route('**/api/efficacy**', (route) =>
    route.fulfill({
      json: {
        concepts_touched: 0,
        first_pass_rate: 0,
        second_pass_rate: 0,
        avg_attempts_per_concept: 0,
        total_attempts: 0,
      },
    }),
  )
  await page.route('**/api/leagues**', (route) => route.fulfill({ json: MY_LEAGUE }))
}

test('a Plus learner sees the badge in the profile sidebar and header', async ({ page }) => {
  await signedIn(page)
  await stubEntitlement(page, PLUS_ENTITLEMENT)
  await stubProfile(page, {})
  await page.goto('/profile')

  const sidebar = page.getByTestId('profile-sidebar')
  await expect(sidebar).toBeVisible({ timeout: 30_000 })
  await expect(sidebar.getByRole('img', { name: 'Mathua Plus' })).toBeVisible()

  const header = page.getByTestId('profile-header')
  await expect(header.getByRole('img', { name: 'Mathua Plus' })).toBeVisible({ timeout: 30_000 })
  await expect(header.locator('[data-league-frame="bronze"]')).toBeVisible()
})

test('leaderboard and league rows render the badge the server sends', async ({ page }) => {
  await signedIn(page)
  await stubEntitlement(page, PLUS_ENTITLEMENT)
  await page.route('**/api/leaderboard*', (route) =>
    route.fulfill({
      json: {
        view: 'weekly',
        page: 1,
        page_size: 25,
        total: 2,
        total_pages: 1,
        week_start: '2026-10-19T00:00:00Z',
        week_end: '2026-10-26T00:00:00Z',
        entries: [
          {
            rank: 1,
            id: 'ada',
            name: 'Ada',
            avatar: { kind: 'generated', style: 'bottts' },
            xp: 120,
            xp_total: 500,
            mastered: 5,
            level: 'Novice',
            badge: 'plus',
            is_me: true,
          },
          {
            rank: 2,
            id: 'bob',
            name: 'Bob',
            xp: 90,
            xp_total: 300,
            mastered: 3,
            level: 'Novice',
          },
        ],
      },
    }),
  )
  await page.route('**/api/leagues**', (route) => route.fulfill({ json: MY_LEAGUE }))
  await page.goto('/leaderboard')

  const plusRow = page.locator('tbody tr', { hasText: 'Ada' })
  await expect(plusRow.getByRole('img', { name: 'Mathua Plus' })).toBeVisible({ timeout: 30_000 })
  const freeRow = page.locator('tbody tr', { hasText: 'Bob' })
  await expect(freeRow.getByRole('img', { name: 'Mathua Plus' })).toHaveCount(0)

  await page.getByRole('tab', { name: 'My league' }).click()
  await expect(page.getByText('bronze league 1')).toBeVisible()
  const leagueRow = page.locator('tbody tr', { hasText: 'Ada' })
  await expect(leagueRow.getByRole('img', { name: 'Mathua Plus' })).toBeVisible()
})

test('Settings previews the badge and persists hiding it', async ({ page }) => {
  await signedIn(page)
  await stubEntitlement(page, PLUS_ENTITLEMENT)

  let saved: Record<string, unknown> | null = null
  await page.route('**/api/settings**', (route) => {
    if (route.request().method() === 'PUT') {
      saved = route.request().postDataJSON() as Record<string, unknown>
      return route.fulfill({ json: { ok: true } })
    }
    return route.fulfill({ json: {} })
  })
  await page.route('**/api/billing/status**', (route) =>
    route.fulfill({
      json: {
        configured: true,
        checkout_available: true,
        prices_approved: true,
        provider: 'paddle',
        plan: 'premium',
        status: 'active',
        source: 'subscription',
        message: 'Mathua Plus is active.',
      },
    }),
  )
  await page.route('**/api/scores/**', (route) => route.fulfill({ json: SCORES }))

  await page.goto('/settings?tab=billing')
  await expect(page.getByRole('img', { name: 'Mathua Plus' })).toBeVisible({ timeout: 30_000 })
  await page.getByRole('button', { name: 'Hide my badge' }).click()
  await expect.poll(() => saved?.show_badges).toBe(false)
  await expect(page.getByText('Hidden', { exact: true })).toBeVisible()
  await expect(page.getByRole('img', { name: 'Mathua Plus' })).toHaveCount(0)
})

test('a learner who hid their badge sees none on profile', async ({ page }) => {
  await signedIn(page)
  await stubEntitlement(page, PLUS_ENTITLEMENT)
  await stubProfile(page, { show_badges: false })
  await page.goto('/profile')

  const sidebar = page.getByTestId('profile-sidebar')
  await expect(sidebar).toBeVisible({ timeout: 30_000 })
  await expect(page.getByTestId('profile-header')).toBeVisible({ timeout: 30_000 })
  await expect(sidebar.getByRole('img', { name: 'Mathua Plus' })).toHaveCount(0)
  await expect(page.getByRole('img', { name: 'Mathua Plus' })).toHaveCount(0)
})

test('a free learner has no account badge', async ({ page }) => {
  await signedIn(page)
  await stubEntitlement(page, FREE_ENTITLEMENT)
  await stubProfile(page, {})
  await page.goto('/profile')

  const sidebar = page.getByTestId('profile-sidebar')
  await expect(sidebar).toBeVisible({ timeout: 30_000 })
  await expect(page.getByTestId('profile-header')).toBeVisible({ timeout: 30_000 })
  await expect(page.getByRole('img', { name: 'Mathua Plus' })).toHaveCount(0)
  await expect(page.getByRole('img', { name: 'Mathua Contributor' })).toHaveCount(0)
})

test('a contributor sees the Contributor cube and the Plus loop', async ({ page }) => {
  await signedIn(page)
  await stubEntitlement(page, CONTRIBUTOR_ENTITLEMENT)
  await stubProfile(page, {})
  await page.goto('/profile')

  const sidebar = page.getByTestId('profile-sidebar')
  await expect(sidebar).toBeVisible({ timeout: 30_000 })
  await expect(sidebar.getByRole('img', { name: 'Mathua Contributor' })).toBeVisible()
  await expect(sidebar.getByRole('img', { name: 'Mathua Plus' })).toBeVisible()
  const header = page.getByTestId('profile-header')
  await expect(header.getByRole('img', { name: 'Mathua Contributor' })).toBeVisible({ timeout: 30_000 })
  await expect(header.getByRole('img', { name: 'Mathua Plus' })).toBeVisible()
})
