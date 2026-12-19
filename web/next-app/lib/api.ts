import { API_BASE } from './apiBase'
import { getAuthHeaders, authedFetch, setToken, getGuestToken, newRequestID, REQUEST_ID_HEADER } from './auth'
import { z } from 'zod'

export { API_BASE }

export const PrereqInfoSchema = z.object({
  id: z.string(),
  label: z.string(),
  status: z.string(),
  mastery_pct: z.number(),
})

const AuthResSchema = z.object({
  token: z.string(),
  student_id: z.string(),
  name: z.string(),
  diagnostic_completed: z.boolean(),
})

const EntitlementSchema = z.object({
  plan: z.string(),
  status: z.string(),
  premium: z.boolean(),
  contributor: z.boolean().optional(),
  access_source: z.string().optional(),
  capabilities: z.array(z.string()),
})

const ScoresSchema = z.object({
  lifetime_points: z.number(),
  weekly_score: z.number(),
  speed_bonus: z.number(),
  concepts_mastered: z.number(),
  current_streak: z.number(),
  level: z.string(),
  xp_total: z.number(),
  xp_today: z.number(),
  daily_xp_goal: z.number(),
  spaced_reps: z.record(z.string(), z.number()).optional(),
  avg_learning_speed: z.number().optional(),
  xp_since_quiz: z.number().optional(),
  quiz_due: z.boolean().optional(),
  quiz_active: z.boolean().optional(),
  // Server policy, not a client constant. This is the scheduling gate, not a
  // learner-facing number: the interface says when a check is ready.
  quiz_gate_xp: z.number().optional(),
})

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- zod parse boundary: input is untrusted by design
function validateResponse<T>(schema: z.ZodType<T>, data: unknown, name: string): T {
  const result = schema.safeParse(data)
  if (!result.success) {
    console.error(`API validation error (${name}):`, result.error.issues)
    throw new Error(`API response validation failed for ${name}`)
  }
  return result.data as T
}

const GraphNodeSchema = z.object({
  id: z.string(),
  label: z.string(),
  domain: z.string(),
  prerequisites: z.array(z.string()),
  grading_type: z.string().optional(),
})

const GraphResSchema = z.object({
  nodes: z.array(GraphNodeSchema),
  count: z.number().optional(),
})

export const ConceptProgressSchema = z.object({
  concept_id: z.string().optional(),
  status: z.string(),
  streak: z.number(),
  best_streak: z.number().optional(),
  avg_response_time: z.number().optional(),
  attempts: z.number().optional(),
  completed: z.boolean().optional(),
  /**
   * Attainment, 0..1, derived server-side from the status tier and progress within it.
   *
   * The graph used to recompute this as `streak / mastery_threshold.streak`, from a
   * *bundled* copy of the corpus. That was wrong twice over: the streak resets on every
   * tier advance, so the bar fell from 100% to ~10% three times on the way up, and a
   * bundled threshold silently disagrees with the server's whenever the corpus is
   * rebuilt. Optional so a payload predating the field still parses.
   */
  mastery_pct: z.number().optional(),
})

const ProgressMapSchema = z.record(z.string(), ConceptProgressSchema)

const WeaknessEntrySchema = z.object({
  id: z.string(),
  label: z.string(),
  weakness: z.number().optional(),
})

const WeaknessResSchema = z.object({
  by_domain: z.record(z.string(), z.array(WeaknessEntrySchema)),
})

const LessonInfoSchema = z.object({
  title: z.string(),
  body: z.string().optional(),
  concepts: z.array(z.string()),
  progress: z.record(z.string(), ConceptProgressSchema).optional(),
  prerequisites: z.array(PrereqInfoSchema).optional(),
  dependents: z.array(PrereqInfoSchema).optional(),
})

const LessonsResSchema = z.object({
  lessons: z.record(z.string(), z.array(LessonInfoSchema)),
})

export interface StartSessionRes {
  student_id: string
  session_id: string
  question: Question | null
}

export interface Question {
  concept_id: string
  concept_name: string
  question: string
  is_review: boolean
  attempt_id?: string
  lesson?: {
    Title: string
    Body: string
    Concepts: string[]
  }
  diagram?: string
  grading_type?: string
  // Public statements for a structured proof item. The key stays on the
  // server; this is everything a host needs to render the arrangement.
  proof?: ProofItem
  scaffold_active?: boolean
  scaffold_step?: number
  scaffold_total?: number
}

export interface AnswerRes {
  result: AnswerResult | null
  next_question: Question | null
  done: boolean
}

export interface AnswerResult {
  correct: boolean
  feedback: string
  new_status: string
  /** Authoritative mastery evidence score 0..1, from internal/mastery.BuildEvidence. */
  evidence_score: number
  /** The same score in plain language. Presentational; claims nothing about retention. */
  evidence_band: string
  explanation: string
  streak: number
  required_streak: number
  xp: number
  xp_adjustment?: number
  xp_note?: string
  xp_reason_code?: string
  xp_source?: 'performance' | 'effort' | 'legacy'
  expected_answer: string
  /** Graded fraction, 0..1. Partial proof credit travels here. */
  score?: number
  ungraded?: boolean
  scaffold_active?: boolean
  scaffold_step?: number
  scaffold_total?: number
  /** One sentence naming the mistake, when it is certain. Empty otherwise. */
  diagnosis?: string
}

export interface GraphRes {
  nodes: {
    id: string
    label: string
    domain: string
    prerequisites: string[]
    grading_type: string
  }[]
  count: number
}

export type LeaderboardView = 'weekly' | 'monthly' | 'all_time'

// No student id reaches the browser. `id` is a username (or a one-way
// derivation of the account id), which is what the avatar route and React keys
// use; a guest id would have been a credential on a public page.
export type AccountBadgeKind = 'contributor' | 'plus'

export interface LeaderboardEntry {
  rank: number
  id: string
  name: string
  avatar?: LeaderboardAvatar
  xp: number
  xp_total: number
  mastered: number
  level: string
  league?: string
  league_xp?: number
  badge?: AccountBadgeKind
  is_me?: boolean
}

export interface LeaderboardAvatar {
  kind: 'custom' | 'generated'
  url?: string
  style?: string
  version?: number
}

export interface LeaderboardPosition {
  rank: number
  xp: number
  eligible: boolean
  guest?: boolean
  in_page: boolean
}

export interface LeaderboardBoard {
  view: LeaderboardView
  period_kind?: LeaderboardView
  period_start?: string
  period_end?: string
  final?: boolean
  earliest_anchor?: string
  page: number
  page_size: number
  total: number
  total_pages: number
  entries: LeaderboardEntry[]
  me?: LeaderboardPosition
  // Kept for one release so a cached bundle can read a weekly response.
  week_start?: string
  week_end?: string
}

export interface Scores {
  lifetime_points: number
  weekly_score: number
  speed_bonus: number
  concepts_mastered: number
  current_streak: number
  level: string
  xp_total: number
  xp_today: number
  daily_xp_goal: number
  spaced_reps?: Record<string, number>
  avg_learning_speed?: number
  paused_until?: string
  // Quiz gate signal (backend); absent on old mocks.
  xp_since_quiz?: number
  quiz_due?: boolean
  quiz_active?: boolean
  quiz_gate_xp?: number
}

export interface ConceptProgress {
  concept_id?: string
  status: string
  streak: number
  best_streak?: number
  avg_response_time?: number
  attempts?: number
  mastery_pct?: number
  // Set by the lesson-completion endpoint (PR1, server-owned). Optional so
  // pre-PR1 payloads keep validating; unlock rules treat absent as false.
  completed?: boolean
  placement_seeded?: boolean
  is_provisional?: boolean
}

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- catch value: unknown is the correct error contract
export function isConflictError(err: unknown): boolean {
  return err instanceof Error && (err as { status?: number }).status === 409
}

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- catch value: unknown is the correct error contract
export function isTooQuickError(err: unknown): boolean {
  return err instanceof Error && (err as { status?: number }).status === 400
}

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- catch value: unknown is the correct error contract
export function isNotFoundError(err: unknown): boolean {
  return err instanceof Error && (err as { status?: number }).status === 404
}

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- catch value: unknown is the correct error contract
export function getErrorStatus(err: unknown): number | undefined {
  if (err instanceof Error) {
    const s = (err as { status?: number }).status
    if (typeof s === 'number') return s
  }
  return undefined
}

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- catch value: unknown is the correct error contract
export function getErrorMessage(err: unknown): string {
  if (err instanceof Error) {
    const e = err as { serverMessage?: string }
    if (typeof e.serverMessage === 'string' && e.serverMessage) return e.serverMessage
    return err.message
  }
  return String(err)
}

// oxlint-disable-next-line anti-slop/no-unknown-parameters -- API failures are catch values
export function getTopicLockedPrerequisites(err: unknown): string[] | null {
  if (!(err instanceof Error)) return null
  const e = err as Error & { status?: number; code?: string; prerequisiteConceptIds?: string[] }
  return e.status === 403 && e.code === 'TOPIC_LOCKED' ? e.prerequisiteConceptIds ?? [] : null
}

async function throwWithResponse(res: Response, fallbackMsg: string): Promise<never> {
  let serverMessage = ''
  let code: string | undefined
  let prerequisiteConceptIds: string[] | undefined
  try {
    const data = await res.json() as { error?: string | { code?: string; message?: string; details?: { prerequisiteConceptIds?: unknown } } }
    if (data && typeof data.error === 'string') serverMessage = data.error
    else if (data?.error && typeof data.error === 'object') {
      if (typeof data.error.message === 'string') serverMessage = data.error.message
      if (typeof data.error.code === 'string') code = data.error.code
      const ids = data.error.details?.prerequisiteConceptIds
      if (Array.isArray(ids)) prerequisiteConceptIds = ids.filter((id): id is string => typeof id === 'string')
    }
  } catch { /* ignore json parse */ }
  const msg = serverMessage ? `${fallbackMsg}: ${serverMessage}` : fallbackMsg
  throw Object.assign(new Error(msg), { status: res.status, serverMessage, code, prerequisiteConceptIds })
}

export async function getProgress(studentID: string): Promise<Record<string, ConceptProgress>> {
  const headers = { ...getAuthHeaders() } satisfies Record<string, string>
  const res = await authedFetch(`${API_BASE}/api/progress/${studentID}`, { headers })
  if (!res.ok) return {}
  return validateResponse(ProgressMapSchema, await res.json(), 'getProgress') as Record<string, ConceptProgress>
}

export async function getScores(studentID: string): Promise<Scores> {
  const headers = { ...getAuthHeaders() } satisfies Record<string, string>
  const res = await authedFetch(`${API_BASE}/api/scores/${studentID}`, { headers })
  if (!res.ok) throw new Error(`Scores fetch failed: ${res.status}`)
  return validateResponse(ScoresSchema, await res.json(), 'getScores') as Scores
}

export async function getGraph(): Promise<GraphRes> {
  const res = await authedFetch(`${API_BASE}/api/graph`)
  if (!res.ok) throw new Error(`Graph fetch failed: ${res.status}`)
  return validateResponse(GraphResSchema, await res.json(), 'getGraph') as GraphRes
}

export interface DomainSummary {
  id: string
  conceptCount: number
  masteredCount: number
  unlockedCount: number
  inProgressCount: number
}

export interface TopicSummary {
  conceptId: string
  title: string
  state: string
  depth: number
}

export interface DomainDetail {
  domain: { id: string }
  topics: TopicSummary[]
}

/**
 * The curriculum browser's data. The server decides each domain's counts and
 * each topic's state; the client only renders them (ADR-042). Fails soft to an
 * empty list so a network blip degrades to the empty state, never to a crash.
 */
export async function getCurriculumDomains(): Promise<DomainSummary[]> {
  const res = await authedFetch(`${API_BASE}/api/curriculum/domains`, { cache: 'no-store' })
  if (!res.ok) return []
  const data = (await res.json()) as { domains?: DomainSummary[] }
  return data.domains ?? []
}

export async function getCurriculumDomain(domainId: string): Promise<DomainDetail | null> {
  const res = await authedFetch(`${API_BASE}/api/curriculum/domains/${encodeURIComponent(domainId)}`, { cache: 'no-store' })
  if (!res.ok) return null
  return res.json() as Promise<DomainDetail>
}

export async function getLeaderboard(
  view: LeaderboardView,
  page: number,
  pageSize = 25,
  anchor?: string,
): Promise<LeaderboardBoard> {
  const params = new URLSearchParams({ view, page: String(page), page_size: String(pageSize) })
  if (anchor && view !== 'all_time') params.set('anchor', anchor)
  const res = await authedFetch(`${API_BASE}/api/leaderboard?${params.toString()}`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load the leaderboard')
  const data = (await res.json()) as Partial<LeaderboardBoard>
  // A deploy in progress can pair this bundle with the previous API, whose
  // response was a bare array. Render the error state rather than crash on
  // `entries.length` underneath the error boundary.
  if (!data || !Array.isArray(data.entries)) {
    throw new Error('The leaderboard response was not a page')
  }
  return data as LeaderboardBoard
}

export interface LeagueMemberLine {
  rank: number
  id: string
  name: string
  avatar?: LeaderboardAvatar
  xp: number
  badge?: AccountBadgeKind
  is_me?: boolean
}

export interface MyLeague {
  week: string
  week_start: string
  week_end: string
  final?: boolean
  earliest_week?: string
  movement?: 'up' | 'down' | 'stay' | 'new' | string
  from_tier?: string
  to_tier?: string
  tier: string
  league_no: number
  size: number
  promote: number
  demote: number
  members: LeagueMemberLine[]
  me?: { rank: number; xp: number }
}

// A signed-in learner's own league. Unauthenticated callers get null rather
// than an error: "sign in to compete" is an answer, not a failure.
export async function getMyLeague(week?: string): Promise<MyLeague | null> {
  const params = week ? `?week=${encodeURIComponent(week)}` : ''
  const res = await authedFetch(`${API_BASE}/api/leagues${params}`, { cache: 'no-store' })
  if (res.status === 401) return null
  if (!res.ok) await throwWithResponse(res, 'Could not load your league')
  return res.json() as Promise<MyLeague>
}

export interface ShareReport {
  // The share link identifies one learner by display name. No internal student
  // id is returned: it is a bearer-claim handle for credential-less guest rows.
  name: string
  scores: Scores
  activity: DailyActivity[]
  progress: Record<string, ConceptProgress>
  weakness: Record<string, number>
  attempts?: AttemptRecord[]
}

export interface AttemptRecord {
  session_id: string
  // Optional because the share report omits it; authenticated attempt history
  // still includes the caller's own id.
  student_id?: string
  concept_id: string
  concept_name?: string
  answer: string
  expected: string
  correct: boolean
  elapsed_seconds: number
  timestamp: string
  question: string
  source: string
  explanation: string
}

export interface AttemptsRes {
  attempts: AttemptRecord[]
  total: number
}

export async function getAttempts(params?: {
  source?: string
  concept_id?: string
  incorrect_only?: boolean
  limit?: number
  offset?: number
}): Promise<AttemptsRes> {
  const q = new URLSearchParams()
  if (params?.source) q.set('source', params.source)
  if (params?.concept_id) q.set('concept_id', params.concept_id)
  if (params?.incorrect_only) q.set('incorrect_only', '1')
  if (params?.limit != null) q.set('limit', String(params.limit))
  if (params?.offset) q.set('offset', String(params.offset))
  const qs = q.toString()
  const res = await authedFetch(`${API_BASE}/api/attempts${qs ? `?${qs}` : ''}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) throw new Error(`Attempts fetch failed: ${res.status}`)
  return res.json()
}

export async function enableShare(): Promise<{ enabled: boolean; token: string }> {
  const res = await authedFetch(`${API_BASE}/api/share`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ enabled: true }),
  })
  if (!res.ok) throw new Error(`Enable share failed: ${res.status}`)
  return res.json()
}

export async function disableShare(): Promise<void> {
  await authedFetch(`${API_BASE}/api/share`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ enabled: false }),
  })
}

export async function getShareReport(token: string): Promise<ShareReport | null> {
  const res = await authedFetch(`${API_BASE}/api/share/${encodeURIComponent(token)}`, { cache: 'no-store' })
  if (!res.ok) return null
  return res.json()
}

export interface CourseProgress {
  total: number
  mastered: number
  pct: number
  days_remaining: number
}

export interface CourseStatus {
  id: string
  name: string
  grade: string
  description: string
  targets: string[]
  progress?: CourseProgress
}

export async function getTranscript(): Promise<CourseStatus[]> {
  const res = await authedFetch(`${API_BASE}/api/transcript`, { headers: { ...getAuthHeaders() }, cache: 'no-store' })
  if (!res.ok) return []
  const data = await res.json()
  return data.courses ?? []
}

export interface EfficacyReport {
  concepts_touched: number
  first_pass_rate: number
  second_pass_rate: number
  avg_attempts_per_concept: number
  total_attempts: number
}

export async function getEfficacy(): Promise<EfficacyReport | null> {
  const res = await authedFetch(`${API_BASE}/api/efficacy`, { headers: { ...getAuthHeaders() } })
  if (!res.ok) return null
  return res.json()
}

export interface EfficacyWeek {
  week_start: string
  attempts: number
  concepts_touched: number
  first_pass_rate: number
  second_pass_rate: number
  active_students: number
}

export interface EfficacyTrend {
  weeks: EfficacyWeek[]
  total_students: number
  returning_students: number
  retention_rate: number
  first_pass_trend: number
}

// Product-wide longitudinal efficacy (weekly first-pass rate + retention).
export async function getEfficacyTrend(): Promise<EfficacyTrend | null> {
  const res = await authedFetch(`${API_BASE}/api/efficacy/trend`, { headers: { ...getAuthHeaders() } })
  if (!res.ok) return null
  return res.json()
}

export interface GooglePickerConfig {
	client_id: string
	api_key: string
	app_id: string
}

export interface ConfigRes {
	auth_enabled: boolean
	google_client_id?: string
	google_picker?: GooglePickerConfig
	providers?: string[]
	/**
	 * Whether optional AI augmentation is configured on the server. A boolean
	 * only: the provider chain, model ids and per-identity quota are operational
	 * detail the client has no use for. When this is false the AI calls below
	 * are not attempted and the deterministic paths stand alone.
	 */
	ai_enabled?: boolean
	/**
	 * Whether the friends surface is exposed. The storage layer ships dark, so
	 * a deployment without MATHUA_FRIENDS=on answers 404 on every friends route
	 * and the navigation must not offer a page that cannot load.
	 */
	friends_enabled?: boolean
	/**
	 * Whether the integrations surface is exposed. The backend keeps it dark
	 * unless the operator enables it; a false value means no provider is
	 * configured and the settings link must not promise a page that cannot load.
	 */
	integrations_enabled?: boolean
	/**
	 * Whether encrypted BYOK AI provider keys can be stored in the learner's
	 * credential vault.
	 */
	byok_enabled?: boolean
	/**
	 * Whether the read-only document assistant is exposed. True only when a
	 * model chain and the document library are both configured; the page hides
	 * its form otherwise rather than offering a control that cannot work.
	 */
	agent_enabled?: boolean
	/**
	 * Whether the pending-change surface is exposed. Approvals carry the only
	 * path to an applied write; a false value means no proposal can be decided.
	 */
	approvals_enabled?: boolean
	/**
	 * Whether the document library is exposed. The backend keeps it dark
	 * unless an object store is configured, so a false value means nothing can
	 * be imported or stored on this deployment.
	 */
	documents_enabled?: boolean
	/**
	 * Whether extracted text is available. Extraction needs the document
	 * library, so this is only true when documents are also enabled.
	 */
	extractions_enabled?: boolean
	/**
	 * Whether a background worker is draining the durable queue. When this is
	 * false the library offers only the inline read, because a queued run would
	 * sit until somebody started one.
	 */
	jobs_enabled?: boolean
	/**
	 * The one price list Mathua sells, in minor units. The server owns these
	 * numbers so the pricing page, the checkout and the tests cannot drift.
	 */
	plus_pricing?: PlusPricing
	/** Whether Paddle checkout is configured and enabled on this server. */
	checkout_available?: boolean
}

/**
 * PlusPricing mirrors billing.PlusPricing in Go. Amounts are minor units of
 * `currency`; the page divides by 100 only for display.
 */
export interface PlusPricing {
	currency: string
	monthly_minor: number
	annual_minor: number
	annual_monthly_equivalent_minor: number
	savings_percent: number
	annual_billed_upfront: boolean
	trial_days: number
}

export async function getConfig(): Promise<ConfigRes | null> {
	const res = await authedFetch(`${API_BASE}/api/config`)
	if (!res.ok) return null
	return res.json()
}

export interface IntegrationProvider {
  name: string
  label: string
  scopes: string[]
  /** `files` for a document source, `courses` for a class list, absent otherwise. */
  kind?: string
  configured: boolean
}

export interface IntegrationConnection {
  provider: string
  external_account_id: string
  scopes: string[]
  expires_at?: string
  updated_at: string
}

export interface IntegrationsResponse {
  enabled: boolean
  /** True while the deployment has paused provider access at runtime. */
  paused: boolean
  providers: IntegrationProvider[]
  connections: IntegrationConnection[]
}

/** List the provider catalog and this learner's connected accounts. */
export async function listIntegrations(): Promise<IntegrationsResponse> {
  const res = await authedFetch(`${API_BASE}/api/integrations`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load connected apps')
  const data = (await res.json()) as Partial<IntegrationsResponse>
  return {
    enabled: data.enabled === true,
    paused: data.paused === true,
    providers: Array.isArray(data.providers) ? data.providers : [],
    connections: Array.isArray(data.connections) ? data.connections : [],
  }
}

/** Start a server-side OAuth flow. The response is the provider URL to visit. */
export async function startIntegration(provider: string, returnTo: string): Promise<{ url: string }> {
  const res = await authedFetch(`${API_BASE}/api/integrations/${encodeURIComponent(provider)}/start`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ return_to: returnTo }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not start the connection')
  const data = (await res.json()) as { url?: string }
  if (!data.url) throw new Error('The connection did not return a sign-in address')
  return { url: data.url }
}

export interface IntegrationDocument {
  id: string
  name: string
  provider: string
  external_id: string
  content_type: string
  size: number
  sha256: string
  state: string
  extraction_version?: string
  created_at: string
  updated_at: string
}

/**
 * Copy one selected provider file into the learner's library. The server
 * downloads it through the stored grant, so the browser never receives the
 * bytes or a token. Repeating the call with the same file and bytes returns
 * the existing document rather than creating a second one.
 */
export async function importIntegrationFile(
  provider: string,
  input: { account?: string; fileID: string; name?: string },
): Promise<IntegrationDocument> {
  const res = await authedFetch(`${API_BASE}/api/integrations/${encodeURIComponent(provider)}/import`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ account: input.account, file_id: input.fileID, name: input.name }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not import the file')
  return (await res.json()) as IntegrationDocument
}

export interface IntegrationBatchResult {
  imported: IntegrationDocument[]
  failed: { file_id: string; error: string }[]
}

/**
 * Copy several selected provider files in one request. Each file keeps its own
 * digest and idempotency, and a failure on one file does not discard the files
 * that already succeeded, so the response carries both lists.
 */
export async function importIntegrationFiles(
  provider: string,
  input: { account?: string; files: { fileID: string; name?: string }[] },
): Promise<IntegrationBatchResult> {
  const res = await authedFetch(`${API_BASE}/api/integrations/${encodeURIComponent(provider)}/import-batch`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      account: input.account,
      files: input.files.map(file => ({ file_id: file.fileID, name: file.name })),
    }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not import the files')
  const data = (await res.json()) as Partial<IntegrationBatchResult>
  return {
    imported: Array.isArray(data.imported) ? data.imported : [],
    failed: Array.isArray(data.failed) ? data.failed : [],
  }
}

/** List the learner's imported documents. No bytes are included. */
export async function listDocuments(): Promise<IntegrationDocument[]> {
  const res = await authedFetch(`${API_BASE}/api/documents`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load your library')
  const data = (await res.json()) as { documents?: IntegrationDocument[] }
  return Array.isArray(data.documents) ? data.documents : []
}

/** Remove one imported document and its stored bytes. */
export async function deleteDocument(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/documents/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) await throwWithResponse(res, 'Could not delete the document')
}

/**
 * One citable page. `number` is the PDF page and is 0 when the format does not
 * paginate; `ordinal` always orders the pages inside a version.
 */
export interface ExtractionPage {
  number: number
  ordinal: number
  heading?: string
  text: string
  sha256: string
}

/** One recorded extraction version. A version is immutable once written. */
export interface DocumentExtraction {
  id: string
  document_id: string
  version: number
  algorithm: string
  content_type: string
  page_count: number
  sha256: string
  created_at: string
  pages: ExtractionPage[]
}

/** Record a new extraction version for an imported document. */
export async function extractDocument(documentID: string): Promise<DocumentExtraction> {
  const res = await authedFetch(`${API_BASE}/api/documents/${encodeURIComponent(documentID)}/extract`, {
    method: 'POST',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not read the text of that document')
  return (await res.json()) as DocumentExtraction
}

/** Read a recorded extraction version. The newest is returned when version is omitted. */
export async function getDocumentExtraction(
  documentID: string,
  version?: number,
): Promise<DocumentExtraction | null> {
  const query = version ? `?version=${version}` : ''
  const res = await authedFetch(`${API_BASE}/api/documents/${encodeURIComponent(documentID)}/extraction${query}`, {
    cache: 'no-store',
  })
  if (res.status === 404) return null
  if (!res.ok) await throwWithResponse(res, 'Could not read the extraction')
  return (await res.json()) as DocumentExtraction
}

/** The state of one queued extraction run. It carries no payload or token. */
export interface ExtractionJobStatus {
  job_id: string
  status: string
  attempts: number
  last_error?: string
}

/**
 * Queue an extraction instead of waiting for it inside the request. The inline
 * extractDocument path stays available, so a deployment without a worker is
 * not left without a way to read a document.
 */
export async function enqueueDocumentExtraction(documentID: string): Promise<ExtractionJobStatus> {
  const res = await authedFetch(
    `${API_BASE}/api/documents/${encodeURIComponent(documentID)}/extraction-job`,
    { method: 'POST' },
  )
  if (!res.ok) await throwWithResponse(res, 'Could not start the background read')
  return (await res.json()) as ExtractionJobStatus
}

/** Report the newest queued run for a document, or null when there is none. */
export async function getDocumentExtractionJob(documentID: string): Promise<ExtractionJobStatus | null> {
  const res = await authedFetch(
    `${API_BASE}/api/documents/${encodeURIComponent(documentID)}/extraction-job`,
    { cache: 'no-store' },
  )
  if (res.status === 404) return null
  if (!res.ok) await throwWithResponse(res, 'Could not read the background job')
  return (await res.json()) as ExtractionJobStatus
}

/**
 * One passage the server read while answering. `page` is the PDF page and is 0
 * when the format does not paginate; `ordinal` orders the passage inside the
 * extraction version. The server collects these, never the model.
 */
export interface AgentCitation {
  document_id: string
  document_name: string
  extraction_version: number
  page: number
  ordinal: number
  heading?: string
  sha256: string
}

/** One answer from the read-only document assistant. */
export interface AgentAnswer {
  answer: string
  citations: AgentCitation[]
  truncated: boolean
  tool_calls: number
  provider?: string
}

/**
 * Ask the document assistant a question. The assistant can only read what the
 * learner already imported and read; it holds no tool that writes a plan, a
 * concept or an edge, so an answer is always advisory.
 */

export interface CourseMapImport {
  mapId: string
  created: boolean
}

/**
 * Build a course map from a document already in the library. The server uses
 * the recorded extraction, so the file is not parsed again, and it refuses to
 * replace a map the learner may already have edited. A refusal is not an
 * error: it reports the existing map and `created: false`.
 */
export async function importCourseMap(documentID: string): Promise<CourseMapImport> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/import`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ document_id: documentID }),
  })
  if (res.status === 409) {
    const data = (await res.json().catch(() => null)) as { map_id?: string } | null
    if (data?.map_id) return { mapId: data.map_id, created: false }
  }
  if (!res.ok) await throwWithResponse(res, 'Could not build a course map from this file')
  const data = (await res.json()) as { id?: string }
  if (!data.id) throw new Error('The course map did not return an id')
  return { mapId: data.id, created: true }
}

