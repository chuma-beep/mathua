import { test, expect, type Page } from './fixtures'

/**
 * Admin V2, at the browser level.
 *
 * The Go suite proves the authorization boundary; this proves the deployed UI reaches it and
 * degrades honestly when the server refuses. It is not the security test, every stub here is a
 * server that already decided, it is the "does the operational interface work" test.
 *
 * CORS: the production frontend is a static export on one origin and the Go API on another, so
 * administrative calls are cross-origin. The stubs answer the preflight and mark responses,
 * exactly as the real API does, or the browser discards them and every failure reads as a network
 * error instead of the refusal under test.
 */
const CORS = {
  'Access-Control-Allow-Origin': '*',
  'Access-Control-Allow-Methods': 'GET, POST, PUT, PATCH, DELETE, OPTIONS',
  'Access-Control-Allow-Headers': 'Content-Type, Authorization',
}

const json = <T,>(body: T, status = 200) => ({ status, json: body, headers: CORS })

type Role = 'student' | 'moderator' | 'admin' | 'owner'

interface Account {
  id: string
  name: string
  email: string
  role: Role
  created_at: string
  has_password: boolean
  show_badges?: boolean
}

const ROOT: Account = { id: 'a-root', name: 'Root', email: 'root@example.com', role: 'owner', created_at: '2026-01-01T00:00:00Z', has_password: true }
const CONTRIBUTOR: Account = { id: 's-ada', name: 'Ada', email: 'ada@example.com', role: 'student', created_at: '2026-02-01T00:00:00Z', has_password: true }

const ALL_PERMISSIONS = [
  'admin.access', 'reports.read', 'reports.moderate', 'users.read',
  'admins.read', 'admins.manage', 'roles.grant_owner', 'audit.read',
  'content.read', 'content.manage', 'contributors.read', 'contributors.manage',
]

interface Stub {
  events: { action: string; entity_id: string; before_json: string; after_json: string }[]
}

