'use client'

import { useActiveHeading } from '../../hooks/useActiveHeading'

export interface SettingsNavSection {
  id: string
  label: string
  danger?: boolean
}

const SCROLL_OFFSET = 96

function jumpToSection(id: string) {
  const el = document.getElementById(id)
  if (!el) return
  const reduced =
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const top = el.getBoundingClientRect().top + window.scrollY - SCROLL_OFFSET
  window.scrollTo({ top: Math.max(0, top), behavior: reduced ? 'auto' : 'smooth' })
  window.history.replaceState(null, '', `#${id}`)
}

export default function SettingsNav({ sections }: { sections: SettingsNavSection[] }) {
  const active = useActiveHeading(sections.map((s) => s.id))
  if (sections.length === 0) return null

  return (
    <>
      {/* Mobile and tablet horizontal jump bar */}
      <nav
        aria-label="Settings sections"
        className="lg:hidden -mx-1 mb-6 flex gap-1.5 overflow-x-auto px-1 pb-2 border-b border-mathua-border"
      >
        {sections.map((section) => {
          const isActive = active === section.id
          return (
            <a
              key={section.id}
              href={`#${section.id}`}
              aria-current={isActive ? 'location' : undefined}
              onClick={(event) => {
                event.preventDefault()
                jumpToSection(section.id)
              }}
              className={`shrink-0 inline-flex min-h-[36px] items-center border px-3 font-mono text-[11px] no-underline transition-colors ${
                isActive
                  ? section.danger
                    ? 'border-mathua-red text-mathua-red bg-mathua-surface'
                    : 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                  : section.danger
                    ? 'border-mathua-border text-mathua-muted hover:border-mathua-red hover:text-mathua-red'
                    : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-primary'
              }`}
            >
              {section.label}
            </a>
          )
        })}
      </nav>

      {/* Desktop sticky left navigation rail */}
      <aside className="hidden lg:block w-[204px] shrink-0 sticky top-24 self-start border-r border-mathua-border pr-5">
        <p className="mb-2 font-mono text-[10px] uppercase tracking-[0.18em] text-mathua-muted">
          Sections
        </p>
        <nav aria-label="Settings sections">
          <ul className="border-l border-mathua-border">
            {sections.map((section) => {
              const isActive = active === section.id
              return (
                <li key={section.id}>
                  <a
                    href={`#${section.id}`}
                    aria-current={isActive ? 'location' : undefined}
                    onClick={(event) => {
                      event.preventDefault()
                      jumpToSection(section.id)
                    }}
                    className={`-ml-px block border-l-2 py-1.5 pl-3 font-mono text-xs leading-5 no-underline transition-colors ${
                      isActive
                        ? section.danger
                          ? 'border-mathua-red text-mathua-red'
                          : 'border-mathua-blue text-mathua-blue'
                        : section.danger
                          ? 'border-transparent text-mathua-muted hover:border-mathua-red hover:text-mathua-red'
                          : 'border-transparent text-mathua-secondary hover:border-mathua-border hover:text-mathua-primary'
                    }`}
                  >
                    {section.label}
                  </a>
                </li>
              )
            })}
          </ul>
        </nav>
      </aside>
    </>
  )
}