export async function askAgent(question: string): Promise<AgentAnswer> {
  const res = await authedFetch(`${API_BASE}/api/agent/ask`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ question }),
  })
  if (!res.ok) await throwWithResponse(res, 'The assistant could not answer')
  const data = (await res.json()) as Partial<AgentAnswer>
  return {
    answer: typeof data.answer === 'string' ? data.answer : '',
    citations: Array.isArray(data.citations) ? data.citations : [],
    truncated: data.truncated === true,
    tool_calls: typeof data.tool_calls === 'number' ? data.tool_calls : 0,
    provider: data.provider,
  }
}

export interface ApprovalChange {
  field: string
  before: string
  after: string
}

export interface ApprovalProposal {
  id: string
  kind: string
  target_type: string
  target_id: string
  summary: string
  changes: ApprovalChange[]
  status: string
  proposed_by: string
  created_at: string
  expires_at: string
  decided_at?: string
}

/** Pending changes waiting for a learner decision. Never contains a payload. */
export async function listApprovals(): Promise<ApprovalProposal[]> {
  const res = await authedFetch(`${API_BASE}/api/approvals`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load pending changes')
  const data = (await res.json()) as { proposals?: ApprovalProposal[] }
  return Array.isArray(data.proposals) ? data.proposals : []
}

/** Apply or discard one proposal. Only the learner can decide. */
export async function decideApproval(id: string, decision: 'approve' | 'reject'): Promise<ApprovalProposal> {
  const res = await authedFetch(`${API_BASE}/api/approvals/${encodeURIComponent(id)}/${decision}`, {
    method: 'POST',
  })
  if (!res.ok) await throwWithResponse(res, decision === 'approve' ? 'The change could not be applied' : 'The change could not be rejected')
  const data = (await res.json()) as { proposal?: ApprovalProposal }
  if (!data.proposal) throw new Error('The decision did not return a proposal')
  return data.proposal
}

/** Remove one connected external account. The operation is idempotent. */
export async function disconnectIntegration(provider: string, externalAccountID: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/integrations/${encodeURIComponent(provider)}/disconnect`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ external_account_id: externalAccountID }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not disconnect the account')
}

export interface IntegrationFile {
  /** Set by the client from the provider it was listed under. */
  provider?: string
  id: string
  name: string
  mime_type: string
  size?: number
  modified_time?: string
  web_view_link?: string
}

export interface IntegrationFilesResponse {
  files: IntegrationFile[]
  next_page_token?: string
}

/**
 * List the files one connected account can see. This is a metadata read: it
 * returns names, types and dates, never content and never a token, and it never
 * imports anything by itself.
 */
export async function listIntegrationFiles(
  provider: string,
  options: { account?: string; name?: string; mime?: string[]; pageToken?: string; pageSize?: number } = {},
): Promise<IntegrationFilesResponse> {
  const params = new URLSearchParams()
  if (options.account) params.set('account', options.account)
  if (options.name) params.set('name', options.name)
  for (const mime of options.mime ?? []) params.append('mime', mime)
  if (options.pageToken) params.set('page_token', options.pageToken)
  if (options.pageSize) params.set('page_size', String(options.pageSize))
  const suffix = params.toString()
  const res = await authedFetch(
    `${API_BASE}/api/integrations/${encodeURIComponent(provider)}/files${suffix ? `?${suffix}` : ''}`,
    { cache: 'no-store' },
  )
  if (!res.ok) await throwWithResponse(res, 'Could not read the files')
  const data = (await res.json()) as Partial<IntegrationFilesResponse>
  return {
    files: Array.isArray(data.files) ? data.files : [],
    next_page_token: data.next_page_token || undefined,
  }
}

/**
 * One class in a read-only course provider. It carries no roster and no grade.
 */
export interface IntegrationCourse {
  id: string
  name: string
  section?: string
  room?: string
  state?: string
  alternate_link?: string
}

/**
 * One published title in a class. The description is truncated by the server,
 * and no submission or grade is ever read.
 */
export interface IntegrationCoursework {
  id: string
  course_id: string
  title: string
  description?: string
  work_type?: string
  state?: string
  due_date?: string
  alternate_link?: string
}

export interface IntegrationCoursesResponse {
  courses: IntegrationCourse[]
  next_page_token?: string
}

export interface IntegrationCourseworkResponse {
  coursework: IntegrationCoursework[]
  next_page_token?: string
}

/** List the active classes this connected account can see. */
export async function listIntegrationCourses(
  provider: string,
  options: { account?: string; pageToken?: string } = {},
): Promise<IntegrationCoursesResponse> {
  const params = new URLSearchParams()
  if (options.account) params.set('account', options.account)
  if (options.pageToken) params.set('page_token', options.pageToken)
  const suffix = params.toString()
  const res = await authedFetch(
    `${API_BASE}/api/integrations/${encodeURIComponent(provider)}/courses${suffix ? `?${suffix}` : ''}`,
    { cache: 'no-store' },
  )
  if (!res.ok) await throwWithResponse(res, 'Could not read the classes')
  const data = (await res.json()) as Partial<IntegrationCoursesResponse>
  return {
    courses: Array.isArray(data.courses) ? data.courses : [],
    next_page_token: data.next_page_token || undefined,
  }
}

/** List the published titles in one class. */
export async function listIntegrationCoursework(
  provider: string,
  options: { course: string; account?: string; pageToken?: string },
): Promise<IntegrationCourseworkResponse> {
  const params = new URLSearchParams()
  params.set('course', options.course)
  if (options.account) params.set('account', options.account)
  if (options.pageToken) params.set('page_token', options.pageToken)
  const res = await authedFetch(
    `${API_BASE}/api/integrations/${encodeURIComponent(provider)}/coursework?${params.toString()}`,
    { cache: 'no-store' },
  )
  if (!res.ok) await throwWithResponse(res, 'Could not read the class work')
  const data = (await res.json()) as Partial<IntegrationCourseworkResponse>
  return {
    coursework: Array.isArray(data.coursework) ? data.coursework : [],
    next_page_token: data.next_page_token || undefined,
  }
}

/**
 * The caller's resolved plan and capabilities. The server decides this, and an
 * anonymous or unreadable plan comes back as Free; the client must not infer a
 * tier from a stored flag. No current page gates learning content on it.
 */
export interface Entitlement {
  plan: string
  status: string
  premium: boolean
  contributor?: boolean
  access_source?: string
  capabilities: string[]
}

export async function getEntitlements(): Promise<Entitlement> {
  const res = await authedFetch(`${API_BASE}/api/entitlements`, { cache: 'no-store' })
  if (!res.ok) throw new Error(`Entitlements fetch failed: ${res.status}`)
  return validateResponse(EntitlementSchema, await res.json(), 'getEntitlements') as Entitlement
}

export interface BillingStatus {
  configured: boolean
  checkout_available: boolean
  prices_approved: boolean
  provider: string
  plan: string
  status: string
  source: string
  access_source?: string
  contributor?: boolean
  valid_until?: string
  trial_ends_at?: string
  current_period_end?: string
  cancel_at?: string
  canceled_at?: string
  grace_until?: string
  provider_customer_id?: string
  provider_product_name?: string
  message: string
}

/** Server-side subscription and contributor state. Read-only by design. */
export async function getBillingStatus(): Promise<BillingStatus> {
  const res = await authedFetch(`${API_BASE}/api/billing/status`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load billing status')
  return (await res.json()) as BillingStatus
}

/**
 * Schedules the caller's own subscription to end at the close of the paid
 * period. The server writes nothing: Paddle confirms the change in a webhook,
 * so the caller re-reads the status instead of trusting this response as the
 * record. Cancelling early would take access away from a period already paid
 * for, so there is no immediate option.
 */
export async function cancelSubscription(): Promise<{ ok: boolean; cancel_at?: string; message: string }> {
  const res = await authedFetch(`${API_BASE}/api/billing/cancel`, { method: 'POST' })
  if (!res.ok) await throwWithResponse(res, 'Could not cancel the subscription')
  return (await res.json()) as { ok: boolean; cancel_at?: string; message: string }
}

/**
 * Mints a Paddle customer portal session. The server returns only the overview
 * URL, because that is all the browser needs and every extra URL is another
 * value that can leak through a referrer header.
 */
export async function getBillingPortal(): Promise<string> {
  const res = await authedFetch(`${API_BASE}/api/billing/portal`, { method: 'POST' })
  if (!res.ok) await throwWithResponse(res, 'Could not open the billing portal')
  const data = (await res.json()) as { url?: string }
  if (!data.url) throw new Error('The billing portal did not return a link')
  return data.url
}

export interface BillingEvent {
  event: string
  occurred_at: string
  outcome: string
}

export async function listBillingEvents(): Promise<BillingEvent[]> {
  const res = await authedFetch(`${API_BASE}/api/billing/events`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load billing history')
  const data = (await res.json()) as { events?: BillingEvent[] }
  return data.events ?? []
}

export interface CheckoutSession {
  checkout_url: string
  transaction_id: string
  environment: 'sandbox'
}

/**
 * Creates a Paddle sandbox transaction when the server has checkout enabled.
 * Otherwise the route answers 503 and no payment is taken.
 */
export async function requestCheckout(plan: 'monthly' | 'annual'): Promise<CheckoutSession> {
  const res = await authedFetch(`${API_BASE}/api/billing/checkout`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ plan }),
  })
  if (!res.ok) await throwWithResponse(res, 'Billing is not open')
  return (await res.json()) as CheckoutSession
}

export async function googleOneTap(idToken: string): Promise<AuthRes> {
	const res = await authedFetch(`${API_BASE}/api/auth/google`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id_token: idToken }) })
	if (!res.ok) throw new Error('Google sign-in failed')
	return validateResponse(AuthResSchema, await res.json(), 'googleOneTap') as AuthRes
}

export async function healthCheck(): Promise<boolean> {
  try {
    const res = await authedFetch(`${API_BASE}/api/health`)
    return res.ok
  } catch {
    return false
  }
}

export interface AuthRes {
  token: string
  student_id: string
  name: string
  diagnostic_completed: boolean
}

export async function signup(name: string, username: string, password: string, email?: string, guestId?: string, turnstileToken = ''): Promise<AuthRes> {
	// Only attempt to claim a guest row when this browser actually holds its
	// guest bearer token; otherwise an orphaned guest_id from an expired/cleared
	// token would fail with 401 "guest token required to claim this guest".
	const claimableGuestId = guestId && getGuestToken() ? guestId : ''
	const res = await authedFetch(`${API_BASE}/api/auth/signup`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ name, username, password, email: email ?? '', student_id: claimableGuestId, turnstile_token: turnstileToken }),
	})
	if (!res.ok) await throwWithResponse(res, `Signup failed`)
	return validateResponse(AuthResSchema, await res.json(), 'signup') as AuthRes
}

export async function login(username: string, password: string, turnstileToken = ''): Promise<AuthRes> {
	// Plain fetch (not authedFetch): login verifies credentials rather than a
	// bearer token, so a wrong-password 401 must never clear a stored guest
	// token or trigger guest-token recovery.
	const res = await fetch(`${API_BASE}/api/auth/login`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', [REQUEST_ID_HEADER]: newRequestID() },
		body: JSON.stringify({ username, password, turnstile_token: turnstileToken }),
	})
	if (res.status === 429) throw new Error('Too many attempts, try again shortly')
	if (!res.ok) throw new Error('Invalid credentials')
	return validateResponse(AuthResSchema, await res.json(), 'login') as AuthRes
}

// Goal-based diagnostic API

export interface GoalPathRes {
	concepts: { id: string; label: string; domain: string; prerequisites: string[] }[]
	count: number
}

export interface DiagnosticProgress {
  answered: number
  estimated_total: number
  min_total: number
  max_total: number
  probe_budget: number
  done: boolean
}

export interface GoalDiagStartRes {
  session_id: string
  student_id?: string
  concept_id?: string
  concept_name?: string
  question?: string
  grading_type?: string
  proof?: ProofItem
  answer_hint?: string
  answer_input_mode?: 'numeric' | 'text'
  done?: boolean
  progress?: DiagnosticProgress
}

export interface GoalDiagAnswerRes {
  done: boolean
  correct?: boolean
  feedback?: string
  concept_id?: string
  concept_name?: string
  question?: string
  grading_type?: string
  proof?: ProofItem
  answer_hint?: string
  answer_input_mode?: 'numeric' | 'text'
  retry_available?: boolean
  progress?: DiagnosticProgress
  /** Graded fraction, 0..1. Only a proof diagnostic sends it. */
  score?: number
  /** The proof grader's statement-level feedback, when there is one. */
  grading_feedback?: string
  /** Present when done; the existing diagnostic report. */
  report?: GoalPlanRes
}

export interface GoalPlanRes {
  readiness: number
  total_tested: number
  correct_count: number
  weak_areas: Record<string, { id: string; label: string }[]>
  strong_areas: Record<string, string[]>
  frontier_label?: string
  frontier_idx?: number
  frontier_conditional?: boolean
  conditionally_completed?: string[]
  placement_course_id?: string
  completion_estimates?: Record<string, string>
}

export interface WeaknessRes {
	by_domain: Record<string, { id: string; label: string; weakness: number }[]>
}

export async function getGoalPath(conceptIds: string[]): Promise<GoalPathRes> {
	const res = await authedFetch(`${API_BASE}/api/goal`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ concept_ids: conceptIds }),
	})
	if (!res.ok) throw new Error(`Goal path fetch failed: ${res.status}`)
	return res.json()
}

export async function startGoalDiagnostic(conceptIds: string[]): Promise<GoalDiagStartRes> {
	const res = await authedFetch(`${API_BASE}/api/goal/diagnostic`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ concept_ids: conceptIds }),
	})
	if (!res.ok) await throwWithResponse(res, `Goal diagnostic start failed: ${res.status}`)
	return res.json()
}

export async function startGoalDiagnosticName(name: string, conceptIds: string[], studentId?: string): Promise<GoalDiagStartRes> {
	const res = await authedFetch(`${API_BASE}/api/goal/diagnostic`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ name, concept_ids: conceptIds, student_id: studentId ?? '' }),
	})
	if (!res.ok) await throwWithResponse(res, `Goal diagnostic start failed: ${res.status}`)
	return res.json()
}

export async function submitGoalAnswer(
	sessionId: string,
	conceptId: string,
	answer: string,
	elapsed: number,
	dontKnow?: boolean,
): Promise<GoalDiagAnswerRes> {
	const res = await authedFetch(`${API_BASE}/api/goal/diagnostic/answer`, {
		// The server records each verdict in diagnostic_answers, keyed by session
		// and concept, and replays a duplicate instead of grading twice. That
		// makes one automatic retry safe in both cases: if the first request
		// committed, the retry receives the stored verdict; if it never arrived,
		// the retry is graded fresh. Without it, a single dropped packet on
		// mobile data ended the whole run.
		//
		// Twelve seconds, not twenty-five: with the retry the worst case is half
		// a minute, and learners reported the screen sitting there for "a good
		// minute" before it gave up. A tutor endpoint that has not answered in
		// twelve seconds is better retried than waited on.
		timeoutMs: 12000,
		retryAttempts: 1,
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ session_id: sessionId, concept_id: conceptId, answer, elapsed, dont_know: dontKnow ?? false }),
	})
	if (!res.ok) await throwWithResponse(res, `Goal answer failed: ${res.status}`)
	return res.json()
}

export async function resumeGoalDiagnostic(sessionId: string): Promise<GoalDiagAnswerRes & { session_id: string }> {
	const res = await authedFetch(`${API_BASE}/api/goal/diagnostic/resume?session_id=${encodeURIComponent(sessionId)}`, {
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) await throwWithResponse(res, `Goal resume failed: ${res.status}`)
	return res.json()
}

// Skip the pending diagnostic question: settles the concept with no evidence
// recorded and serves the next question. Escape hatch for unanswerable items.
export async function skipGoalQuestion(sessionId: string): Promise<GoalDiagAnswerRes> {
	const res = await authedFetch(`${API_BASE}/api/goal/diagnostic/skip`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ session_id: sessionId }),
	})
	if (!res.ok) await throwWithResponse(res, `Goal skip failed: ${res.status}`)
	return res.json()
}

// Void the superseded question's miss and restore it ("silly mistake"
// retry). The concept_id names the question being retried and must match
// the voidable attempt, a stale client that already moved on gets a 400
// instead of voiding the wrong answer.
export async function retryGoalQuestion(sessionId: string, conceptId: string): Promise<GoalDiagAnswerRes> {
	const res = await authedFetch(`${API_BASE}/api/goal/diagnostic/retry`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ session_id: sessionId, concept_id: conceptId }),
	})
	if (!res.ok) await throwWithResponse(res, `Goal retry failed: ${res.status}`)
	return res.json()
}

export async function getGoalPlan(sessionId: string): Promise<GoalPlanRes> {
	const res = await authedFetch(`${API_BASE}/api/goal/plan`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ session_id: sessionId }),
	})
	if (!res.ok) await throwWithResponse(res, `Goal plan failed: ${res.status}`)
	return res.json()
}

export async function setDailyXPGoal(goal: number): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/goals/xp`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ goal }),
	})
	if (!res.ok) throw new Error(`Set goal failed: ${res.status}`)
}

// ── Destinations & study plans ──

export interface DestinationStatus {
	id: string
	name: string
	description: string
	total: number
	mastered: number
	pct: number
}

export async function getDestinations(): Promise<DestinationStatus[]> {
	const res = await authedFetch(`${API_BASE}/api/destinations`, { headers: { ...getAuthHeaders() } })
	if (!res.ok) throw new Error(`Destinations fetch failed: ${res.status}`)
	const data = await res.json()
	return data.destinations ?? []
}

export interface WorkloadEstimate {
	total: number
	mastered: number
	remaining: string[]
	xp_remaining: number
	time_min_remaining: number
	reviews_due: number
	quizzes_ahead: number
	assessment_min: number
	diagnostic_min: number
	days: number
	finish_date: string
	required_per_day: number
	feasible: boolean
	lines: { learning: number; assessment: number; diagnostic: number }
}

export interface EstimateRes {
	destination: string
	estimate: WorkloadEstimate
	pace: { rate: number; source: 'measured' | 'goal'; adherence: number; active_days: number; trailing_days: number }
	probes: string[]
	plan_delta_days?: number
	fresh_start?: boolean
}

