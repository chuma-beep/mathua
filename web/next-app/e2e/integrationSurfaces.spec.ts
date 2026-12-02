import { test, expect } from './fixtures'

// The four integration surfaces are dark unless the deployment enables them, so
// each test has to answer `/api/config` itself. These tests cover the states a
// learner actually reaches: the off switch, a populated library, an assistant
// answer with its citation, and one approval decision. They do not exercise the
// provider flow, which needs a registered OAuth client.

const user = { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }

const document = {
  id: 'doc-1',
  name: 'syllabus.md',
  provider: 'fake',
  external_id: 'file-1',
  content_type: 'text/markdown',
  size: 2048,
  sha256: 'a'.repeat(64),
  state: 'library',
  created_at: '2026-11-30T10:00:00Z',
  updated_at: '2026-11-30T10:00:00Z',
}

const extraction = {
  id: 'ex-1',
  document_id: 'doc-1',
  version: 1,
  algorithm: 'mathua-extract/1',
  content_type: 'text/markdown',
  page_count: 2,
  sha256: 'b'.repeat(64),
  created_at: '2026-11-30T10:05:00Z',
  pages: [
    { number: 0, ordinal: 1, heading: 'Week 1', text: 'Limits and continuity.', sha256: 'c'.repeat(64) },
    { number: 0, ordinal: 2, heading: 'Week 2', text: 'Derivatives.', sha256: 'd'.repeat(64) },
  ],
}

const proposal = {
  id: 'p-1',
  kind: 'course_topic.confirm',
  target_type: 'course_topic',
  target_id: 'topic-1',
  summary: 'Confirm "Vector spaces" as a course topic',
  changes: [{ field: 'status', before: 'suggested', after: 'confirmed' }],
  status: 'pending',
  proposed_by: 'agent',
  created_at: '2026-11-30T10:00:00Z',
  expires_at: '2026-12-01T10:00:00Z',
}

async function signedIn(page: import('@playwright/test').Page, config: Record<string, unknown>) {
  await page.addInitScript((value) => {
    localStorage.setItem('mathua_token', 'e2e-token')
    localStorage.setItem('mathua_user', JSON.stringify(value))
  }, user)
  await page.route('**/api/auth/me**', (route) => route.fulfill({ json: user }))
  await page.route('**/api/config**', (route) =>
    route.fulfill({ json: { auth_enabled: true, ai_enabled: false, ...config } }),
  )
}

