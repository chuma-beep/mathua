import docsGenerated from '../content/docs.generated.json'
import type { TocItem } from '../components/TableOfContents'

export interface DocsNavItem {
  href: string
  slug?: string
  title: string
  description: string
  keywords?: string[]
}

export interface DocsNavGroup {
  id: string
  label: string
  items: DocsNavItem[]
}

export interface DocsRelatedLink {
  href: string
  title: string
  description: string
}

export const CONNECTIONS_HEADINGS: TocItem[] = [
  { id: 'remote-mcp', text: 'Web AI connectors (OAuth 2.1)' },
  { id: 'local-mcp', text: 'Desktop, IDE and CLI AI tools' },
  { id: 'google-drive-onedrive', text: 'Google Drive and OneDrive' },
  { id: 'classroom-canvas', text: 'Google Classroom and Canvas' },
  { id: 'byok', text: 'Bring your own AI key' },
  { id: 'no-account', text: 'Links, paste and study brief' },
  { id: 'mcp-tools', text: 'What MCP clients can read' },
  { id: 'privacy', text: 'Privacy and revocation' },
]

export const DOCS_NAV_GROUPS: DocsNavGroup[] = [
  {
    id: 'overview',
    label: 'Start',
    items: [
      {
        href: '/docs',
        title: 'Overview',
        description: 'Documentation map, learner guides and contributor quickstart.',
        keywords: ['home', 'index', 'start', 'quickstart', 'documentation'],
      },
    ],
  },
  {
    id: 'guides',
    label: 'Guides',
    items: [
      {
        href: '/docs/math-input',
        slug: 'math-input',
        title: 'Math input',
        description: 'MathLive, MathJSON, plain-text shortcuts and the mobile keypad.',
        keywords: ['keyboard', 'latex', 'mathlive', 'sympy', 'fractions', 'mobile', 'keypad'],
      },
      {
        href: '/docs/connections',
        title: 'Connections',
        description: 'Connect global MCP AI clients, 30 AI providers, local runtimes, Google Drive, OneDrive, Classroom and Canvas.',
        keywords: [
          'mcp',
          'oauth',
          'rfc 8707',
          'rfc 7009',
          'gemini',
          'gemini cli',
          'claude',
          'claude code',
          'chatgpt',
          'mistral',
          'le chat',
          'manus',
          'qwen',
          'qwen code',
          'tongyi lingma',
          'kimi',
          'kimi code',
          'trae',
          'cherry studio',
          'opencode',
          'goose',
          'continue',
          'cursor',
          'windsurf',
          'vscode',
          'copilot',
          'cline',
          'roo code',
          'zed',
          'perplexity',
          'notebooklm',
          'google drive',
          'picker',
          'onedrive',
          'classroom',
          'canvas',
          'byok',
          'openai',
          'anthropic',
          'openrouter',
          'litellm',
          'ollama',
          'vllm',
          'lm studio',
          'sglang',
          'deepseek',
          'glm',
          'z.ai',
          'minimax',
          'ernie',
          'qianfan',
          'tencent',
          'nvidia nim',
          'groq',
          'together',
          'fireworks',
          'cerebras',
          'xai',
          'grok',
          'token',
          'study brief',
        ],
      },
    ],
  },
  {
    id: 'system',
    label: 'System and Design',
    items: [
      {
        href: '/docs/architecture',
        slug: 'architecture',
        title: 'Architecture',
        description: 'The five-layer stack, API, core engine, grading, storage and adaptive diagnostic.',
        keywords: ['stack', 'layers', 'go', 'next.js', 'sqlite', 'postgres', 'dag'],
      },
      {
        href: '/docs/system-design',
        slug: 'system-design',
        title: 'System design',
        description: 'Database schema, FSRS-6 scheduler, grading, API surface and trade-offs.',
        keywords: ['database', 'schema', 'fsrs', 'grading', 'sympy', 'api', 'security', 'caching'],
      },
      {
        href: '/docs/efficacy',
        slug: 'efficacy',
        title: 'Efficacy',
        description: 'How Mathua measures learning and the honest limits of those measurements.',
        keywords: ['research', 'pedagogy', 'retention', 'evidence', 'measurement'],
      },
    ],
  },
  {
    id: 'operations',
    label: 'Operations and Contributing',
    items: [
      {
        href: '/docs/administration',
        slug: 'administration',
        title: 'Administration',
        description: 'Roles, permissions, staff invitations, last-owner invariant and the audit trail.',
        keywords: ['roles', 'rbac', 'admin', 'owner', 'audit', 'invitations', 'moderation'],
      },
      {
        href: '/docs/contributing',
        title: 'Contributing',
        description: 'Add a concept, write a generator and pass the validator.',
        keywords: ['pr', 'concept', 'generator', 'validator', 'tests', 'open source', 'pull request'],
      },
    ],
  },
]