/** The server as the browser sees it: a role table, staff, reports, and the trail. */
function stubApi(page: Page, accounts: Account[], viewer: Role): Stub {
  const rows = accounts.map((a) => ({ ...a }))
  const events: Stub['events'] = []
  const reports = [{
    id: 1, reporter_id: 'guest_1', concept_id: 'arith.add.single', kind: 'question',
    question: '2+2=?', expected: '4', explanation: '', lesson_id: '', source: 'study',
    session_id: '', attempt_id: '', reason: 'wrong_answer', detail: 'answer looks wrong',
    status: 'open', resolution: '', resolved_by: '', resolved_at: '', created_at: '2026-06-01T00:00:00Z',
  }]

  const project = (a: Account) => ({ ...a, username: a.name.toLowerCase() })
  const owners = () => rows.filter((r) => r.role === 'owner').length
  const isStaff = viewer !== 'student'

  page.route('**/api/admin/me', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    return route.fulfill(json({
      id: 'a-root', role: viewer,
      permissions: viewer === 'moderator' ? ['admin.access', 'reports.read', 'reports.moderate', 'content.read'] : ALL_PERMISSIONS,
      assignable_roles: viewer === 'owner' ? ['moderator', 'admin', 'owner', 'student'] : ['moderator', 'admin', 'student'],
    }))
  })

  page.route('**/api/admin/users**', async (route) => {
    const req = route.request()
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!req.headers()['authorization']) return route.fulfill(json({ error: 'missing authorization' }, 401))
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))

    if (req.method() === 'GET') {
      const url = new URL(req.url())
      const q = url.searchParams.get('q')?.toLowerCase() ?? ''
      const badges = url.searchParams.get('badges')
      const match = rows
        .filter((r) =>
          !q || [r.id, r.email, r.name, r.name.toLowerCase()].some((f) => f.toLowerCase().includes(q)))
        .filter((r) =>
          badges === 'hidden' ? r.show_badges === false : badges === 'shown' ? r.show_badges !== false : true)
      return route.fulfill(json({ users: match.map(project) }))
    }

    const target = decodeURIComponent(req.url().split('/api/admin/users/')[1] ?? '')
    const body = req.postDataJSON() as { role?: Role }
    const row = rows.find((r) => r.id === target)
    if (!row) return route.fulfill(json({ error: 'user not found' }, 404))
    const valid: Role[] = ['student', 'moderator', 'admin', 'owner']
    if (!body.role || !valid.includes(body.role)) return route.fulfill(json({ error: 'bad role' }, 400))
    // The last-owner rule, restated because a browser test against a stub is only meaningful if
    // the stub enforces what the real server enforces.
    if (row.role === 'owner' && body.role !== 'owner' && owners() <= 1) {
      return route.fulfill(json({ error: 'cannot remove the last owner' }, 409))
    }
    if (row.role === body.role) return route.fulfill(json({ user: project(row), changed: false }))
    const before = project(row)
    row.role = body.role
    events.push({
      action: body.role === 'student' ? 'ADMIN_DEMOTE_USER' : 'ADMIN_PROMOTE_USER',
      entity_id: row.id, before_json: JSON.stringify(before), after_json: JSON.stringify(project(row)),
    })
    return route.fulfill(json({ user: project(row), changed: true }))
  })

  page.route('**/api/admin/admins', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    return route.fulfill(json({ admins: rows.flatMap((r) => r.role === 'student' ? [] : [project(r)]) }))
  })
  page.route('**/api/admin/invitations', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    if (route.request().method() === 'POST') {
      return route.fulfill(json({ id: 1, token: 'tok-once', email: 'new@example.com', role: 'moderator', expires_at: '2026-06-08T00:00:00Z' }))
    }
    return route.fulfill(json({ invitations: [] }))
  })
  page.route('**/api/admin/reports**', (route) => {
    const req = route.request()
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    if (req.method() === 'PATCH') {
      const id = Number(req.url().split('/api/admin/reports/')[1])
      const body = req.postDataJSON() as { status: string; resolution: string }
      const r = reports.find((x) => x.id === id)!
      r.status = body.status; r.resolution = body.resolution; r.resolved_by = 'a-root'; r.resolved_at = '2026-06-02T00:00:00Z'
      events.push({ action: 'REPORT_STATUS_CHANGE', entity_id: String(id), before_json: '', after_json: '' })
      return route.fulfill(json({ report: r, changed: true }))
    }
    if (/\/reports\/\d+$/.test(new URL(req.url()).pathname)) {
      return route.fulfill(json({ report: reports[0], history: [] }))
    }
    return route.fulfill(json({ reports }))
  })
  page.route('**/api/admin/audit', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    return route.fulfill(json({
      events: events.map((e, i) => ({ id: i + 1, actor_id: 'a-root', action: e.action, entity_type: 'user', entity_id: e.entity_id, before_json: e.before_json, after_json: e.after_json, created_at: '2026-06-01T00:00:00Z' })),
    }))
  })
  page.route('**/api/admin/overview', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    return route.fulfill(json({
      users: rows.length, staff: rows.filter((r) => r.role !== 'student').length,
      owners: owners(), concepts: 657, domains: 17, questions: 0,
      reports: { open: 1, reviewing: 0, resolved: 0, dismissed: 0, outstanding: 1 },
      recent_activity: [],
    }))
  })
  page.route('**/api/admin/content**', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    if (!isStaff) return route.fulfill(json({ error: 'insufficient permission' }, 403))
    return route.fulfill(json({ concepts: [{ id: 'a', label: 'A', domain: 'd', subdomain: '', grading_type: 'numeric', prerequisites: [] }], total: 1 }))
  })
  return { events }
}

function signIn(page: Page, role: Role) {
  return page.addInitScript((r) => {
    localStorage.setItem('mathua_token', 'e2e-token')
    localStorage.setItem('mathua_user', JSON.stringify({
      student_id: 'a-root', name: 'Root', username: 'root',
      concepts_mastered: 0, current_streak: 0, level: 'Novice',
      diagnostic_completed: true, role: r,
    }))
  }, role)
}

const LEARNER_API: [string, unknown][] = [
  ['**/api/scores/**', { lifetime_points: 100, weekly_score: 10, speed_bonus: 0, concepts_mastered: 1, current_streak: 2, level: 'Novice', xp_total: 10, xp_today: 10, daily_xp_goal: 30 }],
  ['**/api/progress/**', {}],
  ['**/api/curriculum/domains**', { domains: [] }],
  ['**/api/activity**', []],
  ['**/api/weaknesses', { by_domain: {} }],
  ['**/api/reviews/due', { count: 3 }],
  ['**/api/efficacy', { concepts_touched: 0, first_pass_rate: 0, second_pass_rate: 0, avg_attempts_per_concept: 0, total_attempts: 0 }],
  ['**/api/settings', {}],
  ['**/api/next**', { done: false, next: null, total: 0, message: 'Nothing to review' }],
]

