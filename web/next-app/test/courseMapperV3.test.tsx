import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import EmptyMap from '../components/course-mapper/EmptyMap'
import OriginBadge from '../components/course-mapper/OriginBadge'
import TopicRow from '../components/course-mapper/TopicRow'
import { buildCourseStudyBrief } from '../components/course-mapper/studyBrief'
import CourseMapperPage from '../app/course-mapper/page'
import type { CourseMap, CourseMeta, CourseTopic } from '../lib/api'

const api = vi.hoisted(() => ({
  getConfig: vi.fn(),
  getEntitlements: vi.fn(),
  listCourseMapper: vi.fn(),
  getCourseMap: vi.fn(),
  getCourseMapperDashboard: vi.fn(),
  getGraph: vi.fn(),
  uploadCourseDocument: vi.fn(),
  importCourseDocumentFromUrl: vi.fn(),
  listIntegrations: vi.fn(),
  listIntegrationFiles: vi.fn(),
  startIntegration: vi.fn(),
  importIntegrationFile: vi.fn(),
  listDocuments: vi.fn(),
  extractDocument: vi.fn(),
  importCourseMap: vi.fn(),
  updateCourseMap: vi.fn(),
  confirmCourseMap: vi.fn(),
  deleteCourseDocument: vi.fn(),
  startCourseMapperDiagnostic: vi.fn(),
  buildCourseMapperPlan: vi.fn(),
  getCourseMapperPlan: vi.fn(),
  getLessonKPs: vi.fn(),
  submitGoalAnswer: vi.fn(),
  suggestCourseTopic: vi.fn(),
  auditCourseMapWithAI: vi.fn(),
  resolveCourseMapUnplaced: vi.fn(),
  reanalyzeCourseMap: vi.fn(),
  acceptCourseTopicSuggestion: vi.fn(),
  addCourseMapTopic: vi.fn(),
}))

const pickerMock = vi.hoisted(() => ({
  openGoogleDrivePicker: vi.fn(),
}))

vi.mock('../lib/googlePicker', () => pickerMock)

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

const courseField = (value: string) => ({ value, status: 'explicit' as const, source: 'page 1' })
const baseMeta: CourseMeta = {
  institution: courseField('Oxford'),
  department: courseField('Mathematics'),
  course_code: courseField('M1'),
  title: courseField('Analysis Notes'),
  description: courseField(''),
  semester: courseField(''),
  exam_date: courseField(''),
  objectives: [],
  assessment: [],
  textbooks: [],
  references: [],
  daily_minutes: 30,
}

beforeEach(() => {
  window.localStorage.clear()
  vi.clearAllMocks()
  api.getConfig.mockResolvedValue({ integrations_enabled: false, documents_enabled: false })
  api.getEntitlements.mockResolvedValue({
    plan: 'premium',
    status: 'active',
    premium: true,
    capabilities: ['core_learning', 'course_mapper'],
  })
  api.getGraph.mockResolvedValue({ nodes: [], count: 0 })
  api.getLessonKPs.mockResolvedValue({ kps: [] })
})

describe('OriginBadge', () => {
  it('renders the exact R9.1 labels for all four origins', () => {
    const cases: Array<['outline' | 'schedule' | 'mentions' | 'empty', string]> = [
      ['outline', 'Read from outline'],
      ['schedule', 'Read from schedule'],
      ['mentions', 'Found in text'],
      ['empty', 'Nothing found'],
    ]
    for (const [origin, expected] of cases) {
      const { unmount } = render(<OriginBadge origin={origin} />)
      expect(screen.getByTestId('course-origin-badge').textContent).toBe(expected)
      unmount()
    }
  })
})

describe('EmptyMap', () => {
  it('renders no_text copy and wires Add topics and Discard', () => {
    const onAddTopics = vi.fn()
    const onDiscard = vi.fn()
    render(
      <EmptyMap
        emptyReason="no_text"
        onAddTopics={onAddTopics}
        onDiscard={onDiscard}
      />,
    )
    expect(screen.getByText('This document has no readable text. It may be a scan or a photograph.')).toBeTruthy()
    expect(screen.getByText('Do you want to map it anyway and add topics yourself?')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Add topics' }))
    expect(onAddTopics).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: 'Discard' }))
    expect(onDiscard).toHaveBeenCalledTimes(1)
  })

  it('renders no_concepts copy when readable text yields zero concepts', () => {
    render(
      <EmptyMap
        emptyReason="no_concepts"
        onAddTopics={() => {}}
        onDiscard={() => {}}
      />,
    )
    expect(screen.getByText('No course topics or corpus concepts were found.')).toBeTruthy()
    expect(screen.getByText('Do you want to map it anyway and add topics yourself?')).toBeTruthy()
  })
})

