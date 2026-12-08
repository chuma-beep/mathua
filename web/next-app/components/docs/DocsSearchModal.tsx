'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import { useRouter } from 'next/navigation'
import { Close, Search } from '../icons'
import { DOCS_FLAT_ORDER, searchDocs, type DocsSearchResult } from '../../lib/docsNav'

interface DocsSearchModalProps {
  open: boolean
  onClose: () => void
}

const QUICK_LINKS: DocsSearchResult[] = DOCS_FLAT_ORDER.filter((item) => item.href !== '/docs').map((item) => ({
  href: item.href,
  docTitle: item.title,
  groupLabel: item.groupLabel,
  snippet: item.description,
}))

export default function DocsSearchModal({ open, onClose }: DocsSearchModalProps) {
  const router = useRouter()
  const inputRef = useRef<HTMLInputElement | null>(null)
  const [query, setQuery] = useState('')
  const [activeIndex, setActiveIndex] = useState(0)

  const results = useMemo(() => {
    if (!query.trim()) return QUICK_LINKS
    return searchDocs(query, 12)
  }, [query])

  useEffect(() => {
    if (!open) {
      setQuery('')
      setActiveIndex(0)
      return
    }
    const timer = window.setTimeout(() => inputRef.current?.focus(), 0)
    return () => window.clearTimeout(timer)
  }, [open])

  useEffect(() => {
    setActiveIndex(0)
  }, [query])

  useEffect(() => {
    if (!open) return
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault()
        onClose()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [open, onClose])

  if (!open) return null

  const openResult = (href: string) => {
    onClose()
    router.push(href)
  }

  const handleInputKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      setActiveIndex((idx) => (results.length === 0 ? 0 : (idx + 1) % results.length))
    } else if (event.key === 'ArrowUp') {
      event.preventDefault()
      setActiveIndex((idx) => (results.length === 0 ? 0 : (idx - 1 + results.length) % results.length))
    } else if (event.key === 'Enter' && results[activeIndex]) {
      event.preventDefault()
      openResult(results[activeIndex].href)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/50 px-4 pt-16 sm:pt-24"
      role="dialog"
      aria-modal="true"
      aria-label="Search documentation"
      onClick={onClose}
    >
      <div
        className="w-full max-w-xl border border-mathua-border bg-mathua-surface shadow-lg"
        onClick={(event) => event.stopPropagation()}
      >
        <div className="flex items-center gap-2 border-b border-mathua-border px-3.5 py-2.5">
          <Search size={16} className="shrink-0 text-mathua-muted" aria-hidden="true" />
          <input
            ref={inputRef}
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={handleInputKeyDown}
            placeholder="Search docs, headings and topics (FSRS, MCP, Drive, keypad)..."
            aria-label="Search docs query"
            className="min-h-[44px] sm:min-h-[36px] min-w-0 flex-1 bg-transparent font-mono text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:outline-none"
          />
          <button
            type="button"
            onClick={onClose}
            aria-label="Close search"
            className="inline-flex h-8 w-8 items-center justify-center border border-mathua-border text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
          >
            <Close size={14} aria-hidden="true" />
          </button>
        </div>

        <div className="max-h-[60vh] overflow-y-auto p-2">
          <p className="px-2 pb-1.5 pt-1 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
            {query.trim()
              ? results.length === 0
                ? 'No matches'
                : `${results.length} ${results.length === 1 ? 'result' : 'results'}`
              : 'Jump to page'}
          </p>

          {results.length === 0 ? (
            <p className="px-2 py-6 text-center text-xs text-mathua-muted">
              No documentation matches &ldquo;{query.trim()}&rdquo;. Try FSRS, MCP, Drive, Canvas, BYOK, SymPy or roles.
            </p>
          ) : (
            <ul className="space-y-1" role="listbox" aria-label="Search results">
              {results.map((result, idx) => {
                const isActive = idx === activeIndex
                return (
                  <li key={`${result.href}:${idx}`} role="option" aria-selected={isActive}>
                    <button
                      type="button"
                      onMouseEnter={() => setActiveIndex(idx)}
                      onClick={() => openResult(result.href)}
                      className={`w-full border px-3 py-2.5 text-left transition-colors ${
                        isActive
                          ? 'border-mathua-blue bg-mathua-blue-faint'
                          : 'border-transparent hover:border-mathua-border hover:bg-mathua-bg'
                      }`}
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <span className="font-mono text-xs text-mathua-primary">
                          {result.docTitle}
                          {result.sectionTitle ? (
                            <span className="text-mathua-blue"> / {result.sectionTitle}</span>
                          ) : null}
                        </span>
                        <span className="font-mono text-[10px] text-mathua-muted">{result.groupLabel}</span>
                      </div>
                      {result.snippet ? (
                        <p className="mt-1 line-clamp-2 text-xs text-mathua-muted">{result.snippet}</p>
                      ) : null}
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border px-3.5 py-2 font-mono text-[10px] text-mathua-muted">
          <span>↑ ↓ navigate · Enter open · Esc close</span>
          <span>Shortcut: Ctrl+K or /</span>
        </div>
      </div>
    </div>
  )
}