export interface EstimateParams {
	daily_goal?: number
	deadline_days?: number
	rest_days?: number
	diagnostic_min?: number
}

export async function getEstimate(destId: string, params: EstimateParams = {}): Promise<EstimateRes> {
	const q = new URLSearchParams()
	if (params.daily_goal) q.set('daily_goal', String(params.daily_goal))
	if (params.deadline_days) q.set('deadline_days', String(params.deadline_days))
	if (params.rest_days !== undefined) q.set('rest_days', String(params.rest_days))
	if (params.diagnostic_min) q.set('diagnostic_min', String(params.diagnostic_min))
	const res = await authedFetch(`${API_BASE}/api/destinations/${encodeURIComponent(destId)}/estimate?${q.toString()}`, {
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) throw new Error(`Estimate fetch failed: ${res.status}`)
	return res.json()
}

export interface StudyPlan {
	destination: string
	daily_goal: number
	deadline_days: number
	rest_days: number
	xp_remaining: number
	created: string
}

export async function savePlan(body: { destination: string; daily_goal: number; deadline_days: number; rest_days: number }): Promise<StudyPlan> {
	const res = await authedFetch(`${API_BASE}/api/plans`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify(body),
	})
	if (!res.ok) throw new Error(`Save plan failed: ${res.status}`)
	return res.json()
}

export async function getCurrentPlan(): Promise<{ plan: StudyPlan | null; delta_days?: number; xp_remaining?: number }> {
	const res = await authedFetch(`${API_BASE}/api/plans/current`, { headers: { ...getAuthHeaders() } })
	if (!res.ok) return { plan: null }
	return res.json()
}

export async function resetAccount(phrase: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/account/reset`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ phrase }),
	})
	// Read the {error} envelope rather than res.text(): throwing the raw body
	// put a literal `{"error":"…"}` in the danger zone, which reads as a
	// broken app instead of an explanation.
	if (!res.ok) await throwWithResponse(res, 'Reset failed')
}

// The server's own account payload. `role` was missing here and zod strips unknown keys, so the
// field was being silently discarded on the way in: `/api/auth/me` sent it, `getMe()` dropped
// it, and the Admin navigation entry could never appear. A schema is a filter, so a field the
// type does not name is a field the application does not have, which is the second half of
// ADR-043's duplicate-schema lesson, arriving from the other direction.
const MeSchema = z.object({
	student_id: z.string(),
	name: z.string(),
	has_password: z.boolean().optional(),
	role: z.enum(['student', 'moderator', 'admin', 'owner']).optional(),
	/**
	 * The server's own record that placement happened. The client must read it
	 * here rather than trusting `mathua_user` or inferring it from having shown
	 * the last diagnostic question: local storage can be stale on another device,
	 * and "the final question was displayed" is not a completion.
	 */
	diagnostic_completed: z.boolean().optional(),
	diagnostic_completed_at: z.string().optional(),
	xp_total: z.number().optional(),
	league_tier: z.string().optional(),
})

export type MeInfo = z.infer<typeof MeSchema>

export async function getMe(): Promise<MeInfo> {
	const res = await authedFetch(`${API_BASE}/api/auth/me`, { headers: { ...getAuthHeaders() } })
	if (!res.ok) throw new Error(`Me fetch failed: ${res.status}`)
	return validateResponse(MeSchema, await res.json(), 'getMe')
}

export async function deleteAccount(body: { phrase: string; password?: string }): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/account`, {
		method: 'DELETE',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify(body),
	})
	// Same reason as resetAccount: never surface the raw JSON envelope.
	if (!res.ok) await throwWithResponse(res, 'Delete failed')
}

export async function getWeaknesses(): Promise<WeaknessRes> {
  const res = await authedFetch(`${API_BASE}/api/weaknesses`, {
    headers: { ...getAuthHeaders() },
  })
  if (!res.ok) return { by_domain: {} }
  return validateResponse(WeaknessResSchema, await res.json(), 'getWeaknesses') as WeaknessRes
}

export interface UserSettings {
	show_timer?: boolean
	pause_until?: string | null
	avatar_preset?: number | null
	avatar_dicebear?: { style: string; seed: string } | null
	avatar_custom?: boolean
	avatar_version?: number | null
	// How the leaderboard and league rows name this learner. The server reads
	// the same key from the opaque settings blob; a missing key means "named",
	// which is the behaviour that existed before the setting.
	leaderboard_privacy?: 'named' | 'anonymous' | 'hidden'
	// Whether accepted friends can see this learner's name and shared graph.
	// A missing key means "friends", the RFC default; `nobody` hides the
	// learner from lists and revokes profile and graph access immediately.
	friends_visibility?: 'friends' | 'nobody'
	// Whether to show the account badge (Contributor or Plus) on profile,
	// sidebar and leaderboard surfaces. Missing means true; explicit false hides it.
	show_badges?: boolean
}

export async function getSettings(): Promise<UserSettings> {
	const res = await authedFetch(`${API_BASE}/api/settings`, {
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) return {}
	return res.json()
}

export async function updateSettings(settings: UserSettings): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/settings`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify(settings),
	})
	if (!res.ok) throw new Error(`Update settings failed: ${res.status}`)
}

export interface LearningGoalRes {
	concept_id: string | null
}

export async function getGoal(): Promise<string | null> {
	const res = await authedFetch(`${API_BASE}/api/learning-goal`, {
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) return null
	const data = (await res.json()) as LearningGoalRes
	return data.concept_id ?? null
}

export async function setGoal(conceptID: string): Promise<string> {
	const res = await authedFetch(`${API_BASE}/api/learning-goal`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ concept_id: conceptID }),
	})
	if (!res.ok) throw new Error(`Set learning goal failed: ${res.status}`)
	const data = (await res.json()) as LearningGoalRes
	if (!data.concept_id) throw new Error('Set learning goal returned no concept')
	return data.concept_id
}

export async function clearGoal(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/learning-goal`, {
		method: 'DELETE',
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) throw new Error(`Clear learning goal failed: ${res.status}`)
}

export interface ProfileUpdateRes {
	student_id: string
	name: string
	email?: string
}

export async function updateProfileName(name: string, email?: string): Promise<ProfileUpdateRes> {
	const res = await authedFetch(`${API_BASE}/api/profile`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify(email === undefined ? { name } : { name, email }),
	})
	if (!res.ok) await throwWithResponse(res, `Update profile failed: ${res.status}`)
	return res.json()
}

export async function requestPasswordReset(identifier: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/auth/reset/request`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ identifier }),
	})
	if (!res.ok) await throwWithResponse(res, `Reset request failed: ${res.status}`)
}

export async function completePasswordReset(token: string, password: string): Promise<AuthRes> {
	const res = await authedFetch(`${API_BASE}/api/auth/reset/complete`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ token, password }),
	})
	if (!res.ok) await throwWithResponse(res, `Reset failed: ${res.status}`)
	return validateResponse(AuthResSchema, await res.json(), 'resetComplete') as AuthRes
}

export async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/auth/password`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
		body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }),
	})
	if (!res.ok) await throwWithResponse(res, `Change password failed: ${res.status}`)
	// The change bumped the token generation, so the old token is now dead.
	// Trade the response's fresh token in before the next request.
	const data = (await res.json()) as { token?: string }
	if (typeof data.token === 'string' && data.token) setToken(data.token)
}

export const OAUTH_PROVIDERS = ['google', 'github', 'facebook', 'microsoft', 'discord', 'apple'] as const
export type OAuthProvider = (typeof OAUTH_PROVIDERS)[number]

export const OAUTH_LABELS: Record<OAuthProvider, string> = {
	google: 'Google',
	github: 'GitHub',
	facebook: 'Facebook',
	microsoft: 'Microsoft',
	discord: 'Discord',
	apple: 'Apple',
}

// startOAuthLogin begins a redirect OAuth flow. intent=link binds the dance
// to the current account (needs a link token); otherwise it's a login.
export function startOAuthLogin(provider: string, opts: { intent?: 'login' | 'link'; linkToken?: string; ret?: string } = {}) {
	const q = new URLSearchParams()
	if (opts.intent === 'link') q.set('intent', 'link')
	if (opts.linkToken) q.set('link_token', opts.linkToken)
	q.set('return', opts.ret || '/profile')
	window.location.href = `${API_BASE}/api/auth/${provider}/login?${q.toString()}`
}

export interface IdentityInfo {
	provider: string
	email: string
}

export async function getIdentities(): Promise<IdentityInfo[]> {
	const res = await authedFetch(`${API_BASE}/api/auth/identities`, {
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) return []
	return res.json()
}

export async function deleteIdentity(provider: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/auth/identities/${encodeURIComponent(provider)}`, {
		method: 'DELETE',
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) await throwWithResponse(res, `Disconnect failed: ${res.status}`)
}

export async function createLinkToken(): Promise<string> {
	const res = await authedFetch(`${API_BASE}/api/auth/link-token`, {
		method: 'POST',
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) await throwWithResponse(res, `Link failed: ${res.status}`)
	const data = await res.json()
	return data.link_token as string
}

export async function requestEmailVerification(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/auth/email/request`, {
		method: 'POST',
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) await throwWithResponse(res, `Verification request failed: ${res.status}`)
}

export async function verifyEmail(token: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/auth/email/verify`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ token }),
	})
	if (!res.ok) await throwWithResponse(res, `Verification failed: ${res.status}`)
}

export async function uploadAvatar(file: File): Promise<void> {
	const form = new FormData()
	form.append('avatar', file)
	const res = await authedFetch(`${API_BASE}/api/avatar`, {
		method: 'POST',
		headers: { ...getAuthHeaders() },
		body: form,
	})
	if (!res.ok) throw new Error(`Avatar upload failed: ${res.status}`)
}

export async function deleteAvatar(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/avatar`, {
		method: 'DELETE',
		headers: { ...getAuthHeaders() },
	})
	if (!res.ok) throw new Error(`Avatar delete failed: ${res.status}`)
}

export function avatarImageUrl(v?: string | number): string {
	const suffix = v !== undefined ? `?v=${encodeURIComponent(String(v))}` : ''
	return `${API_BASE}/api/avatar/me${suffix}`
}

export interface PrereqInfo {
    id: string
    label: string
    status: string
    mastery_pct: number
}

export interface LessonInfo {
    title: string
    body?: string
    concepts: string[]
    progress?: Record<string, ConceptProgress>
    prerequisites?: PrereqInfo[]
    dependents?: PrereqInfo[]
}

// Lesson bodies ship separately (the list payload is metadata-only) and are
// fetched on selection. No client-side memoization: a stale body surviving a
// backend restart is worse than an extra request. no-store also bypasses the
// Next.js data cache in dev.
// One figure, table or other instructional block referenced by a lesson.
//
// `src` is the reference exactly as the lesson body writes it; resolution to a served
// URL happens in KatexContent, which is the only place that knows the serving base.
// `line` is the 1-based line in the body, so a renderer can interleave figures with the
// prose rather than appending them.
export interface LessonAsset {
	id: string
	kind: 'image' | 'table'
	src?: string
	alt?: string
	caption?: string
	line: number
	section?: string
	concept_ids?: string[]
	source?: string
}

// A lesson plus its figure inventory. `/study` renders the body verbatim and needs
// nothing from `assets`; the list exists so a figure can be addressed, counted and
// repaired rather than being trapped inside the markdown.
export interface LessonDocument {
	title: string
	body: string
	source?: string
	assets: LessonAsset[]
}

// Lesson bodies ship separately (the list payload is metadata-only) and are
// fetched on selection. No client-side memoization: a stale body surviving a
// backend restart is worse than an extra request. no-store also bypasses the
// Next.js data cache in dev.
export async function getLessonDocument(title: string): Promise<LessonDocument> {
	const res = await authedFetch(`${API_BASE}/api/lessons/body?title=${encodeURIComponent(title)}`, {
		cache: 'no-store',
	})
	if (!res.ok) throw new Error(`Lesson body fetch failed: ${res.status}`)
	const data = (await res.json()) as Partial<LessonDocument>
	// The server sends [] rather than null, but a proxy or an older build could omit the
	// field, and every caller iterates it.
	return {
		title: data.title ?? title,
		body: data.body ?? '',
		source: data.source,
		assets: data.assets ?? [],
	}
}

export async function getLessonBody(title: string): Promise<string> {
	return (await getLessonDocument(title)).body
}

export interface LessonsRes {
	lessons: Record<string, LessonInfo[]>
}

export async function getLessons(studentId?: string): Promise<LessonsRes> {
	const url = studentId ? `${API_BASE}/api/lessons?student_id=${encodeURIComponent(studentId)}` : `${API_BASE}/api/lessons`
	const res = await authedFetch(url, { cache: 'no-store' })
	if (!res.ok) return { lessons: {} }
	return validateResponse(LessonsResSchema, await res.json(), 'getLessons') as LessonsRes
}

// One statement in a structured proof item. The id is what the learner submits
// in the order array; the statement is what the card renders.
export interface ProofStep {
	id: string
	statement: string
}

// The public half of a structured proof item. The private half (the answer key)
// never leaves the server, so this is the whole shape a browser can see.
export interface ProofItem {
	v: number
	kind: 'proof_steps' | 'proof_order' | 'assumption' | 'counterexample'
	prompt: string
	steps?: ProofStep[]
	assumptions?: ProofStep[]
	candidates?: ProofStep[]
}

// The submission a proof item is graded against. It travels in the ordinary
// answer string, so every existing answer path carries it unchanged.
export interface ProofSubmission {
	v: number
	kind: ProofItem['kind']
	order?: string[]
	selected?: string[]
	candidate_id?: string
}

export function proofOrderSubmission(order: string[]): string {
	const submission: ProofSubmission = {
		v: 1,
		kind: 'proof_order',
		order,
	}
	return JSON.stringify(submission)
}

export function proofCounterexampleSubmission(candidateId: string): string {
	const submission: ProofSubmission = {
		v: 1,
		kind: 'counterexample',
		candidate_id: candidateId,
	}
	return JSON.stringify(submission)
}

export function proofAssumptionSubmission(selected: string[]): string {
	const submission: ProofSubmission = {
		v: 1,
		kind: 'assumption',
		selected,
	}
	return JSON.stringify(submission)
}

// The Reasoning Lab is a standalone catalogue. It maps to canonical DSA
// concepts but is not a study session: an answer here awards no XP and moves no
// mastery. Public exercises carry no roles, verdicts or dependency edges.
export type ReasoningKind = 'assumption_identification' | 'counterexample_selection' | 'proof_order'

export interface ReasoningOrigin {
	source_title: string
	source_url?: string
	note: string
}

export interface ReasoningOption {
	id: string
	text: string
}

export interface ReasoningStep {
	id: string
	text: string
}

export interface ReasoningExercise {
	id: string
	kind: ReasoningKind
	title: string
	concept_id: string
	concept_label: string
	domain: string
	kp_ordinal: number
	kp_label: string
	prompt: string
	origin: ReasoningOrigin
	is_sampler?: boolean
	options?: ReasoningOption[]
	steps?: ReasoningStep[]
}

export interface ReasoningAttemptRes {
	attempt_id: number
	exercise_id: string
	kind: ReasoningKind
	concept_id: string
	correct: boolean
	score: number
	feedback: string
	socratic_hint?: string
	explanation?: string
	created_at: string
}

export interface ReasoningSummaryRes {
	concept_id: string
	attempts: number
	best_score: number
	last_attempt: string
}

export interface ReasoningRollup {
	attempts: number
	best_score: number
	last_score: number
	solved: boolean
	last_attempted_at: string
	needs_review: boolean
}

export interface ReasoningHistoryRes {
	attempts: ReasoningAttemptRes[]
	summary: ReasoningSummaryRes[]
	by_exercise: Record<string, ReasoningRollup>
}

export interface ReasoningExercisesRes {
	exercises: ReasoningExercise[]
	locked_total?: number
	is_sampler?: boolean
	domain_counts: Record<string, number>
	recommended_ids?: string[]
}

export interface ReasoningIndexRes {
	total: number
	by_domain: Record<string, number>
	by_concept: Record<string, number>
}

export interface ReasoningExerciseQuery {
	domain?: string
	kind?: ReasoningKind
	concept_id?: string
	mode?: 'recommended'
}

export async function listReasoningExercises(query: ReasoningExerciseQuery = {}): Promise<ReasoningExercisesRes> {
	const params = new URLSearchParams()
	if (query.domain) params.set('domain', query.domain)
	if (query.kind) params.set('kind', query.kind)
	if (query.concept_id) params.set('concept_id', query.concept_id)
	if (query.mode) params.set('mode', query.mode)
	const qs = params.toString()
	const res = await authedFetch(`${API_BASE}/api/reasoning/exercises${qs ? `?${qs}` : ''}`)
	if (!res.ok) await throwWithResponse(res, 'Could not load reasoning exercises')
	const data = (await res.json()) as ReasoningExercisesRes
	return {
		exercises: data.exercises ?? [],
		locked_total: data.locked_total,
		is_sampler: data.is_sampler,
		domain_counts: data.domain_counts ?? {},
	}
}

