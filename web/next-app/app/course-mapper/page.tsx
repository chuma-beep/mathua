'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import dynamic from 'next/dynamic'
import Link from 'next/link'
import { Close } from '../../components/icons'
import Loading from '../../components/Loading'
import LearnStepper from '../../components/LearnStepper'
import CourseLibrary from '../../components/course-mapper/CourseLibrary'
import CourseMapperShell, { type CourseMapperTab } from '../../components/course-mapper/CourseMapperShell'
import CourseOverviewPane from '../../components/course-mapper/CourseOverviewPane'
import CoursePlanPane from '../../components/course-mapper/CoursePlanPane'
import CourseProgressPane from '../../components/course-mapper/CourseProgressPane'
import CourseSourceRail from '../../components/course-mapper/CourseSourceRail'
import CourseSwitcher from '../../components/course-mapper/CourseSwitcher'
import TopicsWorkspace, { type TopicFilterKey } from '../../components/course-mapper/TopicsWorkspace'
import UploadModal, { type UploadSourceTab } from '../../components/course-mapper/UploadModal'
import { buildCourseStudyBrief } from '../../components/course-mapper/studyBrief'
import SocraticStudio from '../../components/socratic/SocraticStudio'
import ProofInput, { proofAnswerForOrder, proofInitialOrder } from '../../components/proof/ProofInput'
import { MathAnswerInput } from '../../components/math/MathInput'
import { useAuthState } from '../../hooks/useAuthState'
import { useTheme } from '../../hooks/useTheme'
import {
  acceptCourseTopicSuggestion,
  addCourseMapTopic,
  auditCourseMapWithAI,
  buildCourseMapperPlan,
  confirmCourseMap,
  deleteCourseDocument,
  getConfig,
  getCourseMap,
  getCourseMapperDashboard,
  getEntitlements,
  getErrorMessage,
  getErrorStatus,
  getGraph,
  getProgress,
  importCourseDocumentFromUrl,
  listCourseMapper,
  reanalyzeCourseMap,
  resumeGoalDiagnostic,
  retryCourseDocument,
  startCourseMapperDiagnostic,
  submitGoalAnswer,
  suggestCourseTopic,
  updateCourseMap,
  uploadCourseDocument,
  type CourseDashboard,
  type CourseDocument,
  type CourseField,
  type CourseMap,
  type CourseMapSummary,
  type CourseMeta,
  type CoursePlan,
  type CourseSuggestion,
  type CourseTopic,
  type ConceptProgress,
  type Entitlement,
  type GoalDiagAnswerRes,
  type GoalDiagStartRes,
  type GooglePickerConfig,
  type ProofItem,
} from '../../lib/api'
import { getUserInfo } from '../../lib/auth'
import { countsAsMastered, masteryState } from '../../lib/progress'
import type { GraphStatus } from '../../lib/graphStatus'

const ConceptGraphFlow = dynamic(() => import('../../components/ConceptGraphFlow'), {
  ssr: false,
  loading: () => <div className="flex h-[320px] items-center justify-center border border-mathua-border bg-mathua-surface"><Loading label="Drawing the course graph" /></div>,
})

// Course Mapper turns a private course outline into a reviewable map, a
// diagnostic scope and a prerequisite-aware plan. It is a Mathua Plus surface:
// the server refuses every route without the course_mapper capability, and this
// page explains that without pretending to be a pricing page or a checkout.
//
// The uploaded document is never shown as a public file. The page renders the
// extracted structure, including explicit/inferred/missing provenance, so a
// learner can see exactly what came from the syllabus and what the mapper
// guessed. Lines that were not placed stay visible.

type Stage = 'home' | 'overview' | 'review' | 'diagnostic' | 'plan' | 'tutor' | 'dashboard'

