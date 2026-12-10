import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CourseMapperPage from '../app/course-mapper/page'

const api = vi.hoisted(() => ({
  getEntitlements: vi.fn(),
  listCourseMapper: vi.fn(),
  getCourseMap: vi.fn(),
  getCourseMapperDashboard: vi.fn(),
  getGraph: vi.fn(),
  uploadCourseDocument: vi.fn(),
  updateCourseMap: vi.fn(),
  confirmCourseMap: vi.fn(),
  deleteCourseDocument: vi.fn(),
  startCourseMapperDiagnostic: vi.fn(),
  buildCourseMapperPlan: vi.fn(),
  getCourseMapperPlan: vi.fn(),
  getLessonKPs: vi.fn(),
  submitGoalAnswer: vi.fn(),
  suggestCourseTopic: vi.fn(),
}))

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, ...api }
})

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true, user: { student_id: 's1', name: 'Ada' } }),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <footer /> }))
vi.mock('../components/SectionHeader', () => ({
  default: ({ label, title }: { label: string; title: string }) => (
    <header>
      <p>{label}</p>
      <h1>{title}</h1>
    </header>
  ),
}))
vi.mock('../components/Loading', () => ({
  default: ({ label }: { label: string }) => <div role="status">{label}</div>,
}))
vi.mock('../components/math/MathInput', () => ({
  MathAnswerInput: () => <input aria-label="answer" />,
}))
vi.mock('../components/proof/ProofInput', () => ({
  default: () => <div />,
  proofInitialOrder: () => [],
  proofAnswerForOrder: () => '',
}))
vi.mock('next/link', () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

beforeEach(() => {
  window.localStorage.clear()
  vi.clearAllMocks()
  api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
  api.getGraph.mockResolvedValue({ nodes: [], count: 0 })
})

describe('Course Mapper page', () => {
  it('explains the Plus capability when the plan does not include it', async () => {
    api.getEntitlements.mockResolvedValue({
      plan: 'free',
      status: 'active',
      premium: false,
      capabilities: ['core_learning', 'practice'],
    })
    render(<CourseMapperPage />)
    expect(await screen.findByText('Course Mapper is a Mathua Plus capability.')).toBeTruthy()
    expect(screen.getByText('Continue learning')).toBeTruthy()
    expect(api.listCourseMapper).not.toHaveBeenCalled()
  })

  it('shows the private upload surface to an entitled learner', async () => {
    api.getEntitlements.mockResolvedValue({
      plan: 'premium',
      status: 'active',
      premium: true,
      capabilities: ['core_learning', 'course_mapper'],
    })
    render(<CourseMapperPage />)
    expect(await screen.findByText('Add a course outline')).toBeTruthy()
    expect(screen.getByLabelText('Course document')).toBeTruthy()
    expect(api.listCourseMapper).toHaveBeenCalled()
  })
})


function localISO(offset = 0): string {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const courseField = (value: string) => ({ value, status: 'explicit' as const, source: 'page 1' })
const courseMeta = {
  institution: courseField('Example University'),
  department: courseField('Mathematics'),
  course_code: courseField('MATH 201'),
  title: courseField('Linear Algebra'),
  description: courseField('A first course.'),
  semester: courseField('Fall 2026'),
  exam_date: courseField('2026-12-15'),
  objectives: [],
  assessment: [],
  textbooks: [],
  references: [],
  daily_minutes: 30,
}
const confirmedMap = {
  id: 'm1', document_id: 'd1', meta: courseMeta, topics: [], status: 'confirmed', daily_minutes: 30,
  created_at: '2026-11-28T00:00:00Z', updated_at: '2026-11-28T00:00:00Z', confirmed_at: '2026-11-28T00:00:00Z',
}
const item = (id: string, title: string, overrides: Record<string, unknown> = {}) => ({
  id, plan_id: 'p1', concept_id: id, title, kind: 'learn' as const, prerequisite_status: 'met', mastery_status: 'UNSEEN',
  minutes: 25, target_date: localISO(0), position: 1, href: `/learn?concept=${id}`, ...overrides,
})
const planFixture = {
  id: 'p1', map_id: 'm1', revision: 1, exam_date: '2026-12-15', daily_minutes: 30,
  items: [
    item('today', 'Today concept', { part: 1, parts: 2 }),
    item('overdue', 'Overdue concept', { target_date: localISO(-1) }),
    item('upcoming', 'Upcoming concept', { target_date: localISO(1) }),
    item('review', 'Review concept', { kind: 'review', target_date: localISO(0) }),
    item('blocked', 'Blocked concept', { prerequisite_status: 'missing_prerequisites', target_date: '', unscheduled_reason: 'blocked_prerequisites' }),
    item('unscheduled', 'Unscheduled concept', { target_date: '', unscheduled_reason: 'deadline_capacity' }),
    item('done', 'Completed concept', { completed_at: '2026-11-28T00:00:00Z' }),
  ],
  summary: { total_items: 7, completed_items: 1, learn_items: 4, practice_items: 0, review_items: 1, blocked_items: 1, unscheduled_items: 1, in_progress_items: 0, estimated_minutes: 100 },
  feasibility: { status: 'feasible_with_warnings', reason: 'The work fits, but some topics still have unmet prerequisites.', available_study_days: 17, capacity_minutes: 510, required_minutes: 100, scheduled_minutes: 75, unscheduled_minutes: 25, warnings: ['oversized_items_split'] },
  idempotency_key: 'key-1', created_at: '2026-11-28T00:00:00Z', updated_at: '2026-11-28T00:00:00Z',
}
const dashboardFixture = {
  map: confirmedMap, plan: planFixture,
  readiness: { level: 'insufficient_evidence', coverage_percent: 100, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: 'No mastery evidence yet.', evidence_sufficient: false },
  unmatched: [], weak_prerequisites: [], due_reviews: 1,
  diagnostic: { completed_at: '2026-11-28T00:00:00Z', report: {} },
}

describe('Course Mapper dashboard categories', () => {
  beforeEach(() => {
    window.history.replaceState({}, '', '/course-mapper?map=m1')
    api.getEntitlements.mockResolvedValue({ plan: 'premium', status: 'active', premium: true, capabilities: ['core_learning', 'course_mapper'] })
    api.listCourseMapper.mockResolvedValue({ documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'confirmed', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } })
    api.getCourseMap.mockResolvedValue(confirmedMap)
    api.getCourseMapperDashboard.mockResolvedValue(dashboardFixture)
  })

  it('renders every plan category once and keeps completed work out of active buckets', async () => {
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Plan & progress' }))
    expect(await screen.findByText('Today concept')).toBeTruthy()
    for (const title of ['Overdue concept', 'Upcoming concept', 'Review concept', 'Blocked concept', 'Unscheduled concept', 'Completed concept']) {
      expect(screen.getByText(title)).toBeTruthy()
    }
    for (const heading of ['Today', 'Overdue', 'Upcoming', 'Due review', 'Blocked', 'Unscheduled', 'Completed']) {
      expect(screen.getByRole('heading', { name: new RegExp('^' + heading) })).toBeTruthy()
    }
    expect(screen.getAllByText('Completed concept')).toHaveLength(1)
    expect(screen.getByText('The work fits, but some topics still have unmet prerequisites.')).toBeTruthy()
    expect(screen.getByText(/Its result is stored with this course map/)).toBeTruthy()
    expect(screen.getByText(/part 1\/2/i)).toBeTruthy()
    expect(screen.getByText(/deadline capacity/i)).toBeTruthy()
    await waitFor(() => expect(document.activeElement?.getAttribute('tabindex')).toBe('-1'))
  })

  it('lets the learner show plan and progress together or separately', async () => {
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Plan & progress' }))
    expect((await screen.findAllByRole('heading', { name: 'Progress' })).length).toBeGreaterThan(0)
    fireEvent.click(screen.getByRole('checkbox', { name: /Show progress here/ }))
    const progressBtns = await screen.findAllByRole('button', { name: 'Progress' })
    expect(progressBtns.length).toBeGreaterThan(0)
    expect(screen.getAllByRole('button', { name: 'Plan' }).length).toBeGreaterThan(0)
    fireEvent.click(progressBtns[0])
    expect((await screen.findAllByRole('heading', { name: 'Progress' })).length).toBeGreaterThan(0)
  })

  it('uses a date control and reuses a retry key but rotates it for Replan', async () => {
    api.buildCourseMapperPlan.mockResolvedValue(planFixture)
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Plan & progress' }))
    expect(await screen.findByText('Today concept')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Replan' }))
    await waitFor(() => expect(api.buildCourseMapperPlan).toHaveBeenCalled())
    const firstKey = api.buildCourseMapperPlan.mock.calls[0][1].idempotency_key
    expect(firstKey).toBeTruthy()
    fireEvent.click(await screen.findByRole('button', { name: 'Plan & progress' }))
    await screen.findByText('Today concept')
    fireEvent.click(screen.getByRole('button', { name: 'Replan' }))
    await waitFor(() => expect(api.buildCourseMapperPlan).toHaveBeenCalledTimes(2))
    const secondKey = api.buildCourseMapperPlan.mock.calls[1][1].idempotency_key
    expect(secondKey).toBeTruthy()
    expect(secondKey).not.toBe(firstKey)

  })

  it('uses a native date control for the exam date', async () => {
    api.getCourseMap.mockResolvedValue({ ...confirmedMap, status: 'draft' })
    api.getCourseMapperDashboard.mockResolvedValue({ ...dashboardFixture, plan: undefined })
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Fix syllabus' }))
    const exam = await screen.findByDisplayValue('2026-12-15')
    expect((exam as HTMLInputElement).type).toBe('date')
    expect((exam as HTMLInputElement).value).toBe('2026-12-15')
  })
})

describe('Course Mapper extraction provenance and low-confidence mappings', () => {
  const draftMap = {
    ...confirmedMap,
    status: 'draft',
    confirmed_at: undefined,
    warnings: ['no structured assessment table was found'],
    diagnostics: ['format=application/pdf', 'topics=1'],
    needs_ocr: false,
    meta: {
      ...courseMeta,
      instructor: courseField('Dr. Grace Hopper'),
      assessment_items: [
        { name: 'Homework', weight: '20%', status: 'explicit' as const, source: 'page 1' },
        { name: 'Final exam', weight: '50%', date: '2026-12-15', status: 'explicit' as const, source: 'page 1' },
      ],
      prerequisites: [courseField('MATH 1A')],
      schedule: [{ week: '1', topic: 'Vector spaces', source: 'page 1' }],
    },
    topics: [
      {
        id: 't1', original_name: 'Derivatives', name: 'Derivatives', source_location: 'page 1',
        parent: 'Calculus', level: 2, concept_id: 'calc.deriv.concept', concept_label: 'Derivative',
        confidence: 'low' as const, rationale: 'The topic is broad, so this is only a suggestion.',
        status: 'suggested' as const, student_confirmed: false,
      },
      {
        id: 't2', original_name: 'Topology', name: 'Topology', source_location: 'page 1',
        confidence: 'unmatched' as const, rationale: 'No canonical concept matches this broad subject.',
        status: 'unmatched' as const, student_confirmed: false,
        supporting: ['linalg.space.axioms'],
      },
    ],
  }

  beforeEach(() => {
    window.history.replaceState({}, '', '/course-mapper?map=m1')
    api.getEntitlements.mockResolvedValue({ plan: 'premium', status: 'active', premium: true, capabilities: ['core_learning', 'course_mapper'] })
    api.listCourseMapper.mockResolvedValue({ documents: [{ id: 'd1', filename: 's.pdf', content_type: 'application/pdf', size_bytes: 10, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }], maps: [{ id: 'm1', document_id: 'd1', status: 'draft', daily_minutes: 30, created_at: '', updated_at: '' }], limits: { max_bytes: 25 << 20, max_pages: 500 } })
    api.getCourseMap.mockResolvedValue(draftMap)
    api.getCourseMapperDashboard.mockResolvedValue({ ...dashboardFixture, plan: undefined })
    api.getLessonKPs.mockResolvedValue({ kps: [] })
    api.getGraph.mockResolvedValue({ nodes: [{ id: 'linalg.space.axioms', label: 'Vector space axioms', domain: 'linear_algebra', prerequisites: [] }], count: 1 })
  })

  it('shows what the extraction could not do and the metadata it found', async () => {
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Fix syllabus' }))
    expect(await screen.findByText('What the extraction could not do')).toBeTruthy()
    expect(screen.getByText('no structured assessment table was found')).toBeTruthy()
    expect(screen.getByText('format=application/pdf')).toBeTruthy()
    expect(screen.getByText('Instructor')).toBeTruthy()
    expect(screen.getByText('Assessment weights and dates')).toBeTruthy()
    expect(screen.getByText('Homework')).toBeTruthy()
    expect(screen.getByText('Final exam')).toBeTruthy()
    expect(screen.getByText('MATH 1A')).toBeTruthy()
    expect(screen.getByText(/Week 1/)).toBeTruthy()
  })

  it('starts the diagnostic from the start card without opening syllabus review', async () => {
    api.confirmCourseMap.mockResolvedValue({ ...draftMap, status: 'confirmed' })
    api.startCourseMapperDiagnostic.mockResolvedValue({
      session_id: 'session-1',
      map_id: 'm1',
      concept_id: 'calc.deriv.concept',
      concept_name: 'Derivative',
      question: 'What is the derivative of x squared?',
      grading_type: 'text',
      progress: { answered: 0, estimated_total: 5, min_total: 5, max_total: 10, cover_done: 0, cover_size: 3, done: false },
    })
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Not sure? Find my level' }))
    await waitFor(() => expect(api.confirmCourseMap).toHaveBeenCalledWith('m1'))
    expect(api.startCourseMapperDiagnostic).toHaveBeenCalledWith('m1')
    expect(await screen.findByRole('heading', { name: 'Placement check' })).toBeTruthy()
    expect(await screen.findByText('What is the derivative of x squared?')).toBeTruthy()
  })

  it('shows a study-next entry and course units from the syllabus hierarchy', async () => {
    render(<CourseMapperPage />)
    expect((await screen.findAllByText('Study next')).length).toBeGreaterThan(0)
    expect(screen.getByText('Course units')).toBeTruthy()
    expect(screen.getByText('1 unit from the syllabus')).toBeTruthy()
    expect(screen.getAllByText('Calculus').length).toBeGreaterThan(0)
  })

  it('shows not-placed lines as a plain card with suggestions', async () => {
    render(<CourseMapperPage />)
    const summary = await screen.findByText('Not placed (1)')
    fireEvent.click(summary)
    expect(await screen.findByText('We could not match this line to a concept.')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Use Vector space axioms' })).toBeTruthy()
    expect(screen.queryByText('Unmatched (1)')).toBeNull()
  })

  it('turns not-placed suggestions into one-click mappings', async () => {
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Fix syllabus' }))
    expect(await screen.findByText('Suggested concepts')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Vector space axioms/ }))
    await waitFor(() => expect(screen.queryByText('Suggested concepts')).toBeNull())
    expect(screen.getAllByText(/Vector space axioms/).length).toBeGreaterThan(0)
  })

  it('asks AI for a ranked concept and lets the learner place it', async () => {
    api.updateCourseMap.mockResolvedValue({
      ...draftMap,
      topics: draftMap.topics.map((topic) => (topic.id === 't2'
        ? { ...topic, concept_id: 'linalg.space.axioms', concept_label: 'Vector space axioms', confidence: 'medium' as const, status: 'confirmed' as const, student_confirmed: true }
        : topic)),
    })
    api.suggestCourseTopic.mockResolvedValue({
      used_ai: true,
      suggestions: [{
        concept_id: 'linalg.space.axioms',
        concept_label: 'Vector space axioms',
        reason: 'The line names the same structure as this concept.',
      }],
    })
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByText('Not placed (1)'))
    fireEvent.click(await screen.findByRole('button', { name: 'Ask AI for a better match' }))
    await waitFor(() => expect(api.suggestCourseTopic).toHaveBeenCalledWith('m1', 't2'))
    expect(await screen.findByText('AI suggestions')).toBeTruthy()
    expect(screen.getByText('The line names the same structure as this concept.')).toBeTruthy()
    const uses = screen.getAllByRole('button', { name: 'Use Vector space axioms' })
    fireEvent.click(uses[uses.length - 1])
    await waitFor(() => expect(api.updateCourseMap).toHaveBeenCalled())
    await waitFor(() => expect(screen.queryByText('Not placed (1)')).toBeNull())
  })

  it('marks a low-confidence mapping as needing confirmation without blocking the diagnostic', async () => {
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Fix syllabus' }))
    expect(await screen.findByText('Check this mapping')).toBeTruthy()
    expect(screen.getByText('The topic is broad, so this is only a suggestion.')).toBeTruthy()
    expect(screen.getByText('Under Calculus')).toBeTruthy()
    const confirmMap = screen.getByRole('button', { name: 'Confirm & build plan' }) as HTMLButtonElement
    expect(confirmMap.disabled).toBe(false)
    expect(screen.getByRole('button', { name: 'Confirm mapping' })).toBeTruthy()
  })

  it('lands on Your courses by default instead of auto-opening the previous course', async () => {
    window.history.replaceState({}, '', '/course-mapper')
    api.getCourseMap.mockClear()
    render(<CourseMapperPage />)
    expect(await screen.findByTestId('course-card-deck')).toBeTruthy()
    expect(screen.getAllByText('Your courses').length).toBeGreaterThan(0)
    expect(api.getCourseMap).not.toHaveBeenCalled()
  })
})