export const DOCS_RELATED_LINKS: DocsRelatedLink[] = [
  { href: '/how-it-works', title: 'How it works', description: 'Mastery, FSRS-6 reviews and the daily study loop.' },
  { href: '/course-mapper/help', title: 'Course workspace help', description: 'Syllabi, course graphs, diagnostics and study plans.' },
  { href: '/licenses', title: 'Licenses', description: 'Open-source and textbook content licenses.' },
]

export const DOCS_FLAT_ORDER: (DocsNavItem & { groupLabel: string })[] = DOCS_NAV_GROUPS.flatMap((group) =>
  group.items.map((item) => ({ ...item, groupLabel: group.label })),
)

export function getDocNavMeta(pathname: string) {
  const clean = pathname.replace(/\/+$/, '') || '/docs'
  const idx = DOCS_FLAT_ORDER.findIndex((item) => item.href === clean)
  if (idx < 0) {
    return { current: null, prev: null, next: null }
  }
  return {
    current: DOCS_FLAT_ORDER[idx],
    prev: idx > 0 ? DOCS_FLAT_ORDER[idx - 1] : null,
    next: idx < DOCS_FLAT_ORDER.length - 1 ? DOCS_FLAT_ORDER[idx + 1] : null,
  }
}

export interface DocsSearchResult {
  href: string
  docTitle: string
  sectionTitle?: string
  groupLabel: string
  snippet: string
}

interface SearchRecord {
  href: string
  docTitle: string
  sectionTitle?: string
  groupLabel: string
  keywords: string
  body: string
  bodyLower: string
  titleLower: string
  sectionLower: string
}

type GeneratedDocEntry = {
  title: string
  description: string
  body: string
  headings: { id: string; text: string; level: number }[]
}