describe('TopicRow', () => {
  it('shows Unplaced with candidate count, evidence truncation and Accept handler', () => {
    const longEvidence = `Definition: ${'a'.repeat(140)}`
    const onAcceptSuggestion = vi.fn()
    const topic: CourseTopic = {
      id: 'm1:t1',
      original_name: 'Paper A5',
      name: 'Paper A5',
      source_location: 'p. 4',
      confidence: 'unmatched',
      rationale: 'Unplaced.',
      status: 'unmatched',
      student_confirmed: false,
      mentions: 4,
      evidence: longEvidence,
      suggested: [
        { concept_id: 'calc.deriv.mvt', concept_label: 'Mean Value Theorem', mentions: 3 },
        { concept_id: 'calc.deriv.chain_rule', concept_label: 'Chain Rule', mentions: 2 },
      ],
    }
    render(
      <TopicRow
        topic={topic}
        origin="outline"
        graph={[]}
        onChange={() => {}}
        onAcceptSuggestion={onAcceptSuggestion}
      />,
    )
    expect(screen.getByText('Unplaced, 2 candidates')).toBeTruthy()
    expect(screen.getByText('4 mentions')).toBeTruthy()
    const evidenceText = screen.getByTestId('topic-evidence').textContent ?? ''
    expect(evidenceText.length).toBeLessThanOrEqual('Evidence: '.length + 120)
    expect(evidenceText.endsWith('...')).toBe(true)

    const acceptButtons = screen.getAllByRole('button', { name: 'Accept' })
    expect(acceptButtons).toHaveLength(2)
    fireEvent.click(acceptButtons[0])
    expect(onAcceptSuggestion).toHaveBeenCalledWith('m1:t1', 'calc.deriv.mvt')
  })
})

