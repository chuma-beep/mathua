import { test, expect } from './fixtures'

const field = (value: string) => ({ value, status: 'explicit', source: 'page 1' })
const meta = {
  institution: field('Example University'), department: field('Mathematics'), course_code: field('MATH 201'),
  title: field('Linear Algebra'), description: field('A first course.'), semester: field('Fall 2026'),
  exam_date: field('2026-12-15'), objectives: [], assessment: [], textbooks: [], references: [], daily_minutes: 30,
}
const map = {
  id: 'm1', document_id: 'd1', meta, status: 'confirmed', daily_minutes: 30,
  created_at: '2026-11-28T00:00:00Z', updated_at: '2026-11-28T00:00:00Z', confirmed_at: '2026-11-28T00:00:00Z',
  topics: [
    { id: 't1', original_name: 'Vector spaces', name: 'Vector spaces', source_location: 'page 1', parent: 'Linear algebra', level: 1, concept_id: 'linalg.space.axioms', concept_label: 'Vector space axioms', confidence: 'high', rationale: 'The syllabus names vector spaces.', status: 'confirmed', student_confirmed: true },
  ],
}

const graphNodes = [
  { id: 'linalg.space.axioms', label: 'Vector space axioms', domain: 'linear_algebra', prerequisites: ['linalg.vector'] },
  { id: 'linalg.vector', label: 'Vector addition', domain: 'linear_algebra', prerequisites: [] },
  { id: 'calc.deriv.concept', label: 'Derivative', domain: 'calculus', prerequisites: [] },
]

