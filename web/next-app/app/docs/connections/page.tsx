import type { Metadata } from 'next'
import Link from 'next/link'
import ConnectionsGuide from '../../../components/docs/ConnectionsGuide'
import DocsPager from '../../../components/docs/DocsPager'
import TableOfContents from '../../../components/TableOfContents'
import { CONNECTIONS_HEADINGS } from '../../../lib/docsNav'

export const metadata: Metadata = {
  title: 'Connections - Mathua Docs',
  description:
    'Connect any MCP-compatible AI tool (Gemini CLI, VS Code Copilot, Cursor, Windsurf, Claude, ChatGPT), Google Drive, OneDrive, Classroom, Canvas LMS and your own AI keys with Mathua.',
}

export default function ConnectionsDocsPage() {
  return (
    <div className="flex items-start gap-10 min-w-0">
      <article className="min-w-0 flex-1 max-w-[760px] overflow-x-clip">
        <div className="mb-4 flex flex-wrap items-center gap-2 font-mono text-xs text-mathua-muted">
          <Link href="/docs" className="text-mathua-muted no-underline hover:text-mathua-primary">
            ← Docs
          </Link>
          <span aria-hidden="true">/</span>
          <span className="text-mathua-blue">Guides</span>
        </div>

        <header className="border-b border-mathua-border pb-5 mb-7">
          <h1 className="text-2xl sm:text-3xl font-normal tracking-tight text-mathua-primary">
            Connections
          </h1>
          <p className="mt-2.5 text-sm sm:text-base text-mathua-muted leading-relaxed">
            Connect external AI assistants, cloud drives, classes or your own AI keys. Every connection is optional, read-only by default and revocable in one click.
          </p>
        </header>

        <ConnectionsGuide />
        <DocsPager currentHref="/docs/connections" />
      </article>

      <TableOfContents headings={CONNECTIONS_HEADINGS} />
    </div>
  )
}
