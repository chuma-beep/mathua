'use client'

import { useState } from 'react'
import { useActiveHeading } from '../hooks/useActiveHeading'
import { Sheet, SheetContent, SheetTitle, SheetTrigger } from './ui/sheet'
import { Layers } from './icons'

// A documentation table of contents.
//
// Desktop: a sticky rail with no scrollbar of its own. The list is short by
// construction, and a second scroll container inside the page is the thing that
// made the old version feel wrong. Mobile and tablet: a sheet, because a
// 220px rail leaves too little room for the prose below 1280px.
//
// The active item is marked with aria-current and a rule, not colour alone. A
// click scrolls with the fixed header's height subtracted, then focuses the
// heading so a keyboard or screen-reader reader lands on the section rather
// than at the top of the document.

const mono = "var(--font-jetbrains-mono), 'JetBrains Mono', monospace"
const HEADER_OFFSET = 104

export interface TocItem {
  id: string
  text: string
}

function scrollToHeading(id: string) {
  const target = document.getElementById(id)
  if (!target) return
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const top = target.getBoundingClientRect().top + window.scrollY - HEADER_OFFSET
  // Long jumps land instantly. A smooth scroll across thousands of pixels keeps a fixed pixel
  // destination while lazy diagrams above it finish laying out, so the heading drifts away from
  // the viewport and the highlight settles on a neighbour. Scroll anchoring corrects an instant
  // jump, not an animated one.
  const behavior = reduced || Math.abs(top - window.scrollY) > window.innerHeight * 2 ? 'auto' : 'smooth'
  window.scrollTo({ top, behavior })
  if (!target.hasAttribute('tabindex')) target.setAttribute('tabindex', '-1')
  target.focus({ preventScroll: true })
  window.history.replaceState(null, '', `#${id}`)
}

export default function TableOfContents({
  headings,
  label = 'On this page',
}: {
  headings: TocItem[]
  label?: string
}) {
  const active = useActiveHeading(headings.map(h => h.id))
  const [open, setOpen] = useState(false)

  if (headings.length === 0) return null

  return (
    <>
      <nav
        aria-label={label}
        className="hidden xl:block w-[220px] shrink-0 self-start sticky top-24"
      >
        <p
          className="mb-2 font-mono text-[10px] uppercase tracking-[0.2em]"
          style={{ color: 'var(--text-muted)', fontFamily: mono }}
        >
          {label}
        </p>
        <ul className="border-l border-mathua-border">
          {headings.map(heading => {
            const isActive = active === heading.id
            return (
              <li key={heading.id}>
                <a
                  href={`#${heading.id}`}
                  aria-current={isActive ? 'location' : undefined}
                  onClick={event => {
                    event.preventDefault()
                    scrollToHeading(heading.id)
                  }}
                  className={`-ml-px block border-l-2 py-1.5 pl-3 font-mono text-[12px] leading-5 transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-mathua-blue ${
                    isActive
                      ? 'border-mathua-blue text-mathua-blue'
                      : 'border-transparent text-mathua-muted hover:border-mathua-border hover:text-mathua-primary'
                  }`}
                >
                  {heading.text}
                </a>
              </li>
            )
          })}
        </ul>
      </nav>

      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger
          aria-label={`${label}: open contents`}
          className="xl:hidden fixed right-4 z-40 inline-flex min-h-[44px] items-center gap-2 border border-mathua-border bg-mathua-surface px-3 font-mono text-[11px] text-mathua-primary shadow-sm"
          style={{ bottom: 'calc(136px + env(safe-area-inset-bottom))' }}
        >
          <Layers size={16} aria-hidden="true" />
          Contents
        </SheetTrigger>
        <SheetContent
          side="bottom"
          className="right-3 bottom-3 left-auto w-[min(17rem,calc(100vw-1.5rem))] max-h-[60vh] overflow-y-auto rounded-none border border-mathua-border bg-mathua-surface p-0"
        >
          <div className="sticky top-0 border-b border-mathua-border bg-mathua-surface px-4 py-3">
            <SheetTitle
              className="font-mono text-[10px] uppercase tracking-[0.2em]"
              style={{ color: 'var(--text-muted)' }}
            >
              {label}
            </SheetTitle>
          </div>
          <nav aria-label={label} className="p-2">
            <ul>
              {headings.map(heading => {
                const isActive = active === heading.id
                return (
                  <li key={heading.id}>
                    <button
                      type="button"
                      aria-current={isActive ? 'location' : undefined}
                      onClick={() => {
                        setOpen(false)
                        scrollToHeading(heading.id)
                      }}
                      className={`flex min-h-[44px] w-full items-center border-l-2 px-3 text-left font-mono text-[12px] focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-mathua-blue ${
                        isActive
                          ? 'border-mathua-blue text-mathua-blue'
                          : 'border-transparent text-mathua-primary hover:text-mathua-blue'
                      }`}
                    >
                      {heading.text}
                    </button>
                  </li>
                )
              })}
            </ul>
          </nav>
        </SheetContent>
      </Sheet>
    </>
  )
}