function localISO(offset = 0): string {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const item = (id: string, title: string, extra: Record<string, unknown> = {}) => ({
  id, plan_id: 'p1', concept_id: id, title, kind: 'learn', prerequisite_status: 'met', mastery_status: 'UNSEEN',
  minutes: 25, target_date: localISO(0), position: 1, href: `/learn?concept=${id}`, ...extra,
})

function planFixture() {
  return {
    id: 'p1', map_id: 'm1', revision: 1, exam_date: '2026-12-15', daily_minutes: 30,
    items: [
      item('today', 'Today concept'),
      item('overdue', 'Overdue concept', { target_date: localISO(-1) }),
      item('upcoming', 'Upcoming concept', { target_date: localISO(1) }),
      item('review', 'Review concept', { kind: 'review', target_date: localISO(0) }),
      item('blocked', 'Blocked concept', { prerequisite_status: 'missing_prerequisites', target_date: '' }),
      item('unscheduled', 'Unscheduled concept', { target_date: '' }),
      item('done', 'Completed concept', { completed_at: '2026-11-28T00:00:00Z' }),
    ],
    summary: { total_items: 7, completed_items: 1, learn_items: 4, practice_items: 0, review_items: 1, blocked_items: 1, unscheduled_items: 1, in_progress_items: 0, estimated_minutes: 100 },
    feasibility: { status: 'infeasible', reason: 'The workload does not fit before the exam.', available_study_days: 1, capacity_minutes: 30, required_minutes: 100, scheduled_minutes: 25, unscheduled_minutes: 75, warnings: ['oversized_items_split'] },
    idempotency_key: 'browser-key', created_at: '2026-11-28T00:00:00Z', updated_at: '2026-11-28T00:00:00Z',
  }
}
const dashboard = {
  map, plan: planFixture(),
  readiness: { level: 'insufficient_evidence', coverage_percent: 100, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: 'No mastery evidence yet.', evidence_sufficient: false },
  unmatched: [], weak_prerequisites: [], due_reviews: 1,
}

const freeCaps = ['core_learning', 'diagnostic', 'practice', 'mastery', 'review', 'quiz', 'history']
const premiumCaps = [...freeCaps, 'course_mapper']

test.describe('Course Mapper browser workflow', () => {
  test.use({ viewport: { width: 320, height: 568 } })

  test('free account sees the Plus explanation without a price', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
    })
    await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'free', status: 'active', premium: false, capabilities: freeCaps } }))
    await page.goto('/course-mapper')
    await expect(page.getByText('Course Mapper is a Mathua Plus capability.')).toBeVisible()
    await expect(page.getByText(/price|checkout|free trial/i)).toHaveCount(0)
    await expect(page.locator('input[type=file]')).toHaveCount(0)
  })

  test('guest sees the sign-in surface', async ({ page }) => {
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'free', status: 'unknown', premium: false, capabilities: freeCaps } }))
    await page.goto('/course-mapper')
    await expect(page.getByText(/sign in/i).first()).toBeVisible()
  })

  test('draft map opens on the graph with a current lesson and no review gate', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
    })
    await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'premium', status: 'active', premium: true, capabilities: premiumCaps } }))
    await page.route('**/api/course-mapper', (route) => route.fulfill({ json: { documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'draft', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } } }))
    const draft = {
      ...map,
      status: 'draft',
      confirmed_at: undefined,
      warnings: ['no structured assessment table was found'],
      diagnostics: ['format=application/pdf'],
      needs_ocr: false,
      meta: { ...meta, instructor: field('Dr. Grace Hopper') },
      topics: [
        { id: 't1', original_name: 'Derivatives', name: 'Derivatives', source_location: 'page 1', parent: 'Calculus', level: 2, concept_id: 'calc.deriv.concept', concept_label: 'Derivative', confidence: 'low', rationale: 'The topic is broad, so this is only a suggestion.', status: 'suggested', student_confirmed: false },
        { id: 't2', original_name: 'Topology', name: 'Topology', source_location: 'page 1', confidence: 'unmatched', rationale: 'No canonical concept matches this broad subject.', status: 'unmatched', student_confirmed: false, supporting: ['linalg.space.axioms'] },
        { id: 't3', original_name: 'Vector spaces', name: 'Vector spaces', source_location: 'page 1', parent: 'Linear algebra', level: 2, concept_id: 'linalg.space.axioms', concept_label: 'Vector space axioms', confidence: 'high', rationale: 'The syllabus names vector spaces.', status: 'confirmed', student_confirmed: true },
      ],
    }
    await page.route('**/api/course-mapper/maps/m1**', (route) => route.fulfill({ json: draft }))
    await page.route('**/api/course-mapper/maps/m1/dashboard**', (route) => route.fulfill({ json: { ...dashboard, map: draft, plan: undefined } }))
    await page.route('**/api/course-mapper/maps/m1/suggest', (route) => route.fulfill({
      json: {
        used_ai: true,
        suggestions: [{ concept_id: 'linalg.space.axioms', concept_label: 'Vector space axioms', reason: 'The line names the same structure as this concept.' }],
      },
    }))
    await page.route('**/api/graph**', (route) => route.fulfill({ json: { nodes: graphNodes, count: graphNodes.length } }))
    await page.route('**/api/lesson/**/kps**', (route) => route.fulfill({ json: { kps: [] } }))

    await page.goto('/course-mapper')
    await expect(page.getByRole('heading', { name: 'Course', exact: true })).toBeVisible()
    await expect(page.getByText('First time here')).toBeVisible()
    await page.getByRole('button', { name: 'Got it', exact: true }).click()
    await expect(page.getByText('First time here')).toHaveCount(0)
    await expect(page.getByText('Your goal')).toBeVisible()
    await expect(page.getByText('Study next').first()).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Course units' })).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Course knowledge graph' })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Course knowledge graph' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Start lesson', exact: true })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Choose another node', exact: true })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Start lesson', exact: true })).toBeVisible()
    await expect(page.getByText('Derivative').first()).toBeVisible()
    await expect(page.getByText('Not placed (1)')).toBeVisible()
    await expect(page.getByText('Vector addition')).toBeVisible()
    await expect(page.locator('[data-context="true"]').filter({ hasText: 'Vector addition' })).toHaveCount(1)
    await page.getByRole('button', { name: 'Hide prerequisites', exact: true }).click()
    await expect(page.getByText('Vector addition')).toHaveCount(0)
    await page.getByRole('button', { name: 'Show prerequisites', exact: true }).click()
    await expect(page.getByText('Vector addition')).toBeVisible()
    await expect(page.getByPlaceholder('Search by concept name or topic')).toHaveCount(0)

    await page.getByText('Not placed (1)').click()
    await expect(page.getByText('We could not match this line to a concept.')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Use Vector space axioms', exact: true })).toBeVisible()
    await page.getByRole('button', { name: 'Ask AI for a better match', exact: true }).click()
    await expect(page.getByText('AI suggestions')).toBeVisible()
    await expect(page.getByText('The line names the same structure as this concept.')).toBeVisible()

    await page.getByRole('button', { name: 'Fix syllabus', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Fix syllabus details' })).toBeVisible()
    await expect(page.getByText('What the extraction could not do')).toBeVisible()
    await expect(page.getByText('no structured assessment table was found')).toBeVisible()
    await expect(page.getByText('Check this mapping')).toBeVisible()
    await expect(page.getByText('Under Calculus')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Use confident matches', exact: true })).toBeEnabled()
    await expect(page.getByRole('button', { name: 'Confirm mapping', exact: true })).toBeVisible()
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(1)
  })

  test('Find my level confirms confident mappings and starts without a review gate', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
    })
    await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'premium', status: 'active', premium: true, capabilities: premiumCaps } }))
    await page.route('**/api/course-mapper', (route) => route.fulfill({ json: { documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'draft', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } } }))
    const draft = {
      ...map,
      status: 'draft',
      confirmed_at: undefined,
      topics: [{ ...map.topics[0], confidence: 'low', status: 'suggested', student_confirmed: false }],
    }
    await page.route('**/api/course-mapper/maps/m1**', (route) => route.fulfill({ json: draft }))
    await page.route('**/api/course-mapper/maps/m1/dashboard**', (route) => route.fulfill({ json: { ...dashboard, map: draft, plan: undefined } }))
    await page.route('**/api/course-mapper/maps/m1/suggest', (route) => route.fulfill({
      json: {
        used_ai: true,
        suggestions: [{ concept_id: 'linalg.space.axioms', concept_label: 'Vector space axioms', reason: 'The line names the same structure as this concept.' }],
      },
    }))
    await page.route('**/api/graph**', (route) => route.fulfill({ json: { nodes: graphNodes, count: graphNodes.length } }))
    let confirmed = false
    await page.route('**/api/course-mapper/maps/m1/confirm', (route) => {
      confirmed = true
      return route.fulfill({ json: { ...draft, status: 'confirmed', confirmed_at: '2026-11-28T00:00:00Z' } })
    })
    await page.route('**/api/course-mapper/maps/m1/diagnostic', (route) => route.fulfill({
      json: {
        session_id: 'session-1',
        map_id: 'm1',
        concept_id: 'linalg.space.axioms',
        concept_name: 'Vector space axioms',
        question: 'Which axiom fails for the empty set?',
        grading_type: 'text',
        progress: { answered: 0, estimated_total: 5, min_total: 5, max_total: 10, cover_done: 0, cover_size: 3, done: false },
      },
    }))

    await page.goto('/course-mapper')
    await page.getByRole('button', { name: 'Not sure? Find my level', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Placement check' })).toBeVisible()
    await expect(page.getByText('Which axiom fails for the empty set?')).toBeVisible()
    expect(confirmed).toBe(true)
  })

  test('clicking a course opens the graph workspace, not the same list', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
    })
    await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'premium', status: 'active', premium: true, capabilities: premiumCaps } }))
    await page.route('**/api/course-mapper', (route) => route.fulfill({ json: { documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'confirmed', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } } }))
    await page.route('**/api/course-mapper/maps/m1**', (route) => route.fulfill({ json: map }))
    await page.route('**/api/course-mapper/maps/m1/dashboard**', (route) => route.fulfill({ json: dashboard }))
    await page.route('**/api/graph**', (route) => route.fulfill({ json: { nodes: graphNodes, count: graphNodes.length } }))

    await page.goto('/course-mapper')
    await expect(page.getByRole('heading', { name: 'Course', exact: true })).toBeVisible()
    await page.getByRole('button', { name: 'Courses', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Your courses' }).first()).toBeVisible()
    await page.getByRole('button', { name: /s\.pdf/, exact: false }).click()
    await expect(page.getByRole('heading', { name: 'Course', exact: true })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Course knowledge graph' })).toBeVisible()
    await expect(page.getByText('linalg.space.axioms')).toHaveCount(0)
    await page.getByText('Vector space axioms').first().click()
    await expect(page.getByText('Selected concept')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Learn here →' })).toBeVisible()
    await page.getByRole('button', { name: 'Learn here →' }).click()
    await expect(page.getByTestId('course-lesson-panel')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Close lesson' })).toBeVisible()
    await page.getByRole('button', { name: 'Close lesson' }).click()
    await expect(page.getByText('linalg.space.axioms')).toHaveCount(0)
  })

  // Extraction itself is covered by the Go fixture tests. This exercises the
  // browser path for both accepted formats: the file input, the multipart
  // upload and the move into review with the extraction notes visible.
  for (const format of [
    { label: 'PDF', name: 'syllabus.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n') },
    { label: 'DOCX', name: 'syllabus.docx', mimeType: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document', buffer: Buffer.from([0x50, 0x4b, 0x03, 0x04]) },
  ]) {
    test(`uploads a ${format.label}, opens the graph and leaves review optional`, async ({ page }) => {
      await page.addInitScript(() => {
        localStorage.setItem('mathua_token', 'e2e-token')
        localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
      })
      await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
      await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'premium', status: 'active', premium: true, capabilities: premiumCaps } }))
      await page.route('**/api/course-mapper', (route) => route.fulfill({ json: { documents: [], maps: [], limits: { max_bytes: 25 << 20, max_pages: 500 } } }))
      const uploadedMap = {
        ...map,
        status: 'draft',
        confirmed_at: undefined,
        warnings: ['no structured assessment table was found'],
        diagnostics: ['format=' + format.mimeType],
        needs_ocr: false,
        topics: [
          { id: 't1', original_name: 'Vector spaces', name: 'Vector spaces', source_location: 'page 1', concept_id: 'linalg.space.axioms', concept_label: 'Vector space axioms', confidence: 'high', rationale: 'The phrase names the canonical concept.', status: 'suggested', student_confirmed: false },
        ],
      }
      let uploadBody = ''
      await page.route('**/api/course-mapper/documents', async (route) => {
        uploadBody = route.request().postDataBuffer()?.toString('latin1') ?? ''
        await route.fulfill({
          json: {
            document: { id: 'd1', filename: format.name, content_type: format.mimeType, size_bytes: format.buffer.length, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' },
            map: uploadedMap,
          },
        })
      })
      await page.route('**/api/course-mapper/maps/m1/dashboard**', (route) => route.fulfill({ json: { ...dashboard, map: uploadedMap, plan: undefined } }))
      let goalBody = ''
      await page.route('**/api/course-mapper/maps/m1', (route) => {
        if (route.request().method() === 'PUT') goalBody = route.request().postData() ?? ''
        return route.fulfill({ json: uploadedMap })
      })
      await page.route('**/api/graph**', (route) => route.fulfill({ json: { nodes: graphNodes, count: graphNodes.length } }))
      await page.route('**/api/lesson/**/kps**', (route) => route.fulfill({ json: { kps: [] } }))

      await page.goto('/course-mapper')
      await page.locator('input[type=file]').setInputFiles({ name: format.name, mimeType: format.mimeType, buffer: format.buffer })
      await page.getByLabel('Exam date (optional)').fill('2026-12-18')
      await page.getByLabel('Minutes per day').fill('45')
      await page.getByRole('button', { name: 'Upload and extract' }).click()

      await expect(page.getByRole('heading', { name: 'Course', exact: true })).toBeVisible()
      await expect(page.getByRole('region', { name: 'Course knowledge graph' })).toBeVisible()
      await expect(page.getByRole('button', { name: 'Start lesson', exact: true })).toBeVisible()
      await expect(page.getByRole('button', { name: 'Choose another node', exact: true })).toBeVisible()
      await expect(page.getByText('Vector space axioms').first()).toBeVisible()
      await page.getByRole('button', { name: 'Fix syllabus', exact: true }).click()
      await expect(page.getByRole('heading', { name: 'Fix syllabus details' })).toBeVisible()
      await expect(page.getByText('What the extraction could not do')).toBeVisible()
      await expect(page.getByRole('textbox', { name: 'Topic', exact: true })).toHaveValue('Vector spaces')
      expect(uploadBody).toContain(format.name)
      expect(goalBody).toContain('2026-12-18')
      expect(goalBody).toContain('"daily_minutes":45')
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
      expect(overflow).toBeLessThanOrEqual(1)
    })
  }

  test('entitled learner sees all categories, no overflow, and focus moves with the stage', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
    })
    await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'premium', status: 'active', premium: true, capabilities: premiumCaps } }))
    await page.route('**/api/course-mapper', (route) => route.fulfill({ json: { documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'confirmed', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } } }))
    await page.route('**/api/course-mapper/maps/m1**', (route) => route.fulfill({ json: map }))
    await page.route('**/api/course-mapper/maps/m1/dashboard**', (route) => route.fulfill({ json: dashboard }))
    await page.route('**/api/graph**', (route) => route.fulfill({ json: { nodes: graphNodes, count: graphNodes.length } }))

    await page.goto('/course-mapper')
    await expect(page.getByRole('heading', { name: 'Course', exact: true })).toBeVisible()
    await expect(page.getByText('Vector space axioms').first()).toBeVisible()
    await page.getByRole('button', { name: 'Plan & progress', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Progress', exact: true })).toBeVisible()
    for (const heading of ['Today', 'Overdue', 'Upcoming', 'Due review', 'Blocked', 'Unscheduled', 'Completed']) {
      await expect(page.getByRole('heading', { name: new RegExp('^' + heading) })).toBeVisible()
    }
    for (const title of ['Today concept', 'Overdue concept', 'Upcoming concept', 'Review concept', 'Blocked concept', 'Unscheduled concept', 'Completed concept']) {
      await expect(page.getByText(title)).toBeVisible()
    }
    await expect(page.getByText('The workload does not fit before the exam.')).toBeVisible()
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(1)

    await page.getByRole('button', { name: 'Fix syllabus', exact: true }).first().click()
    const focused = page.locator(':focus')
    await expect(focused).toHaveJSProperty('tagName', 'H2')
    await expect(focused).toHaveText('Fix syllabus')
  })

  test('the fix syllabus drawer scrolls through a long topic list on a phone', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 700 })
    await page.addInitScript(() => {
      localStorage.setItem('mathua_token', 'e2e-token')
      localStorage.setItem('mathua_user', JSON.stringify({ student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true }))
    })
    await page.route('**/api/auth/me**', (route) => route.fulfill({ json: { student_id: 's1', name: 'Ada', username: 'ada', role: 'student', diagnostic_completed: true } }))
    await page.route('**/api/entitlements**', (route) => route.fulfill({ json: { plan: 'premium', status: 'active', premium: true, capabilities: premiumCaps } }))
    await page.route('**/api/course-mapper', (route) => route.fulfill({ json: { documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'draft', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } } }))
    const tall = {
      ...map,
      status: 'draft',
      confirmed_at: undefined,
      topics: Array.from({ length: 30 }, (_, index) => ({
        ...map.topics[0],
        id: `t${index}`,
        original_name: `Long topic ${index + 1}`,
        name: `Long topic ${index + 1}`,
      })),
    }
    await page.route('**/api/course-mapper/maps/m1**', (route) => route.fulfill({ json: tall }))
    await page.route('**/api/course-mapper/maps/m1/dashboard**', (route) => route.fulfill({ json: { ...dashboard, map: tall, plan: undefined } }))
    await page.route('**/api/graph**', (route) => route.fulfill({ json: { nodes: graphNodes, count: graphNodes.length } }))
    await page.route('**/api/lesson/**/kps**', (route) => route.fulfill({ json: { kps: [] } }))

    await page.goto('/course-mapper')
    await page.getByRole('button', { name: 'Fix syllabus', exact: true }).first().click()
    const drawer = page.getByRole('dialog', { name: 'Fix syllabus' })
    await expect(drawer).toBeVisible()
    const metrics = await drawer.evaluate((el) => ({ scrollHeight: el.scrollHeight, clientHeight: el.clientHeight }))
    expect(metrics.scrollHeight).toBeGreaterThan(metrics.clientHeight)
    await drawer.evaluate((el) => { el.scrollTop = el.scrollHeight })
    expect(await drawer.evaluate((el) => el.scrollTop)).toBeGreaterThan(0)
  })

  test('the help page explains the learner flow', async ({ page }) => {
    await page.goto('/course-mapper/help')
    await expect(page.getByRole('heading', { name: 'How to use your course' })).toBeVisible()
    await expect(page.getByText('Step 1')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Start, continue or review' })).toBeVisible()
    await expect(page.getByText('It does not invent a canonical concept. Not placed lines stay out of the course.')).toBeVisible()
  })
})