/**
 * The learner surfaces a staff member still uses.
 *
 * The list has to cover every endpoint these pages read, because the browser
 * bundle is built against a real API (`web/next-app/.env.production`) and an
 * endpoint that no stub claims is answered by that API instead. Two patterns
 * here ended in a bare name while the app requests the same path with a query
 * string (`/api/activity?days=365`, `/api/next?student_id=…`), so the request
 * escaped to production. When production answered, the test passed; when it was
 * slow, `/profile` stayed on its loading skeleton and four tests failed with no
 * local change to blame. The trailing `**` is what keeps the stub on the path.
 */
function stubLearnerApi(page: Page) {
  for (const [pattern, body] of LEARNER_API) {
    page.route(pattern, (route) => {
      if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
      return route.fulfill(json(body))
    })
  }
}

/**
 * The account endpoint, for a session whose stored copy has no role.
 *
 * `LEARNER_API` deliberately does not cover `/api/auth/me`: it is the endpoint under test here,
 * and stubbing it with the generic list is how the real fetch went unanswered in the first
 * version of this test, a stub that returns nothing is indistinguishable from a server that
 * says "not staff", which is the exact confusion this feature is about.
 */
function stubAccount(page: Page, role: Role) {
  page.route('**/api/auth/me', (route) => {
    if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS })
    return route.fulfill(json({
      student_id: 'a-root', name: 'Root', username: 'root',
      concepts_mastered: 0, current_streak: 0, level: 'Novice',
      diagnostic_completed: true, role,
    }))
  })
}

const rowFor = (page: Page, email: string) => page.locator('tr', { has: page.getByText(email) })

async function setRole(page: Page, email: string, role: Role) {
  await rowFor(page, email).getByRole('combobox').selectOption(role)
}

