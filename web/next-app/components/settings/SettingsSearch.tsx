'use client'

import { useEffect, useRef } from 'react'
import { Close, Search } from '../icons'

interface SettingsSearchProps {
  query: string
  onChange: (value: string) => void
  matchCount: number
  totalCount: number
  firstMatchId?: string
}

export default function SettingsSearch({
  query,
  onChange,
  matchCount,
  totalCount,
  firstMatchId,
}: SettingsSearchProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const hasQuery = query.trim().length > 0

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key !== '/' || event.ctrlKey || event.metaKey || event.altKey) return
      const target = event.target as HTMLElement | null
      if (
        target &&
        (target.tagName === 'INPUT' ||
          target.tagName === 'TEXTAREA' ||
          target.tagName === 'SELECT' ||
          target.isContentEditable)
      ) {
        return
      }
      event.preventDefault()
      inputRef.current?.focus()
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [])

  function jumpToFirstMatch() {
    if (!firstMatchId) return
    const el = document.getElementById(firstMatchId)
    if (!el) return
    const reduced =
      typeof window !== 'undefined' &&
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const top = el.getBoundingClientRect().top + window.scrollY - 96
    window.scrollTo({ top: Math.max(0, top), behavior: reduced ? 'auto' : 'smooth' })
  }

  return (
    <div className="w-full sm:max-w-sm">
      <div className="relative flex items-center">
        <span
          aria-hidden="true"
          className="pointer-events-none absolute left-3 inline-flex items-center text-mathua-muted"
        >
          <Search size={14} isAnimated={false} />
        </span>
        <input
          ref={inputRef}
          type="search"
          value={query}
          onChange={(event) => onChange(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Escape') {
              if (hasQuery) {
                event.preventDefault()
                onChange('')
              } else {
                inputRef.current?.blur()
              }
            } else if (event.key === 'Enter' && hasQuery && firstMatchId) {
              event.preventDefault()
              jumpToFirstMatch()
            }
          }}
          placeholder="Search settings (timer, BYOK, billing...)"
          aria-label="Search settings"
          className="w-full min-h-[40px] border border-mathua-border bg-mathua-surface pl-9 pr-14 font-mono text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none rounded-none"
        />
        {hasQuery ? (
          <button
            type="button"
            onClick={() => {
              onChange('')
              inputRef.current?.focus()
            }}
            aria-label="Clear settings search"
            className="absolute right-2 inline-flex h-7 w-7 items-center justify-center text-mathua-muted hover:text-mathua-primary"
          >
            <Close size={14} isAnimated={false} />
          </button>
        ) : (
          <kbd
            aria-hidden="true"
            className="pointer-events-none absolute right-2.5 hidden sm:inline-flex items-center border border-mathua-border bg-mathua-code px-1.5 py-0.5 font-mono text-[10px] text-mathua-muted"
          >
            /
          </kbd>
        )}
      </div>
      {hasQuery && (
        <p role="status" aria-live="polite" className="mt-1.5 font-mono text-[11px] text-mathua-muted">
          {matchCount === 0
            ? 'No matching sections.'
            : `Showing ${matchCount} of ${totalCount} ${totalCount === 1 ? 'section' : 'sections'}.`}
        </p>
      )}
    </div>
  )
}
