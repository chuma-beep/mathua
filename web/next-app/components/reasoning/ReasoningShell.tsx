'use client'

import { type ReactNode } from 'react'
import Link from 'next/link'
import { useTheme } from '../../hooks/useTheme'
import AppShell from '../app-shell'
import {
  ChevronsLeft,
  ChevronsRight,
  Close,
  Layers,
  PanelLeft,
  SunMoon,
} from '../icons'
import { Sheet, SheetClose, SheetContent, SheetTitle, SheetTrigger } from '../ui/sheet'
import { SidebarTrigger } from '../ui/sidebar'
import AIModelButton from '../ai/AIModelButton'
import type { ReasoningWorkspaceTab } from './types'

interface ReasoningShellProps {
  activeTab: ReasoningWorkspaceTab
  onSelectTab: (tab: ReasoningWorkspaceTab) => void
  solvedCount: number
  totalCount: number
  isSampler: boolean
  lockedTotal: number
  visibleCount: number
  loggedIn: boolean
  loading: boolean
  browserCollapsed: boolean
  onToggleBrowserCollapsed: () => void
  mobileBrowserOpen: boolean
  onMobileBrowserOpenChange: (open: boolean) => void
  mobileBrowserContent?: ReactNode
  banner?: ReactNode
  children: ReactNode
}