describe('CourseMapperPage v3 flows', () => {
  beforeEach(() => {
    window.history.replaceState({}, '', '/course-mapper')
  })

  it('renders origin badge, rescue chips and bulk accept without touching unplaced rows', async () => {
    window.history.replaceState({}, '', '/course-mapper?map=m1')
    const draftMap: CourseMap = {
      id: 'm1',
      document_id: 'd1',
      meta: baseMeta,
      status: 'draft',
      origin: 'mentions',
      daily_minutes: 30,
      created_at: '2026-12-01T00:00:00Z',
      updated_at: '2026-12-01T00:00:00Z',
      topics: [
        {
          id: 'm1:t1',
          original_name: 'Chain Rule',
          name: 'Chain Rule',
          source_location: 'p. 1',
          concept_id: 'calc.deriv.chain_rule',
          concept_label: 'Chain Rule',
          confidence: 'high',
          rationale: 'Found in text.',
          status: 'suggested',
          student_confirmed: false,
          mentions: 3,
          evidence: 'We define the chain rule for composite functions.',
        },
        {
          id: 'm1:t2',
          original_name: 'Mystery Topic',
          name: 'Mystery Topic',
          source_location: 'p. 2',
          confidence: 'unmatched',
          rationale: 'Not matched.',
          status: 'unmatched',
          student_confirmed: false,
          suggested: [
            { concept_id: 'calc.deriv.mvt', concept_label: 'Mean Value Theorem', mentions: 2 },
          ],
        },
      ],
    }

    api.listCourseMapper.mockResolvedValue({
      documents: [{ id: 'd1', filename: 'notes.md', content_type: 'text/markdown', size_bytes: 200, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }],
      maps: [{ id: 'm1', document_id: 'd1', status: 'draft', origin: 'mentions', daily_minutes: 30, created_at: '', updated_at: '' }],
    })
    api.getCourseMap.mockResolvedValue(draftMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: draftMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 50, mastery_percent: 0, retention_percent: 0, unmatched_topics: 1, evidence: '', evidence_sufficient: false },
      unmatched: [draftMap.topics[1]],
      weak_prerequisites: [],
      due_reviews: 0,
    })
    api.acceptCourseTopicSuggestion.mockResolvedValue({
      ...draftMap,
      topics: [
        draftMap.topics[0],
        {
          ...draftMap.topics[1],
          concept_id: 'calc.deriv.mvt',
          concept_label: 'Mean Value Theorem',
          confidence: 'medium',
          status: 'suggested',
          student_confirmed: false,
          suggested: [],
        },
      ],
    })
    api.updateCourseMap.mockImplementation(async (_id, patch) => ({ ...draftMap, topics: patch.topics }))

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Fix syllabus' }))
    expect(screen.getAllByText('Found in text').length).toBeGreaterThan(0)
    expect(await screen.findByText('Unplaced, 1 candidate')).toBeTruthy()

    // Bulk Accept all must confirm placed row and leave unplaced row unplaced.
    fireEvent.click(screen.getByRole('button', { name: 'Accept all' }))
    expect(screen.getByText('Confirmed')).toBeTruthy()
    expect(screen.getByText('Unplaced, 1 candidate')).toBeTruthy()

    // Accept rescue candidate via dedicated endpoint without reload.
    fireEvent.click(screen.getByRole('button', { name: 'Accept' }))
    await waitFor(() =>
      expect(api.acceptCourseTopicSuggestion).toHaveBeenCalledWith('m1', 'm1:t2', 'calc.deriv.mvt'),
    )
    expect(await screen.findByText('Mean Value Theorem')).toBeTruthy()
  })

  it('renders EmptyMap for an empty draft map and discards cleanly', async () => {
    window.history.replaceState({}, '', '/course-mapper?map=m-empty')
    const emptyMap: CourseMap = {
      id: 'm-empty',
      document_id: 'd-empty',
      meta: baseMeta,
      status: 'draft',
      origin: 'empty',
      empty_reason: 'no_text',
      needs_ocr: true,
      daily_minutes: 30,
      created_at: '2026-12-01T00:00:00Z',
      updated_at: '2026-12-01T00:00:00Z',
      topics: [],
    }

    api.listCourseMapper.mockResolvedValue({
      documents: [{ id: 'd-empty', filename: 'scan.pdf', content_type: 'application/pdf', size_bytes: 200, sha256: 'x', page_count: 2, status: 'extracted', error: '', created_at: '', updated_at: '' }],
      maps: [{ id: 'm-empty', document_id: 'd-empty', status: 'draft', origin: 'empty', empty_reason: 'no_text', daily_minutes: 30, created_at: '', updated_at: '' }],
    })
    api.getCourseMap.mockResolvedValue(emptyMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: emptyMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: '', evidence_sufficient: false },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })
    api.deleteCourseDocument.mockResolvedValue(undefined)

    render(<CourseMapperPage />)
    expect(await screen.findByText('This document has no readable text. It may be a scan or a photograph.')).toBeTruthy()
    expect(screen.getByText('Nothing found')).toBeTruthy()
    // Empty map must not render a dead graph or goal summary underneath.
    expect(screen.queryByRole('heading', { name: 'Course knowledge graph' })).toBeNull()
    expect(screen.queryByText('Your goal')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Not sure? Find my level' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Discard' }))
    await waitFor(() => expect(api.deleteCourseDocument).toHaveBeenCalledWith('d-empty'))
  })

  it('filters topics, shows Unsaved changes and closes the review drawer on Escape', async () => {
    window.history.replaceState({}, '', '/course-mapper?map=m2')
    const draftMap: CourseMap = {
      id: 'm2',
      document_id: 'd2',
      meta: baseMeta,
      status: 'draft',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-01T00:00:00Z',
      updated_at: '2026-12-01T00:00:00Z',
      topics: [
        {
          id: 'm2:t1',
          original_name: 'Chain Rule',
          name: 'Chain Rule',
          source_location: 'p. 1',
          concept_id: 'calc.deriv.chain_rule',
          concept_label: 'Chain Rule',
          confidence: 'high',
          rationale: 'Matched.',
          status: 'confirmed',
          student_confirmed: true,
        },
        {
          id: 'm2:t2',
          original_name: 'Mystery Topic',
          name: 'Mystery Topic',
          source_location: 'p. 2',
          confidence: 'unmatched',
          rationale: 'Not matched.',
          status: 'unmatched',
          student_confirmed: false,
        },
      ],
    }

    api.listCourseMapper.mockResolvedValue({
      documents: [{ id: 'd2', filename: 'syllabus.pdf', content_type: 'application/pdf', size_bytes: 200, sha256: 'x', page_count: 1, status: 'extracted', error: '', created_at: '', updated_at: '' }],
      maps: [{ id: 'm2', document_id: 'd2', status: 'draft', origin: 'outline', daily_minutes: 30, created_at: '', updated_at: '' }],
    })
    api.getCourseMap.mockResolvedValue(draftMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: draftMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 50, mastery_percent: 0, retention_percent: 0, unmatched_topics: 1, evidence: '', evidence_sufficient: false },
      unmatched: [draftMap.topics[1]],
      weak_prerequisites: [],
      due_reviews: 0,
    })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Fix syllabus' }))
    expect(await screen.findByTestId('topics-workspace')).toBeTruthy()
    expect(screen.queryByTestId('unsaved-changes-badge')).toBeNull()

    // Filter to Unplaced hides Chain Rule and keeps Mystery Topic.
    fireEvent.click(screen.getByRole('button', { name: 'Unplaced (1)' }))
    expect(screen.getByDisplayValue('Mystery Topic')).toBeTruthy()
    expect(screen.queryByDisplayValue('Chain Rule')).toBeNull()

    // Editing a topic triggers the sticky Unsaved changes badge.
    fireEvent.change(screen.getByDisplayValue('Mystery Topic'), { target: { value: 'Renamed Topic' } })
    expect(screen.getByTestId('unsaved-changes-badge')).toBeTruthy()

    // Escape closes the Topics workspace back to overview.
    fireEvent.keyDown(window, { key: 'Escape' })
    await waitFor(() => expect(screen.queryByTestId('topics-workspace')).toBeNull())
  })

  it('renders NotebookLM card deck with search, Grid/List toggle and pagination on Course Library', async () => {
    const manyMaps = Array.from({ length: 11 }, (_, i) => ({
      id: `m-${i + 1}`,
      document_id: `d-${i + 1}`,
      status: i % 2 === 0 ? 'confirmed' : 'draft',
      origin: 'outline' as const,
      title: `Course Number ${i + 1}`,
      course_code: `MTH ${100 + i}`,
      topic_count: 10,
      mapped_count: 8,
      unplaced_count: i % 2 === 0 ? 0 : 2,
      concept_count: 8,
      mastered_count: 4,
      daily_minutes: 30,
      created_at: `2026-12-0${Math.min(9, i + 1)}T00:00:00Z`,
      updated_at: `2026-12-0${Math.min(9, i + 1)}T00:00:00Z`,
    }))
    const manyDocs = manyMaps.map((m) => ({
      id: m.document_id,
      filename: `${m.course_code}.pdf`,
      content_type: 'application/pdf',
      size_bytes: 500,
      sha256: 'abc',
      page_count: 5,
      status: 'extracted',
      error: '',
      created_at: m.created_at,
      updated_at: m.updated_at,
    }))
    api.listCourseMapper.mockResolvedValue({ documents: manyDocs, maps: manyMaps })
    api.getCourseMap.mockResolvedValue({
      id: 'm-1',
      document_id: 'd-1',
      meta: baseMeta,
      status: 'confirmed',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-01T00:00:00Z',
      updated_at: '2026-12-01T00:00:00Z',
      topics: [],
    })
    api.getCourseMapperDashboard.mockResolvedValue({
      map: { id: 'm-1', document_id: 'd-1', meta: baseMeta, status: 'confirmed', origin: 'outline', daily_minutes: 30, created_at: '', updated_at: '', topics: [] },
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: '', evidence_sufficient: false },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })

    render(<CourseMapperPage />)
    // /course-mapper lands directly on the Courses library showing all courses.
    expect(await screen.findByTestId('course-card-deck')).toBeTruthy()
    expect(screen.getByText('Add a new course')).toBeTruthy()
    expect(screen.getByText('Showing 1 to 8 of 11 courses')).toBeTruthy()

    // Search filters across all pages cleanly.
    fireEvent.change(screen.getByLabelText('Search courses'), { target: { value: 'MTH 110' } })
    expect(screen.getByText('Course Number 11')).toBeTruthy()
    expect(screen.queryByText('Course Number 1')).toBeNull()

    // Clear search and toggle to List view.
    fireEvent.change(screen.getByLabelText('Search courses'), { target: { value: '' } })
    fireEvent.click(screen.getByRole('button', { name: 'List' }))
    expect(screen.getByTestId('course-list-table')).toBeTruthy()
  })

  it('hides Failed uploads on Home when there are no failed documents', async () => {
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
    render(<CourseMapperPage />)
    expect(await screen.findByText('Add a course outline')).toBeTruthy()
    expect(screen.queryByText(/Failed uploads/)).toBeNull()
  })

  it('imports a course from a public HTTPS link using the From link tab', async () => {
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
    const createdMap: CourseMap = {
      id: 'm-url',
      document_id: 'd-url',
      meta: { ...baseMeta, title: courseField('Linear Algebra Syllabus') },
      status: 'draft',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-04T00:00:00Z',
      updated_at: '2026-12-04T00:00:00Z',
      topics: [
        {
          id: 't-1',
          name: 'Eigenvalues',
          original_name: 'Eigenvalues',
          source_location: 'line 1',
          rationale: 'exact match',
          concept_id: 'eigenvalues',
          concept_label: 'Eigenvalues',
          confidence: 'high',
          status: 'suggested',
          student_confirmed: false,
        },
      ],
    }
    api.getCourseMap.mockResolvedValue(createdMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: createdMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: '', evidence_sufficient: false },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })
    api.importCourseDocumentFromUrl.mockResolvedValue({
      document: {
        id: 'd-url',
        filename: 'Linear Algebra Syllabus.md',
        content_type: 'text/markdown',
        size_bytes: 240,
        sha256: 'abc',
        page_count: 1,
        status: 'extracted',
        error: '',
        created_at: '2026-12-04T00:00:00Z',
        updated_at: '2026-12-04T00:00:00Z',
      },
      map: createdMap,
    })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('tab', { name: 'From link' }))
    fireEvent.change(screen.getByLabelText('Public HTTPS link'), {
      target: { value: 'https://math.example.edu/linear-algebra' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Fetch and extract' }))

    await waitFor(() => {
      expect(api.importCourseDocumentFromUrl).toHaveBeenCalledWith('https://math.example.edu/linear-algebra')
    })
    expect(await screen.findByRole('heading', { name: 'Linear Algebra Syllabus' })).toBeTruthy()
  })

  it('keeps the From link tab active when getConfig resolves after the user switches tabs', async () => {
    let resolveConfig: ((value: unknown) => void) | undefined
    api.getConfig.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveConfig = resolve
        }),
    )
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('tab', { name: 'From link' }))
    expect(screen.getByLabelText('Public HTTPS link')).toBeTruthy()

    // Simulate getConfig resolving after the user already switched away from Upload file.
    resolveConfig?.({
      course_import_enabled: true,
      integrations_enabled: true,
      documents_enabled: true,
    })

    // The Cloud / Library tab mounts once config arrives, without resetting the user's chosen tab.
    expect(await screen.findByRole('tab', { name: 'Cloud / Library' })).toBeTruthy()
    expect(screen.getByLabelText('Public HTTPS link')).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'From link' }).getAttribute('aria-selected')).toBe('true')
  })

  it('extracts a pasted syllabus outline as a Markdown file through Paste text', async () => {
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
    api.uploadCourseDocument.mockResolvedValue({
      document: {
        id: 'd-paste',
        filename: 'calc-2.md',
        content_type: 'text/markdown',
        size_bytes: 120,
        sha256: 'def',
        page_count: 1,
        status: 'extracted',
        error: '',
        created_at: '2026-12-04T00:00:00Z',
        updated_at: '2026-12-04T00:00:00Z',
      },
      map: {
        id: 'm-paste',
        document_id: 'd-paste',
        meta: { ...baseMeta, title: courseField('Calc 2') },
        status: 'draft',
        origin: 'outline',
        daily_minutes: 30,
        created_at: '2026-12-04T00:00:00Z',
        updated_at: '2026-12-04T00:00:00Z',
        topics: [
          {
            id: 't-p1',
            name: 'Integration by parts',
            original_name: 'Integration by parts',
            source_location: 'line 1',
            rationale: 'exact match',
            concept_id: 'integration_by_parts',
            concept_label: 'Integration by parts',
            confidence: 'high',
            status: 'suggested',
            student_confirmed: false,
          },
        ],
      },
    })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('tab', { name: 'Paste text' }))
    fireEvent.change(screen.getByLabelText('Course title (optional)'), { target: { value: 'Calc 2' } })
    fireEvent.change(screen.getByLabelText('Syllabus or study outline'), {
      target: { value: '- Integration by parts\n- Taylor series' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Extract from text' }))

    await waitFor(() => expect(api.uploadCourseDocument).toHaveBeenCalledTimes(1))
    const uploadedFile = api.uploadCourseDocument.mock.calls[0][0] as File
    expect(uploadedFile.name).toBe('calc-2.md')
    expect(uploadedFile.type).toBe('text/markdown')
  })

  it('builds and copies a ChatGPT/Claude study brief from the active course map', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    const activeMap: CourseMap = {
      id: 'm-brief',
      document_id: 'd-brief',
      meta: { ...baseMeta, exam_date: courseField('2026-12-20') },
      status: 'confirmed',
      origin: 'outline',
      daily_minutes: 45,
      created_at: '2026-12-01T00:00:00Z',
      updated_at: '2026-12-01T00:00:00Z',
      topics: [
        {
          id: 't-1',
          name: 'Chain Rule',
          original_name: 'Chain Rule',
          source_location: 'line 1',
          rationale: 'exact match',
          parent: 'Unit 1',
          concept_id: 'chain_rule',
          concept_label: 'Chain Rule',
          confidence: 'high',
          status: 'confirmed',
          student_confirmed: true,
        },
        {
          id: 't-2',
          name: 'Special Seminar',
          original_name: 'Special Seminar',
          source_location: 'line 2',
          rationale: '',
          confidence: 'unmatched',
          status: 'unmatched',
          student_confirmed: false,
        },
      ],
    }

    const brief = buildCourseStudyBrief({
      courseTitle: 'Analysis Notes',
      courseCode: 'M1',
      institution: 'Oxford',
      examDate: '2026-12-20',
      dailyMinutes: 45,
      topics: activeMap.topics,
      progress: {},
      graph: [
        { id: 'derivatives', label: 'Derivatives', prerequisites: [] },
        { id: 'chain_rule', label: 'Chain Rule', prerequisites: ['derivatives'] },
      ],
    })
    expect(brief).toContain('M1 · Analysis Notes (Oxford)')
    expect(brief).toContain('Exam date: 2026-12-20')
    expect(brief).toContain('- Derivatives')
    expect(brief).toContain('- Chain Rule (Unit 1)')
    expect(brief).toContain('- Special Seminar')

    api.listCourseMapper.mockResolvedValue({
      documents: [{
        id: 'd-brief',
        filename: 'analysis.pdf',
        content_type: 'application/pdf',
        size_bytes: 500,
        sha256: 'abc',
        page_count: 2,
        status: 'extracted',
        error: '',
        created_at: '2026-12-01T00:00:00Z',
        updated_at: '2026-12-01T00:00:00Z',
      }],
      maps: [{
        id: 'm-brief',
        document_id: 'd-brief',
        status: 'confirmed',
        origin: 'outline',
        title: 'Analysis Notes',
        topic_count: 2,
        mapped_count: 1,
        unplaced_count: 1,
        daily_minutes: 45,
        created_at: '2026-12-01T00:00:00Z',
        updated_at: '2026-12-01T00:00:00Z',
      }],
    })
    api.getCourseMap.mockResolvedValue(activeMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: activeMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 1, evidence: '', evidence_sufficient: false },
      unmatched: [activeMap.topics[1]],
      weak_prerequisites: [],
      due_reviews: 0,
    })
    api.getGraph.mockResolvedValue({
      nodes: [
        { id: 'derivatives', label: 'Derivatives', domain: 'calculus', prerequisites: [] },
        { id: 'chain_rule', label: 'Chain Rule', domain: 'calculus', prerequisites: ['derivatives'] },
      ],
      count: 2,
    })

    window.history.replaceState({}, '', '/course-mapper?map=m-brief')
    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Copy study brief' }))
    await waitFor(() => expect(writeText).toHaveBeenCalledTimes(1))
    expect(writeText.mock.calls[0][0]).toContain('Chain Rule')
    expect(writeText.mock.calls[0][0]).toContain('Derivatives')
    expect(await screen.findByRole('button', { name: 'Copied study brief' })).toBeTruthy()
  })

  it('hides the Cloud / Library tab when integrations and documents are disabled', async () => {
    api.getConfig.mockResolvedValue({ integrations_enabled: false, documents_enabled: false })
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })

    render(<CourseMapperPage />)
    expect(await screen.findByText('Add a course outline')).toBeTruthy()
    expect(screen.queryByRole('tab', { name: 'Cloud / Library' })).toBeNull()
  })

  it('imports, extracts and maps a Google Drive file from the Cloud / Library tab', async () => {
    api.getConfig.mockResolvedValue({ integrations_enabled: true, documents_enabled: true })
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
    api.listIntegrations.mockResolvedValue({
      enabled: true,
      paused: false,
      providers: [
        { name: 'google', label: 'Google Drive', scopes: ['drive.file'], kind: 'files', configured: true },
        { name: 'classroom', label: 'Google Classroom', scopes: [], kind: 'courses', configured: true },
      ],
      connections: [
        { provider: 'google', external_account_id: 'ada@school.edu', scopes: ['drive.file'], updated_at: '2026-12-04T00:00:00Z' },
      ],
    })
    api.listDocuments.mockResolvedValue([])
    api.listIntegrationFiles.mockResolvedValue({
      files: [
        { id: 'drv-1', name: 'MATH 281 Syllabus.pdf', mime_type: 'application/pdf', size: 20480 },
      ],
      next_page_token: '',
    })
    api.importIntegrationFile.mockResolvedValue({
      id: 'lib-doc-1',
      name: 'MATH 281 Syllabus.pdf',
      provider: 'google',
      external_id: 'drv-1',
      content_type: 'application/pdf',
      size: 20480,
      sha256: 'abc',
      state: 'ready',
      created_at: '2026-12-04T00:00:00Z',
      updated_at: '2026-12-04T00:00:00Z',
    })
    api.extractDocument.mockResolvedValue({
      document_id: 'lib-doc-1',
      version: 1,
      algorithm: 'pdf',
      page_count: 3,
      pages: [],
    })
    api.importCourseMap.mockResolvedValue({ mapId: 'm-drive', created: true })
    const driveMap: CourseMap = {
      id: 'm-drive',
      document_id: 'lib-doc-1',
      meta: { ...baseMeta, title: courseField('MATH 281 Numerical Analysis') },
      status: 'draft',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-04T00:00:00Z',
      updated_at: '2026-12-04T00:00:00Z',
      topics: [
        {
          id: 't-d1',
          name: 'Numerical Integration',
          original_name: 'Numerical Integration',
          source_location: 'page 1',
          rationale: 'exact match',
          concept_id: 'num_integration',
          concept_label: 'Numerical Integration',
          confidence: 'high',
          status: 'suggested',
          student_confirmed: false,
        },
      ],
    }
    api.getCourseMap.mockResolvedValue(driveMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: driveMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: '', evidence_sufficient: false },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('tab', { name: 'Cloud / Library' }))
    expect(await screen.findByText('MATH 281 Syllabus.pdf')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Import and map' }))

    await waitFor(() => {
      expect(api.importIntegrationFile).toHaveBeenCalledWith('google', {
        account: 'ada@school.edu',
        fileID: 'drv-1',
        name: 'MATH 281 Syllabus.pdf',
      })
      expect(api.extractDocument).toHaveBeenCalledWith('lib-doc-1')
      expect(api.importCourseMap).toHaveBeenCalledWith('lib-doc-1')
    })
    expect(await screen.findByRole('heading', { name: 'MATH 281 Numerical Analysis' })).toBeTruthy()
  })

  it('maps an already-imported document from Document library in Cloud / Library', async () => {
    api.getConfig.mockResolvedValue({ integrations_enabled: false, documents_enabled: true })
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
    api.listDocuments.mockResolvedValue([
      {
        id: 'lib-doc-2',
        name: 'Real Analysis Notes.docx',
        provider: 'onedrive',
        external_id: 'od-1',
        content_type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
        size: 12000,
        sha256: 'def',
        state: 'ready',
        extraction_version: 'v1',
        created_at: '2026-12-04T00:00:00Z',
        updated_at: '2026-12-04T00:00:00Z',
      },
    ])
    api.importCourseMap.mockResolvedValue({ mapId: 'm-lib', created: false })
    const libMap: CourseMap = {
      id: 'm-lib',
      document_id: 'lib-doc-2',
      meta: { ...baseMeta, title: courseField('Real Analysis I') },
      status: 'confirmed',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-04T00:00:00Z',
      updated_at: '2026-12-04T00:00:00Z',
      topics: [],
    }
    api.getCourseMap.mockResolvedValue(libMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: libMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: '', evidence_sufficient: false },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('tab', { name: 'Cloud / Library' }))
    expect(await screen.findByText('Real Analysis Notes.docx')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Map as course' }))

    await waitFor(() => {
      expect(api.extractDocument).not.toHaveBeenCalled()
      expect(api.importCourseMap).toHaveBeenCalledWith('lib-doc-2')
    })
    expect(await screen.findByRole('heading', { name: 'Real Analysis I' })).toBeTruthy()
  })

  it('picks a Google Doc via Google Picker and imports it into Course Mapper', async () => {
    const pickerCfg = {
      client_id: '123456789012-test.apps.googleusercontent.com',
      api_key: 'AIzaTestPickerKey',
      app_id: '123456789012',
    }
    api.getConfig.mockResolvedValue({
      integrations_enabled: true,
      documents_enabled: true,
      google_picker: pickerCfg,
    })
    api.listCourseMapper.mockResolvedValue({ documents: [], maps: [] })
    api.listIntegrations.mockResolvedValue({
      enabled: true,
      paused: false,
      providers: [
        { name: 'google', label: 'Google Drive', scopes: ['drive.file'], kind: 'files', configured: true },
      ],
      connections: [
        { provider: 'google', external_account_id: 'ada@school.edu', scopes: ['drive.file'], updated_at: '2026-12-04T00:00:00Z' },
      ],
    })
    api.listDocuments.mockResolvedValue([])
    api.listIntegrationFiles.mockResolvedValue({ files: [], next_page_token: '' })
    pickerMock.openGoogleDrivePicker.mockResolvedValue({
      id: 'gdoc-999',
      name: 'MATH 301 Topology Outline',
      mimeType: 'application/vnd.google-apps.document',
    })
    api.importIntegrationFile.mockResolvedValue({
      id: 'lib-doc-gdoc',
      name: 'MATH 301 Topology Outline',
      provider: 'google',
      external_id: 'gdoc-999',
      content_type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
      size: 16384,
      sha256: 'fff',
      state: 'ready',
      created_at: '2026-12-04T00:00:00Z',
      updated_at: '2026-12-04T00:00:00Z',
    })
    api.extractDocument.mockResolvedValue({
      document_id: 'lib-doc-gdoc',
      version: 1,
      algorithm: 'docx',
      page_count: 2,
      pages: [],
    })
    api.importCourseMap.mockResolvedValue({ mapId: 'm-gdoc', created: true })
    const gdocMap: CourseMap = {
      id: 'm-gdoc',
      document_id: 'lib-doc-gdoc',
      meta: { ...baseMeta, title: courseField('MATH 301 Topology') },
      status: 'draft',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-04T00:00:00Z',
      updated_at: '2026-12-04T00:00:00Z',
      topics: [],
    }
    api.getCourseMap.mockResolvedValue(gdocMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: gdocMap,
      plan: undefined,
      readiness: { level: 'insufficient_evidence', coverage_percent: 0, mastery_percent: 0, retention_percent: 0, unmatched_topics: 0, evidence: '', evidence_sufficient: false },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })

    render(<CourseMapperPage />)
    fireEvent.click(await screen.findByRole('tab', { name: 'Cloud / Library' }, { timeout: 4000 }))
    fireEvent.click(await screen.findByRole('button', { name: 'Pick from Google Drive' }, { timeout: 4000 }))

    await waitFor(() => {
      expect(pickerMock.openGoogleDrivePicker).toHaveBeenCalledWith(pickerCfg, 'ada@school.edu')
      expect(api.importIntegrationFile).toHaveBeenCalledWith('google', {
        account: 'ada@school.edu',
        fileID: 'gdoc-999',
        name: 'MATH 301 Topology Outline',
      })
      expect(api.extractDocument).toHaveBeenCalledWith('lib-doc-gdoc')
      expect(api.importCourseMap).toHaveBeenCalledWith('lib-doc-gdoc')
    }, { timeout: 4000 })
    expect(await screen.findByRole('heading', { name: 'MATH 301 Topology' }, { timeout: 4000 })).toBeTruthy()
  })

  it('renders dedicated CourseMapperShell with Back link, syllabus rail toggle and first-class Socratic Tutor tab', async () => {
    window.history.replaceState({}, '', '/course-mapper?map=m-shell')
    const shellMap: CourseMap = {
      id: 'm-shell',
      document_id: 'd-shell',
      meta: { ...baseMeta, title: courseField('MATH 204 Linear Algebra') },
      status: 'confirmed',
      origin: 'outline',
      daily_minutes: 30,
      created_at: '2026-12-07T00:00:00Z',
      updated_at: '2026-12-07T00:00:00Z',
      topics: [
        {
          id: 'm-shell:t1',
          original_name: 'Eigenvalues and Eigenvectors',
          name: 'Eigenvalues and Eigenvectors',
          source_location: 'Week 7',
          concept_id: 'linalg.eigen',
          concept_label: 'Eigenvalues and Eigenvectors',
          confidence: 'high',
          rationale: 'Matched directly.',
          status: 'confirmed',
          student_confirmed: true,
        },
      ],
    }
    api.listCourseMapper.mockResolvedValue({
      documents: [{ id: 'd-shell', filename: 'math204.pdf', format: 'pdf', status: 'mapped', page_count: 4, warnings: [], created_at: '2026-12-07T00:00:00Z', updated_at: '2026-12-07T00:00:00Z' }],
      maps: [{ id: 'm-shell', document_id: 'd-shell', title: 'MATH 204 Linear Algebra', status: 'confirmed', origin: 'outline', topic_count: 1, matched_count: 1, unmatched_count: 0, daily_minutes: 30, updated_at: '2026-12-07T00:00:00Z' }],
      limits: { max_bytes: 12 << 20, max_pages: 200 },
    })
    api.getCourseMap.mockResolvedValue(shellMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: shellMap,
      plan: undefined,
      readiness: { level: 'in_progress', coverage_percent: 50, mastery_percent: 40, retention_percent: 50, unmatched_topics: 0, evidence: 'Active', evidence_sufficient: true },
      unmatched: [],
      weak_prerequisites: [],
      due_reviews: 0,
    })

    render(<CourseMapperPage />)

    expect(await screen.findByRole('heading', { name: 'MATH 204 Linear Algebra' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Back to Mathua' })).toHaveAttribute('href', '/learn')

    const railBtn = screen.getByRole('button', { name: 'Hide syllabus rail' })
    fireEvent.click(railBtn)
    expect(screen.getByRole('button', { name: 'Show syllabus rail' })).toBeTruthy()

    // Switch directly to the first-class Socratic Tutor tab
    const tutorTabs = screen.getAllByRole('button', { name: 'Socratic Tutor' })
    fireEvent.click(tutorTabs[0])
    expect(await screen.findByTestId('course-socratic-studio')).toBeTruthy()
  })

  it('exposes balanced AI controls in Topics workspace for full syllabus audit, Outside curriculum badge, undo and re-analysis', async () => {
    window.history.replaceState({}, '', '/course-mapper?map=m-ai-bal')
    const aiMap: CourseMap = {
      id: 'm-ai-bal',
      document_id: 'd-ai-bal',
      meta: { ...baseMeta, title: courseField('MATH 204 Linear Algebra') },
      status: 'draft',
      origin: 'outline',
      daily_minutes: 30,
      diagnostics: ['extractor=local', 'ai_extract=fallback:timeout'],
      created_at: '2026-12-08T00:00:00Z',
      updated_at: '2026-12-08T00:00:00Z',
      topics: [
        {
          id: 'm-ai-bal:t1',
          original_name: 'Eigenvalues',
          name: 'Eigenvalues',
          source_location: 'p.1',
          concept_id: 'linalg.eigen',
          concept_label: 'Eigenvalues and Eigenvectors',
          confidence: 'high',
          rationale: 'Matched directly.',
          status: 'confirmed',
          student_confirmed: true,
        },
        {
          id: 'm-ai-bal:t2',
          original_name: 'Attendance Policy',
          name: 'Attendance Policy',
          source_location: 'p.1',
          concept_id: '',
          concept_label: '',
          confidence: 'unmatched',
          rationale: '',
          status: 'unmatched',
          student_confirmed: false,
        },
        {
          id: 'm-ai-bal:t3',
          original_name: 'Sheaf Cohomology',
          name: 'Sheaf Cohomology',
          source_location: 'p.2',
          concept_id: '',
          concept_label: '',
          confidence: 'unmatched',
          rationale: '',
          status: 'unmatched',
          student_confirmed: false,
        },
      ],
    }

    const auditedMap: CourseMap = {
      ...aiMap,
      diagnostics: ['extractor=local', 'ai_provider=deepseek', 'ai_model=deepseek-chat'],
      topics: [
        aiMap.topics[0],
        {
          ...aiMap.topics[1],
          status: 'rejected',
          rationale: 'AI cleanup: Administrative attendance policy, not a math topic.',
        },
        {
          ...aiMap.topics[2],
          status: 'unmatched',
          rationale: 'Outside Mathua curriculum: Graduate algebraic geometry topic.',
        },
      ],
    }

    api.listCourseMapper.mockResolvedValue({
      documents: [{ id: 'd-ai-bal', filename: 'math204.pdf', format: 'pdf', status: 'extracted', page_count: 4, warnings: [], created_at: '2026-12-08T00:00:00Z', updated_at: '2026-12-08T00:00:00Z' }],
      maps: [{ id: 'm-ai-bal', document_id: 'd-ai-bal', title: 'MATH 204 Linear Algebra', status: 'draft', origin: 'outline', topic_count: 3, matched_count: 1, unmatched_count: 2, daily_minutes: 30, updated_at: '2026-12-08T00:00:00Z' }],
      limits: { max_bytes: 12 << 20, max_pages: 200 },
    })
    api.getCourseMap.mockResolvedValue(aiMap)
    api.getCourseMapperDashboard.mockResolvedValue({
      map: aiMap,
      plan: undefined,
      readiness: { level: 'in_progress', coverage_percent: 33, mastery_percent: 0, retention_percent: 0, unmatched_topics: 2, evidence: 'Active', evidence_sufficient: false },
      unmatched: [aiMap.topics[1], aiMap.topics[2]],
      weak_prerequisites: [],
      due_reviews: 0,
    })
    api.auditCourseMapWithAI.mockResolvedValue({
      map: auditedMap,
      used_ai: true,
      provider: 'deepseek',
      model: 'deepseek-chat',
      attempted_count: 2,
      removed_count: 1,
      mapped_count: 0,
      split_count: 0,
      split_created_count: 0,
      out_of_curriculum_count: 1,
      kept_count: 0,
    })
    api.updateCourseMap.mockResolvedValue(aiMap)
    api.reanalyzeCourseMap.mockResolvedValue({
      map: auditedMap,
      used_ai: true,
      provider: 'deepseek',
      model: 'deepseek-chat',
      preserved_count: 1,
      topic_count: 3,
      mapped_count: 1,
    })

    render(<CourseMapperPage />)
    expect(await screen.findByRole('heading', { name: 'MATH 204 Linear Algebra' })).toBeTruthy()

    // Open Topics workspace tab (wait for workspace shell tabs to mount)
    const topicsTabs = await screen.findAllByRole('button', { name: /^Topics/ })
    fireEvent.click(topicsTabs[0])
    const aiBar = await screen.findByTestId('topics-ai-bar')
    expect(within(aiBar).getByText('AI fallback: timeout')).toBeTruthy()
    expect(screen.getAllByRole('button', { name: 'Ask AI for a match' }).length).toBeGreaterThan(0)

    // Full syllabus cleanup with AI (single clear primary button)
    fireEvent.click(within(aiBar).getByRole('button', { name: 'Clean up syllabus with AI' }))
    await waitFor(() => expect(api.auditCourseMapWithAI).toHaveBeenCalledWith('m-ai-bal', false))
    expect(await within(aiBar).findByText(/deepseek \(deepseek-chat\): 1 noise line moved to Removed, 1 marked outside curriculum/)).toBeTruthy()
    expect(await screen.findByText('Outside curriculum')).toBeTruthy()

    // One-click Undo restores pre-audit topics
    fireEvent.click(within(aiBar).getByRole('button', { name: 'Undo AI changes' }))
    await waitFor(() => expect(api.updateCourseMap).toHaveBeenCalledTimes(1))
    expect(await within(aiBar).findByText('AI cleanup changes were undone.')).toBeTruthy()

    // Re-analyze syllabus with AI inside progressive-disclosure More AI options
    fireEvent.click(within(aiBar).getByText('More AI options'))
    fireEvent.click(within(aiBar).getByRole('button', { name: 'Re-analyze syllabus with AI' }))
    await waitFor(() => expect(api.reanalyzeCourseMap).toHaveBeenCalledWith('m-ai-bal', true))
    expect(await within(aiBar).findByText(/Re-analyzed syllabus with deepseek \(deepseek-chat\): 3 topics ready for review \(1 confirmed kept\)/)).toBeTruthy()
  })
})
