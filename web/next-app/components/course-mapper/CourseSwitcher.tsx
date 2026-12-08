'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import type { CourseDocument, CourseMapSummary } from '../../lib/api'
import { ChevronDown, Close, Plus } from '../icons'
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
  const menuRef = useRef<HTMLDivElement | null>(null)

  const docById = useMemo(() => new Map(documents.map((doc) => [doc.id, doc])), [documents])

  useEffect(() => {
    if (!open) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
    }
    const onPointer = (event: MouseEvent) => {
      const target = event.target as Node
      if (
        containerRef.current &&
        !containerRef.current.contains(target) &&
        (!menuRef.current || !menuRef.current.contains(target))
      ) {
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
    <div ref={containerRef} className="relative flex flex-nowrap items-center gap-1.5 min-w-0">
      <button
        type="button"
        onClick={onOpenLibrary}
        className="hidden sm:inline-flex h-8 shrink-0 items-center border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
      >
        Courses
      </button>
      <span className="hidden sm:inline shrink-0 font-mono text-xs text-mathua-muted" aria-hidden="true">
        /
      </span>
      <button
        type="button"
        aria-expanded={open}
        aria-haspopup="listbox"
        onClick={() => setOpen((v) => !v)}
        className="flex h-8 min-w-0 max-w-full items-center gap-1.5 border border-mathua-border bg-mathua-bg px-2 sm:px-2.5 text-left hover:border-mathua-blue"
      >
        {currentCode ? (
          <span className="hidden sm:inline shrink-0 font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
            {currentCode}
          </span>
        ) : null}
        <span className="truncate text-xs text-mathua-primary max-w-[140px] sm:max-w-[200px] xl:max-w-[260px]">
          {currentTitle}
        </span>
        <ChevronDown size={13} isAnimated={false} className="shrink-0 text-mathua-muted" />
      </button>

      {open
        ? (() => {
            const menuOverlay = (
              <div
                className="fixed inset-0 z-[100] flex items-start justify-center bg-black/50 p-3 pt-14 sm:justify-start sm:pl-20 sm:bg-black/20"
                onClick={(e) => {
                  if (e.target === e.currentTarget) setOpen(false)
                }}
              >
                <div
                  ref={menuRef}
                  role="listbox"
                  aria-label="Switch course"
                  className="flex w-full max-h-[75dvh] max-w-sm flex-col border border-mathua-border bg-mathua-bg shadow-2xl"
                >
                  <div className="flex items-center justify-between gap-2 border-b border-mathua-border bg-mathua-surface px-3 py-2">
                    <button
                      type="button"
                      onClick={() => {
                        setOpen(false)
                        onOpenLibrary()
                      }}
                      className="font-mono text-xs text-mathua-blue hover:underline"
                    >
                      ← All courses ({maps.length})
                    </button>
                    <button
                      type="button"
                      onClick={() => setOpen(false)}
                      aria-label="Close course switcher"
                      className="inline-flex h-7 w-7 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
                    >
                      <Close size={14} />
                    </button>
                  </div>

                  {maps.length >= 4 ? (
                    <div className="border-b border-mathua-border p-2">
                      <input
                        type="search"
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Filter courses..."
                        aria-label="Filter courses in switcher"
                        className="min-h-[44px] sm:min-h-0 sm:h-9 w-full border border-mathua-border bg-mathua-surface px-2.5 text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                      />
                    </div>
                  ) : null}

                  <ul className="min-h-0 flex-1 max-h-72 divide-y divide-mathua-border overflow-y-auto">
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
                      className="inline-flex h-9 w-full items-center justify-center gap-1.5 border border-mathua-blue bg-mathua-bg px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                    >
                      <Plus size={13} isAnimated={false} />
                      <span>Add a new course</span>
                    </button>
                  </div>
                </div>
              </div>
            )
            return typeof document !== 'undefined' ? createPortal(menuOverlay, document.body) : menuOverlay
          })()
        : null}
    </div>
  )
}