test.describe('integration surfaces', () => {
  test('the library explains when document storage is off', async ({ page }) => {
    await signedIn(page, { documents_enabled: false })
    await page.goto('/documents')
    await expect(page.getByText('The library is not enabled here.')).toBeVisible()
  })

  test('the library reads a document and shows the versioned page', async ({ page }) => {
    await signedIn(page, { documents_enabled: true, extractions_enabled: true, jobs_enabled: false })
    await page.route('**/api/documents', (route) => route.fulfill({ json: { documents: [document] } }))
    await page.route('**/api/documents/doc-1/extract', (route) =>
      route.fulfill({ status: 201, json: extraction }),
    )

    await page.goto('/documents')
    await expect(page.getByText('syllabus.md')).toBeVisible()
    await expect(page.getByText('Not read yet')).toBeVisible()

    await page.getByRole('button', { name: 'Read the text' }).click()
    await expect(page.getByText('Version 1 · 2 page(s) · mathua-extract/1')).toBeVisible()
    await expect(page.getByText('Limits and continuity.')).toBeVisible()
    await expect(page.getByText('Text read: v1')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Map as a course' })).toBeVisible()
  })

  test('a second course map is refused without touching the first', async ({ page }) => {
    await signedIn(page, { documents_enabled: true, extractions_enabled: true, jobs_enabled: false })
    await page.route('**/api/documents', (route) =>
      route.fulfill({ json: { documents: [{ ...document, extraction_version: 'v1' }] } }),
    )
    await page.route('**/api/course-mapper/import', (route) =>
      route.fulfill({ status: 409, json: { error: 'a course map already exists for this file', map_id: 'm1', no_overwrite: true } }),
    )

    await page.goto('/documents')
    await page.getByRole('button', { name: 'Map as a course' }).click()
    await expect(page.getByText('A course map for syllabus.md already exists. It was left unchanged.')).toBeVisible()
  })

  test('the assistant explains when it is off', async ({ page }) => {
    await signedIn(page, { agent_enabled: false })
    await page.goto('/agent')
    await expect(page.getByText('The assistant is not enabled here.')).toBeVisible()
    await expect(page.getByLabel('Your question')).toHaveCount(0)
  })

  test('the assistant answers with the passage the server chose', async ({ page }) => {
    await signedIn(page, { agent_enabled: true })
    await page.route('**/api/agent/ask', (route) =>
      route.fulfill({
        json: {
          answer: 'Week 1 covers limits.',
          citations: [
            { document_id: 'doc-1', document_name: 'syllabus.md', extraction_version: 1, page: 0, ordinal: 1, heading: 'Week 1', sha256: 'c'.repeat(64) },
          ],
          truncated: false,
          tool_calls: 1,
        },
      }),
    )

    await page.goto('/agent')
    await page.getByLabel('Your question').fill('Which week covers limits?')
    await page.getByRole('button', { name: 'Ask' }).click()
    await expect(page.getByText('Week 1 covers limits.')).toBeVisible()
    await expect(page.getByText(/syllabus\.md/)).toBeVisible()
    await expect(page.getByText(/section 1 · Week 1 · text v1/)).toBeVisible()
  })

  test('an approval applies the change the learner was shown', async ({ page }) => {
    await signedIn(page, { approvals_enabled: true })
    await page.route('**/api/approvals', (route) => route.fulfill({ json: { proposals: [proposal] } }))
    await page.route('**/api/approvals/p-1/approve', (route) =>
      route.fulfill({ json: { proposal: { ...proposal, status: 'approved' } } }),
    )

    await page.goto('/approvals')
    await expect(page.getByText(proposal.summary)).toBeVisible()
    await expect(page.getByText('Proposed by the assistant')).toBeVisible()
    await expect(page.getByText(/status: suggested -> confirmed/)).toBeVisible()

    await page.getByRole('button', { name: 'Approve' }).click()
    await expect(page.getByText('No change is waiting for you.')).toBeVisible()
  })

  test('the assistant cannot reach a write surface it was not given', async ({ page }) => {
    await signedIn(page, { agent_enabled: true })
    const asks: string[] = []
    page.on('request', (request) => asks.push(`${request.method()} ${new URL(request.url()).pathname}`))
    await page.route('**/api/agent/ask', (route) =>
      route.fulfill({
        json: { answer: 'I could not find that in your documents.', citations: [], truncated: false, tool_calls: 0 },
      }),
    )

    await page.goto('/agent')
    await page.getByLabel('Your question').fill('Confirm week 2 for me')
    await page.getByRole('button', { name: 'Ask' }).click()
    await expect(page.getByText('No passage was used for this answer.')).toBeVisible()
    // The page performs one request of its own. Any approval call would mean the
    // assistant was answering by writing, which the server must never allow.
    expect(asks.filter((line) => line.includes('/api/approvals'))).toHaveLength(0)
  })

  test('connected apps explain when no provider is configured', async ({ page }) => {
    await signedIn(page, { integrations_enabled: false })
    await page.goto('/settings/integrations')
    await expect(page.getByText('Connections are not enabled here.')).toBeVisible()
  })

  test('a classroom connection lists classes and titles without a file import', async ({ page }) => {
    await signedIn(page, { integrations_enabled: true })
    await page.route('**/api/integrations', (route) =>
      route.fulfill({
        json: {
          enabled: true,
          paused: false,
          providers: [
            {
              name: 'classroom',
              label: 'Google Classroom',
              scopes: ['https://www.googleapis.com/auth/classroom.courses.readonly'],
              kind: 'courses',
              configured: true,
            },
          ],
          connections: [
            {
              provider: 'classroom',
              external_account_id: 'acct-c',
              scopes: ['https://www.googleapis.com/auth/classroom.courses.readonly'],
              updated_at: '2026-11-30T10:00:00Z',
            },
          ],
        },
      }),
    )
    await page.route('**/api/integrations/classroom/courses**', (route) =>
      route.fulfill({
        json: {
          courses: [{ id: '123', name: 'Algebra I', section: 'Period 2', state: 'ACTIVE' }],
          next_page_token: '',
        },
      }),
    )
    await page.route('**/api/integrations/classroom/coursework**', (route) =>
      route.fulfill({
        json: {
          coursework: [
            { id: '555', course_id: '123', title: 'Week 1 problem set', work_type: 'ASSIGNMENT', due_date: '2026-09-14' },
          ],
          next_page_token: '',
        },
      }),
    )

    await page.goto('/settings/integrations')
    await expect(page.getByRole('button', { name: 'Browse files' })).toHaveCount(0)
    await page.getByRole('button', { name: 'Browse classes' }).click()
    await page.getByRole('button', { name: /Algebra I/ }).click()
    await expect(page.getByText('Week 1 problem set')).toBeVisible()
    await expect(page.getByText(/Assignment . due 2026-09-14/)).toBeVisible()
    await expect(page.getByRole('button', { name: /Import/ })).toHaveCount(0)
  })
})
