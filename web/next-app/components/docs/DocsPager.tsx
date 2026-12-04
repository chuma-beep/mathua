'use client'

import Link from 'next/link'
import { getDocNavMeta } from '../../lib/docsNav'

export default function DocsPager({ currentHref }: { currentHref: string }) {
  const { prev, next } = getDocNavMeta(currentHref)
  if (!prev && !next) return null

  return (
    <nav
      aria-label="Documentation pagination"
      className="mt-12 grid gap-3 border-t border-mathua-border pt-6 sm:grid-cols-2"
    >
      {prev ? (
        <Link
          href={prev.href}
          className="group border border-mathua-border bg-mathua-surface p-3.5 text-left no-underline transition-colors hover:border-mathua-blue"
        >
          <span className="block font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
            ← Previous
          </span>
          <span className="mt-1 block font-mono text-xs text-mathua-primary group-hover:text-mathua-blue">
            {prev.title}
          </span>
        </Link>
      ) : (
        <div className="hidden sm:block" />
      )}

      {next ? (
        <Link
          href={next.href}
          className="group border border-mathua-border bg-mathua-surface p-3.5 text-right no-underline transition-colors hover:border-mathua-blue"
        >
          <span className="block font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
            Next →
          </span>
          <span className="mt-1 block font-mono text-xs text-mathua-primary group-hover:text-mathua-blue">
            {next.title}
          </span>
        </Link>
      ) : null}
    </nav>
  )
}