function todayISO(now = new Date()): string {
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function dateInputValue(raw: string): string {
  const value = raw.trim()
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return value
  if (!value) return ''
  const direct = new Date(value)
  if (!Number.isNaN(direct.getTime())) return todayISO(direct)
  const cleaned = value.replace(/(\d)(st|nd|rd|th)\b/i, '$1')
  const retry = new Date(cleaned)
  return Number.isNaN(retry.getTime()) ? '' : todayISO(retry)
}

function newPlanKey(): string {
  try {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') return crypto.randomUUID()
  } catch {
    // fall through to the time-based key
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`
}

function fieldValue(field: CourseField | undefined): string {
  return field?.value ?? ''
}

export default function CourseMapperPage() {
  const { loggedIn } = useAuthState()
  const { theme } = useTheme()
  const [entitlement, setEntitlement] = useState<Entitlement | null>(null)
  const [entLoading, setEntLoading] = useState(true)
  const [entError, setEntError] = useState('')
  const [upgrade, setUpgrade] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [documents, setDocuments] = useState<CourseDocument[]>([])
  const [maps, setMaps] = useState<CourseMapSummary[]>([])
  const [selectedMapID, setSelectedMapID] = useState('')
  const [map, setMap] = useState<CourseMap | null>(null)
  const [draftTopics, setDraftTopics] = useState<CourseTopic[]>([])
  const [meta, setMeta] = useState<CourseMeta | null>(null)
  const [graph, setGraph] = useState<{ id: string; label: string; domain: string; prerequisites: string[] }[]>([])
  const [stage, setStage] = useState<Stage>('home')
  const [mergePlanProgress, setMergePlanProgress] = useState(true)
  const [lessonConceptId, setLessonConceptId] = useState('')
  const [tourOpen, setTourOpen] = useState(false)
  const [selectedTopic, setSelectedTopic] = useState<CourseTopic | null>(null)
  const [selectedGraphConceptId, setSelectedGraphConceptId] = useState<string | null>(null)
  const [railCollapsed, setRailCollapsed] = useState(false)
  const [mobileRailOpen, setMobileRailOpen] = useState(false)
  const [tutorLaunch, setTutorLaunch] = useState<{
    mapId: string
    topicId?: string
    conceptId?: string
    unitName?: string
  } | null>(null)
  const [showPrerequisites, setShowPrerequisites] = useState(false)
  const [progress, setProgress] = useState<Record<string, ConceptProgress>>({})
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [aiTopicID, setAiTopicID] = useState('')
  const [aiSuggestions, setAiSuggestions] = useState<CourseSuggestion[]>([])
  const [aiError, setAiError] = useState('')
  const [aiDisposition, setAiDisposition] = useState<'match' | 'remove_noise' | 'out_of_curriculum' | ''>('')
  const [aiDispositionReason, setAiDispositionReason] = useState('')
  const [aiBusy, setAiBusy] = useState(false)
  const [aiBatchBusy, setAiBatchBusy] = useState<'audit' | 'resolve' | 'reanalyze' | 'undo' | null>(null)
  const [aiBatchNotice, setAiBatchNotice] = useState('')
  const [aiBatchError, setAiBatchError] = useState('')
  const [aiUndoTopics, setAiUndoTopics] = useState<CourseTopic[] | null>(null)
  const [aiUndoMeta, setAiUndoMeta] = useState<CourseMeta | null>(null)
  const [file, setFile] = useState<File | null>(null)
  const [sourceUrl, setSourceUrl] = useState('')
  const [pastedTitle, setPastedTitle] = useState('')
  const [pastedText, setPastedText] = useState('')
  const [briefCopied, setBriefCopied] = useState(false)
  const [integrationsEnabled, setIntegrationsEnabled] = useState(false)
  const [documentsEnabled, setDocumentsEnabled] = useState(false)
  const [googlePicker, setGooglePicker] = useState<GooglePickerConfig | null>(null)
  const [uploadInitialTab, setUploadInitialTab] = useState<UploadSourceTab>('file')
  const [uploadOpen, setUploadOpen] = useState(false)
  const [goalExamDate, setGoalExamDate] = useState('')
  const [goalMinutes, setGoalMinutes] = useState('30')
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState('')
  const [topicFilter, setTopicFilter] = useState<TopicFilterKey>('all')
  const [focusedTopicID, setFocusedTopicID] = useState('')
  const [dashboard, setDashboard] = useState<CourseDashboard | null>(null)
  const [plan, setPlan] = useState<CoursePlan | null>(null)
  const [planError, setPlanError] = useState('')
  const [diagBusy, setDiagBusy] = useState(false)
  const [diagError, setDiagError] = useState('')
  const [diagSession, setDiagSession] = useState('')
  const [diagQuestion, setDiagQuestion] = useState<(GoalDiagStartRes & { map_id?: string }) | null>(null)
  const [diagAnswer, setDiagAnswer] = useState('')
  const [diagProofOrder, setDiagProofOrder] = useState<string[]>([])
  const [diagStartedAt, setDiagStartedAt] = useState(0)
  const [diagProgress, setDiagProgress] = useState<GoalDiagStartRes['progress'] | null>(null)
  const [diagDone, setDiagDone] = useState(false)
  const [resumeSession, setResumeSession] = useState('')
  const [announcement, setAnnouncement] = useState('')
  const [limits, setLimits] = useState<{ max_bytes: number; max_pages: number }>({ max_bytes: 64 << 20, max_pages: 200 })
  const fileInput = useRef<HTMLInputElement | null>(null)
  const graphSection = useRef<HTMLDivElement | null>(null)
  const stageHeading = useRef<HTMLDivElement | null>(null)
  const firstStage = useRef(true)
  const planKey = useRef('')
  const briefTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => () => {
    if (briefTimer.current) clearTimeout(briefTimer.current)
  }, [])

  useEffect(() => {
    if (typeof window === 'undefined') return
    const mapParam = new URLSearchParams(window.location.search).get('map')?.trim()
    if (mapParam) {
      setSelectedMapID(mapParam)
    }
  }, [])

  useEffect(() => {
    try {
      const saved = localStorage.getItem('mathua_course_merge_plan_progress')
      if (saved !== null) setMergePlanProgress(saved !== '0')
    } catch {
      // ignore storage failures
    }
  }, [])

  useEffect(() => {
    if (!map) return
    try {
      if (localStorage.getItem('mathua_course_tour_done') !== '1') setTourOpen(true)
    } catch {
      setTourOpen(true)
    }
  }, [map])

  useEffect(() => {
    if (firstStage.current) {
      firstStage.current = false
      return
    }
    stageHeading.current?.focus()
  }, [stage])

  useEffect(() => {
    if (stage !== 'review' && stage !== 'diagnostic') return
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setFocusedTopicID('')
        setStage('overview')
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [stage])

  useEffect(() => {
    if (!loggedIn) {
      setEntLoading(false)
      return
    }
    let live = true
    setEntLoading(true)
    setEntError('')
    getEntitlements()
      .then((next) => {
        if (!live) return
        setEntitlement(next)
        if (!next.capabilities.includes('course_mapper')) {
          setUpgrade(true)
          setEntLoading(false)
          return
        }
        getConfig()
          .then((cfg) => {
            if (!live || !cfg) return
            const hasIntegrations = cfg.integrations_enabled === true
            const hasDocuments = cfg.documents_enabled === true
            setIntegrationsEnabled(hasIntegrations)
            setDocumentsEnabled(hasDocuments)
            setGooglePicker(cfg.google_picker ?? null)
            if (typeof window !== 'undefined' && (hasIntegrations || hasDocuments)) {
              const params = new URLSearchParams(window.location.search)
              const connected = params.get('connected')
              if (connected) {
                setNotice(`Connected ${connected}. Pick a file from Cloud / Library to build a course map.`)
                setUploadInitialTab('cloud')
                setUploadOpen(true)
                params.delete('connected')
                const nextSearch = params.toString()
                const cleanUrl = `${window.location.pathname}${nextSearch ? `?${nextSearch}` : ''}`
                window.history.replaceState({}, '', cleanUrl)
              }
            }
          })
          .catch(() => {
            // Optional capability probe; never block Course Mapper on config load.
          })
        return listCourseMapper()
          .then((res) => {
            if (!live) return
            setDocuments(res.documents)
            setMaps(res.maps)
            if (res.limits) setLimits(res.limits)
          })
          .catch((err) => {
            if (!live) return
            if (getErrorStatus(err) === 403) setUpgrade(true)
            else setError(getErrorMessage(err))
          })
          .finally(() => {
            if (live) setEntLoading(false)
          })
      })
      .catch((err) => {
        if (!live) return
        setEntError(getErrorMessage(err))
        setEntLoading(false)
      })
    return () => {
      live = false
    }
  }, [loggedIn])

  useEffect(() => {
    if (!loggedIn || upgrade || !selectedMapID) return
    let live = true
    setLoading(true)
    setError('')
    Promise.all([
      getCourseMap(selectedMapID),
      getCourseMapperDashboard(selectedMapID, todayISO()),
      getGraph(),
    ])
      .then(([nextMap, nextDashboard, nextGraph]) => {
        if (!live) return
        setMap(nextMap)
        setDraftTopics(nextMap.topics)
        setMeta(nextMap.meta)
        setDashboard(nextDashboard)
        setPlan(nextDashboard.plan ?? null)
        setGraph(nextGraph.nodes)
        setSelectedTopic(null)
        setSelectedGraphConceptId(null)
        setAiTopicID('')
        setAiSuggestions([])
        setAiError('')
        setAiDisposition('')
        setAiDispositionReason('')
        setAiBatchNotice('')
        setAiBatchError('')
        setAiUndoTopics(null)
        setAiUndoMeta(null)
        // A selected course opens as a workspace, not as a hidden list row.
        // An explicit later navigation (Syllabus, Check, Plan) is preserved.
        setStage((current) => (current === 'home' || current === 'overview' ? 'overview' : current))
        setSelectedMapID(nextMap.id)
        planKey.current = ''
        try {
          setResumeSession(localStorage.getItem(`mathua_course_mapper_diag_${nextMap.id}`) ?? '')
        } catch {
          setResumeSession('')
        }
      })
      .catch((err) => {
        if (!live) return
        if (getErrorStatus(err) === 404) {
          setMap(null)
          setSelectedTopic(null)
          setSelectedMapID('')
          setStage('home')
          syncMapQuery('')
        } else if (getErrorStatus(err) === 403) {
          setUpgrade(true)
        } else {
          setError(getErrorMessage(err))
        }
      })
      .finally(() => {
        if (live) setLoading(false)
      })
    return () => {
      live = false
    }
  }, [loggedIn, selectedMapID, upgrade])

  useEffect(() => {
    if (!loggedIn) return
    const studentID = getUserInfo()?.student_id
    if (!studentID) return
    let live = true
    getProgress(studentID)
      .then((next) => {
        if (live) setProgress(next)
      })
      .catch(() => {
        // Progress is an enhancement. The graph still works without it.
      })
    return () => {
      live = false
    }
  }, [loggedIn, selectedMapID])

  const canUse = entitlement?.capabilities.includes('course_mapper') ?? false
  const activePlan = dashboard?.plan ?? plan

  const refreshList = async () => {
    const res = await listCourseMapper()
    setDocuments(res.documents)
    setMaps(res.maps)
    if (res.limits) setLimits(res.limits)
    return res
  }

  const openLesson = (id: string) => {
    if (!id) return
    setLessonConceptId(id)
    setAnnouncement('Lesson opened in the course workspace.')
  }

  const dismissTour = () => {
    setTourOpen(false)
    try { localStorage.setItem('mathua_course_tour_done', '1') } catch { /* ignore */ }
  }

  const syncMapQuery = (id: string) => {
    if (typeof window === 'undefined') return
    const params = new URLSearchParams(window.location.search)
    if (id) params.set('map', id)
    else params.delete('map')
    const nextSearch = params.toString()
    const nextUrl = `${window.location.pathname}${nextSearch ? `?${nextSearch}` : ''}`
    window.history.replaceState({}, '', nextUrl)
  }

  const openHome = () => {
    setStage('home')
    syncMapQuery('')
  }

  const openMap = (id: string, targetStage: Stage = 'overview') => {
    setSelectedMapID(id)
    setSelectedTopic(null)
    setSelectedGraphConceptId(null)
    setAiTopicID('')
    setAiSuggestions([])
    setAiError('')
    setFocusedTopicID('')
    setTopicFilter('all')
    setStage(targetStage)
    setAnnouncement(targetStage === 'review' ? 'Opening syllabus topics.' : 'Opening course overview.')
    syncMapQuery(id)
  }

  const openUploadModal = (droppedFile?: File, tab: UploadSourceTab = 'file') => {
    if (droppedFile) setFile(droppedFile)
    setUploadInitialTab(droppedFile ? 'file' : tab)
    setUploadError('')
    setUploadOpen(true)
  }

  const deleteLibraryDocument = async (docId: string, label: string) => {
    if (!window.confirm(`Delete "${label}", its map and its plan? This cannot be undone.`)) return
    setSaving(true)
    setError('')
    try {
      await deleteCourseDocument(docId)
      if (map?.document_id === docId) {
        setMap(null)
        setDraftTopics([])
        setMeta(null)
        setPlan(null)
        setDashboard(null)
        setSelectedMapID('')
        syncMapQuery('')
      }
      setNotice('The course document and its derived records were deleted.')
      await refreshList()
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const applyExtractedCourse = async (res: { document: CourseDocument; map: CourseMap }) => {
    let nextMap = res.map
    const minutes = Math.min(240, Math.max(15, Number(goalMinutes) || res.map.meta.daily_minutes || 30))
    if (res.map.topics.length > 0 && (goalExamDate || minutes !== res.map.meta.daily_minutes)) {
      const nextMeta: CourseMeta = {
        ...res.map.meta,
        daily_minutes: minutes,
        exam_date: goalExamDate
          ? { value: goalExamDate, status: 'explicit', source: 'your goal' }
          : res.map.meta.exam_date,
      }
      try {
        nextMap = await updateCourseMap(res.map.id, {
          meta: nextMeta,
          daily_minutes: minutes,
          topics: res.map.topics,
        })
      } catch {
        setError('The course was extracted, but your goal could not be saved. You can set it in the syllabus.')
      }
    }
    const mappedCount = nextMap.topics.filter((t) => t.concept_id && t.status !== 'rejected').length
    const unplacedCount = nextMap.topics.filter((t) => !t.concept_id && t.status !== 'rejected').length
    const nowIso = new Date().toISOString()
    setDocuments((current) => [res.document, ...current.filter((d) => d.id !== res.document.id)])
    setMaps((current) => [
      {
        id: nextMap.id,
        document_id: nextMap.document_id,
        status: nextMap.status,
        origin: nextMap.origin,
        empty_reason: nextMap.empty_reason,
        title: nextMap.meta.title?.value || res.document.filename,
        course_code: nextMap.meta.course_code?.value || '',
        institution: nextMap.meta.institution?.value || '',
        exam_date: nextMap.meta.exam_date?.value || '',
        topic_count: nextMap.topics.filter((t) => t.status !== 'rejected').length,
        mapped_count: mappedCount,
        unplaced_count: unplacedCount,
        daily_minutes: nextMap.meta.daily_minutes,
        created_at: nextMap.created_at || nowIso,
        updated_at: nextMap.updated_at || nowIso,
      },
      ...current.filter((m) => m.id !== nextMap.id),
    ])
    setUploadOpen(false)
    setMap(nextMap)
    setDraftTopics(nextMap.topics)
    setMeta(nextMap.meta)
    setPlan(null)
    setDashboard(null)
    setSelectedMapID(nextMap.id)
    planKey.current = ''
    setSelectedTopic(null)
    setSelectedGraphConceptId(null)
    setAiTopicID('')
    setAiSuggestions([])
    setAiError('')
    setStage('overview')
    if (nextMap.topics.length === 0) {
      setNotice('No topics were placed automatically. Add topics yourself or discard this map.')
      setAnnouncement('Document uploaded with no extracted topics.')
    } else {
      setNotice('The document was read. The graph shows what could be placed in the curriculum.')
      setAnnouncement('Document extracted. The course graph is ready.')
    }
    setFile(null)
    setSourceUrl('')
    setPastedTitle('')
    setPastedText('')
    if (fileInput.current) fileInput.current.value = ''
    syncMapQuery(nextMap.id)
  }

  const upload = async () => {
    if (!file) {
      setUploadError('Choose a PDF, DOCX, Markdown or plain text file first.')
      return
    }
    setUploading(true)
    setUploadError('')
    setNotice('')
    try {
      const res = await uploadCourseDocument(file)
      await applyExtractedCourse(res)
    } catch (err) {
      setUploadError(getErrorMessage(err))
      try {
        await refreshList()
      } catch {
        // the original error is the useful one
      }
    } finally {
      setUploading(false)
    }
  }

  const importFromUrl = async () => {
    const trimmed = sourceUrl.trim()
    if (!trimmed) {
      setUploadError('Enter a public https:// link first.')
      return
    }
    if (!/^https:\/\//i.test(trimmed)) {
      setUploadError('Only public https:// links are supported.')
      return
    }
    setUploading(true)
    setUploadError('')
    setNotice('')
    try {
      const res = await importCourseDocumentFromUrl(trimmed)
      await applyExtractedCourse(res)
    } catch (err) {
      setUploadError(getErrorMessage(err))
      try {
        await refreshList()
      } catch {
        // the original error is the useful one
      }
    } finally {
      setUploading(false)
    }
  }

  const importFromText = async () => {
    const body = pastedText.trim()
    if (!body) {
      setUploadError('Paste a syllabus, topic list or study outline first.')
      return
    }
    const cleanTitle = pastedTitle.trim()
    const markdown = cleanTitle && !body.startsWith('#')
      ? `# ${cleanTitle}\n\n${body}\n`
      : `${body}\n`
    const slug = (cleanTitle || 'pasted-syllabus')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '')
      .slice(0, 64) || 'pasted-syllabus'
    const syntheticFile = new File([markdown], `${slug}.md`, { type: 'text/markdown' })

    setUploading(true)
    setUploadError('')
    setNotice('')
    try {
      const res = await uploadCourseDocument(syntheticFile)
      await applyExtractedCourse(res)
    } catch (err) {
      setUploadError(getErrorMessage(err))
      try {
        await refreshList()
      } catch {
        // the original error is the useful one
      }
    } finally {
      setUploading(false)
    }
  }

  const handleImportedCloudMap = async (result: { mapId: string; created: boolean; filename: string }) => {
    setUploading(true)
    setUploadError('')
    setNotice('')
    try {
      let nextMap = await getCourseMap(result.mapId)
      const minutes = Math.min(240, Math.max(15, Number(goalMinutes) || nextMap.meta.daily_minutes || 30))
      if (result.created && nextMap.topics.length > 0 && (goalExamDate || minutes !== nextMap.meta.daily_minutes)) {
        const nextMeta: CourseMeta = {
          ...nextMap.meta,
          daily_minutes: minutes,
          exam_date: goalExamDate
            ? { value: goalExamDate, status: 'explicit', source: 'your goal' }
            : nextMap.meta.exam_date,
        }
        try {
          nextMap = await updateCourseMap(nextMap.id, {
            meta: nextMeta,
            daily_minutes: minutes,
            topics: nextMap.topics,
          })
        } catch {
          setError('The course was imported, but your goal could not be saved. You can set it in the syllabus.')
        }
      }
      await refreshList()
      setUploadOpen(false)
      setMap(nextMap)
      setDraftTopics(nextMap.topics)
      setMeta(nextMap.meta)
      setPlan(null)
      setDashboard(null)
      setSelectedMapID(nextMap.id)
      planKey.current = ''
      setSelectedTopic(null)
      setSelectedGraphConceptId(null)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setStage('overview')
      setNotice(
        result.created
          ? `Course map built from ${result.filename}.`
          : `Opened the existing course map for ${result.filename}.`,
      )
      setAnnouncement(
        result.created
          ? `Course map built from ${result.filename}.`
          : `Opened existing course map for ${result.filename}.`,
      )
      syncMapQuery(nextMap.id)
    } catch (err) {
      setUploadError(getErrorMessage(err))
    } finally {
      setUploading(false)
    }
  }

  const saveMap = async (): Promise<CourseMap | null> => {
    if (!map || !meta) return null
    setSaving(true)
    setSaveError('')
    try {
      const saved = await updateCourseMap(map.id, {
        meta,
        daily_minutes: meta.daily_minutes,
        topics: draftTopics,
      })
      setMap(saved)
      setDraftTopics(saved.topics)
      setMeta(saved.meta)
      setPlan(null)
      setDashboard(null)
      setNotice('The map was saved. Nothing has been added to your mastery or XP.')
      setAnnouncement('Course map saved.')
      return saved
    } catch (err) {
      setSaveError(getErrorMessage(err))
      return null
    } finally {
      setSaving(false)
    }
  }

  // A not-placed line can be put on the course without opening the whole
  // syllabus drawer. This is an explicit choice by the learner, so it is the
  // one place where a suggestion becomes confirmed without another click.
  const placeNotPlacedTopic = async (topic: CourseTopic, concept: { id: string; label: string }) => {
    if (!map || !meta || saving) return
    const before = draftTopics
    const nextTopics = draftTopics.map((entry) => (entry.id === topic.id
      ? {
          ...entry,
          concept_id: concept.id,
          concept_label: concept.label,
          confidence: 'medium' as const,
          status: 'confirmed' as const,
          student_confirmed: true,
          kp_ordinals: [],
        }
      : entry))
    setDraftTopics(nextTopics)
    setSaving(true)
    setError('')
    try {
      const saved = await updateCourseMap(map.id, { meta, daily_minutes: meta.daily_minutes, topics: nextTopics })
      setMap(saved)
      setDraftTopics(saved.topics)
      setMeta(saved.meta)
      setSelectedTopic(null)
      setSelectedGraphConceptId(concept.id)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setNotice(`“${topic.name}” is now placed as ${concept.label}.`)
      setAnnouncement(`Not placed line ${topic.name} is now placed as ${concept.label}.`)
    } catch (err) {
      setDraftTopics(before)
      setError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  // R9.3 / R10.6: Apply a section-rescued candidate via the dedicated endpoint
  // without reloading the page. The server keeps student_confirmed false so
  // the learner still confirms the map explicitly.
  const acceptRescueSuggestion = async (topicId: string, conceptId: string) => {
    if (!map || saving) return
    setSaving(true)
    setSaveError('')
    setError('')
    try {
      const updated = await acceptCourseTopicSuggestion(map.id, topicId, conceptId)
      setMap(updated)
      setDraftTopics(updated.topics)
      setMeta(updated.meta)
      setNotice('Suggested concept applied. Review and confirm when ready.')
      setAnnouncement('Suggested concept applied.')
    } catch (err) {
      const msg = getErrorMessage(err)
      setSaveError(msg)
      setError(msg)
    } finally {
      setSaving(false)
    }
  }

  // R9.5: Bulk actions in the review stage. Bulk accept never touches rows
  // that have no concept_id.
  const acceptAllHighConfidence = () => {
    setDraftTopics((current) =>
      current.map((topic) =>
        topic.status !== 'rejected' && topic.concept_id && topic.confidence === 'high'
          ? { ...topic, status: 'confirmed', student_confirmed: true }
          : topic,
      ),
    )
    setAnnouncement('Marked all high confidence mappings as confirmed.')
  }

  const acceptAllPlaced = () => {
    setDraftTopics((current) =>
      current.map((topic) =>
        topic.status !== 'rejected' && topic.concept_id
          ? { ...topic, status: 'confirmed', student_confirmed: true }
          : topic,
      ),
    )
    setAnnouncement('Marked all placed mappings as confirmed.')
  }

  const clearAllConfirmations = () => {
    setDraftTopics((current) =>
      current.map((topic) =>
        topic.status !== 'rejected' && topic.concept_id
          ? { ...topic, status: 'suggested', student_confirmed: false }
          : topic,
      ),
    )
    setAnnouncement('Cleared confirmation flags on placed mappings.')
  }

  const addSiblingTopic = (parent?: string) => {
    const added: CourseTopic = {
      id: `manual-${Date.now()}`,
      original_name: 'New topic',
      name: 'New topic',
      source_location: 'student addition',
      parent,
      confidence: 'unmatched',
      rationale: 'Added by the learner.',
      status: 'unmatched',
      student_confirmed: false,
    }
    setDraftTopics((current) => [...current, added])
    setAnnouncement('Added a sibling topic row.')
  }

  const discardEmptyDocument = async () => {
    if (!map || saving) return
    setSaving(true)
    setSaveError('')
    try {
      await deleteCourseDocument(map.document_id)
      setMap(null)
      setDraftTopics([])
      setMeta(null)
      setPlan(null)
      setDashboard(null)
      setSelectedTopic(null)
      setSelectedMapID('')
      planKey.current = ''
      setStage('home')
      setNotice('The empty map and document were discarded.')
      setAnnouncement('Empty map discarded.')
      syncMapQuery('')
      await refreshList()
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  // AI is a suggestion layer, never the mapper. The server shortlists
  // canonical candidates first; this call only asks which of those candidates
  // best matches the line. The learner still chooses.
  const askAIForMatch = async (topic: CourseTopic) => {
    if (!map || aiBusy) return
    setAiTopicID(topic.id)
    setAiSuggestions([])
    setAiError('')
    setAiDisposition('')
    setAiDispositionReason('')
    setAiBusy(true)
    try {
      const res = await suggestCourseTopic(map.id, topic.id)
      if (res.suggestions.length > 0) {
        setAiSuggestions(res.suggestions)
        setAiDisposition('match')
        setAnnouncement(`AI suggested ${res.suggestions.length} concepts for ${topic.name}.`)
        return
      }
      if (res.disposition === 'remove_noise' || res.disposition === 'out_of_curriculum') {
        setAiDisposition(res.disposition)
        setAiDispositionReason(res.disposition_reason ?? '')
        setAnnouncement(
          res.disposition === 'remove_noise'
            ? `AI flagged ${topic.name} as non-syllabus noise.`
            : `AI marked ${topic.name} as outside Mathua's current curriculum.`,
        )
        return
      }
      const messages: Record<string, string> = {
        disabled: 'AI suggestions are unavailable right now. Use a closest concept or fix the line.',
        no_candidates: 'There were no close concepts to ask about. Fix the line or leave it out.',
        failed: 'The AI suggestion could not be loaded. The closest concepts still work.',
        no_match: 'The AI did not find a better match. Use a closest concept or fix the line.',
        already_placed: 'This line is already placed.',
      }
      setAiError(messages[res.reason ?? 'no_match'] ?? messages.no_match)
    } catch (err) {
      setAiError(getErrorMessage(err))
    } finally {
      setAiBusy(false)
    }
  }

  const runAIAudit = async (onlyUnplaced: boolean) => {
    if (!map || aiBatchBusy || aiBusy) return
    setAiBatchError('')
    setAiBatchNotice('')
    setAiBatchBusy(onlyUnplaced ? 'resolve' : 'audit')
    try {
      let activeMap = map
      if (hasUnsavedChanges) {
        const saved = await saveMap()
        if (!saved) return
        activeMap = saved
      }
      const priorTopics = activeMap.topics.map((t) => ({ ...t }))
      const priorMeta = activeMap.meta ? { ...activeMap.meta } : null
      const res = await auditCourseMapWithAI(activeMap.id, onlyUnplaced)
      if (!res.used_ai) {
        const reasonMap: Record<string, string> = {
          disabled: 'No cloud AI model is connected yet. Connect a provider in the top bar or Settings -> AI Models.',
          no_unplaced: 'There are no unplaced topics left to resolve.',
          no_unconfirmed: 'Every active topic is already confirmed.',
          timeout: 'The AI model timed out while auditing the syllabus. Try again or switch to a faster model.',
          provider: 'The AI provider returned an error during the audit. Check your key or model in Settings.',
          daily_cap: 'Daily built-in AI allowance reached. Connect your own API key to continue.',
        }
        setAiBatchError(reasonMap[res.reason ?? 'provider'] ?? reasonMap.provider)
        return
      }
      const unitsAssigned = res.units_assigned_count ?? 0
      const metaUpdated = Boolean(res.meta_updated)
      const changed = res.removed_count > 0 || res.mapped_count > 0 || res.split_count > 0 || res.out_of_curriculum_count > 0 || unitsAssigned > 0 || metaUpdated
      if (res.map) {
        setMap(res.map)
        setDraftTopics(res.map.topics)
        setMeta(res.map.meta)
      }
      if (changed) {
        setAiUndoTopics(priorTopics)
        setAiUndoMeta(priorMeta)
      }
      const modelTag = res.provider
        ? res.model
          ? `${res.provider} (${res.model})`
          : res.provider
        : 'AI'
      const parts: string[] = []
      if (res.removed_count > 0) parts.push(`${res.removed_count} noise line${res.removed_count === 1 ? '' : 's'} moved to Removed`)
      if (res.mapped_count > 0) parts.push(`${res.mapped_count} mapped`)
      if (res.split_count > 0) parts.push(`${res.split_count} compound line${res.split_count === 1 ? '' : 's'} split into ${res.split_created_count}`)
      if (res.out_of_curriculum_count > 0) parts.push(`${res.out_of_curriculum_count} marked outside curriculum`)
      if (unitsAssigned > 0) parts.push(`${unitsAssigned} grouped into units`)
      if (metaUpdated) parts.push('updated course title/details')
      const msg = parts.length > 0
        ? `${modelTag}: ${parts.join(', ')}. Review in Needs check or Overview.`
        : `${modelTag} reviewed ${res.attempted_count} topics and found no changes needed.`
      setAiBatchNotice(msg)
      setAnnouncement(msg)
      await refreshList()
    } catch (err) {
      setAiBatchError(getErrorMessage(err))
    } finally {
      setAiBatchBusy(null)
    }
  }

  const resolveUnplacedWithAI = async () => {
    await runAIAudit(true)
  }

  const auditSyllabusWithAI = async () => {
    await runAIAudit(false)
  }

  const undoLastAIChanges = async () => {
    if (!map || !meta || !aiUndoTopics || aiBatchBusy) return
    setAiBatchError('')
    setAiBatchBusy('undo')
    try {
      const targetMeta = aiUndoMeta ?? meta
      const restored = await updateCourseMap(map.id, {
        meta: targetMeta,
        daily_minutes: targetMeta.daily_minutes,
        topics: aiUndoTopics,
      })
      setMap(restored)
      setDraftTopics(restored.topics)
      setMeta(restored.meta)
      setAiUndoTopics(null)
      setAiUndoMeta(null)
      setAiBatchNotice('AI cleanup changes were undone.')
      setAnnouncement('AI cleanup changes were undone.')
      await refreshList()
    } catch (err) {
      setAiBatchError(getErrorMessage(err))
    } finally {
      setAiBatchBusy(null)
    }
  }

  const reanalyzeWithAI = async (preserveConfirmed: boolean) => {
    if (!map || aiBatchBusy || aiBusy) return
    setAiBatchError('')
    setAiBatchNotice('')
    setAiBatchBusy('reanalyze')
    try {
      let activeMap = map
      if (hasUnsavedChanges) {
        const saved = await saveMap()
        if (!saved) return
        activeMap = saved
      }
      const priorTopics = activeMap.topics.map((t) => ({ ...t }))
      const res = await reanalyzeCourseMap(activeMap.id, preserveConfirmed)
      if (!res.used_ai) {
        const reasonMap: Record<string, string> = {
          disabled: 'No cloud AI model is connected yet. Connect a provider in the top bar or Settings -> AI Models.',
          timeout: 'The AI model timed out while re-analyzing the syllabus. Try again or pick a faster model.',
          provider: 'The AI provider returned an error while re-analyzing the syllabus. Check your key or model in Settings.',
          daily_cap: 'Daily built-in AI allowance reached. Connect your own API key to continue.',
        }
        setAiBatchError(reasonMap[res.reason ?? 'provider'] ?? reasonMap.provider)
        return
      }
      setAiUndoTopics(priorTopics)
      setMap(res.map)
      setDraftTopics(res.map.topics)
      setMeta(res.map.meta)
      setAiSuggestions([])
      setAiTopicID('')
      setAiError('')
      setAiDisposition('')
      setAiDispositionReason('')
      const modelTag = res.provider
        ? res.model
          ? `${res.provider} (${res.model})`
          : res.provider
        : 'AI'
      const keptNote = res.preserved_count > 0 ? ` (${res.preserved_count} confirmed kept)` : ''
      const msg = `Re-analyzed syllabus with ${modelTag}: ${res.topic_count} topics ready for review${keptNote}.`
      setAiBatchNotice(msg)
      setAnnouncement(msg)
      await refreshList()
    } catch (err) {
      setAiBatchError(getErrorMessage(err))
    } finally {
      setAiBatchBusy(null)
    }
  }

  const confirm = async () => {
    const saved = await saveMap()
    if (!saved) return
    setSaving(true)
    setSaveError('')
    try {
      const confirmed = await confirmCourseMap(saved.id)
      setMap(confirmed)
      setDraftTopics(confirmed.topics)
      setMeta(confirmed.meta)
      setPlan(null)
      setDashboard(null)
      setStage('overview')
      setNotice('The map is confirmed. The course graph is ready; the diagnostic will check what you already know without awarding XP or mastery.')
      setAnnouncement('Course map confirmed. The course overview is ready.')
    } catch (err) {
      setSaveError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const startDiagnostic = async () => {
    if (!map) return
    setDiagBusy(true)
    setDiagError('')
    setDiagDone(false)
    try {
      const res = await startCourseMapperDiagnostic(map.id)
      if (res.done) {
        setDiagDone(true)
        setDiagSession(res.session_id)
        setDiagProgress(res.progress ?? null)
        setAnnouncement('No diagnostic question was needed. You can build the plan.')
        return
      }
      setDiagSession(res.session_id)
      if (map) {
        try {
          localStorage.setItem(`mathua_course_mapper_diag_${map.id}`, res.session_id)
        } catch {
          // ignore storage failures
        }
      }
      setDiagQuestion(res)
      setDiagProgress(res.progress ?? null)
      setDiagAnswer('')
      setDiagProofOrder(proofInitialOrder(res.proof))
      setDiagStartedAt(Date.now())
      setAnnouncement('Diagnostic started. Answer at your own pace.')
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const finishPlan = async (sessionID?: string, freshKey = false) => {
    if (!map) return
    setDiagBusy(true)
    setPlanError('')
    try {
      const intentional = freshKey || (!!sessionID && !!plan)
      if (intentional || !planKey.current) planKey.current = newPlanKey()
      const built = await buildCourseMapperPlan(map.id, {
        daily_minutes: meta?.daily_minutes ?? 30,
        exam_date: dateInputValue(fieldValue(meta?.exam_date)),
        session_id: sessionID,
        reason: sessionID ? 'diagnostic' : freshKey || plan ? 'replan' : 'initial',
        idempotency_key: planKey.current,
        today: todayISO(),
      })
      setPlan(built)
      if (map) {
        try {
          localStorage.removeItem(`mathua_course_mapper_diag_${map.id}`)
        } catch {
          // ignore
        }
      }
      setResumeSession('')
      setStage('plan')
      setNotice('The plan uses your confirmed map, the prerequisite graph and the evidence you already have.')
      setAnnouncement('Study plan built.')
      const dash = await getCourseMapperDashboard(map.id, todayISO())
      setDashboard(dash)
    } catch (err) {
      setPlanError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const resumeDiagnostic = async () => {
    if (!resumeSession) return
    setDiagBusy(true)
    setDiagError('')
    try {
      const res = await resumeGoalDiagnostic(resumeSession)
      setDiagSession(res.session_id)
      if (res.done) {
        setDiagDone(true)
        setDiagProgress(res.progress ?? null)
        setDiagQuestion(null)
        return
      }
      setDiagQuestion({
        session_id: res.session_id,
        map_id: map?.id,
        concept_id: res.concept_id,
        concept_name: res.concept_name,
        question: res.question,
        grading_type: res.grading_type,
        proof: res.proof,
        answer_hint: res.answer_hint,
        answer_input_mode: res.answer_input_mode,
        progress: res.progress,
      })
      setDiagProgress(res.progress ?? null)
      setDiagAnswer('')
      setDiagProofOrder(proofInitialOrder(res.proof))
      setDiagStartedAt(Date.now())
      setAnnouncement('Diagnostic resumed.')
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const submitDiagnostic = async () => {
    if (!diagQuestion?.concept_id || !diagSession) return
    const answer = diagQuestion.proof
      ? proofAnswerForOrder(diagQuestion.proof, diagProofOrder)
      : diagAnswer.trim()
    if (!answer) {
      setDiagError('Choose an answer before checking it.')
      return
    }
    setDiagBusy(true)
    setDiagError('')
    try {
      const elapsed = Math.max(0.5, (Date.now() - diagStartedAt) / 1000)
      const res: GoalDiagAnswerRes = await submitGoalAnswer(diagSession, diagQuestion.concept_id, answer, elapsed)
      if (res.done) {
        setDiagDone(true)
        setDiagProgress(res.progress ?? null)
        setDiagQuestion(null)
        setAnnouncement('Diagnostic complete. Building the plan.')
        await finishPlan(diagSession)
        return
      }
      setDiagQuestion({
        session_id: diagSession,
        map_id: map?.id,
        concept_id: res.concept_id,
        concept_name: res.concept_name,
        question: res.question,
        grading_type: res.grading_type,
        proof: res.proof,
        answer_hint: res.answer_hint,
        answer_input_mode: res.answer_input_mode,
        progress: res.progress,
      })
      setDiagProgress(res.progress ?? null)
      setDiagAnswer('')
      setDiagProofOrder(proofInitialOrder(res.proof))
      setDiagStartedAt(Date.now())
      setAnnouncement('Next diagnostic question.')
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const deleteCurrentDocument = async () => {
    if (!map) return
    const ok = window.confirm('Delete this course document, its map and its plan? This cannot be undone.')
    if (!ok) return
    setSaving(true)
    setSaveError('')
    try {
      await deleteCourseDocument(map.document_id)
      setMap(null)
      setDraftTopics([])
      setMeta(null)
      setPlan(null)
      setDashboard(null)
      setSelectedTopic(null)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setSelectedMapID('')
      planKey.current = ''
      setStage('home')
      setNotice('The course document and its derived records were deleted.')
      setAnnouncement('Course document deleted.')
      syncMapQuery('')
      await refreshList()
    } catch (err) {
      setSaveError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const retryFailed = async (id: string) => {
    setSaving(true)
    setUploadError('')
    try {
      const res = await retryCourseDocument(id)
      setDocuments((current) => current.map((d) => d.id === id ? res.document : d))
      setMap(res.map)
      setDraftTopics(res.map.topics)
      setMeta(res.map.meta)
      setPlan(null)
      setDashboard(null)
      setSelectedMapID(res.map.id)
      setSelectedTopic(null)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setStage('overview')
      setNotice('The document was extracted on retry. The course graph is ready.')
      setAnnouncement('Document extracted. The course graph is ready.')
      syncMapQuery(res.map.id)
    } catch (err) {
      setUploadError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const deleteFailed = async (id: string) => {
    if (!window.confirm('Delete this failed upload?')) return
    setSaving(true)
    try {
      await deleteCourseDocument(id)
      setDocuments((current) => current.filter((d) => d.id !== id))
      setNotice('The failed upload was deleted.')
    } catch (err) {
      setUploadError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }



  const currentDocument = documents.find((doc) => doc.id === map?.document_id)
  const courseTitle = fieldValue(meta?.title) || currentDocument?.filename || 'Your course'
  const courseCode = fieldValue(meta?.course_code)
  const institution = fieldValue(meta?.institution)
  const examDate = fieldValue(meta?.exam_date) || plan?.exam_date || ''
  const dailyMinutes = meta?.daily_minutes || plan?.daily_minutes || 30
  const mappedTopics = draftTopics.filter((topic) => topic.concept_id && topic.status !== 'rejected')
  // The pipeline records its own provenance in the diagnostics it stores, so the
  // header can say how the draft was produced without a second field.
  const mapAssisted = (map?.diagnostics ?? []).some((entry) => entry.includes('extractor=ai_v2'))
  const courseConceptIDs = useMemo(
    () => [...new Set(mappedTopics.flatMap((topic) => (topic.concept_id ? [topic.concept_id] : [])))],
    [mappedTopics],
  )
  // The course graph shows the syllabus concepts first. Prerequisites are
  // context, not homework, so they stay behind a toggle instead of turning a
  // short syllabus into dozens of extra nodes.
  const courseGraphWithPrereqs = useMemo(() => {
    const byId = new Map(graph.map((concept) => [concept.id, concept]))
    const keep = new Set<string>()
    const visit = (id: string) => {
      if (keep.has(id)) return
      const concept = byId.get(id)
      if (!concept) return
      keep.add(id)
      for (const prerequisite of concept.prerequisites) visit(prerequisite)
    }
    for (const id of courseConceptIDs) visit(id)
    return graph.filter((concept) => keep.has(concept.id))
  }, [graph, courseConceptIDs])
  const coursePrerequisiteIDs = useMemo(
    () => courseGraphWithPrereqs.filter((concept) => !courseConceptIDs.includes(concept.id)).map((concept) => concept.id),
    [courseGraphWithPrereqs, courseConceptIDs],
  )
  const courseGraphConcepts = useMemo(
    () => (showPrerequisites ? courseGraphWithPrereqs : graph.filter((concept) => courseConceptIDs.includes(concept.id))),
    [graph, courseConceptIDs, courseGraphWithPrereqs, showPrerequisites],
  )
  // Build syllabus unit groupings in document order so the compact Overview
  // graph arranges multi-unit courses into clean visual bands.
  const { courseConceptGroups, hasCourseUnits } = useMemo(() => {
    const groups: Record<string, { label: string; order: number }> = {}
    const unitOrder = new Map<string, number>()
    let nextOrder = 0
    for (const topic of mappedTopics) {
      if (!topic.concept_id) continue
      const unit = topic.parent?.trim()
      if (!unit) continue
      let order = unitOrder.get(unit)
      if (order === undefined) {
        order = nextOrder++
        unitOrder.set(unit, order)
      }
      if (!groups[topic.concept_id]) {
        groups[topic.concept_id] = { label: unit, order }
      }
    }
    return { courseConceptGroups: groups, hasCourseUnits: unitOrder.size >= 2 }
  }, [mappedTopics])
  // When intermediate prerequisites are hidden, compute the transitive
  // reduction of the verified curriculum DAG restricted to courseConceptIDs.
  // Every arrow represents a real dependency path in Mathua's canonical DAG.
  const courseInducedEdges = useMemo(() => {
    if (showPrerequisites || courseConceptIDs.length < 2 || graph.length === 0) return []
    const byId = new Map(graph.map((c) => [c.id, c]))
    const courseSet = new Set(courseConceptIDs)
    const ancCache = new Map<string, Set<string>>()
    const getCourseAncestors = (id: string, visiting = new Set<string>()): Set<string> => {
      const cached = ancCache.get(id)
      if (cached) return cached
      const out = new Set<string>()
      if (visiting.has(id)) return out
      visiting.add(id)
      const node = byId.get(id)
      if (node) {
        for (const p of node.prerequisites) {
          if (courseSet.has(p)) out.add(p)
          for (const a of getCourseAncestors(p, visiting)) out.add(a)
        }
      }
      visiting.delete(id)
      ancCache.set(id, out)
      return out
    }
    const edges: { source: string; target: string; indirect: boolean }[] = []
    for (const target of courseConceptIDs) {
      const ancestors = getCourseAncestors(target)
      if (ancestors.size === 0) continue
      const directSet = new Set(byId.get(target)?.prerequisites ?? [])
      for (const source of ancestors) {
        let coveredByIntermediate = false
        for (const mid of ancestors) {
          if (mid !== source && getCourseAncestors(mid).has(source)) {
            coveredByIntermediate = true
            break
          }
        }
        if (!coveredByIntermediate) {
          edges.push({ source, target, indirect: !directSet.has(source) })
        }
      }
    }
    return edges
  }, [showPrerequisites, courseConceptIDs, graph])
  const courseConceptStatuses = useMemo(() => {
    const statuses: Record<string, GraphStatus> = {}
    for (const concept of courseGraphWithPrereqs) {
      statuses[concept.id] = masteryState(progress[concept.id])
    }
    return statuses
  }, [courseGraphWithPrereqs, progress])
  // The graph is a study workspace, not a mapping report. The current node is
  // the first course concept the learner has not learned yet. If they click a
  // different node, that selection wins until they clear it.
  const currentTopic = mappedTopics.find((topic) => topic.concept_id && !countsAsMastered(progress[topic.concept_id])) ?? mappedTopics[0] ?? null
  const activeConceptId = selectedGraphConceptId ?? selectedTopic?.concept_id ?? currentTopic?.concept_id ?? null
  const activeTopic = mappedTopics.find((topic) => topic.concept_id === activeConceptId) ?? null
  const activeConcept = courseGraphWithPrereqs.find((concept) => concept.id === activeConceptId) ?? null
  const activeLabel = activeConcept?.label || activeTopic?.concept_label || activeTopic?.name || 'Choose a concept'
  const lessonConcept = courseGraphWithPrereqs.find((concept) => concept.id === lessonConceptId) ?? null
  const lessonTitle = lessonConcept?.label || lessonConceptId
  const activeState = masteryState(activeConceptId ? progress[activeConceptId] : undefined)
  const activeCta = activeState === 'mastered' || activeState === 'decaying'
    ? 'Review concept'
    : activeState === 'learning' || activeState === 'practicing'
      ? 'Continue lesson'
      : 'Start lesson'
  const panelTopic = selectedTopic ?? activeTopic
  const panelConceptId = panelTopic?.concept_id || activeConceptId
  const activeStateLabel = activeState === 'mastered'
    ? 'Mastered'
    : activeState === 'decaying'
      ? 'Due for review'
      : activeState === 'learning' || activeState === 'practicing'
        ? 'In progress'
        : 'Not started'
  const unmatchedTopics = draftTopics.filter((topic) => !topic.concept_id && topic.status !== 'rejected')
  const activeTopics = draftTopics.filter((topic) => topic.status !== 'rejected')
  const hasUnsavedChanges = useMemo(() => {
    if (!map) return false
    try {
      return JSON.stringify(draftTopics) !== JSON.stringify(map.topics) || JSON.stringify(meta) !== JSON.stringify(map.meta)
    } catch {
      return false
    }
  }, [map, draftTopics, meta])
  const openReviewForTopic = (topicId = '', filter: TopicFilterKey = 'all') => {
    setFocusedTopicID(topicId)
    setTopicFilter(filter)
    setStage('review')
  }
  const addManualTopic = async (trimmed: string) => {
    const manual: CourseTopic = {
      id: `manual-${Date.now()}`,
      original_name: trimmed,
      name: trimmed,
      source_location: 'student addition',
      confidence: 'unmatched',
      rationale: 'Added by the learner.',
      status: 'unmatched',
      student_confirmed: false,
    }
    if (map && map.topics.length === 0 && draftTopics.length === 0) {
      setSaving(true)
      setSaveError('')
      try {
        const updated = await addCourseMapTopic(map.id, manual)
        setMap(updated)
        setDraftTopics(updated.topics)
        setMeta(updated.meta)
        return
      } catch (err) {
        setSaveError(getErrorMessage(err))
      } finally {
        setSaving(false)
      }
    }
    setDraftTopics((current) => [...current, manual])
  }
  // The fork's Study queue puts due reviews before new plan work. This course
  // page has one course, but the order is the same: review, then the next
  // scheduled topic, then the current node as the fallback.
  const duePlanItem = plan?.items.find((item) => !item.completed_at && item.kind === 'review') ?? null
  const nextPlanItem = plan?.items.find((item) => !item.completed_at && item.kind !== 'review') ?? null
  const studyNext = duePlanItem
    ? { kind: 'review' as const, title: duePlanItem.title, detail: `Due review · ${duePlanItem.minutes} min`, action: 'Review', conceptId: duePlanItem.concept_id }
    : nextPlanItem
      ? { kind: 'plan' as const, title: nextPlanItem.title, detail: `Next in plan${nextPlanItem.target_date ? ` · ${nextPlanItem.target_date}` : ' · unscheduled'}${nextPlanItem.part ? ` · part ${nextPlanItem.part}/${nextPlanItem.parts ?? nextPlanItem.part}` : ''}`, action: 'Start', conceptId: nextPlanItem.concept_id }
      : activeConceptId
        ? { kind: 'concept' as const, title: activeLabel, detail: activeStateLabel, action: activeCta === 'Start lesson' ? 'Start' : activeCta, conceptId: activeConceptId }
        : null
  const courseUnits = useMemo(() => {
    const groups = new Map<string, CourseTopic[]>()
    for (const topic of activeTopics) {
      if (!topic.concept_id) continue
      const key = topic.parent?.trim() || 'Course topics'
      const list = groups.get(key) ?? []
      list.push(topic)
      groups.set(key, list)
    }
    return [...groups.entries()].map(([name, topics]) => {
      const ids = [...new Set(topics.map((topic) => topic.concept_id as string))]
      const learned = ids.filter((id) => countsAsMastered(progress[id])).length
      const nextTopic = topics.find((topic) => topic.concept_id && !countsAsMastered(progress[topic.concept_id])) ?? topics[0]
      return { name, topics, total: ids.length, learned, nextTopic, percent: ids.length ? Math.round((learned / ids.length) * 100) : 0 }
    })
  }, [activeTopics, progress])
  const learnedCount = courseConceptIDs.filter((id) => countsAsMastered(progress[id])).length
  const inProgressCount = courseConceptIDs.filter((id) => {
    const state = masteryState(progress[id])
    return state === 'learning' || state === 'practicing'
  }).length
  const dueReviewCount = courseConceptIDs.filter((id) => masteryState(progress[id]) === 'decaying').length
  const courseProgress = courseConceptIDs.length > 0 ? Math.round((learnedCount / courseConceptIDs.length) * 100) : 0
  const beginDiagnostic = async () => {
    if (!map || diagBusy) return
    setDiagBusy(true)
    setDiagError('')
    try {
      if (map.status !== 'confirmed') {
        // Starting the check places the confident mappings. The server keeps
        // every low-confidence topic suggested, so it cannot be silently
        // confirmed or counted in the diagnostic.
        const confirmed = await confirmCourseMap(map.id)
        setMap(confirmed)
        setDraftTopics(confirmed.topics)
        setMeta(confirmed.meta)
      }
      setStage('diagnostic')
      await startDiagnostic()
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const selectGraphConcept = (id: string | null) => {
    setSelectedGraphConceptId(id)
    setSelectedTopic(id ? mappedTopics.find((topic) => topic.concept_id === id) ?? null : null)
  }

  const pickOnGraph = () => {
    setAnnouncement('Select a concept in the graph to open its lesson.')
    graphSection.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    graphSection.current?.focus({ preventScroll: true })
  }

  const togglePrerequisites = () => {
    const next = !showPrerequisites
    setShowPrerequisites(next)
    if (!next && selectedGraphConceptId && !courseConceptIDs.includes(selectedGraphConceptId)) {
      setSelectedGraphConceptId(null)
      setSelectedTopic(null)
    }
    setAnnouncement(next ? 'Prerequisite concepts are shown.' : 'Showing course concepts only.')
  }

  const copyStudyBrief = async () => {
    if (!map || !meta) return
    const brief = buildCourseStudyBrief({
      courseTitle,
      courseCode,
      institution,
      examDate: fieldValue(meta.exam_date),
      dailyMinutes: meta.daily_minutes,
      topics: draftTopics,
      progress,
      graph,
    })
    try {
      if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(brief)
      } else {
        throw new Error('clipboard unavailable')
      }
      setBriefCopied(true)
      setNotice('Study brief copied. Paste it into ChatGPT, Claude or any study tutor.')
      setAnnouncement('Study brief copied to clipboard.')
      if (briefTimer.current) clearTimeout(briefTimer.current)
      briefTimer.current = setTimeout(() => setBriefCopied(false), 2500)
    } catch {
      setError('Could not access the clipboard in this browser.')
    }
  }

  function openCourseTutor(opts?: { topicId?: string; conceptId?: string; unitName?: string }) {
    if (!map) return
    if (opts?.topicId || opts?.conceptId || opts?.unitName) {
      setTutorLaunch({
        mapId: map.id,
        topicId: opts.topicId,
        conceptId: opts.conceptId,
        unitName: opts.unitName,
      })
    } else {
      setTutorLaunch(null)
    }
    setStage('tutor')
  }

  function handleSelectShellTab(tab: CourseMapperTab) {
    if (tab === 'home') {
      openHome()
      return
    }
    if (tab === 'review') {
      openReviewForTopic('')
      return
    }
    setStage(tab)
  }

  const shellActiveTab: CourseMapperTab = stage === 'diagnostic' ? 'overview' : stage

  if (!loggedIn) {
    return (
      <CourseMapperShell
        activeTab="home"
        hasActiveCourse={false}
        hasPlan={false}
        mergePlanProgress={mergePlanProgress}
        topicsCount={0}
        onSelectTab={handleSelectShellTab}
      >
        <div className="mx-auto w-full max-w-3xl px-4 py-10 sm:px-6">
          <div className="border border-mathua-border bg-mathua-surface p-6 space-y-3">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">Mathua Plus</p>
            <h1 className="text-xl font-normal text-mathua-primary">Course Mapper</h1>
            <p className="text-sm text-mathua-primary">Sign in to map a course outline.</p>
            <p className="text-sm text-mathua-muted">
              Course Mapper is a private workspace for your own syllabus. It never publishes the document or adds it to the shared curriculum.
            </p>
            <Link
              href="/login"
              className="mt-2 inline-flex min-h-[42px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
            >
              Sign in
            </Link>
          </div>
        </div>
      </CourseMapperShell>
    )
  }

  if (entLoading) {
    return (
      <CourseMapperShell
        activeTab="home"
        hasActiveCourse={false}
        hasPlan={false}
        mergePlanProgress={mergePlanProgress}
        topicsCount={0}
        onSelectTab={handleSelectShellTab}
      >
        <div className="mx-auto w-full max-w-3xl px-4 py-10 sm:px-6">
          <Loading label="Checking your plan and course documents" />
        </div>
      </CourseMapperShell>
    )
  }

  if (entError) {
    return (
      <CourseMapperShell
        activeTab="home"
        hasActiveCourse={false}
        hasPlan={false}
        mergePlanProgress={mergePlanProgress}
        topicsCount={0}
        onSelectTab={handleSelectShellTab}
      >
        <div className="mx-auto w-full max-w-3xl px-4 py-10 sm:px-6">
          <div className="border border-mathua-red-faint bg-mathua-surface p-6 space-y-2" role="alert">
            <p className="text-sm text-mathua-primary">Could not check your plan.</p>
            <p className="font-mono text-xs text-mathua-muted">{entError}</p>
            <button
              type="button"
              onClick={() => window.location.reload()}
              className="mt-2 min-h-[40px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
            >
              Try again
            </button>
          </div>
        </div>
      </CourseMapperShell>
    )
  }

  if (upgrade || !canUse) {
    return (
      <CourseMapperShell
        activeTab="home"
        hasActiveCourse={false}
        hasPlan={false}
        mergePlanProgress={mergePlanProgress}
        topicsCount={0}
        onSelectTab={handleSelectShellTab}
      >
        <div className="mx-auto w-full max-w-3xl px-4 py-10 sm:px-6">
          <div className="border border-mathua-border bg-mathua-surface p-6 space-y-3">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">Mathua Plus</p>
            <h1 className="text-xl font-normal text-mathua-primary">Course Mapper</h1>
            <p className="text-sm text-mathua-primary">Course Mapper is a Mathua Plus capability.</p>
            <div className="flex flex-wrap gap-3 pt-1">
              <Link
                href="/upgrade"
                className="inline-flex min-h-[42px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
              >
                About Mathua Plus
              </Link>
              <Link
                href="/learn"
                className="inline-flex min-h-[42px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
              >
                Continue learning
              </Link>
              <Link
                href="/profile"
                className="inline-flex min-h-[42px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
              >
                Profile
              </Link>
            </div>
          </div>
        </div>
      </CourseMapperShell>
    )
  }

  const showOverviewRail = stage === 'overview' && Boolean(map) && draftTopics.length > 0

  const sourceRailNode = map ? (
    <CourseSourceRail
      embedded
      activeTopics={activeTopics}
      unmatchedTopics={unmatchedTopics}
      courseUnits={courseUnits}
      progress={progress}
      graph={graph}
      activeConceptId={activeConceptId}
      saving={saving}
      aiBusy={aiBusy}
      aiTopicID={aiTopicID}
      aiSuggestions={aiSuggestions}
      aiError={aiError}
      onSelectTopic={(topic) => {
        setSelectedTopic(topic)
        setSelectedGraphConceptId(topic.concept_id ?? null)
        setMobileRailOpen(false)
      }}
      onOpenLesson={(cid) => {
        setMobileRailOpen(false)
        openLesson(cid)
      }}
      onAcceptRescue={acceptRescueSuggestion}
      onPlaceTopic={placeNotPlacedTopic}
      onAskAI={askAIForMatch}
      onFixTopic={(topic) => {
        setMobileRailOpen(false)
        setSelectedTopic(topic)
        openReviewForTopic(topic.id, 'all')
      }}
      onReviewAllUnplaced={() => {
        setMobileRailOpen(false)
        openReviewForTopic('', 'unplaced')
      }}
    />
  ) : null

  return (
    <CourseMapperShell
      activeTab={shellActiveTab}
      hasActiveCourse={Boolean(map)}
      hasPlan={Boolean(plan)}
      mergePlanProgress={mergePlanProgress}
      topicsCount={activeTopics.length}
      onSelectTab={handleSelectShellTab}
      onOpenUpload={() => openUploadModal()}
      showRailToggle={showOverviewRail}
      railCollapsed={railCollapsed}
      onToggleRailCollapsed={() => setRailCollapsed((v) => !v)}
      mobileRailOpen={mobileRailOpen}
      onMobileRailOpenChange={setMobileRailOpen}
      mobileRailContent={sourceRailNode}
      courseSwitcher={
        map ? (
          <CourseSwitcher
            maps={maps}
            documents={documents}
            currentMapId={map.id}
            currentTitle={courseTitle}
            currentCode={courseCode}
            onSelectMap={(id) => openMap(id, 'overview')}
            onOpenLibrary={openHome}
            onOpenUpload={() => openUploadModal()}
          />
        ) : undefined
      }
    >
      <p className="sr-only" role="status" aria-live="polite">
        {announcement}
      </p>
      <div ref={stageHeading} tabIndex={-1} className="sr-only outline-none" />

      {(notice || error) && (
        <div className="mx-auto w-full max-w-6xl px-4 pt-4 sm:px-6 lg:px-8 space-y-2">
          {notice ? (
            <p className="border border-mathua-green-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-primary" role="status">
              {notice}
            </p>
          ) : null}
          {error ? (
            <p className="border border-mathua-red-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-red" role="alert">
              {error}
            </p>
          ) : null}
        </div>
      )}

      {loading ? (
        <div className="mx-auto w-full max-w-6xl px-4 py-10 sm:px-6 lg:px-8">
          <Loading label="Loading your course" />
        </div>
      ) : null}

      {stage === 'home' && !loading ? (
        <div className="mx-auto w-full max-w-6xl px-4 py-6 sm:px-6 lg:px-8 space-y-5">
          <div className="border-b border-mathua-border pb-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">Course Mapper</p>
            <h1 className="mt-1 text-2xl font-normal tracking-tight text-mathua-primary">Your courses</h1>
            <p className="mt-1 max-w-3xl text-xs text-mathua-secondary leading-relaxed">
              Upload a syllabus, import a public link or paste an outline. Open its knowledge graph, launch lessons or Socratic Tutor and track your exam plan privately.
            </p>
          </div>

          {maps.length === 0 ? (
            <div className="max-w-3xl space-y-4">
              {documents.filter((d) => d.status === 'failed').length > 0 ? (
                <div className="border border-mathua-red-faint bg-mathua-surface p-4">
                  <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-red">Failed uploads</h2>
                  <ul className="mt-2 divide-y divide-mathua-border">
                    {documents
                      .filter((d) => d.status === 'failed')
                      .map((doc) => (
                        <li key={doc.id} className="py-2">
                          <p className="text-sm text-mathua-primary break-words">{doc.filename}</p>
                          <p className="mt-1 font-mono text-[10px] text-mathua-red break-words">{doc.error}</p>
                          <div className="mt-2 flex flex-wrap gap-2">
                            <button
                              type="button"
                              onClick={() => retryFailed(doc.id)}
                              disabled={saving}
                              className="min-h-[36px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                            >
                              Retry
                            </button>
                            <button
                              type="button"
                              onClick={() => deleteFailed(doc.id)}
                              disabled={saving}
                              className="min-h-[36px] border border-mathua-red-faint px-3 font-mono text-xs text-mathua-red disabled:opacity-50"
                            >
                              Delete
                            </button>
                          </div>
                        </li>
                      ))}
                  </ul>
                </div>
              ) : null}
              <UploadModal
                inline
                file={file}
                onFileChange={setFile}
                fileInputRef={fileInput}
                sourceUrl={sourceUrl}
                onSourceUrlChange={setSourceUrl}
                pastedTitle={pastedTitle}
                onPastedTitleChange={setPastedTitle}
                pastedText={pastedText}
                onPastedTextChange={setPastedText}
                integrationsEnabled={integrationsEnabled}
                documentsEnabled={documentsEnabled}
                googlePicker={googlePicker}
                initialTab={uploadInitialTab}
                goalExamDate={goalExamDate}
                onGoalExamDateChange={setGoalExamDate}
                goalMinutes={goalMinutes}
                onGoalMinutesChange={setGoalMinutes}
                uploading={uploading}
                uploadError={uploadError}
                limitText={courseMapperLimitText(limits)}
                onUpload={upload}
                onImportUrl={importFromUrl}
                onImportText={importFromText}
                onImportedCloudMap={handleImportedCloudMap}
                onSetUploadError={setUploadError}
                onClearError={() => setUploadError('')}
              />
            </div>
          ) : (
            <CourseLibrary
              maps={maps}
              documents={documents}
              saving={saving}
              onOpenMap={(id) => openMap(id, 'overview')}
              onFixMap={(id) => openMap(id, 'review')}
              onDeleteDocument={deleteLibraryDocument}
              onRetryFailed={retryFailed}
              onDeleteFailed={deleteFailed}
              onOpenUpload={openUploadModal}
            />
          )}
        </div>
      ) : null}

      <UploadModal
        open={uploadOpen}
        onClose={() => setUploadOpen(false)}
        file={file}
        onFileChange={setFile}
        fileInputRef={fileInput}
        sourceUrl={sourceUrl}
        onSourceUrlChange={setSourceUrl}
        pastedTitle={pastedTitle}
        onPastedTitleChange={setPastedTitle}
        pastedText={pastedText}
        onPastedTextChange={setPastedText}
        integrationsEnabled={integrationsEnabled}
        documentsEnabled={documentsEnabled}
        googlePicker={googlePicker}
        initialTab={uploadInitialTab}
        goalExamDate={goalExamDate}
        onGoalExamDateChange={setGoalExamDate}
        goalMinutes={goalMinutes}
        onGoalMinutesChange={setGoalMinutes}
        uploading={uploading}
        uploadError={uploadError}
        limitText={courseMapperLimitText(limits)}
        onUpload={upload}
        onImportUrl={importFromUrl}
        onImportText={importFromText}
        onImportedCloudMap={handleImportedCloudMap}
        onSetUploadError={setUploadError}
        onClearError={() => setUploadError('')}
      />

      {stage === 'overview' && map && meta ? (
        <CourseOverviewPane
          map={map}
          currentDocument={currentDocument}
          courseCode={courseCode}
          courseTitle={courseTitle}
          institution={institution}
          mapAssisted={mapAssisted}
          draftTopics={draftTopics}
          activeTopics={activeTopics}
          mappedTopics={mappedTopics}
          unmatchedTopics={unmatchedTopics}
          courseConceptIDs={courseConceptIDs}
          coursePrerequisiteIDs={coursePrerequisiteIDs}
          courseGraphConcepts={courseGraphConcepts}
          courseConceptStatuses={courseConceptStatuses}
          activeConceptId={activeConceptId}
          activeConcept={activeConcept}
          activeTopic={activeTopic}
          panelTopic={panelTopic}
          panelConceptId={panelConceptId}
          activeLabel={activeLabel}
          activeStateLabel={activeStateLabel}
          activeCta={activeCta}
          studyNext={studyNext}
          examDate={examDate}
          dailyMinutes={dailyMinutes}
          learnedCount={learnedCount}
          inProgressCount={inProgressCount}
          dueReviewCount={dueReviewCount}
          courseProgress={courseProgress}
          showPrerequisites={showPrerequisites}
          canGroupWithAI={!hasCourseUnits && courseConceptIDs.length >= 8 && !showPrerequisites}
          aiOrganizeBusy={aiBatchBusy === 'audit'}
          aiOrganizeNotice={aiBatchNotice}
          aiOrganizeError={aiBatchError}
          saving={saving}
          diagBusy={diagBusy}
          diagError={diagError}
          briefCopied={briefCopied}
          tourOpen={tourOpen}
          railCollapsed={railCollapsed}
          graphSectionRef={graphSection}
          sourceRailElement={sourceRailNode}
          graphElement={
            loading && graph.length === 0 && courseConceptIDs.length > 0 ? (
              <div className="flex h-[360px] items-center justify-center border border-mathua-border bg-mathua-surface">
                <Loading label="Drawing the course graph" />
              </div>
            ) : (
              <ConceptGraphFlow
                concepts={courseGraphConcepts}
                conceptStatuses={courseConceptStatuses}
                onPathNodes={courseConceptIDs}
                contextIds={coursePrerequisiteIDs}
                dimUnrelated={false}
                compact
                conceptGroups={hasCourseUnits && !showPrerequisites ? courseConceptGroups : undefined}
                extraEdges={!showPrerequisites ? courseInducedEdges : undefined}
                theme={theme}
                selectedId={activeConceptId}
                onSelectionChange={selectGraphConcept}
                onLearn={openLesson}
              />
            )
          }
          onDismissTour={dismissTour}
          onCopyStudyBrief={copyStudyBrief}
          onFixSyllabus={() => openReviewForTopic('')}
          onOpenReviewForTopic={(tid) => openReviewForTopic(tid)}
          onDiscardEmptyDocument={discardEmptyDocument}
          onOpenLesson={openLesson}
          onOpenTutor={openCourseTutor}
          onPickOnGraph={pickOnGraph}
          onBeginDiagnostic={beginDiagnostic}
          onTogglePrerequisites={togglePrerequisites}
          onOrganizeWithAI={() => void auditSyllabusWithAI()}
        />
      ) : null}

      {stage === 'review' && map && meta ? (
        <div className="mx-auto w-full max-w-6xl px-4 py-5 sm:px-6 lg:px-8 min-w-0">
          <TopicsWorkspace
            map={map}
            meta={meta}
            currentDocument={currentDocument}
            draftTopics={draftTopics}
            graph={graph}
            saving={saving}
            saveError={saveError}
            hasUnsavedChanges={hasUnsavedChanges}
            initialFilter={topicFilter}
            focusedTopicID={focusedTopicID}
            aiBusy={aiBusy}
            aiTopicID={aiTopicID}
            aiSuggestions={aiSuggestions}
            aiError={aiError}
            aiDisposition={aiDisposition}
            aiDispositionReason={aiDispositionReason}
            aiBatchBusy={aiBatchBusy}
            aiBatchNotice={aiBatchNotice}
            aiBatchError={aiBatchError}
            canUndoAIChanges={Boolean(aiUndoTopics)}
            onChangeTopic={(index, next) =>
              setDraftTopics((current) => current.map((t, i) => (i === index ? next : t)))
            }
            onAcceptSuggestion={acceptRescueSuggestion}
            onAskAI={askAIForMatch}
            onAuditSyllabusWithAI={auditSyllabusWithAI}
            onResolveUnplacedWithAI={resolveUnplacedWithAI}
            onReanalyzeWithAI={reanalyzeWithAI}
            onUndoAIChanges={undoLastAIChanges}
            onAddSibling={addSiblingTopic}
            onAddManualTopic={addManualTopic}
            onAcceptAllHigh={acceptAllHighConfidence}
            onAcceptAllPlaced={acceptAllPlaced}
            onClearAllConfirmations={clearAllConfirmations}
            onUpdateMeta={setMeta}
            onSaveMap={saveMap}
            onConfirmMap={confirm}
            onDeleteDocument={deleteCurrentDocument}
            onClose={() => {
              setFocusedTopicID('')
              setStage('overview')
            }}
          />
        </div>
      ) : null}

      {stage === 'tutor' && map ? (
        <div className="flex flex-1 flex-col min-w-0" data-testid="course-socratic-studio">
          <SocraticStudio
            launchRequest={
              tutorLaunch
                ? {
                    surface: 'course_topic',
                    map_id: tutorLaunch.mapId,
                    topic_id: tutorLaunch.topicId,
                    concept_id: tutorLaunch.conceptId,
                    unit_name: tutorLaunch.unitName,
                  }
                : null
            }
            onLaunchConsumed={() => setTutorLaunch(null)}
            suggestedConcepts={courseGraphWithPrereqs.map((c) => ({
              id: c.id,
              label: c.label,
            }))}
            fullPageHref={`/reasoning?tab=tutor&map=${encodeURIComponent(map.id)}`}
          />
        </div>
      ) : null}

      {(stage === 'plan' || stage === 'dashboard') && map ? (
        <div className="mx-auto w-full max-w-6xl px-4 py-6 sm:px-6 lg:px-8 space-y-6 min-w-0">
          {stage === 'plan' && plan ? (
            <CoursePlanPane
              plan={plan}
              planError={planError}
              mergePlanProgress={mergePlanProgress}
              onToggleMergePlanProgress={(next) => {
                setMergePlanProgress(next)
                try {
                  localStorage.setItem('mathua_course_merge_plan_progress', next ? '1' : '0')
                } catch {
                  /* ignore */
                }
              }}
              onOpenProgress={() => setStage('dashboard')}
              onOpenLesson={openLesson}
              onOpenTutor={(cid) => openCourseTutor({ conceptId: cid })}
            />
          ) : null}

          {(stage === 'dashboard' || (stage === 'plan' && mergePlanProgress)) && dashboard ? (
            <CourseProgressPane
              courseTitle={fieldValue(meta?.title) || 'Your course'}
              dashboard={dashboard}
              activePlan={activePlan}
              mergePlanProgress={mergePlanProgress}
              planError={planError}
              diagBusy={diagBusy}
              saving={saving}
              onFixSyllabus={() => setStage('review')}
              onReplan={() => finishPlan(undefined, true)}
              onBuildPlan={() => finishPlan()}
              onDeleteCourse={deleteCurrentDocument}
              onOpenLesson={openLesson}
              onOpenTutor={(cid) => openCourseTutor({ conceptId: cid })}
            />
          ) : null}
        </div>
      ) : null}

      {stage === 'diagnostic' && map ? (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-2 sm:p-4"
          role="dialog"
          aria-modal="true"
          aria-label="Find your level"
          onClick={(event) => {
            if (event.target === event.currentTarget) setStage('overview')
          }}
        >
          <div className="max-h-full w-full max-w-2xl overflow-y-auto border border-mathua-border bg-mathua-bg shadow-xl">
            <div className="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-mathua-border bg-mathua-bg px-4 py-3">
              <p className="text-sm text-mathua-primary">Find your level</p>
              <button
                type="button"
                onClick={() => setStage('overview')}
                aria-label="Close"
                title="Close"
                className="inline-flex h-9 w-9 shrink-0 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
              >
                <Close size={16} />
              </button>
            </div>
            <div className="p-4">
              <div className="border border-mathua-border bg-mathua-surface p-4">
                <h2 className="text-lg text-mathua-primary">Placement check</h2>
                <p className="mt-2 text-sm text-mathua-muted">
                  This uses the same diagnostic engine as the rest of Mathua. It can save and resume, awards no XP or mastery and skips concepts where your evidence is already strong.
                </p>
                {diagError ? (
                  <p className="mt-3 text-sm text-mathua-red" role="alert">
                    {diagError}
                  </p>
                ) : null}
                {diagDone ? (
                  <div className="mt-4">
                    <p className="text-sm text-mathua-primary">The diagnostic is complete.</p>
                    <p className="mt-1 text-sm text-mathua-muted">
                      The plan uses the evidence from this run. It will not silently reassess every mastered concept.
                    </p>
                    <button
                      type="button"
                      onClick={() => finishPlan(diagSession)}
                      disabled={diagBusy}
                      className="mt-3 min-h-[42px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                    >
                      {diagBusy ? 'Building...' : 'Build the plan'}
                    </button>
                  </div>
                ) : diagQuestion ? (
                  <div className="mt-4">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                      {diagQuestion.concept_name ?? diagQuestion.concept_id}
                    </p>
                    <p className="mt-2 whitespace-pre-wrap text-sm text-mathua-primary break-words">
                      {diagQuestion.question}
                    </p>
                    {diagQuestion.answer_hint ? (
                      <p className="mt-2 font-mono text-[10px] text-mathua-muted">{diagQuestion.answer_hint}</p>
                    ) : null}
                    <div className="mt-3">
                      {diagQuestion.proof ? (
                        <ProofInput
                          proof={diagQuestion.proof as ProofItem}
                          order={diagProofOrder}
                          onChange={setDiagProofOrder}
                          disabled={diagBusy}
                        />
                      ) : (
                        <MathAnswerInput
                          id="course-mapper-diagnostic-answer"
                          value={diagAnswer}
                          onChange={setDiagAnswer}
                          onSubmit={submitDiagnostic}
                          gradingType={diagQuestion.grading_type ?? 'numeric'}
                          conceptId={diagQuestion.concept_id ?? ''}
                          inputMode={diagQuestion.answer_input_mode}
                          disabled={diagBusy}
                          ariaLabel="Diagnostic answer"
                          placeholder="Your answer"
                        />
                      )}
                    </div>
                    <div className="mt-3 flex flex-wrap gap-2">
                      <button
                        type="button"
                        onClick={submitDiagnostic}
                        disabled={diagBusy}
                        className="min-h-[42px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                      >
                        {diagBusy ? 'Checking...' : 'Check answer'}
                      </button>
                      <button
                        type="button"
                        onClick={() => finishPlan()}
                        disabled={diagBusy}
                        className="min-h-[42px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted disabled:opacity-50"
                      >
                        Skip the diagnostic
                      </button>
                    </div>
                    {diagProgress ? (
                      <p className="mt-3 font-mono text-[10px] text-mathua-muted">
                        Question {diagProgress.answered} of an estimated {diagProgress.estimated_total}. This is a budget, not a promise.
                      </p>
                    ) : null}
                  </div>
                ) : (
                  <div className="mt-4 flex flex-wrap gap-2">
                    {resumeSession ? (
                      <button
                        type="button"
                        onClick={resumeDiagnostic}
                        disabled={diagBusy}
                        className="min-h-[42px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                      >
                        Resume saved diagnostic
                      </button>
                    ) : null}
                    <button
                      type="button"
                      onClick={beginDiagnostic}
                      disabled={diagBusy}
                      className="min-h-[42px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                    >
                      {diagBusy ? 'Starting...' : 'Start the diagnostic'}
                    </button>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      ) : null}

      {lessonConceptId ? (
        <div
          className="fixed inset-0 z-[60] flex flex-col overflow-hidden bg-mathua-bg"
          role="dialog"
          aria-modal="true"
          aria-label="Lesson workspace"
          data-testid="course-lesson-panel"
        >
          <div className="sticky top-0 z-10 shrink-0 flex flex-nowrap items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-4 py-2">
            <div className="min-w-0 flex-1">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Lesson</p>
              <p className="truncate text-sm text-mathua-primary">{lessonTitle}</p>
            </div>
            <div className="flex flex-nowrap shrink-0 items-center gap-2">
              <Link
                href={`/learn?concept=${encodeURIComponent(lessonConceptId)}`}
                className="inline-flex h-9 items-center border border-mathua-border px-3 font-mono text-xs text-mathua-primary whitespace-nowrap"
              >
                Open full page
              </Link>
              <button
                type="button"
                onClick={() => setLessonConceptId('')}
                aria-label="Close lesson"
                title="Close lesson"
                className="inline-flex h-9 w-9 shrink-0 items-center justify-center border border-mathua-blue bg-mathua-surface text-mathua-blue hover:bg-mathua-blue-faint"
              >
                <Close size={16} />
              </button>
            </div>
          </div>
          <div className="min-h-0 flex-1 overflow-y-auto">
            <div className="mx-auto max-w-3xl px-4 py-4">
              <LearnStepper key={lessonConceptId} conceptId={lessonConceptId} />
            </div>
          </div>
        </div>
      ) : null}
    </CourseMapperShell>
  )
}

function courseMapperLimitText(limits: { max_bytes: number; max_pages: number }): string {
  const mb = Math.max(1, Math.round(limits.max_bytes / (1024 * 1024)))
  return `PDF, DOCX, Markdown or plain text, up to ${mb} MB. Long or scanned PDFs read the table of contents automatically.`
}