function stripMarkdown(md: string): string {
  return md
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/`([^`]+)`/g, '$1')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/^#{1,6}\s+/gm, '')
    .replace(/[*_~>|]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

const CONNECTIONS_SEARCH_SECTIONS: { id: string; title: string; body: string; keywords: string }[] = [
  {
    id: 'remote-mcp',
    title: 'Web AI connectors (OAuth 2.1)',
    keywords: 'mcp oauth 2.1 remote web connector claude web chatgpt mistral le chat manus rfc 8707 rfc 7009 approve discovery',
    body: 'Connect any web AI client that supports MCP OAuth 2.1 automatic discovery (including ChatGPT, Claude, Mistral Le Chat and Manus) using https://mathua.com/api/mcp and read-only read:study scope.',
  },
  {
    id: 'local-mcp',
    title: 'Desktop, IDE and CLI AI tools',
    keywords: 'mcp pat personal access token mth_pat gemini cli claude code vscode copilot cursor windsurf opencode cline roo code continue goose qwen code tongyi lingma kimi code trae cherry studio deepseek glm minimax streamable http',
    body: 'Create a scoped personal access token in Settings and copy the client-specific config for Claude Code, Gemini CLI, VS Code Copilot, Cursor, Windsurf, OpenCode, Cline, Roo Code, Continue, Goose, Qwen Code, Tongyi Lingma, Kimi Code CLI, Trae or Cherry Studio.',
  },
  {
    id: 'google-drive-onedrive',
    title: 'Google Drive and OneDrive',
    keywords: 'google drive picker drive.file onedrive pdf docx google docs export cloud files',
    body: 'Connect Google Drive or OneDrive in Connected apps or Course Mapper Cloud / Library. Use Google Picker under narrow drive.file scope to import PDF, Word or Google Docs files.',
  },
  {
    id: 'classroom-canvas',
    title: 'Google Classroom and Canvas',
    keywords: 'google classroom canvas lms classes coursework syllabus_body import and map',
    body: 'Connect Google Classroom or Canvas LMS and import an active class syllabus body and published coursework directly into Course Mapper.',
  },
  {
    id: 'byok',
    title: 'Bring your own AI key (BYOK)',
    keywords: 'byok 30 providers google gemini openai anthropic openrouter litellm deepseek qwen alibaba z.ai glm minimax moonshot kimi baidu qianfan ernie tencent nvidia nim groq together fireworks cerebras deepinfra novita siliconflow replicate hugging face ollama vllm lm studio sglang api key aes-256-gcm encrypted vault socratic tutor',
    body: 'Connect 30 AI providers, aggregators (OpenRouter, LiteLLM), international inference platforms or local runtimes (Ollama, vLLM, LM Studio, SGLang) with AES-256-GCM encryption, per-task capability routing and strict no-silent-substitution checks.',
  },
  {
    id: 'no-account',
    title: 'Links, paste and study brief',
    keywords: 'from link public url github paste text copy study brief zero account gemini perplexity deepseek grok notebooklm le chat mistral chatgpt claude',
    body: 'Import syllabi from public HTTPS links, paste plain text or click Copy study brief to paste your unmastered topics and prerequisites into Gemini, Perplexity, DeepSeek, Grok, NotebookLM, Mistral Le Chat, ChatGPT, Claude or a human tutor.',
  },
  {
    id: 'mcp-tools',
    title: 'What MCP clients can read',
    keywords: 'get_learning_profile list_course_maps get_course_map_gaps get_study_plan get_concept_study_guide get_due_reviews get_learning_progress get_weak_concepts get_learning_history explain_concept_prerequisites',
    body: 'Mathua exposes 10 strictly read-only MCP tools for your study profile, course maps, transitive prerequisite gaps, study plans, practice hints, worked examples, due reviews, mastery progress, weak concepts and recent learning history.',
  },
  {
    id: 'privacy',
    title: 'Privacy and revocation',
    keywords: 'revoke disconnect read-only private security audit',
    body: 'Every cloud and MCP grant is read-only unless you explicitly import. Disconnecting an app or revoking a token takes effect immediately.',
  },
]

const CONTRIBUTING_SEARCH_SECTIONS: { title: string; body: string; keywords: string }[] = [
  {
    title: 'Adding concepts and prerequisites',
    keywords: 'concept schema json dag prerequisites domains knowledge points',
    body: 'Add new mathematics concepts with canonical IDs, prerequisite edges, knowledge points and domain metadata, then run the curriculum validator.',
  },
  {
    title: 'Writing problem generators',
    keywords: 'go generator sympy grading deterministic answer tests',
    body: 'Implement deterministic Go problem generators with worked solutions and grading types verified by the Go test suite and SymPy equivalence grader.',
  },
]

let cachedIndex: SearchRecord[] | null = null

function buildSearchIndex(): SearchRecord[] {
  if (cachedIndex) return cachedIndex
  const records: SearchRecord[] = []
  const generated = docsGenerated as Record<string, GeneratedDocEntry>

  for (const item of DOCS_FLAT_ORDER) {
    const baseKeywords = (item.keywords ?? []).join(' ').toLowerCase()
    records.push({
      href: item.href,
      docTitle: item.title,
      groupLabel: item.groupLabel,
      keywords: baseKeywords,
      body: item.description,
      bodyLower: item.description.toLowerCase(),
      titleLower: item.title.toLowerCase(),
      sectionLower: '',
    })

    if (item.slug && generated[item.slug]) {
      const doc = generated[item.slug]
      const rawSections = doc.body.split(/^##\s+/m)
      const byHeadingText = new Map<string, string>()
      for (let i = 1; i < rawSections.length; i++) {
        const block = rawSections[i]
        const nl = block.indexOf('\n')
        const headingLine = (nl >= 0 ? block.slice(0, nl) : block).trim()
        const bodyPart = nl >= 0 ? block.slice(nl + 1) : ''
        byHeadingText.set(headingLine, stripMarkdown(bodyPart))
      }
      for (const heading of doc.headings) {
        const text = byHeadingText.get(heading.text) || doc.description
        records.push({
          href: `${item.href}#${heading.id}`,
          docTitle: item.title,
          sectionTitle: heading.text,
          groupLabel: item.groupLabel,
          keywords: baseKeywords,
          body: text,
          bodyLower: text.toLowerCase(),
          titleLower: item.title.toLowerCase(),
          sectionLower: heading.text.toLowerCase(),
        })
      }
    }

    if (item.href === '/docs/connections') {
      for (const sec of CONNECTIONS_SEARCH_SECTIONS) {
        records.push({
          href: `/docs/connections#${sec.id}`,
          docTitle: item.title,
          sectionTitle: sec.title,
          groupLabel: item.groupLabel,
          keywords: sec.keywords.toLowerCase(),
          body: sec.body,
          bodyLower: sec.body.toLowerCase(),
          titleLower: item.title.toLowerCase(),
          sectionLower: sec.title.toLowerCase(),
        })
      }
    }

    if (item.href === '/docs/contributing') {
      for (const sec of CONTRIBUTING_SEARCH_SECTIONS) {
        records.push({
          href: '/docs/contributing',
          docTitle: item.title,
          sectionTitle: sec.title,
          groupLabel: item.groupLabel,
          keywords: sec.keywords.toLowerCase(),
          body: sec.body,
          bodyLower: sec.body.toLowerCase(),
          titleLower: item.title.toLowerCase(),
          sectionLower: sec.title.toLowerCase(),
        })
      }
    }
  }

  cachedIndex = records
  return records
}

