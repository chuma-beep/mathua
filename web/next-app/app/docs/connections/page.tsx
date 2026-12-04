import type { Metadata } from 'next'
import Link from 'next/link'
import ConnectionsGuide from '../../../components/docs/ConnectionsGuide'

export const metadata: Metadata = {
  title: 'Connections guide - Mathua',
  description:
    'Step-by-step guide to connecting Claude, ChatGPT, Cursor, Google Drive, OneDrive, Google Classroom, Canvas LMS and your own AI keys with Mathua.',
}

const monoFont = "var(--font-jetbrains-mono), 'JetBrains Mono', monospace"
const bodyFont = "var(--font-space-grotesk), 'Space Grotesk', serif"

export default function ConnectionsDocsPage() {
  return (
    <div className="max-w-[820px] mx-auto px-4 sm:px-6 py-12 sm:py-16 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 overflow-x-hidden min-w-0">
      <Link href="/docs" style={{ fontFamily: monoFont, fontSize: '13px', color: 'var(--text-muted)' }}>
        ← Docs
      </Link>
      <h1
        style={{
          fontFamily: bodyFont,
          fontWeight: 400,
          fontSize: '1.9rem',
          color: 'var(--text-primary)',
          marginTop: '0.5rem',
          marginBottom: '0.5rem',
          borderBottom: '0.5px solid var(--border)',
          paddingBottom: '0.5rem',
        }}
      >
        Connections guide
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
        Pick the app or workflow you want to connect. Everything is optional, read-only by default and revocable in one click.
      </p>

      <ConnectionsGuide />
    </div>
  )
}