export async function getReasoningIndex(): Promise<ReasoningIndexRes> {
	const res = await fetch(`${API_BASE}/api/reasoning/index`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the reasoning index')
	const data = (await res.json()) as ReasoningIndexRes
	return {
		total: data.total ?? 0,
		by_domain: data.by_domain ?? {},
		by_concept: data.by_concept ?? {},
	}
}

export async function listReasoningAttempts(): Promise<ReasoningHistoryRes> {
	const res = await authedFetch(`${API_BASE}/api/reasoning/attempts`)
	if (!res.ok) await throwWithResponse(res, 'Could not load reasoning history')
	const data = (await res.json()) as Partial<ReasoningHistoryRes>
	return {
		attempts: data.attempts ?? [],
		summary: data.summary ?? [],
		by_exercise: data.by_exercise ?? {},
	}
}

export async function submitReasoningAttempt(
	exerciseId: string,
	submission: ProofSubmission,
	attemptKey?: string,
	socraticMode?: boolean,
): Promise<ReasoningAttemptRes> {
	const payload: Record<string, unknown> = {
		exercise_id: exerciseId,
		attempt_key: attemptKey,
		submission,
	}
	if (socraticMode) {
		payload.socratic_mode = true
	}
	const res = await authedFetch(`${API_BASE}/api/reasoning/attempts`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(payload),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not submit the reasoning attempt')
	return (await res.json()) as ReasoningAttemptRes
}

export interface SocraticTurn {
	role: 'user' | 'assistant'
	content: string
}

export interface SocraticSuggestedAction {
	label: string
	href: string
}

export interface SocraticTurnRequest {
	surface: 'reasoning' | 'course_topic'
	exercise_id?: string
	last_submission?: ProofSubmission
	map_id?: string
	topic_id?: string
	concept_id?: string
	message?: string
	history?: SocraticTurn[]
}

export interface SocraticTurnResponse {
	reply: string
	turn: number
	max_turns: number
	used_ai: boolean
	using_user_model?: boolean
	provider?: string
	suggested_action?: SocraticSuggestedAction
}

export async function requestSocraticTurn(req: SocraticTurnRequest): Promise<SocraticTurnResponse> {
	const res = await authedFetch(`${API_BASE}/api/socratic/turn`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(req),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not reach Socratic reasoning')
	return (await res.json()) as SocraticTurnResponse
}

export type SocraticSessionPhase =
	| 'diagnostic'
	| 'skill_map'
	| 'teaching'
	| 'spaced_review'
	| 'final_assessment'
	| 'completed'

export interface SocraticSourceRef {
	concept_id?: string
	exercise_id?: string
	map_id?: string
	topic_id?: string
}

export interface SocraticSubskill {
	id: string
	title: string
	concept_id?: string
	level: number
	checks_passed: number
	unprompted_recall_passed: boolean
	edge_case_passed: boolean
	teach_back_passed: boolean
	consecutive_misses: number
	must_retest: boolean
	misconceptions?: string[]
}

export interface SocraticSessionTurn {
	role: 'user' | 'assistant'
	content: string
	phase?: string
	move?: string
	assessment?: string
	subskill_id?: string
	created_at?: string
}

export interface SocraticSessionSummary {
	id: string
	surface: string
	topic_title: string
	phase: SocraticSessionPhase
	target_level: number
	overall_percent: number
	subskill_count: number
	turn_count: number
	source_ref: SocraticSourceRef
	updated_at: string
}

export interface SocraticSessionView {
	id: string
	surface: string
	topic_title: string
	source_ref: SocraticSourceRef
	phase: SocraticSessionPhase
	target_level: number
	difficulty_bias: number
	active_subskill_id: string
	overall_percent: number
	subskills: SocraticSubskill[]
	turns: SocraticSessionTurn[]
	diagnostic_asked: number
	diagnostic_target: number
	review_subskill_id?: string
	weakest_areas?: string[]
	state_block: string
	used_ai: boolean
	using_user_model?: boolean
	provider?: string
	suggested_action?: SocraticSuggestedAction
	updated_at: string
}

export interface CreateSocraticSessionRequest {
	surface?: 'reasoning' | 'course_topic' | 'concept' | 'custom'
	exercise_id?: string
	concept_id?: string
	map_id?: string
	topic_id?: string
	unit_name?: string
	custom_topic?: string
	target_level?: 4 | 5
	resume_state?: string
}

export interface SocraticSessionTurnRequest {
	message?: string
	command?:
		| 'harder'
		| 'easier'
		| 'just_tell_me'
		| 'focus'
		| 'set_target_level'
		| 'start_teaching'
		| 'show_progress'
	focus_subskill?: string
	target_level?: 4 | 5
}

export async function listSocraticSessions(): Promise<{ sessions: SocraticSessionSummary[] }> {
	const res = await authedFetch(`${API_BASE}/api/socratic/sessions`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load Socratic sessions')
	return (await res.json()) as { sessions: SocraticSessionSummary[] }
}

export async function createSocraticSession(
	req: CreateSocraticSessionRequest,
): Promise<SocraticSessionView> {
	const res = await authedFetch(`${API_BASE}/api/socratic/sessions`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(req),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not start Socratic tutoring session')
	return (await res.json()) as SocraticSessionView
}

export async function getSocraticSession(sessionId: string): Promise<SocraticSessionView> {
	const res = await authedFetch(
		`${API_BASE}/api/socratic/sessions/${encodeURIComponent(sessionId)}`,
		{ cache: 'no-store' },
	)
	if (!res.ok) await throwWithResponse(res, 'Could not open Socratic session')
	return (await res.json()) as SocraticSessionView
}

export async function sendSocraticSessionTurn(
	sessionId: string,
	req: SocraticSessionTurnRequest,
): Promise<SocraticSessionView> {
	const res = await authedFetch(
		`${API_BASE}/api/socratic/sessions/${encodeURIComponent(sessionId)}/turn`,
		{
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(req),
		},
	)
	if (!res.ok) await throwWithResponse(res, 'Could not send Socratic tutor reply')
	return (await res.json()) as SocraticSessionView
}

export async function deleteSocraticSession(sessionId: string): Promise<{ deleted: boolean; id: string }> {
	const res = await authedFetch(
		`${API_BASE}/api/socratic/sessions/${encodeURIComponent(sessionId)}`,
		{ method: 'DELETE' },
	)
	if (!res.ok) await throwWithResponse(res, 'Could not delete Socratic session')
	return (await res.json()) as { deleted: boolean; id: string }
}

export interface PracticeQuestion {
	question: string
	// The answer and explanation are deliberately absent. They are returned by
	// POST /api/study/answer after the learner submits, so the served question
	// cannot be inspected for its verdict before evidence is produced.
	// Declared by the generator that produced the question, because the
	// concept's grading type describes the grader and not the answer syntax.
	answer_hint?: string
	answer_input_mode?: 'numeric' | 'text'
	// Proof is the public payload of a structured proof item. It carries the
	// statements to arrange and never the key that says which order is right.
	proof?: ProofItem
}

export interface LessonPracticeRes {
	questions: PracticeQuestion[]
	concept_id: string
}

export interface KpInfo {
	label: string
	section?: string
	subgoals: string[]
	worked_example: string
	// Figures belonging to this learning step, selected from the lesson by section (or by
	// an authored asset_ids list on the shard). `/learn` shows these; `/study` shows the
	// whole lesson. Optional so a response from a build predating the field still renders.
	assets?: LessonAsset[]
	// An optional interactive figure for this step. Declarative: the type names a
	// template in the frontend registry and params are validated against its schema.
	// Optional for the same reason as assets: an older server omits the field.
	visual?: VisualSpec
}

export interface VisualSpec {
	type: string
	title?: string
	caption?: string
	params?: unknown
	// An optional question the figure asks before it is explored. The proposal's
	// teaching sequence puts prediction before revelation, so the prompt travels
	// with the visual rather than with the template that draws it.
	predict?: PredictSpec
}

export interface PredictSpec {
	question: string
	options: string[]
	answer: number
	explain?: string
}

export interface LessonKpsRes {
	concept_id: string
	kps: KpInfo[]
	diagram?: string
}

export async function getLessonPractice(conceptId: string, count = 5, opts?: { seed?: number; exclude?: string[]; difficulty?: number; kp_ordinal?: number }): Promise<LessonPracticeRes> {
	const params = new URLSearchParams({ count: String(count) })
	if (opts?.seed) params.set('seed', String(opts.seed))
	if (opts?.difficulty !== undefined) params.set('difficulty', String(opts.difficulty))
	if (opts?.kp_ordinal) params.set('kp_ordinal', String(opts.kp_ordinal))
	for (const ex of opts?.exclude ?? []) params.append('exclude', ex)
	const res = await authedFetch(`${API_BASE}/api/lessons/${encodeURIComponent(conceptId)}/practice?${params.toString()}`)
	if (!res.ok) throw new Error(`Lesson practice fetch failed: ${res.status}`)
	return res.json()
}

// The knowledge-point shard, shared between concurrent callers for the length of the request.
//
// `/learn` needs it twice on one page: LearnStepper renders the worked example for the current
// section, and the reference panel renders every block for the same concept. Two callers, one
// payload, and the shard is authored content that does not change while the tab is open, so
// this is the in-flight cache rather than the session cache, because a later visit should
// re-read it (a shard can be corrected, and a stale copy of a teaching section is a wrong
// lesson rather than a stale progress bar).
const lessonKPsInFlight = new Map<string, Promise<LessonKpsRes>>()

export function getLessonKPs(conceptId: string): Promise<LessonKpsRes> {
	const existing = lessonKPsInFlight.get(conceptId)
	if (existing) return existing
	const p = (async () => {
		const res = await authedFetch(`${API_BASE}/api/lessons/${encodeURIComponent(conceptId)}/kp`, { cache: 'no-store' })
		if (!res.ok) return { concept_id: conceptId, kps: [] }
		return res.json() as Promise<LessonKpsRes>
	})().finally(() => {
		lessonKPsInFlight.delete(conceptId)
	})
	lessonKPsInFlight.set(conceptId, p)
	return p
}

/** What kind of work a recommendation is. Mirrors scheduler.Kind in Go. */
export type RecommendationKind = 'learn' | 'practice' | 'review' | 'mastery_check'

/** Why the task was chosen, in language a learner can act on. Mirrors scheduler.Reason. */
export type RecommendationReason = 'new' | 'review_due' | 'needs_practice' | 'prerequisite' | 'mastery_ready'

/**
 * One worthwhile task, decided by the engine.
 *
 * The wording is the server's, and that is the point: `/profile` and `/learn` used to format
 * one head two ways, "Currently working towards X / Answer it" beside "Next up / Continue: X",
 * sometimes with different labels for the same concept, because each derived its own copy.
 */
export interface Recommendation {
  id: string
  conceptId: string
  conceptTitle: string
  kind: RecommendationKind
  reason: RecommendationReason
  priority: number
  estimatedMinutes?: number
  xp?: number
  action: { type: RecommendationKind; href: string }
  badge: string
  detail: string
  cta: string
}

/**
 * The engine's answer: one dominant task plus the alternatives the learner may pick.
 *
 * "The engine chooses; the learner disposes", so `alternatives` is part of the contract rather
 * than an afterthought, and a learner who disagrees with the head can act on it.
 */
export interface RecommendationRes {
  primary: Recommendation | null
  alternatives: Recommendation[]
  generatedAt: string
}

/**
 * GET /api/next, the single answer to "what should I do now?".
 *
 * A successful response with no head degrades to the same orientation card the
 * server uses, so an older build or a proxy that drops the field cannot turn
 * this page into a render error.
 *
 * A *failed* request does not. It used to return that card too, and the comment
 * here used to defend it as graceful degradation. It is not: with the API
 * blocked, the learn page told the learner "All learned, nothing is due right
 * now" while their queue was untouched and simply unreachable. A learning app
 * that reports an outage as an empty queue is lying about the one fact it
 * exists to state, and the honest failure state cannot be reached at all
 * because the error never leaves this function.
 */
export async function getNext(exclude?: string[]): Promise<RecommendationRes> {
  const fallback: RecommendationRes = {
    primary: {
      id: 'graph',
      conceptId: '',
      conceptTitle: 'Concept graph',
      kind: 'learn',
      reason: 'new',
      priority: 0,
      action: { type: 'learn', href: '/graph' },
      badge: 'All learned',
      detail: 'Nothing is due right now, the graph shows what builds on what you have',
      cta: 'See the graph →',
    },
    alternatives: [],
    generatedAt: new Date().toISOString(),
  }
  const params = new URLSearchParams()
  if (exclude?.length) params.set('exclude', exclude.join(','))
  const qs = params.toString()
  const res = await authedFetch(`${API_BASE}/api/next${qs ? `?${qs}` : ''}`, { cache: 'no-store', timeoutMs: 10000 })
  if (!res.ok) await throwWithResponse(res, 'Could not load what to study next')
  const data = (await res.json()) as Partial<RecommendationRes>
  if (!data.primary) return fallback
  return { primary: data.primary, alternatives: data.alternatives ?? [], generatedAt: data.generatedAt ?? '' }
}

export interface EligibilityPrereq {
	conceptId: string
	title: string
	state: string
	met: boolean
}

export interface ReadinessRes {
	concept_id: string
	ready: boolean
	weak: { id: string; label: string; status: string; mastery_pct: number }[]
	missing: { id: string; label: string; status: string; mastery_pct: number }[]
	/**
	 * The server's eligibility verdict, present on current servers and absent on
	 * older payloads. The client renders it; it never computes it. `eligible`
	 * false means the topic's prerequisites are unmet and /learn will refuse it.
	 */
	eligible?: boolean
	state?: string
	reason?: string
	prerequisites?: EligibilityPrereq[]
}

export async function getLessonReadiness(conceptId: string): Promise<ReadinessRes> {
	const res = await authedFetch(`${API_BASE}/api/lessons/${encodeURIComponent(conceptId)}/readiness`, { cache: 'no-store' })
	// Fail soft, in the direction that matters: a blip must not block a learner
	// whose prerequisites are satisfied. The practice endpoint still refuses a
	// genuinely locked topic, so the server remains the authority.
	if (!res.ok) return { concept_id: conceptId, ready: true, weak: [], missing: [], eligible: true }
	return res.json()
}

/** The canonical eligibility read. Thin alias so call sites name the intent. */
export async function getLessonEligibility(conceptId: string): Promise<ReadinessRes> {
	return getLessonReadiness(conceptId)
}

export interface StudyAnswerRes {
	correct: boolean
	/** Graded fraction in [0, 1]. Present for proof items, whose partial credit needs naming. */
	score?: number
	feedback: string
	explanation?: string
	new_status?: string
	streak?: number
	required_streak?: number
	xp: number
	xp_adjustment?: number
	xp_note?: string
	xp_reason_code?: string
	xp_source?: 'performance' | 'effort' | 'legacy'
	expected_answer?: string
	ungraded?: boolean
	scaffold_active?: boolean
	scaffold_step?: number
	scaffold_total?: number
	/** One sentence naming the mistake, when it is certain. Empty otherwise. */
	diagnosis?: string
	/**
	 * Authoritative mastery evidence score for this concept, 0..1, from the same
	 * `BuildEvidence` the ladder decides on.
	 *
	 * Absent on an ungraded answer: nothing was recorded, so there is no new evidence.
	 */
	evidence_score?: number
	/**
	 * `evidence_score` in plain language, from `mastery.EvidenceBand`. Presentational only,
	 * and deliberately claiming nothing about retention, the evidence model has no spacing
	 * term, so it cannot support such a claim.
	 *
	 * Empty before the evidence floor is met, which is what stops a single correct answer
	 * from reading as a strong result.
	 */
	evidence_band?: string
}

interface StudyAnswerBody {
	concept_id: string
	answer: string
	elapsed: number
	student_id?: string
	question?: string
	submission_id: string
}

function newSubmissionId(): string {
	const c = globalThis.crypto
	if (c && typeof c.randomUUID === 'function') return c.randomUUID()
	return `study-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

// No `expected` is sent: the server anchors every served question against its
// own answer, so a client-supplied one is either redundant or an attempt to
// grade itself. A 409 means the server has no record of this question (the
// anchor's TTL expired, or the tab was left open too long) and the caller
// should re-serve rather than resubmit.
export async function submitStudyAnswer(conceptId: string, answer: string, elapsed: number, question?: string): Promise<StudyAnswerRes> {
	const { getGuestId } = await import('./auth')
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const body: StudyAnswerBody = {
		concept_id: conceptId,
		answer,
		elapsed,
		question,
		submission_id: newSubmissionId(),
	}
	const guestId = getGuestId()
	if (guestId && !('Authorization' in headers)) {
		body.student_id = guestId
	}
	const res = await authedFetch(`${API_BASE}/api/study/answer`, {
		// The same submission_id goes out on every retry, so the server
		// replays the stored verdict instead of writing a second attempt.
		retryAttempts: 1,
		timeoutMs: 25000,
		method: 'POST',
		headers,
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, `Study answer failed: ${res.status}`)
	return res.json() as Promise<StudyAnswerRes>
}

export interface DueReviewsRes {
	count: number
}

export interface DailyActivity {
	date: string
	questions: number
	correct: number
	concepts: string[]
}

export async function getActivity(days: number = 365): Promise<DailyActivity[]> {
	const headers = { ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/activity?days=${days}`, { headers })
	if (!res.ok) return []
	return res.json()
}

export async function getDueReviews(): Promise<DueReviewsRes> {
	const headers = { ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/reviews/due`, { headers })
	if (!res.ok) return { count: 0 }
	return res.json()
}

export async function startReviewSession(): Promise<StartSessionRes> {
	const headers = {
		'Content-Type': 'application/json',
		...getAuthHeaders(),
	} satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/reviews/session`, {
		method: 'POST',
		headers,
	})
	if (!res.ok) throw new Error(`Review session start failed: ${res.status}`)
	return res.json()
}

export async function submitReviewAnswer(
	sessionID: string,
	answer: string,
	elapsed: number,
	attemptID: string,
): Promise<AnswerRes> {
	const headers = {
		'Content-Type': 'application/json',
		...getAuthHeaders(),
	} satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/reviews/answer`, {
		method: 'POST',
		retryAttempts: 1,
		timeoutMs: 25000,
		headers,
		body: JSON.stringify({ session_id: sessionID, attempt_id: attemptID, answer, elapsed }),
	})
	if (!res.ok) await throwWithResponse(res, `Review answer submit failed: ${res.status}`)
	return res.json()
}

// Quiz (actionable on the mastery-check schedule, 80% difficulty target, own
// grading path, anonymous demo ungated)
export interface QuizStartRes {
	session_id: string
	student_id?: string
	concept_id?: string
  concept_name?: string
  question?: string
  done?: boolean
  grading_type?: string
  proof?: ProofItem
  answer_hint?: string
  answer_input_mode?: 'numeric' | 'text'
  // Closed-book response metadata; the time limit classifies slow answers, not a hard deadline.
  closed_book?: boolean
  time_limit_seconds?: number
  questions_total?: number
}
export interface QuizAnswerRes {
  done: boolean
  correct?: boolean
  /** Graded fraction, 0..1. Partial proof credit travels here. */
  score?: number
  /** Structured proof feedback naming the statements that were missing or misplaced. */
  grading_feedback?: string
  // A verdict, or one of the grader's bare status tokens ("Not equivalent"). Never the
  // solution: a test measures knowledge and does not teach, so the response carries no
  // explanation and no answer-revealing diagnosis. Instruction is reached through /learn.
  feedback?: string
  xp?: number
  xp_adjustment?: number
  xp_note?: string
  xp_reason_code?: string
  xp_source?: 'performance' | 'effort' | 'legacy'
  new_status?: string
  /**
   * Authoritative mastery evidence score, 0..1.
   *
   * Absent on an ungraded answer (nothing was recorded, so there is no new evidence).
   * This is a progress reading, not a mastery verdict, `new_status` is the verdict, and
   * the score alone never means anything without the evidence floor the ladder also
   * requires.
   */
  evidence_score?: number
  concept_id?: string
  concept_name?: string
  question?: string
  grading_type?: string
  proof?: ProofItem
  answer_hint?: string
  answer_input_mode?: 'numeric' | 'text'
	// Immediate remedial concepts and whether the server will allow a retake.
	remedial?: string[]
	retake_available?: boolean
	closed_book?: boolean
	time_limit_seconds?: number
	questions_total?: number
}

interface QuizSessionBody {
	student_id?: string
}

export async function startQuizSession(): Promise<QuizStartRes> {
	const { getGuestId } = await import('./auth')
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const body: QuizSessionBody = {}
	const guestId = getGuestId()
	if (guestId && !('Authorization' in headers)) body.student_id = guestId
	const res = await authedFetch(`${API_BASE}/api/quiz/session`, {
		method: 'POST',
		headers,
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, `Quiz session start failed: ${res.status}`)
	return res.json()
}
interface QuizAnswerBody {
	session_id: string
	concept_id: string
	answer: string
	elapsed: number
	student_id?: string
}

export async function submitQuizAnswer(sessionId: string, conceptId: string, answer: string, elapsed: number, dontKnow?: boolean): Promise<QuizAnswerRes> {
	const { getGuestId } = await import('./auth')
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const body: QuizAnswerBody & { dont_know: boolean } = { session_id: sessionId, concept_id: conceptId, answer, elapsed, dont_know: dontKnow ?? false }
	const guestId = getGuestId()
	if (guestId && !('Authorization' in headers)) body.student_id = guestId
	const res = await authedFetch(`${API_BASE}/api/quiz/answer`, {
    // The engine replays an attempt id it has already graded, so repeating
    // this exact body cannot grade or award twice.
    retryAttempts: 1,
		timeoutMs: 25000,
		method: 'POST',
		headers,
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, `Quiz answer failed: ${res.status}`)
	return res.json()
}

interface QuizSkipBody {
	session_id: string
	student_id?: string
}

// Skip the pending quiz question: advances with no grade, no XP, no remedial.
export async function skipQuizQuestion(sessionId: string): Promise<QuizAnswerRes> {
	const { getGuestId } = await import('./auth')
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const body: QuizSkipBody = { session_id: sessionId }
	const guestId = getGuestId()
	if (guestId && !('Authorization' in headers)) body.student_id = guestId
	const res = await authedFetch(`${API_BASE}/api/quiz/skip`, {
		method: 'POST',
		headers,
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, `Quiz skip failed: ${res.status}`)
	return res.json()
}

// Timed quiz. This is a separate assessment from the mastery check: its gate
// counts positive XP earned after the durable rollout baseline, and the run is
// server-timed.
export interface TimedQuizRunSummary {
	run_id: string
	status: string
	started_at: number
	deadline_at: number
	completed_at?: number
	question_count: number
	correct_count: number
	unanswered_count: number
	xp_earned: number
}

export interface TimedQuizSummaryRes {
	eligible_xp: number
	gate_xp: number
	due: boolean
	server_now: number
	active?: TimedQuizRunSummary
	latest?: TimedQuizRunSummary
}

export interface TimedQuizQuestion {
	id: string
	item_id: string
	concept_id: string
	concept_name: string
	position: number
	question: string
	grading_type?: string
	proof?: ProofItem
	answer_hint?: string
	answer_input_mode?: 'numeric' | 'text'
	served_at: number
	status: string
}

export interface TimedQuizSessionRes {
	run_id: string
	status: string
	started_at: number
	deadline_at: number
	server_now: number
	duration_seconds: number
	questions_total: number
	closed_book: boolean
	items: TimedQuizQuestion[]
}

export interface TimedQuizResultItem {
	item_id: string
	concept_id: string
	concept_name: string
	position: number
	question: string
	expected_answer: string
	answer: string
	correct: boolean
	status: string
	explanation: string
	/** True for a structured proof item; its answer is a submission, not text. */
	proof?: boolean
	/** Graded fraction, 0..1, recomputed from the stored envelope. */
	score?: number
	/** Statement-level grader feedback for a proof item. */
	grading_feedback?: string
	xp_earned: number
	xp_adjustment?: number
	xp_note?: string
	xp_reason_code?: string
	xp_source?: 'performance' | 'effort' | 'legacy'
	elapsed_seconds: number
}

export interface TimedQuizRemediation {
	concept_id: string
	concept_name: string
	href: string
}

export interface TimedQuizResultRes extends TimedQuizRunSummary {
	score_percent: number
	items: TimedQuizResultItem[]
	remediation: TimedQuizRemediation[]
}

export interface TimedQuizAnswerRes {
	run_id: string
	item_id: string
	concept_id?: string
	concept_name?: string
	correct?: boolean
	/** Graded fraction, 0..1. Partial proof credit travels here. */
	score?: number
	feedback?: string
	/** Statement-level grader feedback for a proof item. */
	grading_feedback?: string
	explanation?: string
	xp?: number
	xp_adjustment?: number
	xp_note?: string
	xp_reason_code?: string
	xp_source?: 'performance' | 'effort' | 'legacy'
	new_status?: string
	completed?: boolean
	result?: TimedQuizResultRes
	expired?: boolean
	skipped?: boolean
	ungraded?: boolean
}

export async function getTimedQuiz(): Promise<TimedQuizSummaryRes> {
	const headers = { ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/timed-quiz`, { headers })
	if (!res.ok) await throwWithResponse(res, `Timed quiz summary failed: ${res.status}`)
	return res.json()
}

export async function startTimedQuizSession(): Promise<TimedQuizSessionRes | { expired: true; result: TimedQuizResultRes }> {
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/timed-quiz/session`, { method: 'POST', headers })
	if (!res.ok) await throwWithResponse(res, `Timed quiz session start failed: ${res.status}`)
	return res.json()
}

export async function submitTimedQuizAnswer(
	runId: string,
	itemId: string,
	answer: string,
	elapsed: number,
	submissionId: string,
	dontKnow = false,
): Promise<TimedQuizAnswerRes> {
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/timed-quiz/answer`, {
		method: 'POST',
		retryAttempts: 1,
		timeoutMs: 25000,
		headers,
		body: JSON.stringify({ run_id: runId, item_id: itemId, answer, elapsed, submission_id: submissionId, dont_know: dontKnow }),
	})
	if (!res.ok) await throwWithResponse(res, `Timed quiz answer failed: ${res.status}`)
	return res.json()
}

export async function skipTimedQuizItem(runId: string, itemId: string): Promise<TimedQuizAnswerRes> {
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/timed-quiz/skip`, {
		method: 'POST',
		headers,
		body: JSON.stringify({ run_id: runId, item_id: itemId }),
	})
	if (!res.ok) await throwWithResponse(res, `Timed quiz skip failed: ${res.status}`)
	return res.json()
}

export async function finalizeTimedQuiz(runId: string): Promise<TimedQuizResultRes> {
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/timed-quiz/finalize`, {
		method: 'POST',
		headers,
		body: JSON.stringify({ run_id: runId }),
	})
	if (!res.ok) await throwWithResponse(res, `Timed quiz finalize failed: ${res.status}`)
	return res.json()
}

export async function getTimedQuizResult(runId: string): Promise<TimedQuizResultRes> {
	const headers = { ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/timed-quiz/result?id=${encodeURIComponent(runId)}`, { headers })
	if (!res.ok) await throwWithResponse(res, `Timed quiz result failed: ${res.status}`)
	return res.json()
}

export async function validateToken(): Promise<{ valid: boolean; student_id: string }> {
	const headers = getAuthHeaders()
	if (!headers.Authorization) return { valid: false, student_id: '' }
	// Canonical route is /api/auth/me (the server has no /api/me).
	// Network failures reject so callers never mistake "offline" for "logged out".
	const res = await authedFetch(`${API_BASE}/api/auth/me`, { headers })
	if (!res.ok) return { valid: false, student_id: '' }
	try {
		const me = await res.json()
		return { valid: true, student_id: typeof me?.student_id === 'string' ? me.student_id : '' }
	} catch {
		// Unparseable body is NOT a valid session, never report valid:true.
		return { valid: false, student_id: '' }
	}
}

// Content reports, users complain about questions, explanations,
// lesson bodies, worked examples, or diagrams.
export type ReportKind = 'question' | 'explanation' | 'lesson_body' | 'worked_example' | 'diagram' | 'message'
export type ReportReason = 'wrong_answer' | 'bad_explanation' | 'unclear' | 'formatting' | 'other'
// The server's vocabulary, not the old confirmed/fixed pair, which the
// moderation endpoint stopped accepting. A type that names a status the
// server rejects is a bug waiting for a caller.
export type ReportStatus = 'open' | 'reviewing' | 'resolved' | 'dismissed'

export interface SubmitReportInput {
	concept_id?: string
	kind: ReportKind
	question?: string
	expected?: string
	explanation?: string
	lesson_id?: string
	source?: string
	session_id?: string
	attempt_id?: string
	reason: ReportReason
	detail?: string
	// What the learner typed and the format the field offered. Sent from the
	// payload already in hand so a moderator can rebuild the exact attempt.
	answer_given?: string
	grading_type?: string
	answer_hint?: string
	answer_input_mode?: string
	/** Optional screenshot. When present the request becomes multipart, so the
	 * text and the image are one report rather than two retryable operations. */
	image?: File
}

export interface SubmitReportRes {
	id: number
	status: ReportStatus
	has_image?: boolean
}

export async function submitReport(rawInput: SubmitReportInput): Promise<SubmitReportRes> {
	const { getGuestId } = await import('./auth')
	const { image, ...input } = rawInput
	const guestId = getGuestId()
	const authHeaders = getAuthHeaders()
	const reporterID = guestId && !('Authorization' in authHeaders) ? guestId : ''

	if (image) {
		const form = new FormData()
		for (const [key, value] of Object.entries(input)) {
			if (value !== undefined && value !== null && value !== '') form.append(key, String(value))
		}
		if (reporterID) form.append('reporter_id', reporterID)
		form.append('image', image)
		const res = await authedFetch(`${API_BASE}/api/reports`, {
			method: 'POST',
			headers: authHeaders,
			body: form,
		})
		if (!res.ok) throw new Error(`Report submit failed: ${res.status}`)
		return res.json() as Promise<SubmitReportRes>
	}

	const headers = { 'Content-Type': 'application/json', ...authHeaders } satisfies Record<string, string>
	const body = { ...input, ...(reporterID ? { reporter_id: reporterID } : {}) }
	const res = await authedFetch(`${API_BASE}/api/reports`, {
		method: 'POST',
		headers,
		body: JSON.stringify(body),
	})
	if (!res.ok) throw new Error(`Report submit failed: ${res.status}`)
	return res.json() as Promise<SubmitReportRes>
}

// ── Role-based administration ──────────────────────────────────────────────
//
// A different mechanism from the triage session above, on purpose. Triage is gated by a shared
// password from the deployment environment and confers no account identity; these calls carry
// the learner's own token and are authorized by the role on that account. The server decides, 
// a 403 here means the backend said no, and hiding the pages in the UI is a convenience on top
// of that, never the control.
//
// Every one of these uses authedFetch. A 401 means the caller's own session is not signed in,
// a 403 means the account lacks the permission, and authedFetch's handling of a 401 is correct
// for the first case. The server decides; hiding a page in the UI is a convenience on top.

const RoleSchema = z.enum(['student', 'moderator', 'admin', 'owner'])

// The account preview shows the same picture the learner sees in their profile.
// The server resolves the precedence once: a custom upload becomes a relative
// by-id route, a Google photo stays absolute, and DiceBear or a legacy preset
// travels as data for the client to draw. Optional because the role-change
// response carries the account without a picture.
const AdminUserAvatarSchema = z.object({
	avatar_url: z.string().optional(),
	avatar_dicebear: z.object({ style: z.string(), seed: z.string() }).nullable().optional(),
	avatar_preset: z.number().nullable().optional(),
})

export type AdminUserAvatar = z.infer<typeof AdminUserAvatarSchema>

// AdminUser mirrors the server's AdminUser projection. It has no field for a password hash, a
// share token or learning state, and the schema is the reason: a response carrying a field this
// type does not name cannot reach a page, whatever the server sends.
const AdminUserPlusSchema = z.object({
	active: z.boolean(),
	access_source: z.string(),
	status: z.string().optional(),
	valid_until: z.string().optional(),
	can_grant: z.boolean(),
	can_revoke: z.boolean(),
})

export type AdminUserPlus = z.infer<typeof AdminUserPlusSchema>

const AdminUserContributorSchema = z.object({
	active: z.boolean(),
	contributor_id: z.string().optional(),
	github_id: z.string().optional(),
	github_username: z.string().optional(),
	email: z.string().optional(),
	approval_reason: z.string().optional(),
	can_grant: z.boolean(),
	can_revoke: z.boolean(),
})

export type AdminUserContributor = z.infer<typeof AdminUserContributorSchema>

const AdminUserSchema = z.object({
	id: z.string(),
	name: z.string(),
	username: z.string(),
	email: z.string(),
	role: RoleSchema,
	created_at: z.string(),
	has_password: z.boolean(),
	avatar: AdminUserAvatarSchema.optional(),
	plus: AdminUserPlusSchema.optional(),
	// Whether the account badge is visible on profile, sidebar and leaderboard surfaces.
	// Absent means shown, matching the client default for an older server.
	show_badges: z.boolean().optional(),
	league_tier: z.string().optional(),
	xp_total: z.number().optional(),
	// Absent for an account that has not made a signed-in request since the
	// activity capture shipped. The server sends a country code, a coarse
	// device class and a day, never a raw address or user agent.
	country: z.string().optional(),
	device: z.string().optional(),
	last_seen_at: z.string().optional(),
})

export type AdminUser = z.infer<typeof AdminUserSchema>
export type Role = z.infer<typeof RoleSchema>

// Country-level only. The server resolves the country at the edge and this
// client never sees an address, a city or a coordinate. Field names carry no
// length: the window is `days`, chosen by the range control, and every count on
// the page moves with it.
const AdminLocationCountrySchema = z.object({
	code: z.string(),
	known: z.number(),
	active: z.number(),
	active_prev: z.number(),
	new: z.number(),
	new_prev: z.number(),
})

const AdminLocationDaySchema = z.object({ day: z.string(), active: z.number() })

const AdminLocationDeviceSchema = z.object({
	device: z.string(),
	active: z.number(),
	active_prev: z.number(),
})

// Each field is distinct learners on that class that day, so the three lines
// can add up to more than the day's active total.
const AdminLocationDeviceDaySchema = z.object({
	day: z.string(),
	mobile: z.number(),
	tablet: z.number(),
	desktop: z.number(),
})

const AdminLocationsSchema = z.object({
	// Length of the selected window, and the exact number of daily points.
	days: z.number(),
	// The first and last day of the window, so a custom range can be labelled
	// with the dates the server actually answered for.
	from: z.string(),
	to: z.string(),
	countries: z.array(AdminLocationCountrySchema),
	located: z.number(),
	total: z.number(),
	active: z.number(),
	active_prev: z.number(),
	new: z.number(),
	new_prev: z.number(),
	// A visit is one signed-in learner-day. Visits therefore count repeat
	// activity, while active counts distinct learners.
	visits: z.number(),
	visits_prev: z.number(),
	devices: z.array(AdminLocationDeviceSchema),
	device_daily: z.array(AdminLocationDeviceDaySchema),
	daily: z.array(AdminLocationDaySchema),
	generated_at: z.string(),
})

export type AdminLocationCountry = z.infer<typeof AdminLocationCountrySchema>
export type AdminLocationDay = z.infer<typeof AdminLocationDaySchema>
export type AdminLocationDevice = z.infer<typeof AdminLocationDeviceSchema>
export type AdminLocationDeviceDay = z.infer<typeof AdminLocationDeviceDaySchema>
export type AdminLocations = z.infer<typeof AdminLocationsSchema>

// One definition, used by the overview's "recent activity" and by the audit page. Two schemas
// for one row type is how the two surfaces come to disagree about what an event looks like.
const AdminAuditEventSchema = z.object({
	id: z.number(),
	actor_id: z.string(),
	action: z.string(),
	entity_type: z.string(),
	entity_id: z.string(),
	before_json: z.string(),
	after_json: z.string(),
	created_at: z.string(),
})

const AdminOverviewSchema = z.object({
	users: z.number(),
	// Live learner counts: a session seen in the last fifteen minutes, and an
	// attempt since midnight UTC. Guests are separate because a page full of
	// guest sessions is not the same as people who can come back tomorrow.
	active_now: z.number(),
	active_now_guests: z.number(),
	active_today: z.number(),
	active_today_guests: z.number(),
	// Signed-in learners seen on any request inside a short window. This is
	// browsing presence, not the answer-based activity above.
	online_now: z.number(),
	online_window_seconds: z.number(),
	staff: z.number(),
	owners: z.number(),
	concepts: z.number(),
	domains: z.number(),
	questions: z.number(),
	reports: z.object({
		open: z.number(),
		reviewing: z.number(),
		resolved: z.number(),
		dismissed: z.number(),
		outstanding: z.number(),
	}),
	recent_activity: z.array(AdminAuditEventSchema),
})

export type AdminOverview = z.infer<typeof AdminOverviewSchema>
export type AdminAuditEvent = z.infer<typeof AdminAuditEventSchema>

export interface AdminUsersRes {
	users: AdminUser[]
}

export interface AdminAuditRes {
	events: AdminAuditEvent[]
}

export async function adminOverview(): Promise<AdminOverview> {
	const res = await authedFetch(`${API_BASE}/api/admin/overview`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the overview')
	return validateResponse(AdminOverviewSchema, await res.json(), 'adminOverview')
}

const AdminActivityPointSchema = z.object({
	start: z.number(),
	registered: z.number(),
	guests: z.number(),
	unclassified: z.number(),
	answers: z.number(),
	correct: z.number(),
})

const AdminSeriesPointSchema = z.object({
	start: z.number(),
	value: z.number(),
})

const AdminXPPointSchema = z.object({
	start: z.number(),
	awarded: z.number(),
	deducted: z.number(),
})

const AdminReportPointSchema = z.object({
	start: z.number(),
	opened: z.number(),
	resolved: z.number(),
})

const AdminConceptMetricSchema = z.object({
	concept_id: z.string(),
	attempts: z.number(),
	correct: z.number(),
	reports: z.number(),
})

const AdminMetricTotalsSchema = z.object({
	unique_learners: z.number(),
	unique_registered: z.number(),
	unique_guests: z.number(),
	unique_unclassified: z.number(),
	answers: z.number(),
	correct: z.number(),
	new_registrations: z.number(),
	diagnostic_cohort_registered: z.number(),
	diagnostic_cohort_completed: z.number(),
	quiz_completions: z.number(),
	timed_quiz_completions: z.number(),
	xp_awarded: z.number(),
	xp_deducted: z.number(),
	diagnostic_completions: z.number(),
	reports_opened: z.number(),
	reports_resolved: z.number(),
})

const AdminAccountCountsSchema = z.object({
	total: z.number(),
	registered: z.number(),
	guest: z.number(),
	unclassified: z.number(),
})

export const AdminAnalyticsSchema = z.object({
	range: z.string(),
	view: z.string().optional(),
	sections: z.array(z.string()).optional(),
	from: z.string(),
	to: z.string(),
	bucket_seconds: z.number(),
	generated_at: z.string(),
	partial_last_bucket: z.boolean(),
	previous: AdminMetricTotalsSchema.nullable().optional(),
	previous_from: z.string().optional(),
	previous_to: z.string().optional(),
	accounts: AdminAccountCountsSchema.optional(),
	totals: AdminMetricTotalsSchema.optional(),
	activity: z.array(AdminActivityPointSchema).optional(),
	signups: z.array(AdminSeriesPointSchema).optional(),
	mastery: z.array(AdminSeriesPointSchema).optional(),
	xp: z.array(AdminXPPointSchema).optional(),
	reports: z.array(AdminReportPointSchema).optional(),
	quizzes: z.array(AdminSeriesPointSchema).optional(),
	timed_quizzes: z.array(AdminSeriesPointSchema).optional(),
	diagnostic_completions: z.array(AdminSeriesPointSchema).optional(),
	top_concepts: z.array(AdminConceptMetricSchema).optional(),
	most_reported: z.array(AdminConceptMetricSchema).optional(),
	mastered_by_concept: z.record(z.string(), z.number()).optional(),
	mastered_current: z.number().optional(),
	report_status: z.record(z.string(), z.number()).optional(),
})

export const AdminAnalyticsLiveSchema = z.object({
	online_now: z.number(),
	online_window_seconds: z.number(),
	practicing_now: z.number(),
	guest_practice_now: z.number(),
	answers_15m: z.number(),
	active_sessions: z.number(),
	generated_at: z.string(),
})

export type AdminAnalytics = z.infer<typeof AdminAnalyticsSchema>
// The registry is part of the admin analytics contract. Phase 1a has no view
// to import it directly yet, so the API module re-exports it and Phase 1b can
// move the import to the components that render the definitions.
export { ADMIN_METRICS, adminMetric } from './adminMetrics'
export type { AdminMetricDefinition, AdminMetricFormat, AdminMetricKind } from './adminMetrics'

export type AdminAnalyticsLive = z.infer<typeof AdminAnalyticsLiveSchema>

export async function adminAnalytics(
	range: string,
	options: { sections?: string[]; view?: string; from?: string; to?: string } = {},
): Promise<AdminAnalytics> {
	const params = new URLSearchParams({ range })
	if (options.view) params.set('view', options.view)
	// Custom windows are two inclusive UTC days. The server refuses a request
	// that carries only one of them, so they travel together or not at all.
	if (options.from && options.to) {
		params.set('from', options.from)
		params.set('to', options.to)
	}
	if (options.sections && options.sections.length > 0) params.set('sections', options.sections.join(','))
	const res = await authedFetch(`${API_BASE}/api/admin/analytics?${params.toString()}`)
	if (!res.ok) await throwWithResponse(res, 'Could not load analytics')
	return validateResponse(AdminAnalyticsSchema, await res.json(), 'adminAnalytics')
}

export async function adminAnalyticsLive(): Promise<AdminAnalyticsLive> {
	const res = await authedFetch(`${API_BASE}/api/admin/analytics/live`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load live analytics')
	return validateResponse(AdminAnalyticsLiveSchema, await res.json(), 'adminAnalyticsLive')
}

const AdminBillingTotalSchema = z.object({
	currency: z.string(),
	gross_minor: z.number(),
	refund_minor: z.number(),
	chargeback_minor: z.number(),
	fee_minor: z.number(),
	net_minor: z.number(),
	payments: z.number(),
	refunds: z.number(),
	chargebacks: z.number(),
})

export const AdminRevenueSchema = z.object({
	generated_at: z.string(),
	range: z.object({ from: z.string(), to: z.string(), days: z.number() }),
	previous_range: z.object({ from: z.string(), to: z.string(), days: z.number() }),
	labels: z.record(z.string(), z.string()),
	totals: z.array(AdminBillingTotalSchema),
	previous_totals: z.array(AdminBillingTotalSchema),
	daily: z.array(z.object({
		day: z.string(),
		currency: z.string(),
		gross_minor: z.number(),
		refund_minor: z.number(),
		chargeback_minor: z.number(),
		fee_minor: z.number(),
		net_minor: z.number(),
		payments: z.number(),
		refunds: z.number(),
		chargebacks: z.number(),
	})),
	subscriptions: z.array(z.object({ price_id: z.string(), status: z.string(), count: z.number() })),
	mrr_estimate: z.object({
		currency: z.string(),
		estimated_monthly_minor: z.number(),
		active_subscriptions: z.number(),
		price_matched_subscriptions: z.number(),
		prices_configured: z.boolean(),
		note: z.string(),
	}),
	recent: z.array(z.object({
		id: z.number(),
		provider: z.string(),
		provider_transaction_id: z.string().optional(),
		kind: z.string(),
		status: z.string().optional(),
		currency: z.string(),
		gross_minor: z.number(),
		fee_minor: z.number(),
		net_minor: z.number(),
		occurred_at: z.string(),
		student_id: z.string().optional(),
		student_username: z.string().optional(),
		student_name: z.string().optional(),
	})),
	commercial_counts: z.unknown().optional(),
})
export type AdminRevenue = z.infer<typeof AdminRevenueSchema>

const AdminUsageTotalSchema = z.object({
	Metric: z.string().optional(),
	metric: z.string().optional(),
	Plan: z.string().optional(),
	plan: z.string().optional(),
	SubjectKind: z.string().optional(),
	subject_kind: z.string().optional(),
	Value: z.number().optional(),
	value: z.number().optional(),
	Subjects: z.number().optional(),
	subjects: z.number().optional(),
})

export const AdminInfrastructureSchema = z.object({
	generated_at: z.string(),
	range: z.object({ from: z.string(), to: z.string(), days: z.number() }),
	labels: z.record(z.string(), z.string()),
	usage: z.object({
		active_users: z.object({
			free_registered: z.number(),
			plus_registered: z.number(),
			anonymous: z.number(),
			registered_total: z.number(),
		}),
		totals: z.array(AdminUsageTotalSchema),
		daily: z.array(z.object({ Day: z.string().optional(), day: z.string().optional(), Metric: z.string().optional(), metric: z.string().optional(), Value: z.number().optional(), value: z.number().optional() })),
		active_daily: z.array(z.object({
			day: z.string(),
			registered: z.number(),
			anonymous: z.number(),
			active: z.number(),
		})),
		gauges: z.array(z.object({ Metric: z.string().optional(), metric: z.string().optional(), Value: z.number().optional(), value: z.number().optional(), SubjectKind: z.string().optional(), subject_kind: z.string().optional() })),
		summary: z.record(z.string(), z.number()),
	}),
	cost: z.object({
		currency: z.string(),
		actual_provider_reported: z.object({ amount_minor: z.number(), records: z.array(z.unknown()) }),
		estimated_monthly: z.object({
			total_usd: z.number(),
			fixed_usd: z.number(),
			variable_usd: z.number(),
			breakdown: z.record(z.string(), z.number()),
			inputs: z.record(z.string(), z.union([z.number(), z.string()])),
			rate_card: z.record(z.string(), z.number()),
		}),
		allocated_per_user: z.object({
			cost_per_active_user_usd: z.number(),
			cost_per_paying_user_usd: z.number(),
		}),
		monthly_budget_usd: z.number(),
		budget_exceeded: z.boolean(),
	}),
	imported_usage_samples: z.array(z.unknown()).optional(),
})
export type AdminInfrastructure = z.infer<typeof AdminInfrastructureSchema>

export async function adminRevenue(days = 30): Promise<AdminRevenue> {
	const res = await authedFetch(`${API_BASE}/api/admin/billing/revenue?days=${days}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load revenue report')
	return validateResponse(AdminRevenueSchema, await res.json(), 'adminRevenue')
}

export async function adminInfrastructure(days = 30): Promise<AdminInfrastructure> {
	const res = await authedFetch(`${API_BASE}/api/admin/infrastructure?range=${days}d`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load infrastructure report')
	return validateResponse(AdminInfrastructureSchema, await res.json(), 'adminInfrastructure')
}

export interface AdminBillingTransactionImport {
	provider?: string
	provider_transaction_id?: string
	event_id?: string
	student_id?: string
	provider_customer_id?: string
	provider_subscription_id?: string
	kind: string
	status?: string
	currency?: string
	gross_minor: number
	fee_minor?: number
	net_minor?: number
	occurred_at?: string
	source?: string
	note?: string
}

export const AdminBillingTransactionImportResponseSchema = z.object({
	recorded: z.boolean(),
	duplicate: z.boolean(),
})

export async function importAdminBillingTransaction(payload: AdminBillingTransactionImport): Promise<{ recorded: boolean; duplicate: boolean }> {
	const res = await authedFetch(`${API_BASE}/api/admin/billing/transactions`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(payload),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not import billing transaction')
	return validateResponse(AdminBillingTransactionImportResponseSchema, await res.json(), 'importAdminBillingTransaction')
}

export interface AdminInfraBillingImport {
	provider: string
	period_start: string
	period_end: string
	currency?: string
	amount_minor: number
	category?: string
	source?: string
	note?: string
}

export async function importAdminInfrastructureBilling(payload: AdminInfraBillingImport): Promise<{ recorded: boolean; duplicate: boolean }> {
	const res = await authedFetch(`${API_BASE}/api/admin/infrastructure/billing`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(payload),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not import provider billing record')
	return validateResponse(AdminBillingTransactionImportResponseSchema, await res.json(), 'importAdminInfrastructureBilling')
}

export interface AdminInfraUsageImport {
	provider: string
	resource: string
	metric: string
	period_start: string
	period_end: string
	value: number
	unit?: string
	source?: string
}

export async function importAdminInfrastructureUsage(payload: AdminInfraUsageImport): Promise<{ recorded: boolean; duplicate: boolean }> {
	const res = await authedFetch(`${API_BASE}/api/admin/infrastructure/usage`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(payload),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not import provider usage record')
	return validateResponse(AdminBillingTransactionImportResponseSchema, await res.json(), 'importAdminInfrastructureUsage')
}

// The account page reads one response: profile, role history, counts and the reports that
// account filed. Splitting it into four requests would give the page four ways to half-load,
// and the counts would disagree with the list while the slower one was still arriving.
const AdminActivitySchema = z.object({
	xp_total: z.number(),
	xp_today: z.number(),
	concepts_touched: z.number(),
	concepts_mastered: z.number(),
	attempts: z.number(),
	last_attempt_at: z.string(),
	last_active_day: z.string(),
	diagnostic_completed_at: z.string(),
	reports_filed: z.number(),
})

// Only the fields the page renders. A report carries the learner's answer and the expected
// answer; the account page does not need either to say who sent it, and a schema that omits
// them is why they cannot appear here by accident.
const AdminUserReportSchema = z.object({
	id: z.number(),
	kind: z.string(),
	concept_id: z.string(),
	reason: z.string(),
	status: z.string(),
	detail: z.string(),
	created_at: z.string(),
})

export type AdminUserReport = z.infer<typeof AdminUserReportSchema>
export type AdminActivity = z.infer<typeof AdminActivitySchema>

// The account detail page shows the same picture the learner sees in their
// profile, from the same schema the list uses.
export interface AdminUserDetail {
	user: AdminUser
	avatar: AdminUserAvatar
	plus?: AdminUserPlus
	contributor?: AdminUserContributor
	league_tier?: string
	xp_total?: number
	history: AdminAuditEvent[]
	activity: AdminActivity
	reports: AdminUserReport[]
}

export async function getAdminUser(id: string): Promise<AdminUserDetail> {
	const res = await authedFetch(`${API_BASE}/api/admin/users/${encodeURIComponent(id)}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load that account')
	const data = await res.json()
	return validateResponse(
		z.object({
			user: AdminUserSchema,
			avatar: AdminUserAvatarSchema,
			plus: AdminUserPlusSchema.optional(),
			contributor: AdminUserContributorSchema.optional(),
			league_tier: z.string().optional(),
			xp_total: z.number().optional(),
			history: z.array(AdminAuditEventSchema),
			activity: AdminActivitySchema,
			reports: z.array(AdminUserReportSchema),
		}),
		data,
		'adminUserDetail',
	)
}

// The administrator's view of the weekly leagues.
//
// The public league endpoint answers only "where am I", so an administrator cannot see a cohort
// at all. This payload is the pyramid: every league that exists in a week, and one roster when a
// tier and league number are given. Member rows carry the account id, which the public board
// deliberately withholds, because this is the surface where a row has to link to an account.
const AdminLeagueMemberSchema = z.object({
	rank: z.number(),
	name: z.string(),
	username: z.string(),
	student_id: z.string(),
	xp: z.number(),
	avatar_url: z.string().optional(),
	avatar_dicebear: z.object({ style: z.string(), seed: z.string() }).nullable().optional(),
	avatar_preset: z.number().nullable().optional(),
})

const AdminLeagueSchema = z.object({
	tier: z.string(),
	league_no: z.number(),
	size: z.number(),
	movers: z.number(),
	members: z.array(AdminLeagueMemberSchema).optional(),
})

const AdminLeaguesSchema = z.object({
	week: z.string(),
	week_start: z.string(),
	week_end: z.string(),
	promote: z.number(),
	demote: z.number(),
	seats: z.number(),
	leagues: z.array(AdminLeagueSchema),
})

export type AdminLeague = z.infer<typeof AdminLeagueSchema>
export type AdminLeagueMember = z.infer<typeof AdminLeagueMemberSchema>
export type AdminLeagues = z.infer<typeof AdminLeaguesSchema>

const AdminLeagueRangeTierSchema = z.object({
	tier: z.string(),
	leagues: z.number(),
	seats: z.number(),
	unique_learners: z.number(),
})

const AdminLeagueRangeBucketSchema = z.object({
	key: z.string(),
	label: z.string(),
	weeks: z.number(),
	seats: z.number(),
	unique_learners: z.number(),
	promoted: z.number(),
	demoted: z.number(),
	stayed: z.number(),
	new: z.number(),
})

const AdminLeagueRangeLearnerSchema = z.object({
	student_id: z.string(),
	name: z.string(),
	username: z.string(),
	xp: z.number(),
	tier: z.string(),
	avatar_url: z.string().optional(),
	avatar_dicebear: z.object({ style: z.string(), seed: z.string() }).nullable().optional(),
	avatar_preset: z.number().nullable().optional(),
})

const AdminLeagueRangeSchema = z.object({
	from: z.string(),
	to: z.string(),
	group: z.string(),
	weeks: z.number(),
	weeks_available: z.array(z.string()),
	seats: z.number(),
	unique_learners: z.number(),
	promoted: z.number(),
	demoted: z.number(),
	stayed: z.number(),
	new: z.number(),
	unique_promoted: z.number(),
	unique_demoted: z.number(),
	left: z.number(),
	matrix: z.array(z.object({ from: z.string(), to: z.string(), count: z.number() })),
	tiers: z.array(AdminLeagueRangeTierSchema),
	buckets: z.array(AdminLeagueRangeBucketSchema),
	top_range: z.array(AdminLeagueRangeLearnerSchema),
	top_latest: z.array(AdminLeagueRangeLearnerSchema),
})

export type AdminLeagueRange = z.infer<typeof AdminLeagueRangeSchema>


/**
 * Read the week's leagues, or one league's standings.
 *
 * All three parameters travel together or not at all: a tier without a league number is refused
 * by the server rather than ignored, because a page that asked for one tier and then rendered the
 * whole pyramid would be showing something other than what it requested.
 */
export async function getAdminLeagues(
	query: { week?: string; tier?: string; league?: number } = {},
): Promise<AdminLeagues> {
	const params = new URLSearchParams()
	if (query.week) params.set('week', query.week)
	if (query.tier && query.league) {
		params.set('tier', query.tier)
		params.set('league', String(query.league))
	}
	const qs = params.toString()
	const res = await authedFetch(`${API_BASE}/api/admin/leagues${qs ? `?${qs}` : ''}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load leagues')
	return validateResponse(AdminLeaguesSchema, await res.json(), 'adminLeagues')
}


export async function getAdminLeagueRange(
	from: string,
	to: string,
	group: 'week' | 'month',
): Promise<AdminLeagueRange> {
	const params = new URLSearchParams({ from, to, group })
	const res = await authedFetch(`${API_BASE}/api/admin/leagues/range?${params.toString()}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load league range')
	return validateResponse(AdminLeagueRangeSchema, await res.json(), 'adminLeagueRange')
}

export interface AdminNotificationStat {
	channel: string
	status: string
	count: number
}

export interface AdminNotificationProblem {
	notification_id: string
	student_id: string
	student_name: string
	title: string
	channel: string
	status: string
	attempts: number
	last_error?: string
	suppressed_reason?: string
	created_at: string
}

export interface AdminNotificationEngagement {
	kind: string
	channel: string
	sent: number
	opened: number
	clicked: number
}

export interface AdminNotificationSuppression {
	reason: string
	channel: string
	count: number
}

/**
 * Delivery health for the notification pipeline.
 *
 * Two reads in one response: counts per channel and status, and the rows that
 * will never move again. Retries are excluded from the problem list because a
 * queue that is still retrying is not a queue that is stuck.
 */
export interface AdminNotificationRetention {
	days: number
	push_failure_days: number
	push_failure_limit: number
}

export async function getAdminNotificationHealth(limit = 50): Promise<{
	stats: AdminNotificationStat[]
	problems: AdminNotificationProblem[]
	engagement: AdminNotificationEngagement[]
	suppressions: AdminNotificationSuppression[]
	retention?: AdminNotificationRetention
}> {
	const res = await authedFetch(`${API_BASE}/api/admin/notifications?limit=${limit}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load notification delivery health')
	const data = (await res.json()) as {
		stats?: AdminNotificationStat[]
		problems?: AdminNotificationProblem[]
		engagement?: AdminNotificationEngagement[]
		suppressions?: AdminNotificationSuppression[]
		retention?: AdminNotificationRetention
	}
	return {
		stats: data.stats ?? [],
		problems: data.problems ?? [],
		engagement: data.engagement ?? [],
		suppressions: data.suppressions ?? [],
		retention: data.retention,
	}
}

export interface AdminNotificationDeliveryDetail {
	notification_id: string
	channel: string
	status: string
	attempts: number
	provider_id?: string
	last_error?: string
	suppressed_reason?: string
	next_attempt_at?: string
	sent_at?: string
	opened_at?: string
	clicked_at?: string
}

export async function replayNotificationDelivery(notificationId: string, channel: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/admin/notifications/replay`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ notification_id: notificationId, channel }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not replay the delivery')
}

export async function getAdminNotificationHistory(params: {
	notificationId?: string
	studentId?: string
	limit?: number
}): Promise<AdminNotificationDeliveryDetail[]> {
	const qs = new URLSearchParams()
	if (params.notificationId) qs.set('notification_id', params.notificationId)
	if (params.studentId) qs.set('student_id', params.studentId)
	if (params.limit) qs.set('limit', String(params.limit))
	const res = await authedFetch(`${API_BASE}/api/admin/notifications/history?${qs.toString()}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load notification history')
	const data = (await res.json()) as { deliveries?: AdminNotificationDeliveryDetail[] }
	return data.deliveries ?? []
}

export async function searchAdminUsers(
	q: string,
	badges?: 'shown' | 'hidden',
): Promise<AdminUsersRes> {
	const params = new URLSearchParams()
	if (q.trim()) params.set('q', q.trim())
	if (badges) params.set('badges', badges)
	const qs = params.toString()
	const res = await authedFetch(`${API_BASE}/api/admin/users${qs ? `?${qs}` : ''}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load users')
	const data = (await res.json()) as { users?: unknown }
	return { users: validateResponse(z.array(AdminUserSchema), data.users ?? [], 'adminUsers') }
}

/**
 * The admin audience aggregate: known accounts by country, activity in the
 * selected and previous equally long windows, new accounts and a daily series.
 * Country only; see the server handler for why no address is stored.
 *
 * A caller names one window, either a number of days ending today or a
 * `from`/`to` pair. The pair is used as given and both ends are inclusive.
 */
export async function fetchAdminLocations(
	query: { days?: number; from?: string; to?: string } = { days: 30 },
): Promise<AdminLocations> {
	const params = new URLSearchParams()
	if (query.from && query.to) {
		params.set('from', query.from)
		params.set('to', query.to)
	} else {
		params.set('days', String(query.days ?? 30))
	}
	const res = await authedFetch(`${API_BASE}/api/admin/locations?${params.toString()}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load locations')
	const data = (await res.json()) as unknown
	return validateResponse(AdminLocationsSchema, data, 'adminLocations')
}

/**
 * Set an account's role.
 *
 * `role` is a closed union here as well as on the server. Both ends reject anything else, and
 * the reason they both bother is that coercing would let the response say one thing and the row
 * say another, which is exactly the sort of quiet disagreement the rest of this client has been
 * bitten by.
 */
export async function setUserRole(userId: string, role: Role): Promise<{ user: AdminUser; changed: boolean }> {
	const res = await authedFetch(`${API_BASE}/api/admin/users/${encodeURIComponent(userId)}`, {
		method: 'PATCH',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ role }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not change the role')
	const data = (await res.json()) as { user?: unknown; changed?: unknown }
	return {
		user: validateResponse(AdminUserSchema, data.user, 'adminUserRole'),
		changed: data.changed === true,
	}
}

export async function grantAdminUserPlus(
	userId: string,
	opts: { duration_days?: number; reason?: string } = {},
): Promise<{ user_id: string; plus: AdminUserPlus; changed: boolean }> {
	const res = await authedFetch(`${API_BASE}/api/admin/users/${encodeURIComponent(userId)}/plus`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({
			duration_days: opts.duration_days ?? 0,
			reason: opts.reason?.trim() ?? '',
		}),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not grant Plus access')
	const data = (await res.json()) as { user_id?: unknown; plus?: unknown; changed?: unknown }
	return {
		user_id: typeof data.user_id === 'string' ? data.user_id : userId,
		plus: validateResponse(AdminUserPlusSchema, data.plus, 'adminUserPlus'),
		changed: data.changed === true,
	}
}

export async function revokeAdminUserPlus(
	userId: string,
	reason = '',
): Promise<{ user_id: string; plus: AdminUserPlus; changed: boolean }> {
	const res = await authedFetch(`${API_BASE}/api/admin/users/${encodeURIComponent(userId)}/plus`, {
		method: 'DELETE',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ reason: reason.trim() }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not revoke Plus access')
	const data = (await res.json()) as { user_id?: unknown; plus?: unknown; changed?: unknown }
	return {
		user_id: typeof data.user_id === 'string' ? data.user_id : userId,
		plus: validateResponse(AdminUserPlusSchema, data.plus, 'adminUserPlus'),
		changed: data.changed === true,
	}
}

export async function listAdminAudit(query = '', limit = 50, offset = 0): Promise<AdminAuditRes & { total?: number }> {
	const params = new URLSearchParams({ limit: String(limit), offset: String(offset) })
	if (query.trim()) params.set('q', query.trim())
	const res = await authedFetch(`${API_BASE}/api/admin/audit?${params.toString()}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the audit log')
	const data = (await res.json()) as { events?: unknown; total?: number }
	return {
		events: validateResponse(z.array(AdminAuditEventSchema), data.events ?? [], 'adminAudit'),
		total: typeof data.total === 'number' ? data.total : (data.events as unknown[] | undefined)?.length ?? 0,
	}
}

// ── Admin V2 ──────────────────────────────────────────────────────────────
//
// The moderation queue, contributor management and content inspection. The permission list from
// /api/admin/me drives which sections render; every call is still authorized server-side.

export interface AdminMe {
	id: string
	role: Role
	permissions: string[]
	assignable_roles: Role[]
}

export async function adminMe(): Promise<AdminMe> {
	const res = await authedFetch(`${API_BASE}/api/admin/me`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load your admin access')
	const data = (await res.json()) as AdminMe
	return data
}

// A moderation record. It is never deleted; resolved/dismissed stamp who decided and why.
const QuestionReportSchema = z.object({
	id: z.number(),
	reporter_id: z.string(),
	reporter_username: z.string().optional(),
	reporter_name: z.string().optional(),
	concept_id: z.string(),
	kind: z.string(),
	question: z.string(),
	expected: z.string(),
	explanation: z.string(),
	lesson_id: z.string(),
	source: z.string(),
	session_id: z.string(),
	attempt_id: z.string(),
	// Captured with the report so a moderator can replay the attempt rather
	// than guess it: what the learner typed, and the field they typed it in.
	// Older rows predate the capture, hence optional.
	answer_given: z.string().optional(),
	grading_type: z.string().optional(),
	answer_hint: z.string().optional(),
	// The Go field has no omitempty, so a report filed before the capture
	// existed carries "" rather than omitting the key. Without the preprocess
	// that empty string fails the enum and one old row hides the whole queue.
	answer_input_mode: z.preprocess(
		v => (v === '' ? undefined : v),
		z.enum(['numeric', 'text']).optional(),
	),
	reason: z.string(),
	detail: z.string(),
	status: z.string(),
	resolution: z.string(),
	resolved_by: z.string(),
	resolved_at: z.string(),
	created_at: z.string(),
	// Older rows and non-image reports carry false/absent. The moderation page
	// fetches the bytes separately because an <img> tag cannot send the token.
	has_image: z.boolean().optional(),
	unread: z.boolean().optional(),
})
export type QuestionReport = z.infer<typeof QuestionReportSchema>

export type ModerationStatus = 'open' | 'reviewing' | 'resolved' | 'dismissed'

export interface MyReportsResponse {
	reports: QuestionReport[]
	unread: number
}

// The learner-facing view of the reports this account filed. Moderation is
// separate; this endpoint returns only the caller's rows.
export async function listMyReports(): Promise<MyReportsResponse> {
	const res = await authedFetch(`${API_BASE}/api/reports/mine`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load your reports')
	const data = (await res.json()) as { reports?: unknown; unread?: unknown }
	return {
		reports: validateResponse(z.array(QuestionReportSchema), data.reports ?? [], 'myReports'),
		unread: typeof data.unread === 'number' ? data.unread : 0,
	}
}

export async function markMyReportsRead(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/reports/mine/read`, { method: 'POST' })
	if (!res.ok) await throwWithResponse(res, 'Could not mark your reports as read')
}

export async function clearMyReports(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/reports/mine/clear`, { method: 'POST' })
	if (!res.ok) await throwWithResponse(res, 'Could not clear your reports')
}

const AnnouncementSchema = z.object({
	id: z.string(),
	title: z.string(),
	body: z.string(),
	published: z.boolean(),
	created_at: z.string(),
	published_at: z.string(),
	read: z.boolean().optional(),
})
export type Announcement = z.infer<typeof AnnouncementSchema>

export interface MyAnnouncementsResponse {
	announcements: Announcement[]
	unread: number
}

export async function listAnnouncements(): Promise<MyAnnouncementsResponse> {
	const res = await authedFetch(`${API_BASE}/api/announcements`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load announcements')
	const data = (await res.json()) as { announcements?: unknown; unread?: unknown }
	return {
		announcements: validateResponse(z.array(AnnouncementSchema), data.announcements ?? [], 'announcements'),
		unread: typeof data.unread === 'number' ? data.unread : 0,
	}
}

export async function markAnnouncementRead(id: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/announcements/${encodeURIComponent(id)}/read`, {
		method: 'POST',
	})
	if (!res.ok) await throwWithResponse(res, 'Could not mark the announcement as read')
}

export async function markAnnouncementsRead(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/announcements/read`, { method: 'POST' })
	if (!res.ok) await throwWithResponse(res, 'Could not mark announcements as read')
}

const AppNotificationSchema = z.object({
	id: z.string(),
	kind: z.string(),
	title: z.string(),
	body: z.string(),
	href: z.string(),
	created_at: z.string(),
	read: z.boolean(),
	read_at: z.string().optional(),
})
export type AppNotification = z.infer<typeof AppNotificationSchema>

export interface NotificationPage {
	notifications: AppNotification[]
	unread: number
	has_more: boolean
	next_cursor: string
}

export async function listNotifications(opts: { limit?: number; cursor?: string; unreadOnly?: boolean; kind?: string } = {}): Promise<NotificationPage> {
	const qs = new URLSearchParams()
	if (opts.limit) qs.set('limit', String(opts.limit))
	if (opts.cursor) qs.set('cursor', opts.cursor)
	if (opts.unreadOnly) qs.set('unread', 'true')
	if (opts.kind) qs.set('kind', opts.kind)
	const suffix = qs.toString() ? `?${qs.toString()}` : ''
	const res = await authedFetch(`${API_BASE}/api/notifications${suffix}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load notifications')
	const data = (await res.json()) as { notifications?: unknown; unread?: unknown; has_more?: unknown; next_cursor?: unknown }
	return {
		notifications: validateResponse(z.array(AppNotificationSchema), data.notifications ?? [], 'notifications'),
		unread: typeof data.unread === 'number' ? data.unread : 0,
		has_more: data.has_more === true,
		next_cursor: typeof data.next_cursor === 'string' ? data.next_cursor : '',
	}
}

export async function getNotificationUnreadCount(): Promise<number> {
	const res = await authedFetch(`${API_BASE}/api/notifications/unread-count`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not count notifications')
	const data = (await res.json()) as { unread?: unknown }
	return typeof data.unread === 'number' ? data.unread : 0
}

export async function markNotificationRead(id: string): Promise<number> {
	const res = await authedFetch(`${API_BASE}/api/notifications/read`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ id }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not mark notification read')
	const data = (await res.json()) as { unread?: unknown }
	return typeof data.unread === 'number' ? data.unread : 0
}

export async function markAllNotificationsRead(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/notifications/read-all`, { method: 'POST' })
	if (!res.ok) await throwWithResponse(res, 'Could not mark notifications read')
}

/**
 * Engagement stamps.
 *
 * `open` is the feed opening an item, `click` is the service worker reporting
 * that a push was followed. A click implies an open, so the server writes both.
 */
export async function reportNotificationOpen(id: string): Promise<number> {
	const res = await authedFetch(`${API_BASE}/api/notifications/open`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ id }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not record the notification open')
	const data = (await res.json()) as { unread?: number }
	return data.unread ?? 0
}

export async function reportNotificationClick(id: string): Promise<number> {
	const res = await authedFetch(`${API_BASE}/api/notifications/click`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ id }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not record the notification click')
	const data = (await res.json()) as { unread?: number }
	return data.unread ?? 0
}

export interface NotificationDevice {
	id: string
	user_agent?: string
	created_at: string
	last_success_at?: string
	failures: number
}

export async function listPushDevices(): Promise<NotificationDevice[]> {
	const res = await authedFetch(`${API_BASE}/api/notifications/push/devices`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load push devices')
	const data = (await res.json()) as { devices?: NotificationDevice[] }
	return data.devices ?? []
}

export async function revokePushDevice(id: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/notifications/push/revoke`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ id }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not revoke the push device')
}

export interface NotificationPreferences {
	student_id: string
	email_enabled: boolean
	push_enabled: boolean
	digest: string
	in_app_enabled: boolean
	reviews_enabled: boolean
	study_enabled: boolean
	milestones_enabled: boolean
	inactivity_enabled: boolean
	preferred_time_min: number
	study_days: string
	study_time_min: number
	timezone: string
	quiet_start_min: number
	quiet_end_min: number
	paused_until?: string | null
	created_at?: string
	updated_at?: string
}

export async function getNotificationPreferences(): Promise<NotificationPreferences> {
	const res = await authedFetch(`${API_BASE}/api/notifications/preferences`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load notification preferences')
	return (await res.json()) as NotificationPreferences
}

export async function updateNotificationPreferences(prefs: NotificationPreferences): Promise<NotificationPreferences> {
	const res = await authedFetch(`${API_BASE}/api/notifications/preferences`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(prefs),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not save notification preferences')
	return (await res.json()) as NotificationPreferences
}

export interface PushKeyResponse {
	configured: boolean
	public_key: string
}

export async function getPushKey(): Promise<PushKeyResponse> {
	const res = await authedFetch(`${API_BASE}/api/notifications/push/key`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the push key')
	return (await res.json()) as PushKeyResponse
}

export interface PushSubscriptionPayload {
	endpoint: string
	keys: { p256dh: string; auth: string }
}

export async function subscribePush(payload: PushSubscriptionPayload): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/notifications/push/subscribe`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(payload),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not save the browser subscription')
}

export async function unsubscribePush(endpoint: string): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/notifications/push/unsubscribe`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ endpoint }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not remove the browser subscription')
}

export async function unsubscribeNotifications(token: string): Promise<void> {
	const res = await fetch(`${API_BASE}/api/notifications/unsubscribe`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ token }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not unsubscribe from email notifications')
}

export async function clearAnnouncements(): Promise<void> {
	const res = await authedFetch(`${API_BASE}/api/announcements/clear`, { method: 'POST' })
	if (!res.ok) await throwWithResponse(res, 'Could not clear announcements')
}

// Friends. The flag is server-owned; a 404 here means the deployment has not
// cleared the surface, not that the page is broken, so callers should treat it
// as "not available" rather than an error to retry.
export interface FriendAvatar {
	avatar_url?: string
	avatar_dicebear?: { style: string; seed: string } | null
	avatar_preset?: number | null
}

export interface FriendIdentity {
	profile_id: string
	friend_code: string
}

export interface FriendSummary {
	profile_id: string
	name: string
	username?: string
	avatar: FriendAvatar
	xp_total: number
	mastered: number
	friends_since?: string
}

export interface FriendRequest {
	profile_id: string
	name: string
	username?: string
	avatar: FriendAvatar
	direction: 'incoming' | 'outgoing'
	created_at: string
}

export interface FriendsFeed {
	identity: FriendIdentity
	friends: FriendSummary[]
	incoming: FriendRequest[]
	outgoing: FriendRequest[]
}

export interface FriendGraphNode {
	concept_id: string
	status: string
}

export interface FriendLeaderboardRow {
	profile_id: string
	name: string
	username?: string
	avatar: FriendAvatar
	xp: number
	mastered: number
	is_me: boolean
}

export async function getFriends(): Promise<FriendsFeed> {
	const res = await authedFetch(`${API_BASE}/api/friends`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load friends')
	return (await res.json()) as FriendsFeed
}

async function friendPost(path: string, body: Record<string, string>): Promise<Response> {
	const res = await authedFetch(`${API_BASE}/api/friends/${path}`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, 'Friend action failed')
	return res
}

export async function sendFriendRequest(query: string): Promise<'pending' | 'accepted'> {
	const res = await friendPost('requests', { query })
	const data = (await res.json()) as { status?: string }
	return data.status === 'accepted' ? 'accepted' : 'pending'
}

export async function acceptFriendRequest(profileId: string): Promise<void> {
	await friendPost('requests/accept', { profile_id: profileId })
}

export async function declineFriendRequest(profileId: string): Promise<void> {
	await friendPost('requests/decline', { profile_id: profileId })
}

export async function cancelFriendRequest(profileId: string): Promise<void> {
	await friendPost('requests/cancel', { profile_id: profileId })
}

export async function removeFriend(profileId: string): Promise<void> {
	await friendPost('remove', { profile_id: profileId })
}

export async function blockFriend(profileId: string): Promise<void> {
	await friendPost('block', { profile_id: profileId })
}

export async function unblockFriend(profileId: string): Promise<void> {
	await friendPost('unblock', { profile_id: profileId })
}

export async function rotateFriendCode(): Promise<string> {
	const res = await friendPost('code/rotate', {})
	const data = (await res.json()) as { friend_code?: string }
	return data.friend_code ?? ''
}

export async function getFriendProfile(profileId: string): Promise<FriendSummary> {
	const res = await authedFetch(`${API_BASE}/api/friends/profile?profile_id=${encodeURIComponent(profileId)}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load this friend')
	return (await res.json()) as FriendSummary
}

export async function getFriendGraph(profileId: string): Promise<FriendGraphNode[]> {
	const res = await authedFetch(`${API_BASE}/api/friends/graph?profile_id=${encodeURIComponent(profileId)}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load this graph')
	const data = (await res.json()) as { nodes?: FriendGraphNode[] }
	return data.nodes ?? []
}

export async function getFriendsLeaderboard(view: 'weekly' | 'all_time'): Promise<FriendLeaderboardRow[]> {
	const res = await authedFetch(`${API_BASE}/api/friends/leaderboard?view=${view}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the friends leaderboard')
	const data = (await res.json()) as { rows?: FriendLeaderboardRow[] }
	return data.rows ?? []
}

export async function listAdminAnnouncements(): Promise<{ announcements: Announcement[] }> {
	const res = await authedFetch(`${API_BASE}/api/admin/announcements`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load announcements')
	const data = (await res.json()) as { announcements?: unknown }
	return { announcements: validateResponse(z.array(AnnouncementSchema), data.announcements ?? [], 'adminAnnouncements') }
}

export interface AnnouncementInput {
	title: string
	body: string
	published: boolean
}

export async function createAdminAnnouncement(input: AnnouncementInput): Promise<Announcement> {
	const res = await authedFetch(`${API_BASE}/api/admin/announcements`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(input),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not create the announcement')
	const data = (await res.json()) as { announcement?: unknown }
	return validateResponse(AnnouncementSchema, data.announcement, 'createAnnouncement')
}

export async function updateAdminAnnouncement(
	id: string,
	input: Partial<AnnouncementInput>,
): Promise<Announcement> {
	const res = await authedFetch(`${API_BASE}/api/admin/announcements/${encodeURIComponent(id)}`, {
		method: 'PATCH',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(input),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not update the announcement')
	const data = (await res.json()) as { announcement?: unknown }
	return validateResponse(AnnouncementSchema, data.announcement, 'updateAnnouncement')
}

export async function listAdminReports(status?: string, query = '', limit = 20, offset = 0): Promise<{ reports: QuestionReport[]; total?: number }> {
	const params = new URLSearchParams({ limit: String(limit), offset: String(offset) })
	if (status && status !== 'all') params.set('status', status)
	if (query.trim()) params.set('q', query.trim())
	const res = await authedFetch(`${API_BASE}/api/admin/reports?${params.toString()}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load reports')
	const data = (await res.json()) as { reports?: unknown; total?: number }
	return {
		reports: validateResponse(z.array(QuestionReportSchema), data.reports ?? [], 'adminReports'),
		total: typeof data.total === 'number' ? data.total : (data.reports as unknown[] | undefined)?.length ?? 0,
	}
}

export async function getAdminReportImage(id: number): Promise<Blob> {
	const res = await authedFetch(`${API_BASE}/api/admin/reports/${id}/image`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the screenshot')
	return res.blob()
}

export async function getAdminReport(id: number): Promise<{ report: QuestionReport; history: AdminAuditEvent[] }> {
	const res = await authedFetch(`${API_BASE}/api/admin/reports/${id}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load the report')
	const data = (await res.json()) as { report?: unknown; history?: unknown }
	return {
		report: validateResponse(QuestionReportSchema, data.report, 'adminReport'),
		history: validateResponse(z.array(AdminAuditEventSchema), data.history ?? [], 'adminReportHistory'),
	}
}

// Replays a stored attempt through the same grader the learner faced. The
// endpoint is pure: it never enters SubmitAnswer, so no XP, streak, attempt or
// mastery changes. `writes: false` in the response is the server saying so.
export interface AdminGradeRes {
	correct: boolean
	score: number
	feedback?: string
	diagnosis?: string
	unavailable?: boolean
	graded_answer: string
	expected: string
	answer_hint?: string
	answer_input_mode?: 'numeric' | 'text'
	writes: boolean
}

export async function gradeAdminReport(id: number, answer: string): Promise<AdminGradeRes> {
	const res = await authedFetch(`${API_BASE}/api/admin/reports/${id}/grade`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ answer }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not grade the reported answer')
	return (await res.json()) as AdminGradeRes
}

export async function moderateReport(id: number, status: ModerationStatus, resolution: string): Promise<QuestionReport> {
	const res = await authedFetch(`${API_BASE}/api/admin/reports/${id}`, {
		method: 'PATCH',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ status, resolution }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not update the report')
	const data = (await res.json()) as { report?: unknown }
	return validateResponse(QuestionReportSchema, data.report, 'adminReportUpdate')
}

export interface BulkModerationRes {
	updated: number
	skipped: number
	failed: { id: number; error: string }[]
}

// One decision across a concept's unsettled reports: a fix is usually one bug,
// not one report. The server still writes one transaction, stamp and audit row
// per report, this call only saves the operator from retyping the same reason.
export async function bulkModerateReports(
	selector: { ids?: number[]; concept_id?: string },
	status: ModerationStatus,
	resolution: string,
): Promise<BulkModerationRes> {
	const res = await authedFetch(`${API_BASE}/api/admin/reports/bulk`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ ...selector, status, resolution }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not close the reports')
	const data = (await res.json()) as Partial<BulkModerationRes>
	return {
		updated: data.updated ?? 0,
		skipped: data.skipped ?? 0,
		failed: Array.isArray(data.failed) ? data.failed : [],
	}
}

export async function listAdmins(): Promise<{ admins: AdminUser[] }> {
	const res = await authedFetch(`${API_BASE}/api/admin/admins`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load staff')
	const data = (await res.json()) as { admins?: unknown }
	return { admins: validateResponse(z.array(AdminUserSchema), data.admins ?? [], 'adminAdmins') }
}

const AdminInvitationSchema = z.object({
	id: z.number(),
	email: z.string(),
	role: RoleSchema,
	invited_by: z.string(),
	created_at: z.string(),
	expires_at: z.string(),
	accepted_at: z.string(),
	accepted_by: z.string(),
	revoked_at: z.string(),
	revoked_by: z.string(),
})
export type AdminInvitation = z.infer<typeof AdminInvitationSchema>

export async function listAdminInvitations(): Promise<{ invitations: AdminInvitation[] }> {
	const res = await authedFetch(`${API_BASE}/api/admin/invitations`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load invitations')
	const data = (await res.json()) as { invitations?: unknown }
	return { invitations: validateResponse(z.array(AdminInvitationSchema), data.invitations ?? [], 'adminInvitations') }
}

export async function createAdminInvitation(email: string, role: Role): Promise<{ id: number; token: string; email: string; role: Role; expires_at: string }> {
	const res = await authedFetch(`${API_BASE}/api/admin/invitations`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ email, role }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not create the invitation')
	return res.json() as Promise<{ id: number; token: string; email: string; role: Role; expires_at: string }>
}

export async function acceptAdminInvitation(token: string): Promise<{ role: Role }> {
	const res = await authedFetch(`${API_BASE}/api/admin/invitations/accept`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ token }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not accept the invitation')
	return res.json() as Promise<{ role: Role }>
}

export async function revokeAdminInvitation(id: number): Promise<AdminInvitation> {
	const res = await authedFetch(`${API_BASE}/api/admin/invitations/${id}/revoke`, { method: 'POST' })
	if (!res.ok) await throwWithResponse(res, 'Could not revoke the invitation')
	const data = (await res.json()) as { invitation?: unknown }
	return validateResponse(AdminInvitationSchema, data.invitation, 'adminInvitationRevoke')
}

// ── Optional AI augmentation ──
//
// Both calls are best-effort enhancements, never a dependency. The server
// refuses them when AI is disabled (503) or the caller's daily budget is spent
// (429); getGoalScope folds either into used_ai=false so a caller falls back to
// its deterministic match with no special case. No `expected_answer` is ever a
// field here: the graded answer stays on the server.

export interface AssistantLink {
	/** The id the assistant named, e.g. "glossary" or a destination id. */
	id: string
	label: string
	/** An internal route the server chose; never built from the model's text. */
	href: string
}

export interface AssistantTurn {
	role: 'user' | 'assistant'
	content: string
}

/**
 * One run of a reply: either text or a link. Links arrive as parts rather than
 * as a list beside the text, so the label appears where the assistant wrote it
 * and is not printed a second time underneath.
 */
export interface AssistantPart {
	text?: string
	link?: AssistantLink
}

export interface AssistantReply {
	reply: string
	segments: AssistantPart[]
	provider_id?: string
	provider_name?: string
	model_id?: string
	using_user_model?: boolean
}

/**
 * Ask the floating assistant. For visitors on the shared key it answers product
 * orientation questions; for Plus learners with a connected AI provider it runs
 * as their personal math and Mathua assistant and returns attribution metadata.
 * `history` is replayed so follow-up questions keep context; the server bounds
 * it and keeps only user and assistant turns.
 */
export async function askAssistant(body: { message: string; history?: AssistantTurn[] }): Promise<AssistantReply> {
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/ai/assistant`, {
		method: 'POST',
		headers,
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, `Assistant unavailable: ${res.status}`)
	const data = (await res.json()) as AssistantReply
	return {
		reply: data.reply,
		segments: data.segments ?? [],
		provider_id: data.provider_id,
		provider_name: data.provider_name,
		model_id: data.model_id,
		using_user_model: data.using_user_model,
	}
}

export interface GoalScopeRes {
	/** Destination ids the model chose, validated against the server's own list. */
	destinations: string[]
	/** False when AI is off, failed, or chose nothing, use the deterministic match. */
	used_ai: boolean
	/**
	 * Why AI did not contribute, set only when used_ai is false. The server
	 * distinguishes "the provider failed" from "the model chose nothing", so the
	 * UI can say "suggestions unavailable" instead of silently showing an empty
	 * list for both.
	 */
	reason?: 'disabled' | 'no_candidates' | 'failed' | 'no_match'
}

/**
 * Ask the model to map a free-text goal to destinations. Never throws: a
 * failure is reported as used_ai=false, because the caller already has a
 * deterministic answer on screen and must not lose it to a provider outage.
 */
export async function getGoalScope(goal: string): Promise<GoalScopeRes> {
	const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() } satisfies Record<string, string>
	const res = await authedFetch(`${API_BASE}/api/ai/goal-scope`, {
		method: 'POST',
		headers,
		body: JSON.stringify({ goal }),
	})
	if (!res.ok) return { destinations: [], used_ai: false }
	return res.json() as Promise<GoalScopeRes>
}

export interface AdminContentConcept {
	id: string
	label: string
	domain: string
	subdomain: string
	grading_type: string
	prerequisites: string[]
	// The format the question will actually be served with, and whether it was
	// declared by the generator rather than derived from the grading type. The
	// concept record alone cannot answer this: grading_type names the grader.
	answer_hint: string
	answer_input_mode: 'numeric' | 'text'
	answer_overridden: boolean
}

export async function listAdminContent(
	q = '',
	opts: { overridden?: boolean } = {},
): Promise<{ concepts: AdminContentConcept[]; total: number }> {
	const params = new URLSearchParams()
	if (q.trim()) params.set('q', q.trim())
	if (opts.overridden) params.set('overridden', '1')
	const qs = params.toString() ? `?${params.toString()}` : ''
	const res = await authedFetch(`${API_BASE}/api/admin/content${qs}`, { cache: 'no-store' })
	if (!res.ok) await throwWithResponse(res, 'Could not load content')
	const data = (await res.json()) as { concepts?: AdminContentConcept[]; total?: number }
	return { concepts: data.concepts ?? [], total: data.total ?? 0 }
}

// The lab. Both routes are read-only: generate serves what the generator would
// produce for a concept, and grade runs the same pure GradeAnswer the report
// replay uses. `writes: false` in each response is the server stating that.
export interface LabQuestion {
	question: string
	// Absent for a structured proof item: its answer is the private key, so the
	// browser gets proof and proof_ref instead.
	answer?: string
	explanation: string
	answer_hint: string
	answer_input_mode: 'numeric' | 'text'
	proof?: ProofItem
	proof_ref?: string
}

export interface LabGenerateRes {
	concept_id: string
	concept_name: string
	grading_type: string
	answer_hint: string
	answer_input_mode: 'numeric' | 'text'
	difficulty: number
	questions: LabQuestion[]
	writes: boolean
}

export async function generateLabQuestions(
	conceptId: string,
	count = 3,
	difficulty = 0.5,
): Promise<LabGenerateRes> {
	const res = await authedFetch(`${API_BASE}/api/admin/lab/generate`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ concept_id: conceptId, count, difficulty }),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not generate questions')
	return (await res.json()) as LabGenerateRes
}

export async function gradeLabAnswer(
	conceptId: string,
	expected: string,
	answer: string,
	proofRef?: string,
): Promise<AdminGradeRes> {
	// A proof item has no expected answer the browser may hold, so it submits the
	// opaque reference instead and the server resolves the key against it.
	const body = proofRef
		? { concept_id: conceptId, proof_ref: proofRef, answer }
		: { concept_id: conceptId, expected, answer }
	const res = await authedFetch(`${API_BASE}/api/admin/lab/grade`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body),
	})
	if (!res.ok) await throwWithResponse(res, 'Could not grade the answer')
	const data = (await res.json()) as AdminGradeRes
	return data
}

// Learner reports read only what the server can substantiate. The response
// deliberately carries its limitations, so the page can state what it does not
// know instead of inferring a history from current totals.
export interface LearnerReportPeriod {
  days: number
  since?: string
  until: string
  label: string
}

export interface LearnerReportOverview {
  total: number
  mastered: number
  in_progress: number
  unlocked: number
  locked: number
  xp_lifetime: number
  xp_period: number
  activity_days: number
  questions: number
  correct: number
}

export interface LearnerDomainSummary {
  id: string
  conceptCount: number
  masteredCount: number
  unlockedCount: number
  inProgressCount: number
}

export interface LearnerReportGap {
  concept_id: string
  label: string
  state?: string
}

export interface LearnerMasteryRow {
  concept_id: string
  label: string
  domain: string
  state: string
  status: string
  decaying: boolean
  mastery_pct: number
  mastered_at?: string
  attempts: number
  streak: number
  last_attempted?: string
  next_review?: string
  placement_seeded: boolean
  provisional: boolean
  prerequisite_gaps: LearnerReportGap[] | null
  href: string
}

export interface LearnerAssessment {
  id: string
  type: string
  title: string
  status: string
  started_at?: string
  completed_at?: string
  questions: number
  correct: number
  accuracy?: number
  concepts: string[] | null
  findings: LearnerReportGap[] | null
  href?: string
  note?: string
}

export interface LearnerHistoryEvent {
  id: string
  kind: string
  at: string
  title: string
  concept_id?: string
  source?: string
  detail?: string
  href?: string
  correct?: boolean
  xp?: number
}

export interface LearnerReport {
  generated_at: string
  learner: Record<string, string>
  period: LearnerReportPeriod
  overview: LearnerReportOverview
  domains: LearnerDomainSummary[] | null
  mastery: LearnerMasteryRow[] | null
  assessments: LearnerAssessment[] | null
  activity: { date: string; questions: number; correct: number; concepts: string[] | null }[] | null
  history: LearnerHistoryEvent[] | null
  history_total: number
  limitations: string[] | null
}

export interface LearnerReportHistory {
  events: LearnerHistoryEvent[]
  total: number
  limit: number
  offset: number
}

export async function getLearnerReport(params: { days?: number; domain?: string } = {}): Promise<LearnerReport> {
  const qs = new URLSearchParams()
  if (params.days !== undefined) qs.set('days', String(params.days))
  if (params.domain) qs.set('domain', params.domain)
  const query = qs.toString()
  const res = await authedFetch(`${API_BASE}/api/learner/reports${query ? `?${query}` : ''}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) throw new Error(`Reports fetch failed: ${res.status}`)
  return res.json()
}

export async function getLearnerReportHistory(params: { limit?: number; offset?: number } = {}): Promise<LearnerReportHistory> {
  const qs = new URLSearchParams()
  if (params.limit !== undefined) qs.set('limit', String(params.limit))
  if (params.offset !== undefined) qs.set('offset', String(params.offset))
  const query = qs.toString()
  const res = await authedFetch(`${API_BASE}/api/learner/reports/history${query ? `?${query}` : ''}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) throw new Error(`Report history fetch failed: ${res.status}`)
  return res.json()
}

// Course Mapper (Mathua Plus). The server enforces the course_mapper
// entitlement on every route, including reads; these helpers only describe the
// wire shape and never attempt to bypass a 403.

export type CourseFieldStatus = 'explicit' | 'inferred' | 'missing'
export type CourseConfidence = 'high' | 'medium' | 'low' | 'unmatched'
export type CourseTopicStatus = 'suggested' | 'confirmed' | 'rejected' | 'unmatched'
export type CourseOrigin = 'outline' | 'schedule' | 'mentions' | 'empty'
export type CourseEmptyReason = 'no_text' | 'no_concepts'

export interface CourseCandidate {
  concept_id: string
  concept_label: string
  domain?: string
  mentions?: number
  evidence?: string
}

export interface CourseField {
  value: string
  status: CourseFieldStatus
  source?: string
}

export interface CourseAssessmentItem {
  name: string
  weight?: string
  date?: string
  status: CourseFieldStatus
  source?: string
}

export interface CourseScheduleItem {
  week?: string
  topic: string
  date?: string
  source?: string
}

export interface CourseMeta {
  institution: CourseField
  department: CourseField
  course_code: CourseField
  title: CourseField
  instructor?: CourseField
  description: CourseField
  semester: CourseField
  exam_date: CourseField
  objectives: CourseField[]
  assessment: CourseField[]
  assessment_items?: CourseAssessmentItem[]
  prerequisites?: CourseField[]
  textbooks: CourseField[]
  references: CourseField[]
  schedule?: CourseScheduleItem[]
  daily_minutes: number
}

export interface CourseDocument {
  id: string
  filename: string
  content_type: string
  size_bytes: number
  sha256: string
  page_count: number
  status: string
  error: string
  created_at: string
  updated_at: string
}

export interface CourseTopic {
  id: string
  original_name: string
  name: string
  source_location: string
  parent?: string
  level?: number
  concept_id?: string
  concept_label?: string
  kp_ordinals?: number[]
  confidence: CourseConfidence
  rationale: string
  status: CourseTopicStatus
  student_confirmed: boolean
  direct_prerequisites?: string[]
  transitive_prerequisites?: string[]
  supporting?: string[]
  mentions?: number
  evidence?: string
  suggested?: CourseCandidate[]
}

export interface CourseMap {
  id: string
  document_id: string
  meta: CourseMeta
  topics: CourseTopic[]
  status: string
  origin?: CourseOrigin
  empty_reason?: CourseEmptyReason
  daily_minutes?: number
  created_at: string
  updated_at: string
  confirmed_at?: string
  warnings?: string[]
  diagnostics?: string[]
  needs_ocr?: boolean
}

export interface CourseMapSummary {
  id: string
  document_id: string
  status: string
  origin?: CourseOrigin
  empty_reason?: CourseEmptyReason
  title?: string
  course_code?: string
  institution?: string
  exam_date?: string
  topic_count?: number
  mapped_count?: number
  unplaced_count?: number
  needs_check_count?: number
  concept_count?: number
  mastered_count?: number
  due_reviews?: number
  daily_minutes: number
  created_at: string
  updated_at: string
  confirmed_at?: string
}

export interface CourseMapperList {
  documents: CourseDocument[]
  limits?: { max_bytes: number; max_pages: number }
  maps: CourseMapSummary[]
}

export type CoursePlanKind = 'learn' | 'practice' | 'review'

export interface CoursePlanItem {
  id: string
  plan_id: string
  concept_id: string
  topic_id?: string
  title: string
  kind: CoursePlanKind
  prerequisite_status: string
  mastery_status: string
  minutes: number
  target_date?: string
  position: number
  part?: number
  parts?: number
  unscheduled_reason?: string
  completed_at?: string
  href: string
}

export interface CoursePlanSummary {
  total_items: number
  completed_items: number
  learn_items: number
  practice_items: number
  review_items: number
  blocked_items: number
  unscheduled_items?: number
  in_progress_items?: number
  estimated_minutes: number
}

export type CoursePlanFeasibilityStatus = 'feasible' | 'feasible_with_warnings' | 'infeasible' | 'no_deadline'

export interface CoursePlanFeasibility {
  status: CoursePlanFeasibilityStatus
  reason: string
  available_study_days: number
  capacity_minutes: number
  required_minutes: number
  scheduled_minutes: number
  unscheduled_minutes: number
  warnings?: string[]
}

export interface CoursePlan {
  id: string
  map_id: string
  revision: number
  exam_date?: string
  daily_minutes: number
  items: CoursePlanItem[]
  summary: CoursePlanSummary
  feasibility?: CoursePlanFeasibility
  idempotency_key?: string
  created_at: string
  updated_at: string
}

export interface CourseDiagnosticSummary {
  completed_at?: string
  report?: unknown
}

export interface CourseReadiness {
  level: string
  coverage_percent: number
  mastery_percent: number
  retention_percent: number
  unmatched_topics: number
  evidence: string
  evidence_sufficient: boolean
}

export interface CourseDashboard {
  map: CourseMap
  plan?: CoursePlan
  readiness: CourseReadiness
  unmatched: CourseTopic[]
  weak_prerequisites: Array<{ id: string; label: string; status: string }>
  due_reviews: number
  diagnostic?: CourseDiagnosticSummary
}

export async function listCourseMapper(): Promise<CourseMapperList> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load Course Mapper')
  return res.json()
}

export async function uploadCourseDocument(file: File): Promise<{ document: CourseDocument; map: CourseMap }> {
  const form = new FormData()
  form.append('document', file)
  const res = await authedFetch(`${API_BASE}/api/course-mapper/documents`, {
    method: 'POST',
    body: form,
    timeoutMs: 60000,
  })
  if (!res.ok) await throwWithResponse(res, 'Could not upload the course document')
  return res.json()
}

export async function importCourseDocumentFromUrl(url: string): Promise<{ document: CourseDocument; map: CourseMap }> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/documents/from-url`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ url }),
    timeoutMs: 60000,
  })
  if (!res.ok) await throwWithResponse(res, 'Could not import the linked course document')
  return res.json()
}

export interface PersonalAccessToken {
  id: string
  name: string
  prefix: string
  scopes: string
  created_at: string
  last_used_at?: string
  expires_at?: string
}

export function getMcpEndpointUrl(): string {
  const base = API_BASE || (typeof window !== 'undefined' ? window.location.origin : 'https://mathua.com')
  return `${base.replace(/\/$/, '')}/api/mcp`
}

export async function listPersonalTokens(): Promise<PersonalAccessToken[]> {
  const res = await authedFetch(`${API_BASE}/api/tokens`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load access tokens')
  const data = (await res.json()) as { tokens?: PersonalAccessToken[] }
  return Array.isArray(data.tokens) ? data.tokens : []
}

export async function createPersonalToken(input: {
  name: string
  expires_in_days?: number
}): Promise<{ token: string; record: PersonalAccessToken }> {
  const res = await authedFetch(`${API_BASE}/api/tokens`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not create access token')
  return res.json()
}

export async function revokePersonalToken(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/tokens/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    headers: { ...getAuthHeaders() },
  })
  if (!res.ok) await throwWithResponse(res, 'Could not revoke access token')
}

export async function getCourseDocument(id: string): Promise<{ document: CourseDocument; map?: CourseMap }> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/documents/${encodeURIComponent(id)}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load the course document')
  return res.json()
}

export async function deleteCourseDocument(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/documents/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not delete the course document')
}

export async function retryCourseDocument(id: string): Promise<{ document: CourseDocument; map: CourseMap }> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/documents/${encodeURIComponent(id)}/retry`, {
    method: 'POST',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not retry the extraction')
  return res.json()
}

export async function getCourseMap(id: string): Promise<CourseMap> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(id)}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load the course map')
  return res.json()
}

export async function updateCourseMap(
  id: string,
  patch: { meta?: CourseMeta; daily_minutes?: number; topics: CourseTopic[] },
): Promise<CourseMap> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(patch),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not save the course map')
  return res.json()
}

export async function confirmCourseMap(id: string): Promise<CourseMap> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(id)}/confirm`, {
    method: 'POST',
    headers: { ...getAuthHeaders() },
  })
  if (!res.ok) await throwWithResponse(res, 'Could not confirm the course map')
  return res.json()
}

export interface CourseSuggestion {
  concept_id: string
  concept_label: string
  reason: string
}

export interface CourseSuggestionResponse {
  suggestions: CourseSuggestion[]
  used_ai: boolean
  reason?: 'disabled' | 'no_candidates' | 'failed' | 'no_match' | 'already_placed' | 'remove_noise' | 'out_of_curriculum'
  disposition?: 'match' | 'remove_noise' | 'out_of_curriculum'
  disposition_reason?: string
}

export async function suggestCourseTopic(mapId: string, topicId: string): Promise<CourseSuggestionResponse> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/suggest`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ topic_id: topicId }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not ask for a match suggestion')
  return res.json()
}

export interface CourseResolveUnplacedResponse {
  map: CourseMap
  used_ai: boolean
  resolved_count: number
  attempted_count: number
  provider?: string
  model?: string
  reason?: string
}

export async function resolveCourseMapUnplaced(mapId: string): Promise<CourseResolveUnplacedResponse> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/resolve-unplaced`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({}),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not resolve unplaced topics with AI')
  return res.json()
}

export interface CourseAuditAIResponse {
  map: CourseMap
  used_ai: boolean
  provider?: string
  model?: string
  attempted_count: number
  removed_count: number
  mapped_count: number
  split_count: number
  split_created_count: number
  out_of_curriculum_count: number
  units_assigned_count?: number
  meta_updated?: boolean
  kept_count: number
  reason?: string
}

export async function auditCourseMapWithAI(
  mapId: string,
  onlyUnplaced = false,
): Promise<CourseAuditAIResponse> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/audit-ai`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ only_unplaced: onlyUnplaced }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not audit syllabus with AI')
  return res.json()
}

export interface CourseReanalyzeResponse {
  map: CourseMap
  used_ai: boolean
  provider?: string
  model?: string
  preserved_count: number
  topic_count: number
  mapped_count?: number
  reason?: string
}

export async function reanalyzeCourseMap(
  mapId: string,
  preserveConfirmed = true,
): Promise<CourseReanalyzeResponse> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/reanalyze`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ preserve_confirmed: preserveConfirmed }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not re-analyze syllabus with AI')
  return res.json()
}

export async function acceptCourseTopicSuggestion(
  mapId: string,
  topicId: string,
  conceptId: string,
): Promise<CourseMap> {
  const res = await authedFetch(
    `${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/topics/${encodeURIComponent(topicId)}/suggestion`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify({ concept_id: conceptId }),
    },
  )
  if (!res.ok) await throwWithResponse(res, 'Could not apply the suggested concept')
  return res.json()
}

export async function addCourseMapTopic(
  mapId: string,
  topic: Partial<CourseTopic> & { name: string },
): Promise<CourseMap> {
  const res = await authedFetch(
    `${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/topics`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify(topic),
    },
  )
  if (!res.ok) await throwWithResponse(res, 'Could not add the topic')
  return res.json()
}

export async function startCourseMapperDiagnostic(mapId: string): Promise<GoalDiagStartRes & { map_id: string }> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/diagnostic`, {
    method: 'POST',
    headers: { ...getAuthHeaders() },
  })
  if (!res.ok) await throwWithResponse(res, 'Could not start the course diagnostic')
  return res.json()
}

export async function buildCourseMapperPlan(
  mapId: string,
  opts: { daily_minutes?: number; exam_date?: string; session_id?: string; reason?: string; idempotency_key?: string; today?: string } = {},
): Promise<CoursePlan> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/plan`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(opts),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not build the study plan')
  return res.json()
}

export async function getCourseMapperPlan(mapId: string, today?: string): Promise<CoursePlan> {
  const q = today ? `?today=${encodeURIComponent(today)}` : ''
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/plan${q}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load the study plan')
  return res.json()
}

export async function getCourseMapperDashboard(mapId: string, today?: string): Promise<CourseDashboard> {
  const qs = today ? `?today=${encodeURIComponent(today)}` : ''
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/dashboard${qs}`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load the course dashboard')
  return res.json()
}

export async function getCourseMapperRevisions(mapId: string): Promise<{ revisions: Array<{ id: string; plan_id: string; revision: number; reason: string; created_at: string }> }> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/maps/${encodeURIComponent(mapId)}/revisions`, {
    headers: { ...getAuthHeaders() },
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not load plan revisions')
  return res.json()
}

export interface AdminContributor {
  id: string
  github_id: string
  github_username: string
  email: string
  student_id: string
  status: 'approved' | 'revoked'
  approved_at?: string
  approved_by: string
  approval_source: string
  approval_reason: string
  revoked_at?: string
  revoked_by: string
  revocation_reason: string
  created_at?: string
  updated_at?: string
}

export interface AdminContributorAudit {
  id: number
  contributor_id: string
  action: string
  actor: string
  reason: string
  detail: string
  created_at?: string
}

export async function listAdminContributors(query = '', status = ''): Promise<{ contributors: AdminContributor[]; total: number }> {
  const params = new URLSearchParams()
  if (query) params.set('q', query)
  if (status) params.set('status', status)
  const res = await authedFetch(`${API_BASE}/api/admin/contributors?${params.toString()}`)
  if (!res.ok) await throwWithResponse(res, 'Could not load contributors')
  return (await res.json()) as { contributors: AdminContributor[]; total: number }
}

export async function approveAdminContributor(input: {
  github_id?: string
  github_username?: string
  email?: string
  student_id?: string
  reason: string
}): Promise<AdminContributor> {
  const res = await authedFetch(`${API_BASE}/api/admin/contributors`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not approve contributor')
  const data = (await res.json()) as { contributor: AdminContributor }
  return data.contributor
}

export async function revokeAdminContributor(id: string, reason: string): Promise<AdminContributor> {
  const res = await authedFetch(`${API_BASE}/api/admin/contributors/${id}/revoke`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ reason }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not revoke contributor')
  const data = (await res.json()) as { contributor: AdminContributor }
  return data.contributor
}

export async function restoreAdminContributor(id: string, reason: string): Promise<AdminContributor> {
  const res = await authedFetch(`${API_BASE}/api/admin/contributors/${id}/restore`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ reason }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not restore contributor')
  const data = (await res.json()) as { contributor: AdminContributor }
  return data.contributor
}

export async function getAdminContributorAudit(id: string): Promise<AdminContributorAudit[]> {
  const res = await authedFetch(`${API_BASE}/api/admin/contributors/${id}/audit`)
  if (!res.ok) await throwWithResponse(res, 'Could not load contributor audit')
  const data = (await res.json()) as { audit?: AdminContributorAudit[] }
  return data.audit ?? []
}

export interface ByokProviderSpec {
  name: string
  label: string
  default_model: string
  placeholder: string
}

export interface ByokKeyMetadata {
  provider: string
  label: string
  key_hint: string
  model: string
  updated_at?: string
}

export interface ByokListResponse {
  enabled: boolean
  providers: ByokProviderSpec[]
  keys: ByokKeyMetadata[]
}

export async function listByokKeys(): Promise<ByokListResponse> {
  const res = await authedFetch(`${API_BASE}/api/byok`)
  if (!res.ok) await throwWithResponse(res, 'Could not load saved API keys')
  const data = (await res.json()) as Partial<ByokListResponse>
  return {
    enabled: Boolean(data.enabled),
    providers: Array.isArray(data.providers) ? data.providers : [],
    keys: Array.isArray(data.keys) ? data.keys : [],
  }
}

export async function saveByokKey(provider: string, apiKey: string, model?: string): Promise<ByokKeyMetadata> {
  const res = await authedFetch(`${API_BASE}/api/byok/${encodeURIComponent(provider)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ api_key: apiKey, model: model?.trim() || '' }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not save API key')
  return (await res.json()) as ByokKeyMetadata
}

export async function deleteByokKey(provider: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/byok/${encodeURIComponent(provider)}`, {
    method: 'DELETE',
  })
  if (!res.ok && res.status !== 204) await throwWithResponse(res, 'Could not remove API key')
}

export async function importCourseMapFromLMS(input: {
  provider: string
  account?: string
  courseID: string
  courseName?: string
  courseSection?: string
}): Promise<{ mapId: string; created: boolean; filename: string }> {
  const res = await authedFetch(`${API_BASE}/api/course-mapper/import-course`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      provider: input.provider,
      account: input.account || '',
      course_id: input.courseID,
      course_name: input.courseName || '',
      course_section: input.courseSection || '',
    }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not import class syllabus')
  const data = (await res.json()) as {
    map?: { id?: string }
    document?: { filename?: string }
  }
  return {
    mapId: data.map?.id ?? '',
    created: true,
    filename: data.document?.filename || input.courseName || 'Imported class',
  }
}

export interface McpOAuthClientInfo {
  client_id: string
  client_name: string
  redirect_uri: string
  scopes: string[]
}

export async function inspectMcpOAuthClient(clientID: string, redirectURI: string): Promise<McpOAuthClientInfo> {
  const params = new URLSearchParams({ client_id: clientID, redirect_uri: redirectURI })
  const res = await fetch(`${API_BASE}/api/mcp/oauth/client?${params.toString()}`)
  if (!res.ok) await throwWithResponse(res, 'Could not verify the requesting app')
  return (await res.json()) as McpOAuthClientInfo
}

export async function decideMcpOAuthAuthorization(input: {
  client_id: string
  redirect_uri: string
  state: string
  code_challenge: string
  code_challenge_method: string
  scope: string
  resource?: string
  approve: boolean
}): Promise<{ redirect_url: string }> {
  const res = await authedFetch(`${API_BASE}/api/mcp/oauth/authorize`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not complete authorization')
  return (await res.json()) as { redirect_url: string }
}

// ---------------------------------------------------------------------------
// Global AI Provider Ecosystem
// ---------------------------------------------------------------------------

export interface AIRegionEndpoint {
  id: string
  label: string
  base_url: string
  note?: string
}

export interface AIModelMetadata {
  provider: string
  model_id: string
  display_name: string
  underlying_provider?: string
  context_window: number
  max_output_tokens: number
  input_modalities: string[]
  output_modalities: string[]
  supports_tools: boolean
  supports_structured_output: boolean
  supports_streaming: boolean
  supports_reasoning: boolean
  supports_vision: boolean
  supports_files: boolean
  availability_status: string
  pricing_input_per_1m?: number
  pricing_output_per_1m?: number
  currency?: string
  region_restrictions?: string[]
  verified_at: string
  source: string
}

export interface AIProviderManifest {
  id: string
  name: string
  priority: number
  category: 'direct' | 'aggregator' | 'inference' | 'local' | string
  connection_types: string[]
  default_connection_type: string
  wire_format: string
  regions: AIRegionEndpoint[]
  default_model: string
  key_placeholder: string
  requires_api_key: boolean
  supports_custom_base_url: boolean
  supports_browser_local: boolean
  supports_discovery: boolean
  discovery_path?: string
  docs_url: string
  billing_note: string
  privacy_note: string
  region_notes: string
  curated_models: AIModelMetadata[]
}

export interface AITaskSpec {
  key: string
  label: string
  description: string
  requires_structured_json: boolean
}

export interface AIProviderRegistryResponse {
  providers: AIProviderManifest[]
  tasks: AITaskSpec[]
  allow_local_endpoints: boolean
  verified_at: string
}

export interface AIConnectionView {
  id: string
  provider_id: string
  provider_name: string
  category: string
  label: string
  connection_type: string
  region: string
  base_url?: string
  api_format: string
  execution_mode: 'server' | 'browser_local' | string
  default_model: string
  key_hint: string
  spending_limit_usd: number
  billing_note: string
  privacy_note: string
  last_test_status?: string
  last_test_error?: string
  last_tested_at?: string
  updated_at: string
}

export interface AITaskRouteOverride {
  connection_id: string
  model?: string
}

export interface AIRoutingView {
  default_connection_id: string
  default_model: string
  task_routes: Record<string, AITaskRouteOverride>
  explicit_fallback_enabled: boolean
  fallback_connection_ids: string[]
  fallback_consent_at?: string
  data_disclosure_ack_at?: string
}

export interface AIUsageSummary {
  connection_id: string
  provider_id: string
  requests: number
  prompt_tokens: number
  output_tokens: number
  estimated_cost_usd: number
}

export interface AIUsageEvent {
  id: number
  connection_id: string
  provider_id: string
  underlying_provider?: string
  model_id: string
  task_key: string
  prompt_tokens: number
  output_tokens: number
  estimated_cost_usd: number
  currency: string
  status: string
  latency_ms: number
  created_at: string
}

export interface AIConnectionsListResponse {
  enabled: boolean
  connections: AIConnectionView[]
  routing: AIRoutingView
  usage: AIUsageSummary[]
}

export interface AIConnectionTestResult {
  ok: boolean
  latency_ms?: number
  model_count?: number
  message?: string
  error?: string
}

export interface AIDiscoveryResult {
  provider_id: string
  source: string
  verified_at: string
  models: AIModelMetadata[]
  error?: string
}

export interface AIUsageResponse {
  month_start: string
  summary: AIUsageSummary[]
  events: AIUsageEvent[]
}

export function aiConnectionTypeLabel(connectionType: string, executionMode?: string): string {
  if (executionMode === 'browser_local') return 'Browser-local'
  switch (connectionType) {
    case 'aggregator_key':
      return 'Aggregator API key'
    case 'local_endpoint':
      return 'Self-hosted / Local'
    case 'oauth_delegated':
      return 'Delegated OAuth'
    case 'org_project':
      return 'Org / Project key'
    case 'subscription_linked':
      return 'Subscription-linked'
    default:
      return 'Direct API key'
  }
}

export function aiConnectionShortBadge(category: string, connectionType: string, executionMode?: string): string {
  if (executionMode === 'browser_local') return 'Local'
  if (category === 'aggregator' || connectionType === 'aggregator_key') return 'Aggregator'
  if (category === 'local' || connectionType === 'local_endpoint') return 'Self-hosted'
  if (category === 'inference') return 'Inference'
  return 'Direct'
}

export async function getAIProviderRegistry(): Promise<AIProviderRegistryResponse> {
  const res = await fetch(`${API_BASE}/api/ai/providers`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load AI provider catalogue')
  const data = (await res.json()) as Partial<AIProviderRegistryResponse>
  return {
    providers: Array.isArray(data.providers) ? data.providers : [],
    tasks: Array.isArray(data.tasks) ? data.tasks : [],
    allow_local_endpoints: Boolean(data.allow_local_endpoints),
    verified_at: data.verified_at || '',
  }
}

export async function listAIConnections(): Promise<AIConnectionsListResponse> {
  const res = await authedFetch(`${API_BASE}/api/ai/connections`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load AI connections')
  const data = (await res.json()) as Partial<AIConnectionsListResponse>
  return {
    enabled: Boolean(data.enabled),
    connections: Array.isArray(data.connections) ? data.connections : [],
    routing: data.routing ?? {
      default_connection_id: '',
      default_model: '',
      task_routes: {},
      explicit_fallback_enabled: false,
      fallback_connection_ids: [],
    },
    usage: Array.isArray(data.usage) ? data.usage : [],
  }
}

export async function createAIConnection(input: {
  provider_id: string
  label?: string
  connection_type?: string
  region?: string
  base_url?: string
  api_format?: string
  execution_mode?: 'server' | 'browser_local'
  api_key?: string
  default_model?: string
  spending_limit_usd?: number
  set_as_default?: boolean
}): Promise<AIConnectionView> {
  const res = await authedFetch(`${API_BASE}/api/ai/connections`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not save AI connection')
  return (await res.json()) as AIConnectionView
}

export async function updateAIConnection(
  id: string,
  input: {
    label?: string
    region?: string
    base_url?: string
    api_key?: string
    default_model?: string
    spending_limit_usd?: number
  },
): Promise<AIConnectionView> {
  const res = await authedFetch(`${API_BASE}/api/ai/connections/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not update AI connection')
  return (await res.json()) as AIConnectionView
}

export async function deleteAIConnection(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/ai/connections/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  })
  if (!res.ok && res.status !== 204) await throwWithResponse(res, 'Could not remove AI connection')
}

