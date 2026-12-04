'use client'

import { useMemo, useState } from 'react'
import Link from 'next/link'

export interface DocHeadingLink {
  id: string
  text: string
}

export interface DocEntry {
  href: string
  title: string
  blurb: string
  keywords?: string[]
  headings?: DocHeadingLink[]
}

export interface DocSection {
  id: string
  label: string
  description: string
  items: DocEntry[]
}

interface DocsDirectoryProps {
  sections: DocSection[]
}

export default function DocsDirectory({ sections }: DocsDirectoryProps) {
  const [query, setQuery] = useState('')
  const trimmed = query.trim().toLowerCase()

  const filteredSections = useMemo(() => {
    if (!trimmed) {
      return sections.map((section) => ({
        ...section,
        items: section.items.map((item) => ({ item, matchingHeadings: [] as DocHeadingLink[] })),
      }))
    }
    const terms = trimmed.split(/\s+/).filter(Boolean)
    return sections
      .map((section) => {
        const items = section.items
          .map((item) => {
            const haystack = [
              item.title,
              item.blurb,
              ...(item.keywords ?? []),
              ...(item.headings ?? []).map((h) => h.text),
            ]
              .join(' ')
              .toLowerCase()
            const matches = terms.every((term) => haystack.includes(term))
            if (!matches) return null
            const matchingHeadings = (item.headings ?? [])
              .filter((h) => terms.some((term) => h.text.toLowerCase().includes(term)))
              .slice(0, 4)
            return { item, matchingHeadings }
          })
          .filter((entry): entry is { item: DocEntry; matchingHeadings: DocHeadingLink[] } => entry !== null)
        return { ...section, items }
      })
      .filter((section) => section.items.length > 0)
  }, [sections, trimmed])

  const totalMatches = filteredSections.reduce((acc, section) => acc + section.items.length, 0)

  return (
    <div className="space-y-8 min-w-0">
      <div className="flex flex-wrap items-center gap-2">
        <label htmlFor="docs-search" className="sr-only">
          Search documentation
        </label>
        <input
          id="docs-search"
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Escape' && query) {
              setQuery('')
            }
          }}
          placeholder="Search docs and sections (e.g. FSRS, MCP, Drive, keypad, roles)..."
          aria-label="Search documentation"
          className="min-h-[42px] min-w-0 flex-1 border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary focus:border-mathua-blue"
        />
        {query ? (
          <button
            type="button"
            onClick={() => setQuery('')}
            className="min-h-[42px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
          >
            Clear
          </button>
        ) : null}
      </div>

      {trimmed ? (
        <p className="font-mono text-[11px] text-mathua-muted" role="status">
          {totalMatches === 0
            ? `No documentation matches "${query.trim()}".`
            : `${totalMatches} matching ${totalMatches === 1 ? 'guide' : 'guides'}`}
        </p>
      ) : null}

      {filteredSections.map((section) => (
        <section key={section.id} aria-labelledby={`docs-section-${section.id}`} className="space-y-2 min-w-0">
          <div className="flex flex-wrap items-baseline justify-between gap-2 pb-1 border-b border-mathua-border">
            <h2
              id={`docs-section-${section.id}`}
              className="font-mono text-xs uppercase tracking-wide text-mathua-blue"
            >
              {section.label}
            </h2>
            <p className="text-xs text-mathua-muted">{section.description}</p>
          </div>

          <ol className="divide-y divide-mathua-border">
            {section.items.map(({ item, matchingHeadings }, index) => (
              <li key={item.href} className="py-3 min-w-0">
                <Link href={item.href} className="group flex gap-4 text-inherit no-underline min-w-0">
                  <span className="min-w-[1.5rem] pt-0.5 font-mono text-xs text-mathua-blue">
                    {index + 1}.
                  </span>
                  <div className="min-w-0 flex-1">
                    <div className="text-base text-mathua-primary group-hover:text-mathua-blue">
                      {item.title}
                    </div>
                    <p className="mt-0.5 text-sm text-mathua-muted leading-relaxed">
                      {item.blurb}
                    </p>
                  </div>
                </Link>

                {matchingHeadings.length > 0 ? (
                  <div className="mt-2 ml-10 flex flex-wrap gap-1.5">
                    {matchingHeadings.map((heading) => (
                      <Link
                        key={heading.id}
                        href={`${item.href}#${heading.id}`}
                        className="border border-mathua-border bg-mathua-surface px-2 py-0.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
                      >
                        # {heading.text}
                      </Link>
                    ))}
                  </div>
                ) : null}
              </li>
            ))}
          </ol>
        </section>
      ))}
    </div>
  )
}