function excerptAround(text: string, terms: string[]): string {
  if (!text) return ''
  const lower = text.toLowerCase()
  let bestPos = -1
  for (const term of terms) {
    const pos = lower.indexOf(term)
    if (pos >= 0 && (bestPos === -1 || pos < bestPos)) {
      bestPos = pos
    }
  }
  const maxLen = 140
  if (bestPos < 0 || text.length <= maxLen) {
    return text.length > maxLen ? `${text.slice(0, maxLen).trim()}...` : text
  }
  const start = Math.max(0, bestPos - 42)
  const end = Math.min(text.length, start + maxLen)
  const prefix = start > 0 ? '...' : ''
  const suffix = end < text.length ? '...' : ''
  return `${prefix}${text.slice(start, end).trim()}${suffix}`
}

export function searchDocs(query: string, limit = 12): DocsSearchResult[] {
  const trimmed = query.trim().toLowerCase()
  if (!trimmed) return []
  const terms = trimmed.split(/\s+/).filter(Boolean)
  if (terms.length === 0) return []

  const index = buildSearchIndex()
  const scored: { score: number; result: DocsSearchResult }[] = []
  const seenHrefs = new Set<string>()

  for (const rec of index) {
    const combined = `${rec.titleLower} ${rec.sectionLower} ${rec.keywords} ${rec.bodyLower}`
    if (!terms.every((t) => combined.includes(t))) continue
    if (seenHrefs.has(rec.href)) continue
    seenHrefs.add(rec.href)

    let score = 0
    let titleHit = false
    let sectionHit = false
    for (const t of terms) {
      if (rec.titleLower.includes(t)) {
        score += 12
        titleHit = true
      }
      if (rec.sectionLower.includes(t)) {
        score += 11
        sectionHit = true
      }
      if (rec.keywords.includes(t)) score += 6
      if (rec.bodyLower.includes(t)) score += 3
    }
    if (!rec.sectionTitle && titleHit) score += 4
    if (rec.sectionTitle && !titleHit) score += sectionHit ? 5 : 2
    scored.push({
      score,
      result: {
        href: rec.href,
        docTitle: rec.docTitle,
        sectionTitle: rec.sectionTitle,
        groupLabel: rec.groupLabel,
        snippet: excerptAround(rec.body, terms),
      },
    })
  }

  scored.sort((a, b) => b.score - a.score)
  return scored.slice(0, limit).map((entry) => entry.result)
}