export async function testAIConnection(id: string): Promise<AIConnectionTestResult> {
  const res = await authedFetch(`${API_BASE}/api/ai/connections/${encodeURIComponent(id)}/test`, {
    method: 'POST',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not test AI connection')
  return (await res.json()) as AIConnectionTestResult
}

export async function discoverAIConnectionModels(id: string): Promise<AIDiscoveryResult> {
  const res = await authedFetch(`${API_BASE}/api/ai/connections/${encodeURIComponent(id)}/models`, {
    cache: 'no-store',
  })
  if (!res.ok) await throwWithResponse(res, 'Could not discover models')
  const data = (await res.json()) as Partial<AIDiscoveryResult>
  return {
    provider_id: data.provider_id || '',
    source: data.source || 'curated_fallback',
    verified_at: data.verified_at || '',
    models: Array.isArray(data.models) ? data.models : [],
    error: data.error,
  }
}

export async function updateAIRouting(input: {
  default_connection_id: string
  default_model?: string
  task_routes?: Record<string, AITaskRouteOverride>
  explicit_fallback_enabled: boolean
  fallback_connection_ids: string[]
  ack_fallback_consent?: boolean
  ack_data_disclosure?: boolean
}): Promise<AIRoutingView> {
  const res = await authedFetch(`${API_BASE}/api/ai/routing`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not update routing preferences')
  return (await res.json()) as AIRoutingView
}

export async function getAIUsage(): Promise<AIUsageResponse> {
  const res = await authedFetch(`${API_BASE}/api/ai/usage`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load AI usage')
  const data = (await res.json()) as Partial<AIUsageResponse>
  return {
    month_start: data.month_start || '',
    summary: Array.isArray(data.summary) ? data.summary : [],
    events: Array.isArray(data.events) ? data.events : [],
  }
}

const DirectThreadSchema = z.object({
  id: z.string(),
  student_id: z.string(),
  student_name: z.string().optional(),
  student_username: z.string().optional(),
  student_email: z.string().optional(),
  subject: z.string(),
  status: z.enum(['open', 'closed']),
  admin_unread: z.number(),
  student_unread: z.number(),
  last_message_at: z.string(),
  last_sender_role: z.string(),
  last_preview: z.string(),
  message_count: z.number(),
  created_at: z.string(),
  updated_at: z.string(),
})

const DirectMessageSchema = z.object({
  id: z.string(),
  thread_id: z.string(),
  sender_role: z.enum(['admin', 'student']),
  sender_name: z.string(),
  body: z.string(),
  created_at: z.string(),
})

export type DirectThread = z.infer<typeof DirectThreadSchema>
export type DirectMessage = z.infer<typeof DirectMessageSchema>

export async function listAdminMessages(opts: {
  status?: 'open' | 'closed' | 'all'
  studentId?: string
  q?: string
  limit?: number
  offset?: number
} = {}): Promise<{ threads: DirectThread[]; total: number; unread_threads: number }> {
  const params = new URLSearchParams()
  if (opts.status && opts.status !== 'all') params.set('status', opts.status)
  if (opts.studentId) params.set('student_id', opts.studentId)
  if (opts.q?.trim()) params.set('q', opts.q.trim())
  if (opts.limit) params.set('limit', String(opts.limit))
  if (opts.offset) params.set('offset', String(opts.offset))
  const qs = params.toString()
  const res = await authedFetch(`${API_BASE}/api/admin/messages${qs ? `?${qs}` : ''}`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load messages')
  const data = (await res.json()) as { threads?: unknown; total?: unknown; unread_threads?: unknown }
  return {
    threads: validateResponse(z.array(DirectThreadSchema), data.threads ?? [], 'adminDirectThreads'),
    total: typeof data.total === 'number' ? data.total : 0,
    unread_threads: typeof data.unread_threads === 'number' ? data.unread_threads : 0,
  }
}

export async function createAdminMessage(input: {
  student_id: string
  subject: string
  body: string
  send_email?: boolean
}): Promise<{ thread: DirectThread; messages: DirectMessage[] }> {
  const res = await authedFetch(`${API_BASE}/api/admin/messages`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not send message')
  const data = (await res.json()) as { thread?: unknown; messages?: unknown }
  return {
    thread: validateResponse(DirectThreadSchema, data.thread, 'adminDirectThreadCreate'),
    messages: validateResponse(z.array(DirectMessageSchema), data.messages ?? [], 'adminDirectMessagesCreate'),
  }
}

export async function getAdminMessageThread(threadId: string): Promise<{ thread: DirectThread; messages: DirectMessage[] }> {
  const res = await authedFetch(`${API_BASE}/api/admin/messages/${encodeURIComponent(threadId)}`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load conversation')
  const data = (await res.json()) as { thread?: unknown; messages?: unknown }
  return {
    thread: validateResponse(DirectThreadSchema, data.thread, 'adminDirectThread'),
    messages: validateResponse(z.array(DirectMessageSchema), data.messages ?? [], 'adminDirectMessages'),
  }
}

export async function replyAdminMessageThread(
  threadId: string,
  body: string,
  sendEmail = false,
): Promise<{ thread: DirectThread; messages: DirectMessage[] }> {
  const res = await authedFetch(`${API_BASE}/api/admin/messages/${encodeURIComponent(threadId)}/reply`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ body, send_email: sendEmail }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not send reply')
  const data = (await res.json()) as { thread?: unknown; messages?: unknown }
  return {
    thread: validateResponse(DirectThreadSchema, data.thread, 'adminDirectThreadReply'),
    messages: validateResponse(z.array(DirectMessageSchema), data.messages ?? [], 'adminDirectMessagesReply'),
  }
}

export async function setAdminMessageThreadStatus(
  threadId: string,
  status: 'open' | 'closed',
): Promise<{ thread: DirectThread }> {
  const res = await authedFetch(`${API_BASE}/api/admin/messages/${encodeURIComponent(threadId)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ status }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not update conversation status')
  const data = (await res.json()) as { thread?: unknown }
  return {
    thread: validateResponse(DirectThreadSchema, data.thread, 'adminDirectThreadStatus'),
  }
}

export async function listMyMessages(): Promise<{ threads: DirectThread[]; unread: number }> {
  const res = await authedFetch(`${API_BASE}/api/messages`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load messages')
  const data = (await res.json()) as { threads?: unknown; unread?: unknown }
  return {
    threads: validateResponse(z.array(DirectThreadSchema), data.threads ?? [], 'learnerDirectThreads'),
    unread: typeof data.unread === 'number' ? data.unread : 0,
  }
}

export async function getMyMessageThread(threadId: string): Promise<{ thread: DirectThread; messages: DirectMessage[] }> {
  const res = await authedFetch(`${API_BASE}/api/messages/${encodeURIComponent(threadId)}`, { cache: 'no-store' })
  if (!res.ok) await throwWithResponse(res, 'Could not load conversation')
  const data = (await res.json()) as { thread?: unknown; messages?: unknown }
  return {
    thread: validateResponse(DirectThreadSchema, data.thread, 'learnerDirectThread'),
    messages: validateResponse(z.array(DirectMessageSchema), data.messages ?? [], 'learnerDirectMessages'),
  }
}

export async function replyMyMessageThread(
  threadId: string,
  body: string,
): Promise<{ thread: DirectThread; messages: DirectMessage[] }> {
  const res = await authedFetch(`${API_BASE}/api/messages/${encodeURIComponent(threadId)}/reply`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ body }),
  })
  if (!res.ok) await throwWithResponse(res, 'Could not send reply')
  const data = (await res.json()) as { thread?: unknown; messages?: unknown }
  return {
    thread: validateResponse(DirectThreadSchema, data.thread, 'learnerDirectThreadReply'),
    messages: validateResponse(z.array(DirectMessageSchema), data.messages ?? [], 'learnerDirectMessagesReply'),
  }
}
