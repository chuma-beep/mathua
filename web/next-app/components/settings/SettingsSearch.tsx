'use client'

import { useEffect, useRef, useState } from 'react'
import { Close, Search } from '../icons'
import { getTabLabel, searchSettingsItems, type SettingsSearchItem } from '../../lib/settingsIndex'

interface SettingsSearchProps {
  onSelect: (item: SettingsSearchItem) => void
}

export default function SettingsSearch({ onSelect }: SettingsSearchProps) {
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(0)
  const containerRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  const trimmed = query.trim()
  const results = trimmed.length > 0 ? searchSettingsItems(trimmed) : []
  const showDropdown = open && trimmed.length > 0

  useEffect(() => {
    setActiveIndex(0)
  }, [trimmed])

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
      setOpen(true)
    }

    function handleClickOutside(event: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setOpen(false)
      }
    }

    window.addEventListener('keydown', handleKeyDown)
    document.addEventListener('mousedown', handleClickOutside)
    return () => {
      window.removeEventListener('keydown', handleKeyDown)
      document.removeEventListener('mousedown', handleClickOutside)
    }
  }, [])

  function pick(item: SettingsSearchItem) {
    onSelect(item)
    setOpen(false)
    setQuery('')
    inputRef.current?.blur()
  }

  return (
    <div ref={containerRef} className="relative w-full sm:w-80 shrink-0">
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
          role="combobox"
          aria-expanded={showDropdown}
          aria-controls="settings-search-results"
          aria-autocomplete="list"
          aria-label="Search settings"
          value={query}
          onFocus={() => setOpen(true)}
          onChange={(event) => {
            setQuery(event.target.value)
            setOpen(true)
          }}
          onKeyDown={(event) => {
            if (event.key === 'Escape') {
              event.preventDefault()
              if (query) {
                setQuery('')
              } else {
                setOpen(false)
                inputRef.current?.blur()
              }
            } else if (event.key === 'ArrowDown' && results.length > 0) {
              event.preventDefault()
              setActiveIndex((idx) => (idx + 1) % results.length)
            } else if (event.key === 'ArrowUp' && results.length > 0) {
              event.preventDefault()
              setActiveIndex((idx) => (idx - 1 + results.length) % results.length)
            } else if (event.key === 'Enter' && results.length > 0) {
              event.preventDefault()
              pick(results[Math.min(activeIndex, results.length - 1)])
            }
          }}
          placeholder="Search settings (timer, BYOK, billing...)"
          className="w-full min-h-[44px] sm:min-h-[40px] border border-mathua-border bg-mathua-surface pl-9 pr-12 font-mono text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none rounded-none"
        />
        {trimmed.length > 0 ? (
          <button
            type="button"
            onClick={() => {
              setQuery('')
              setOpen(false)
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

      {showDropdown ? (
        <div
          id="settings-search-results"
          role="listbox"
          aria-label="Matching settings"
          className="absolute right-0 left-0 top-full z-40 mt-1 max-h-80 overflow-y-auto border border-mathua-border bg-mathua-surface shadow-sm"
        >
          {results.length === 0 ? (
            <div className="p-3 space-y-1">
              <p className="font-mono text-xs text-mathua-primary">
                No settings match &ldquo;{trimmed}&rdquo;.
              </p>
              <p className="text-[11px] text-mathua-muted">
                Try timer, avatar, quiet hours, leaderboard, Gemini, MCP, password or billing.
              </p>
            </div>
          ) : (
            <ul className="divide-y divide-mathua-border">
              {results.map((item, idx) => {
                const isSelected = idx === activeIndex
                return (
                  <li key={item.id} role="option" aria-selected={isSelected}>
                    <button
                      type="button"
                      onMouseEnter={() => setActiveIndex(idx)}
                      onClick={() => pick(item)}
                      className={`w-full px-3 py-2.5 text-left transition-colors ${
                        isSelected ? 'bg-mathua-blue-faint' : 'hover:bg-mathua-code'
                      }`}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-xs text-mathua-primary">{item.title}</span>
                        <span className="shrink-0 border border-mathua-border bg-mathua-code px-1.5 py-0.5 font-mono text-[10px] text-mathua-muted">
                          {getTabLabel(item.tab)}
                        </span>
                      </div>
                      <p className="mt-0.5 text-[11px] text-mathua-muted line-clamp-1">
                        {item.description}
                      </p>
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      ) : null}
    </div>
  )
}