export default function ReasoningShell({
  activeTab,
  onSelectTab,
  solvedCount,
  totalCount,
  isSampler,
  lockedTotal,
  visibleCount,
  loggedIn,
  loading,
  browserCollapsed,
  onToggleBrowserCollapsed,
  mobileBrowserOpen,
  onMobileBrowserOpenChange,
  mobileBrowserContent,
  banner,
  children,
}: ReasoningShellProps) {
  const { mounted, toggleTheme } = useTheme()

  const showWorkspaceControls = loggedIn && !loading

  const tabButtonClass = (active: boolean) =>
    `h-9 md:h-8 px-2 sm:px-3.5 font-mono text-[11px] transition-colors truncate ${
      active
        ? 'bg-mathua-blue-faint text-mathua-blue'
        : 'text-mathua-secondary hover:text-mathua-primary'
    }`

  return (
    <AppShell defaultSidebarOpen={false} hideMobileHeader hideBottomTabs>
      <div className="min-h-dvh flex flex-col bg-mathua-bg text-mathua-primary overflow-x-clip">
        {/* Dedicated workspace top bar: 2 clean rows on mobile (< md), 1 sleek row on md+ */}
        <header className="sticky top-0 z-30 shrink-0 border-b border-mathua-border bg-mathua-surface">
          <div className="flex h-12 md:h-14 items-center justify-between gap-2 px-3 sm:px-5">
            {/* Left: Sidebar toggle, Brand, back link and desktop list toggle */}
            <div className="flex items-center gap-2 sm:gap-3 min-w-0">
              <SidebarTrigger
                variant="outline"
                aria-label="Toggle Mathua sidebar"
                title="Toggle Mathua sidebar"
                className="h-8 w-8 min-h-0 min-w-0 shrink-0 rounded-none border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                <PanelLeft size={14} isAnimated={false} />
              </SidebarTrigger>
              <Link
              href="/profile"
              className="inline-flex h-9 items-center gap-1.5 sm:gap-2 font-mono text-xs text-mathua-secondary hover:text-mathua-blue no-underline shrink-0"
              aria-label="Back to Mathua"
            >
              <span aria-hidden="true" className="font-mono text-base text-mathua-blue">
                λ
              </span>
              <span aria-hidden="true">←</span>
              <span className="hidden sm:inline">Mathua</span>
            </Link>

            <span aria-hidden="true" className="h-4 w-px bg-mathua-border shrink-0" />

            <div className="flex items-center gap-2 min-w-0">
              <h1 className="truncate font-mono text-xs uppercase tracking-wider text-mathua-primary">
                Reasoning Lab
              </h1>
              {showWorkspaceControls && activeTab === 'practice' && (
                <button
                  type="button"
                  onClick={onToggleBrowserCollapsed}
                  aria-label={browserCollapsed ? 'Show exercise list' : 'Hide exercise list'}
                  aria-expanded={!browserCollapsed}
                  title={browserCollapsed ? 'Show exercise list' : 'Hide exercise list'}
                  className="hidden lg:inline-flex h-8 items-center gap-1.5 border border-mathua-border bg-mathua-bg px-2 font-mono text-[10px] uppercase tracking-wider text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue shrink-0"
                >
                  {browserCollapsed ? (
                    <>
                      <ChevronsRight size={13} isAnimated={false} />
                      <span>Exercises ({visibleCount})</span>
                    </>
                  ) : (
                    <>
                      <ChevronsLeft size={13} isAnimated={false} />
                      <span>Hide list</span>
                    </>
                  )}
                </button>
              )}
            </div>
          </div>

          {/* Center tabs on md+ screens */}
          {showWorkspaceControls && (
            <div
              role="tablist"
              aria-label="Reasoning Lab views"
              className="hidden md:flex items-center border border-mathua-border bg-mathua-bg p-0.5 shrink-0"
            >
              <button
                type="button"
                role="tab"
                aria-selected={activeTab === 'practice'}
                onClick={() => onSelectTab('practice')}
                className={tabButtonClass(activeTab === 'practice')}
              >
                Drills
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={activeTab === 'tutor'}
                onClick={() => onSelectTab('tutor')}
                className={tabButtonClass(activeTab === 'tutor')}
              >
                Socratic Tutor
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={activeTab === 'progress'}
                onClick={() => onSelectTab('progress')}
                className={tabButtonClass(activeTab === 'progress')}
              >
                Progress
                {totalCount > 0 && (
                  <span className="ml-1.5 text-[10px] text-mathua-muted">
                    {solvedCount}/{totalCount}
                  </span>
                )}
              </button>
            </div>
          )}

          {/* Right: Mobile exercise drawer trigger, sampler badge and theme toggle */}
          <div className="flex items-center gap-1.5 sm:gap-2 shrink-0">
            {showWorkspaceControls && activeTab === 'practice' && mobileBrowserContent && (
              <Sheet open={mobileBrowserOpen} onOpenChange={onMobileBrowserOpenChange}>
                <SheetTrigger asChild>
                  <button
                    type="button"
                    aria-label="Open exercise list"
                    className="inline-flex lg:hidden h-9 items-center gap-1.5 border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue"
                  >
                    <Layers size={13} isAnimated={false} />
                    <span>List ({visibleCount})</span>
                  </button>
                </SheetTrigger>
                <SheetContent
                  side="left"
                  className="flex h-dvh max-h-dvh w-[90vw] max-w-sm flex-col border-r border-mathua-border bg-mathua-surface p-0"
                >
                  <SheetTitle className="sr-only">Reasoning exercises</SheetTitle>
                  <div className="flex h-12 shrink-0 items-center justify-between border-b border-mathua-border px-4">
                    <span className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
                      Exercises ({visibleCount})
                    </span>
                    <SheetClose
                      aria-label="Close exercise list"
                      className="flex h-9 w-9 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
                    >
                      <Close size={15} isAnimated={false} />
                    </SheetClose>
                  </div>
                  <div className="min-h-0 flex-1 overflow-hidden flex flex-col">
                    {mobileBrowserContent}
                  </div>
                </SheetContent>
              </Sheet>
            )}

            {showWorkspaceControls && (
              <AIModelButton
                taskKey={activeTab === 'tutor' ? 'socratic_tutor' : 'reasoning_coach'}
                taskLabel={activeTab === 'tutor' ? 'Socratic Tutor' : 'Socratic Reasoning'}
                compact
              />
            )}

            {showWorkspaceControls && isSampler && (
              <Link
                href="/settings?tab=billing"
                className="hidden md:inline-flex h-8 items-center border border-mathua-blue bg-mathua-blue-faint px-2.5 font-mono text-[10px] uppercase tracking-wider text-mathua-blue no-underline hover:bg-mathua-surface"
                title={`3 free preview exercises, ${lockedTotal} more with Mathua Plus`}
              >
                Plus ({lockedTotal} locked)
              </Link>
            )}

            {mounted && (
              <button
                type="button"
                onClick={toggleTheme}
                aria-label="Toggle theme"
                title="Toggle theme"
                className="flex h-9 w-9 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                <SunMoon size={15} isAnimated={false} />
              </button>
            )}
          </div>
        </div>

        {/* Dedicated full-width 3-column tab row on mobile (< md) so nothing crowds or clips */}
        {showWorkspaceControls && (
          <div
            aria-label="Mobile Reasoning Lab views"
            className="grid grid-cols-3 border-t border-mathua-border bg-mathua-bg md:hidden"
          >
            <button
              type="button"
              aria-pressed={activeTab === 'practice'}
              onClick={() => onSelectTab('practice')}
              className={`h-10 border-r border-mathua-border px-2 font-mono text-[11px] transition-colors ${
                activeTab === 'practice'
                  ? 'bg-mathua-blue-faint text-mathua-blue'
                  : 'text-mathua-secondary'
              }`}
            >
              Drills
            </button>
            <button
              type="button"
              aria-pressed={activeTab === 'tutor'}
              onClick={() => onSelectTab('tutor')}
              className={`h-10 border-r border-mathua-border px-2 font-mono text-[11px] transition-colors ${
                activeTab === 'tutor'
                  ? 'bg-mathua-blue-faint text-mathua-blue'
                  : 'text-mathua-secondary'
              }`}
            >
              Tutor
            </button>
            <button
              type="button"
              aria-pressed={activeTab === 'progress'}
              onClick={() => onSelectTab('progress')}
              className={`h-10 px-2 font-mono text-[11px] transition-colors ${
                activeTab === 'progress'
                  ? 'bg-mathua-blue-faint text-mathua-blue'
                  : 'text-mathua-secondary'
              }`}
            >
              Progress
              {totalCount > 0 && (
                <span className="ml-1 text-[10px] text-mathua-muted">
                  {solvedCount}/{totalCount}
                </span>
              )}
            </button>
          </div>
        )}
      </header>

      {/* Optional slim top banner (Free sampler info or active ?concept= deep-link filter) */}
      {banner}

      {/* Main workspace body: natural window scroll (no viewport overflow-hidden lock) */}
      <main className="flex-1 flex flex-col min-w-0">
        {children}
      </main>
      </div>
    </AppShell>
  )
}