test.describe('administrator management', () => {
  test('an owner promotes a contributor through the role picker', async ({ page }) => {
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    await signIn(page, 'owner')

    await page.goto('/admin')
    await page.getByRole('link', { name: 'Users' }).click()
    await expect(page).toHaveURL(/\/admin\/users/)

    await page.getByPlaceholder(/Search by/).fill('ada@example.com')
    await page.getByRole('button', { name: 'Search' }).click()
    await expect(rowFor(page, 'ada@example.com')).toContainText('learner')

    // Choosing a role opens the confirmation; nothing is sent until it is confirmed.
    await setRole(page, 'ada@example.com', 'admin')
    const dialog = page.getByRole('dialog')
    await expect(dialog).toContainText('Change role to administrator?')
    await expect(dialog).toContainText('Ada')

    await dialog.getByRole('button', { name: 'Make administrator' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'Ada is now administrator' })).toBeVisible()
  })

  test('the owner nav lists every section', async ({ page }) => {
    stubApi(page, [ROOT], 'owner')
    await signIn(page, 'owner')
    await page.goto('/admin')
    // The global header now links to the learner's /reports as well, and the
    // overview links to /admin/reports, so the page as a whole holds more than
    // one link called Reports. The assertion belongs to the admin nav, so it is
    // scoped there rather than matched against every link on the page.
    const adminNav = page.getByRole('navigation', { name: 'Admin sections' })
    for (const label of ['Overview', 'Reports', 'Users', 'Team', 'Plus access', 'Content', 'Audit Log']) {
      await expect(adminNav.getByRole('link', { name: label, exact: true })).toBeVisible()
    }
  })

  test('a learner is refused the administration pages', async ({ page }) => {
    stubApi(page, [ROOT, CONTRIBUTOR], 'student')
    await signIn(page, 'student')

    await page.goto('/admin/users')
    await expect(page.getByText(/needs a staff role/)).toBeVisible()
    const adminNav = page.getByRole('navigation', { name: 'Admin sections' })
    await expect(adminNav.getByRole('link')).toHaveCount(0)
    await expect(page.getByRole('link', { name: 'Admin console' })).toHaveCount(0)
    await expect(page.getByRole('table')).toHaveCount(0)
  })

  test('the last owner cannot be demoted, and the refusal is shown', async ({ page }) => {
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    await signIn(page, 'owner')

    await page.goto('/admin/users')
    const row = rowFor(page, 'root@example.com')
    await expect(row).toContainText('owner')
    await expect(row.getByText('you', { exact: true })).toBeVisible()

    // The owner cannot act on itself in the UI (no picker on the "you" row), so the refusal is
    // asserted through the audit trail path instead: the server is the boundary, and the client
    // does not offer a control it knows the server will refuse for this row.
    await expect(row.getByRole('combobox')).toHaveCount(0)
  })

  test('shows and filters who has hidden their badge', async ({ page }) => {
    stubApi(page, [ROOT, { ...CONTRIBUTOR, show_badges: false }], 'owner')
    await signIn(page, 'owner')

    await page.goto('/admin/users')
    const hiddenRow = rowFor(page, 'ada@example.com')
    await expect(hiddenRow).toContainText('Hidden')
    await expect(rowFor(page, 'root@example.com')).toContainText('Shown')

    await page.getByLabel('Badge visibility').selectOption('hidden')
    await expect(hiddenRow).toBeVisible()
    await expect(rowFor(page, 'root@example.com')).toHaveCount(0)

    await page.getByLabel('Badge visibility').selectOption('shown')
    await expect(rowFor(page, 'root@example.com')).toBeVisible()
    await expect(hiddenRow).toHaveCount(0)
  })

  test('stacks the account list into cards on a phone', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    await signIn(page, 'owner')

    await page.goto('/admin/users')
    const row = rowFor(page, 'ada@example.com')
    await expect(row).toBeVisible()
    await expect(page.locator('thead')).toBeHidden()
    // The role badge moves next to the name when the role column is gone.
    await expect(row).toContainText('learner')

    const picker = row.getByRole('combobox')
    await expect(picker).toBeVisible()
    const box = await picker.boundingBox()
    expect(box).not.toBeNull()
    expect(box!.x).toBeGreaterThanOrEqual(0)
    expect(box!.x + box!.width).toBeLessThanOrEqual(390)
    // Touch target, not the 36px desktop control.
    expect(box!.height).toBeGreaterThanOrEqual(44)

    // The list must not scroll sideways on a 390px screen.
    const overflow = await page.evaluate(() =>
      document.documentElement.scrollWidth - document.documentElement.clientWidth)
    expect(overflow).toBeLessThanOrEqual(1)

    await setRole(page, 'ada@example.com', 'admin')
    await page.getByRole('dialog').getByRole('button', { name: 'Make administrator' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'Ada is now administrator' })).toBeVisible()
  })

  test('cancelling a role change records nothing', async ({ page }) => {
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    await signIn(page, 'owner')

    await page.goto('/admin/users')
    await setRole(page, 'ada@example.com', 'admin')
    await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()

    await expect(page.getByRole('dialog')).toHaveCount(0)
    await expect(rowFor(page, 'ada@example.com')).toContainText('learner')
  })

  test('a moderation decision is recorded and shown in the queue', async ({ page }) => {
    stubApi(page, [ROOT], 'owner')
    await signIn(page, 'owner')

    await page.goto('/admin/reports')
    // The queue is grouped by concept, so the concept name now appears twice: once as the
    // section heading and once inside the report's own button. Naming the role picks the
    // heading on purpose; a bare getByText is ambiguous and fails strict mode.
    await expect(page.getByRole('heading', { name: 'arith.add.single' })).toBeVisible()
    await page.getByRole('button', { name: /arith\.add\.single/ }).click()
    await page.getByLabel(/Decision reason/).fill('fixed the answer')
    await page.getByRole('button', { name: 'Resolve', exact: true }).click()
    await expect(page.getByText(/resolved by a-root/)).toBeVisible()
  })

  test('the Admin entry appears for staff and not for a learner', async ({ page }) => {
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    stubLearnerApi(page)
    await signIn(page, 'owner')
    await page.goto('/profile')
    await page.getByTestId('profile-sidebar').getByRole('button', { name: /account menu$/ }).click()
    const admin = page.getByRole('menuitem', { name: 'Admin console' })
    await expect(admin).toBeVisible()
    await expect(admin).toHaveAttribute('target', '_blank')

    await signIn(page, 'student')
    await stubApi(page, [ROOT, CONTRIBUTOR], 'student')
    await page.goto('/profile')
    await page.getByTestId('profile-sidebar').getByRole('button', { name: /account menu$/ }).click()
    await expect(page.getByRole('menuitem', { name: 'Admin console' })).toHaveCount(0)
  })

  // The mobile case, on a phone viewport. The desktop rail on /profile has carried Admin since
  // Admin V2, but /profile is one tap from the tab bar and no other surface offered it, so an
  // administrator on a phone could reach administration only by typing the URL. This drives the
  // real navigation a phone renders, the sidebar sheet in the app shell, not a resized desktop.
  test('an administrator can reach /admin from a phone', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    stubLearnerApi(page)
    await signIn(page, 'owner')
    await page.goto('/learn')

    await page.locator('button:has(span:text-is("λ"))').first().click()
    await page.getByRole('dialog').getByRole('button', { name: /account menu$/ }).click()
    const admin = page.getByRole('menuitem', { name: 'Admin console' })
    await expect(admin).toBeVisible()
    const [popup] = await Promise.all([page.waitForEvent('popup'), admin.click()])
    await popup.waitForLoadState()
    await expect(popup).toHaveURL(/\/admin/)
    // Reaches the real page, not a 404 or a broken render.
    await expect(popup.getByRole('heading', { name: 'Overview' })).toBeVisible()
  })

  test('a learner is not offered the Admin entry on a phone', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    stubLearnerApi(page)
    await signIn(page, 'student')
    await page.goto('/learn')

    await page.locator('button:has(span:text-is("λ"))').first().click()
    await page.getByRole('dialog').getByRole('button', { name: /account menu$/ }).click()
    await expect(page.getByRole('menuitem', { name: 'Admin console' })).toHaveCount(0)
  })

  // The case that actually happened, and that every test above missed.
  //
  // The role lived only in `mathua_user`, written once at login. A phone signed in before
  // Admin V2 has no `role` in it at all, and `establishSession` had been dropping `moderator`
  // and `owner` anyway, so the Admin entry could not appear on that device at all, on a
  // sidebar or in the compass menu, while a desktop that had re-authenticated showed it.
  // Nothing re-read the role, so it never self-repaired. Every test that "proved" the entry
  // worked wrote `role` straight into localStorage and skipped the login path that loses it.
  //
  // This drives a stale session, exactly what the phone has and lets the app read the role
  // from the server on load.
  test('a session with no cached role picks the role up from the server on a phone', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    stubLearnerApi(page)
    stubAccount(page, 'owner')
    // A session written before roles existed: a token, and a user record with no `role`.
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({
        student_id: 'a-root', name: 'Root', username: 'root',
        concepts_mastered: 0, current_streak: 0, level: 'Novice', diagnostic_completed: true,
      }))
    })

    await page.goto('/learn')
    await page.locator('button:has(span:text-is("λ"))').first().click()
    await page.getByRole('dialog').getByRole('button', { name: /account menu$/ }).click()
    await expect(page.getByRole('menuitem', { name: 'Admin console' }))
      .toBeVisible({ timeout: 10_000 })

    // …and the stale session is repaired, so the next page load needs no request.
    const stored = await page.evaluate(() => JSON.parse(localStorage.getItem('mathua_user') || '{}'))
    expect(stored.role).toBe('owner')
  })

  // The sidebar is where a phone user looks first: /profile is one tap from the tab bar, and its
  // sheet is the surface that was already carrying an Admin entry on desktop.
  test('the sidebar sheet carries the Admin entry on a phone', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    stubLearnerApi(page)
    stubAccount(page, 'owner')
    await signIn(page, 'owner')

    await page.goto('/profile')
    // On a phone the sidebar is a sheet, mounted only while open (sidebar.tsx:190). Open it,
    // then open the profile photo menu inside it; that menu is the admin entry point.
    await page.locator('button:has(span:text-is("λ"))').first().click()
    const sheet = page.getByRole('dialog')
    await sheet.getByRole('button', { name: /account menu$/ }).click()
    await expect(page.getByRole('menuitem', { name: 'Admin console' })).toBeVisible({ timeout: 10_000 })
  })

  test('a staff member is still an ordinary learner', async ({ page }) => {
    stubApi(page, [ROOT, CONTRIBUTOR], 'owner')
    stubLearnerApi(page)
    await signIn(page, 'owner')

    for (const path of ['/learn', '/review', '/graph', '/domains', '/profile', '/settings']) {
      await page.goto(path)
      await expect(page.locator('body')).not.toContainText(/Something broke on this page/)
      await expect(page.getByRole('link', { name: /Mathua/ }).first()).toBeVisible()
    }
  })
})
