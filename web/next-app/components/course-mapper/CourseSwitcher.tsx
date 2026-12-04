'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import type { CourseDocument, CourseMapSummary } from '../../lib/api'
import OriginBadge from './OriginBadge'

export interface CourseSwitcherProps {
  maps: CourseMapSummary[]
  documents: CourseDocument[]
  currentMapId: string
  currentTitle: string
  currentCode?: string
  onSelectMap: (mapId: string) => void
  onOpenLibrary: () => void
  onOpenUpload: () => void
}

export default function CourseSwitcher({
  maps,
  documents,
  currentMapId,
  currentTitle,
  currentCode,
  onSelectMap,
  onOpenLibrary,
  onOpenUpload,
}: CourseSwitcherProps) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const containerRef = useRef<HTMLDivElement | null>(null)

  const docById = useMemo(() => new Map(documents.map((doc) => [doc.id, doc])), [documents])

  useEffect(() => {
    if (!open) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
    }
    const onPointer = (event: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setOpen(false)
      }
    }
    window.addEventListener('keydown', onKey)
    window.addEventListener('mousedown', onPointer)
    return () => {
      window.removeEventListener('keydown', onKey)
      window.removeEventListener('mousedown', onPointer)
    }
  }, [open])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return maps
    return maps.filter((entry) => {
      const doc = docById.get(entry.document_id)
      const text = [entry.title, entry.course_code, entry.institution, doc?.filename]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
      return text.includes(q)
    })
  }, [maps, docById, query])

  return (
    <div ref={containerRef} className="relative flex flex-wrap items-center gap-2 min-w-0">
      <button
        type="button"
        onClick={onOpenLibrary}
        className="min-h-[40px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
      >
        Courses
      </button>
      <span className="font-mono text-xs text-mathua-muted" aria-hidden="true">/</span>
      <button
        type="button"
        aria-expanded={open}
        aria-haspopup="listbox"
        onClick={() => setOpen((v) => !v)}
        className="flex min-h-[40px] max-w-full items-center gap-2 border border-mathua-border bg-mathua-surface px-3 text-left hover:border-mathua-blue min-w-0"
      >
        {currentCode ? (
          <span className="shrink-0 font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
            {currentCode}
          </span>
        ) : null}
        <span className="truncate text-xs text-mathua-primary max-w-[220px] sm:max-w-[320px]">
          {currentTitle}
        </span>
        <span className="shrink-0 font-mono text-[10px] text-mathua-muted" aria-hidden="true">
          {open ? '▴' : '▾'}
        </span>
      </button>

      {open ? (
        <div
          role="listbox"
          aria-label="Switch course"
          className="absolute left-0 top-full z-40 mt-1.5 w-[min(92vw,380px)] border border-mathua-border bg-mathua-bg shadow-xl"
        >
          {maps.length >= 4 ? (
            <div className="border-b border-mathua-border p-2">
              <input
                type="search"
                autoFocus
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Filter courses..."
                aria-label="Filter courses in switcher"
                className="min-h-[36px] w-full border border-mathua-border bg-mathua-surface px-2.5 text-xs text-mathua-primary focus:border-mathua-blue"
              />
            </div>
          ) : null}
          <ul className="max-h-72 divide-y divide-mathua-border overflow-y-auto">
            {filtered.length === 0 ? (
              <li className="px-3 py-3 text-xs text-mathua-muted">No matching courses.</li>
            ) : (
              filtered.map((entry) => {
                const doc = docById.get(entry.document_id)
                const label = entry.title || doc?.filename || entry.document_id
                const active = entry.id === currentMapId
                return (
                  <li key={entry.id}>
                    <button
                      type="button"
                      role="option"
                      aria-selected={active}
                      onClick={() => {
                        setOpen(false)
                        setQuery('')
                        onSelectMap(entry.id)
                      }}
                      className={`flex min-h-[44px] w-full flex-col items-start px-3 py-2 text-left hover:bg-mathua-surface ${
                        active ? 'bg-mathua-surface' : ''
                      }`}
                    >
                      <span className="flex w-full items-center justify-between gap-2">
                        <span className="truncate text-xs text-mathua-primary">
                          {entry.course_code ? `${entry.course_code} · ` : ''}
                          {label}
                        </span>
                        {active ? (
                          <span className="shrink-0 font-mono text-[10px] text-mathua-blue">Current</span>
                        ) : null}
                      </span>
                      <span className="mt-1 flex flex-wrap items-center gap-1.5 font-mono text-[10px] text-mathua-muted">
                        <span>{entry.status}</span>
                        {entry.origin ? <OriginBadge origin={entry.origin} /> : null}
                      </span>
                    </button>
                  </li>
                )
              })
            )}
          </ul>
          <div className="border-t border-mathua-border p-2">
            <button
              type="button"
              onClick={() => {
                setOpen(false)
                onOpenUpload()
              }}
              className="min-h-[38px] w-full border border-mathua-blue px-3 font-mono text-xs text-mathua-blue"
            >
              + Add a new course
            </button>
          </div>
        </div>
      ) : null}
    </div>
  )
}
