'use client'

import { useEffect, useState, type ReactNode } from 'react'
import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { ChevronsLeft, ChevronsRight, Search } from '../icons'
import { Sheet, SheetContent, SheetTitle, SheetTrigger } from '../ui/sheet'
import { DOCS_NAV_GROUPS, DOCS_RELATED_LINKS, getDocNavMeta } from '../../lib/docsNav'
import DocsSearchModal from './DocsSearchModal'

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

function DocsNavList({
  pathname,
  onNavigate,
}: {
  pathname: string
  onNavigate?: () => void
}) {
  const cleanPath = pathname.replace(/\/+$/, '') || '/docs'
  return (
    <nav aria-label="Documentation navigation" className="space-y-5">
      {DOCS_NAV_GROUPS.map((group) => (
        <div key={group.id}>
          <p className="mb-1.5 font-mono text-[10px] uppercase tracking-[0.18em] text-mathua-muted">
            {group.label}
          </p>
          <ul className="border-l border-mathua-border">
            {group.items.map((item) => {
              const isActive = cleanPath === item.href
              return (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    onClick={onNavigate}
                    aria-current={isActive ? 'page' : undefined}
                    className={`-ml-px block border-l-2 py-1.5 pl-3 font-mono text-xs leading-5 no-underline transition-colors ${
                      isActive
                        ? 'border-mathua-blue text-mathua-blue'
                        : 'border-transparent text-mathua-secondary hover:border-mathua-border hover:text-mathua-primary'
                    }`}
                  >
                    {item.title}
                  </Link>
                </li>
              )
            })}
          </ul>
        </div>
      ))}

      <div className="border-t border-mathua-border pt-4">
        <p className="mb-1.5 font-mono text-[10px] uppercase tracking-[0.18em] text-mathua-muted">
          Related
        </p>
        <ul className="space-y-1">
          {DOCS_RELATED_LINKS.map((link) => (
            <li key={link.href}>
              <Link
                href={link.href}
                onClick={onNavigate}
                className="flex items-center justify-between py-1 font-mono text-xs text-mathua-muted no-underline hover:text-mathua-primary"
              >
                <span>{link.title}</span>
                <span aria-hidden="true">→</span>
              </Link>
            </li>
          ))}
        </ul>
      </div>
    </nav>
  )
}

export default function DocsShell({ children }: { children: ReactNode }) {
  const pathname = usePathname() || '/docs'
  const [searchOpen, setSearchOpen] = useState(false)
  const [mobileNavOpen, setMobileNavOpen] = useState(false)
  const [desktopCollapsed, setDesktopCollapsed] = useState(false)

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        setSearchOpen((prev) => !prev)
        return
      }
      if (event.key === '/' && !event.metaKey && !event.ctrlKey && !event.altKey && !isEditableTarget(event.target)) {
        event.preventDefault()
        setSearchOpen(true)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  const { current } = getDocNavMeta(pathname)

  return (
    <div className="mx-auto w-full max-w-[1320px] px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-16 min-w-0">
      {/* Mobile / tablet docs bar */}
      <div className="lg:hidden sticky top-14 z-30 -mx-4 sm:-mx-6 mb-4 flex items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-4 py-2 sm:px-6">
        <Sheet open={mobileNavOpen} onOpenChange={setMobileNavOpen}>
          <SheetTrigger
            aria-label="Open documentation menu"
            className="inline-flex min-h-[40px] items-center gap-2.5 border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
          >
            <span className="flex flex-col items-center justify-center leading-none" aria-hidden="true">
              <span className="font-mono text-xs text-mathua-blue">λ</span>
              <ChevronsRight size={10} className="text-mathua-muted" />
            </span>
            <span>{current ? current.title : 'Docs'}</span>
          </SheetTrigger>
          <SheetContent
            side="left"
            className="w-[min(18rem,85vw)] overflow-y-auto rounded-none border-r border-mathua-border bg-mathua-surface p-4"
          >
            <SheetTitle className="mb-4 font-mono text-xs uppercase tracking-wide text-mathua-primary">
              Documentation
            </SheetTitle>
            <DocsNavList pathname={pathname} onNavigate={() => setMobileNavOpen(false)} />
          </SheetContent>
        </Sheet>

        <button
          type="button"
          onClick={() => setSearchOpen(true)}
          aria-label="Search documentation"
          className="inline-flex min-h-[38px] items-center gap-2 border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
        >
          <Search size={14} aria-hidden="true" />
          <span>Search</span>
        </button>
      </div>

      <div className="flex items-start gap-8 lg:pt-8 min-w-0">
        {/* Desktop left navigation sidebar */}
        {desktopCollapsed ? (
          <aside className="hidden lg:flex w-11 shrink-0 sticky top-24 self-start flex-col items-center gap-2 border-r border-mathua-border pr-2">
            <button
              type="button"
              onClick={() => setDesktopCollapsed(false)}
              aria-label="Expand documentation sidebar"
              title="Expand documentation sidebar"
              className="flex size-10 flex-col items-center justify-center gap-0.5 border border-mathua-border bg-mathua-surface font-mono text-sm text-mathua-blue hover:border-mathua-blue"
            >
              <span aria-hidden="true">λ</span>
              <ChevronsRight size={10} className="text-mathua-muted" />
            </button>
            <button
              type="button"
              onClick={() => setSearchOpen(true)}
              aria-label="Search documentation"
              title="Search documentation (Ctrl+K)"
              className="flex size-10 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
            >
              <Search size={14} aria-hidden="true" />
            </button>
          </aside>
        ) : (
          <aside className="hidden lg:block w-[228px] shrink-0 sticky top-24 self-start max-h-[calc(100dvh-7rem)] overflow-y-auto border-r border-mathua-border pr-6">
            <div className="mb-5 flex items-center gap-2">
              <button
                type="button"
                onClick={() => setSearchOpen(true)}
                aria-label="Search documentation"
                className="flex min-h-[38px] min-w-0 flex-1 items-center justify-between gap-2 border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-muted transition-colors hover:border-mathua-blue hover:text-mathua-primary"
              >
                <span className="inline-flex items-center gap-2 truncate">
                  <Search size={14} aria-hidden="true" />
                  <span>Search docs</span>
                </span>
                <kbd className="border border-mathua-border px-1.5 py-0.5 text-[10px] text-mathua-muted">Ctrl+K</kbd>
              </button>
              <button
                type="button"
                onClick={() => setDesktopCollapsed(true)}
                aria-label="Collapse documentation sidebar"
                title="Collapse documentation sidebar"
                className="flex size-[38px] shrink-0 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
              >
                <ChevronsLeft size={14} aria-hidden="true" />
              </button>
            </div>

            <DocsNavList pathname={pathname} />
          </aside>
        )}

        {/* Center content + right TOC column */}
        <div className="min-w-0 flex-1">{children}</div>
      </div>

      <DocsSearchModal open={searchOpen} onClose={() => setSearchOpen(false)} />
    </div>
  )
}
