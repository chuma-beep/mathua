import type { Metadata } from 'next'
import Link from 'next/link'
import docsGenerated from '../../content/docs.generated.json'
import DocsDirectory, { type DocHeadingLink, type DocSection } from '../../components/docs/DocsDirectory'

export const metadata: Metadata = {
  title: 'Documentation - Mathua',
  description:
    'Learner guides, connections, architecture, system design, administration, math input and the contributing guide for Mathua, the open-source adaptive math learning engine.',
}

const monoFont = "var(--font-jetbrains-mono), 'JetBrains Mono', monospace"
const bodyFont = "var(--font-space-grotesk), 'Space Grotesk', serif"

type GeneratedDocMap = Record<
  string,
  {
    headings?: { id: string; text: string; level?: number }[]
  }
>

function headingsFor(slug: string): DocHeadingLink[] {
  const doc = (docsGenerated as GeneratedDocMap)[slug]
  if (!doc?.headings) return []
  return doc.headings.map((h) => ({ id: h.id, text: h.text }))
}

// Keep the directory grouped by audience so learners land on study guides first
// and engineering references stay together in their own order.
const DOC_SECTIONS: DocSection[] = [
  {
    id: 'using-mathua',
    label: 'Using Mathua',
    description: 'Guides for learners, syllabi and connected apps',
    items: [
      {
        href: '/how-it-works',
        title: 'How it works',
        blurb: 'Mastery thresholds, FSRS-6 spaced repetition, the adaptive diagnostic and the daily study loop.',
        keywords: ['mastery', 'fsrs', 'spaced repetition', 'diagnostic', 'xp', 'review', 'beginner'],
      },
      {
        href: '/docs/math-input',
        title: 'Math input',
        blurb: 'How a typed answer reaches a verdict: MathLive, MathJSON, the plain-text shim and the mobile keypad.',
        keywords: ['keyboard', 'latex', 'mathlive', 'sympy', 'fractions', 'mobile', 'keypad'],
        headings: headingsFor('math-input'),
      },
      {
        href: '/course-mapper/help',
        title: 'Course workspace',
        blurb: 'Upload a syllabus, inspect the course graph, run a placement check and follow a deadline plan.',
        keywords: ['syllabus', 'pdf', 'docx', 'course mapper', 'study brief', 'plan', 'unplaced'],
      },
      {
        href: '/docs/connections',
        title: 'Connections',
        blurb: 'Connect Claude, ChatGPT, Cursor (MCP), Google Drive, OneDrive, Classroom, Canvas and your own AI keys.',
        keywords: ['mcp', 'oauth', 'claude', 'chatgpt', 'cursor', 'google drive', 'picker', 'onedrive', 'classroom', 'canvas', 'byok', 'openai', 'anthropic', 'groq', 'token'],
      },
    ],
  },
  {
    id: 'engineering',
    label: 'Engineering and design',
    description: 'Architecture, schema, operations and contributor references',
    items: [
      {
        href: '/docs/architecture',
        title: 'Architecture',
        blurb: 'The five-layer stack, UI, API, core engine, grading and storage and the computerised adaptive diagnostic.',
        keywords: ['stack', 'layers', 'go', 'next.js', 'sqlite', 'postgres', 'dag'],
        headings: headingsFor('architecture'),
      },
      {
        href: '/docs/system-design',
        title: 'System design',
        blurb: 'Schema, FSRS-6 scheduler, grading, the API surface and the trade-offs behind each.',
        keywords: ['database', 'schema', 'fsrs', 'grading', 'sympy', 'api', 'security', 'caching'],
        headings: headingsFor('system-design'),
      },
      {
        href: '/docs/administration',
        title: 'Administration',
        blurb: 'Roles, the permission model, staff invitations, the last-owner invariant and the audit trail.',
        keywords: ['roles', 'rbac', 'admin', 'owner', 'audit', 'invitations', 'moderation'],
        headings: headingsFor('administration'),
      },
      {
        href: '/docs/efficacy',
        title: 'Efficacy',
        blurb: 'How Mathua measures learning and the honest limits of those measurements.',
        keywords: ['research', 'pedagogy', 'retention', 'evidence', 'measurement'],
        headings: headingsFor('efficacy'),
      },
      {
        href: '/docs/contributing',
        title: 'Contributing',
        blurb: 'Add a concept, write a generator and pass the validator.',
        keywords: ['pr', 'concept', 'generator', 'validator', 'tests', 'open source'],
      },
    ],
  },
]

export default function DocsIndexPage() {
  return (
    <div className="max-w-[760px] mx-auto px-4 sm:px-6 py-12 sm:py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 overflow-x-hidden min-w-0">
      <Link href="/" style={{ fontFamily: monoFont, fontSize: '13px', color: 'var(--text-muted)' }}>
        ← Back
      </Link>
      <h1
        style={{
          fontFamily: bodyFont,
          fontWeight: 400,
          fontSize: '1.9rem',
          color: 'var(--text-primary)',
          marginBottom: '0.5rem',
          borderBottom: '0.5px solid var(--border)',
          paddingBottom: '0.5rem',
        }}
      >
        Documentation
      </h1>

      <p
        style={{
          fontFamily: bodyFont,
          fontSize: '0.95rem',
          color: 'var(--text-secondary)',
          lineHeight: 1.7,
          marginBottom: '1.75rem',
        }}
      >
        Guides for learners and technical references for contributors. Generated engineering docs are built directly from the repository Markdown so they stay in sync with the code.
      </p>

      <div className="mb-12">
        <DocsDirectory sections={DOC_SECTIONS} />
      </div>

      <div style={{ borderTop: '0.5px solid var(--border)', paddingTop: '2.5rem' }}>
        <h2
          style={{
            fontFamily: bodyFont,
            fontWeight: 400,
            fontSize: '1.3rem',
            color: 'var(--text-primary)',
            marginBottom: '1rem',
          }}
        >
          Quickstart <span style={{ fontFamily: monoFont, fontSize: '12px', color: 'var(--text-muted)' }}>(for contributors)</span>
        </h2>

        <pre
          style={{
            fontFamily: monoFont,
            fontSize: '13px',
            color: 'var(--text-secondary)',
            whiteSpace: 'pre',
            overflowX: 'auto',
            lineHeight: 1.6,
            margin: 0,
            width: '100%',
            maxWidth: '100%',
            minWidth: 0,
          }}
        >
          {`git clone https://github.com/chuma-beep/mathua.git
cd mathua
go build -o bin/mathua ./cmd/mathua

# Run the web server (SQLite by default)
./bin/mathua --serve --port 8080`}
        </pre>

        <p
          style={{
            fontFamily: bodyFont,
            fontStyle: 'italic',
            fontSize: '0.9rem',
            color: 'var(--text-muted)',
            marginTop: '1rem',
            lineHeight: 1.7,
          }}
        >
          Requirements: Go 1.26+ · Licenses are at{' '}
          <Link href="/licenses" className="link-underline" style={{ color: 'var(--accent-blue)' }}>
            Licenses
          </Link>
          .
        </p>
      </div>
    </div>
  )
}
