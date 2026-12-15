'use client'

import { type ReactNode } from 'react'
import Link from 'next/link'
import { useTheme } from '../../hooks/useTheme'
import AIModelButton from '../ai/AIModelButton'
import AppShell from '../app-shell'
import {
  ChevronsLeft,
  ChevronsRight,
  Close,
  Layers,
  PanelLeft,
  Plus,
  SunMoon,
} from '../icons'
import { Sheet, SheetClose, SheetContent, SheetTitle, SheetTrigger } from '../ui/sheet'
import { SidebarTrigger } from '../ui/sidebar'

export type CourseMapperTab = 'home' | 'overview' | 'review' | 'plan' | 'tutor' | 'dashboard'

interface CourseMapperShellProps {
  activeTab: CourseMapperTab
  hasActiveCourse: boolean
  hasPlan: boolean
  mergePlanProgress: boolean
  topicsCount: number
  courseSwitcher?: ReactNode
  onSelectTab: (tab: CourseMapperTab) => void
  onOpenUpload?: () => void
  showRailToggle?: boolean
  railCollapsed?: boolean
  onToggleRailCollapsed?: () => void
  mobileRailOpen?: boolean
  onMobileRailOpenChange?: (open: boolean) => void
  mobileRailContent?: ReactNode
  children: ReactNode
}

function tabButtonClass(active: boolean) {
  return `h-8 px-3 font-mono text-[11px] uppercase tracking-wider transition-colors whitespace-nowrap ${
    active
      ? 'bg-mathua-blue text-white'
      : 'text-mathua-secondary hover:bg-mathua-surface-elevated hover:text-mathua-primary'
  }`
}

function mobileTabClass(active: boolean) {
  return `flex h-10 shrink-0 items-center justify-center px-3 font-mono text-[11px] uppercase tracking-wider border-b-2 transition-colors whitespace-nowrap ${
    active
      ? 'border-mathua-blue text-mathua-blue bg-mathua-bg'
      : 'border-transparent text-mathua-secondary hover:text-mathua-primary'
  }`
}

export default function CourseMapperShell({
  activeTab,
  hasActiveCourse,
  hasPlan,
  mergePlanProgress,
  topicsCount,
  courseSwitcher,
  onSelectTab,
  onOpenUpload,
  showRailToggle = false,
  railCollapsed = false,
  onToggleRailCollapsed,
  mobileRailOpen = false,
  onMobileRailOpenChange,
  mobileRailContent,
  children,
}: CourseMapperShellProps) {
  const { toggleTheme, mounted } = useTheme()

  const showCourseTabs = hasActiveCourse && activeTab !== 'home'

  const tabs: Array<{ id: CourseMapperTab; label: string; shortLabel?: string; badge?: string }> = [
    { id: 'overview', label: 'Overview' },
    { id: 'review', label: 'Topics', badge: String(topicsCount) },
    ...(hasPlan
      ? [{ id: 'plan' as const, label: mergePlanProgress ? 'Plan & progress' : 'Plan', shortLabel: 'Plan' }]
      : []),
    { id: 'tutor', label: 'Socratic Tutor', shortLabel: 'Tutor' },
    ...(hasPlan && !mergePlanProgress ? [{ id: 'dashboard' as const, label: 'Progress' }] : []),
  ]

  return (
    <AppShell defaultSidebarOpen={false} hideMobileHeader hideBottomTabs>
      <div className="min-h-dvh flex flex-col overflow-x-clip bg-mathua-bg text-mathua-primary">
        <header className="sticky top-0 z-30 shrink-0 border-b border-mathua-border bg-mathua-surface">
          {/* Row 1: Single-line nowrap workspace bar (never wraps on mobile) */}
          <div className="flex h-12 sm:h-14 flex-nowrap items-center justify-between gap-2 px-3 sm:px-5">
            {/* Left: Sidebar toggle + Exit to Mathua + Course Mapper title / Course Switcher */}
            <div className="flex min-w-0 flex-1 items-center gap-2 sm:gap-2.5 lg:flex-initial">
              <SidebarTrigger
                variant="outline"
                aria-label="Toggle Mathua sidebar"
                title="Toggle Mathua sidebar"
                className="h-8 w-8 min-h-0 min-w-0 shrink-0 rounded-none border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                <PanelLeft size={14} isAnimated={false} />
              </SidebarTrigger>
              <Link
              href="/learn"
              aria-label="Back to Mathua"
              className="inline-flex h-8 shrink-0 items-center gap-1 font-mono text-xs text-mathua-secondary no-underline transition-colors hover:text-mathua-blue"
            >
              <span aria-hidden="true" className="font-mono text-base text-mathua-blue">
                λ
              </span>
              <span aria-hidden="true">←</span>
              <span className="hidden md:inline">Mathua</span>
            </Link>

            <span aria-hidden="true" className="h-4 w-px shrink-0 bg-mathua-border" />

            {showCourseTabs && courseSwitcher ? (
              <div className="min-w-0 flex-1 lg:flex-initial">{courseSwitcher}</div>
            ) : (
              <button
                type="button"
                onClick={() => onSelectTab('home')}
                className="truncate font-mono text-xs uppercase tracking-wider text-mathua-primary hover:text-mathua-blue"
              >
                Course Mapper
              </button>
            )}
          </div>

          {/* Center: Course workspace tabs on lg+ */}
          {showCourseTabs && (
            <nav
              aria-label="Course sections"
              className="hidden lg:flex shrink-0 items-center border border-mathua-border bg-mathua-bg p-0.5"
            >
              {tabs.map((tab) => {
                const isActive = activeTab === tab.id
                return (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={() => onSelectTab(tab.id)}
                    aria-current={isActive ? 'page' : undefined}
                    className={tabButtonClass(isActive)}
                  >
                    {tab.label}
                    {tab.badge ? (
                      <span className={`ml-1.5 text-[10px] ${isActive ? 'text-white' : 'text-mathua-muted'}`}>
                        ({tab.badge})
                      </span>
                    ) : null}
                  </button>
                )
              })}
            </nav>
          )}

          {/* Right: Desktop rail toggle, inline AI model switcher, + Add course, Help, Theme */}
          <div className="flex shrink-0 items-center gap-1.5">
            {showRailToggle && onToggleRailCollapsed && (
              <button
                type="button"
                onClick={onToggleRailCollapsed}
                aria-label={railCollapsed ? 'Show syllabus rail' : 'Hide syllabus rail'}
                aria-expanded={!railCollapsed}
                title={railCollapsed ? 'Show syllabus rail' : 'Hide syllabus rail'}
                className="hidden lg:inline-flex h-8 shrink-0 items-center gap-1.5 border border-mathua-border bg-mathua-bg px-2 font-mono text-[10px] uppercase tracking-wider text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                {railCollapsed ? (
                  <>
                    <ChevronsLeft size={13} isAnimated={false} />
                    <span>Syllabus</span>
                  </>
                ) : (
                  <>
                    <span>Hide rail</span>
                    <ChevronsRight size={13} isAnimated={false} />
                  </>
                )}
              </button>
            )}

            <AIModelButton
              taskKey={
                activeTab === 'tutor'
                  ? 'socratic_tutor'
                  : activeTab === 'review'
                    ? 'course_map_structure'
                    : 'course_map_extract'
              }
              taskLabel={
                activeTab === 'tutor'
                  ? 'Socratic Tutor'
                  : activeTab === 'review'
                    ? 'Course Map Alignment'
                    : 'Course Outline Analysis'
              }
              compact
            />

            {onOpenUpload && (
              <button
                type="button"
                onClick={onOpenUpload}
                aria-label="Add course"
                title="Add course"
                className="inline-flex h-8 w-8 sm:w-auto items-center justify-center gap-1 border border-mathua-blue bg-mathua-bg sm:px-2.5 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint"
              >
                <Plus size={13} isAnimated={false} />
                <span className="hidden sm:inline">Add course</span>
              </button>
            )}

            <Link
              href="/course-mapper/help"
              className="hidden xl:inline-flex h-8 items-center border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[11px] text-mathua-secondary no-underline hover:border-mathua-blue hover:text-mathua-blue"
            >
              Help
            </Link>

            {mounted && (
              <button
                type="button"
                onClick={toggleTheme}
                aria-label="Toggle theme"
                title="Toggle theme"
                className="flex h-8 w-8 sm:h-9 sm:w-9 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                <SunMoon size={15} isAnimated={false} />
              </button>
            )}
          </div>
        </div>

        {/* Row 2: Mobile / tablet scrollable tab strip + pinned Syllabus trigger */}
        {showCourseTabs && (
          <div className="flex lg:hidden items-center border-t border-mathua-border bg-mathua-surface">
            <nav
              aria-label="Course sections mobile"
              className="flex min-w-0 flex-1 overflow-x-auto px-1.5"
            >
              {tabs.map((tab) => {
                const isActive = activeTab === tab.id
                return (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={() => onSelectTab(tab.id)}
                    aria-current={isActive ? 'page' : undefined}
                    className={mobileTabClass(isActive)}
                  >
                    <span>{tab.shortLabel ?? tab.label}</span>
                    {tab.badge ? (
                      <span className="ml-1 text-[10px] text-mathua-muted">({tab.badge})</span>
                    ) : null}
                  </button>
                )
              })}
            </nav>

            {showRailToggle && mobileRailContent && onMobileRailOpenChange && (
              <Sheet open={mobileRailOpen} onOpenChange={onMobileRailOpenChange}>
                <SheetTrigger asChild>
                  <button
                    type="button"
                    aria-label="Open course syllabus rail"
                    className="inline-flex h-10 shrink-0 items-center gap-1.5 border-l border-mathua-border bg-mathua-bg px-3 font-mono text-[11px] text-mathua-primary hover:text-mathua-blue"
                  >
                    <Layers size={13} isAnimated={false} />
                    <span>Syllabus</span>
                  </button>
                </SheetTrigger>
                <SheetContent
                  side="right"
                  className="flex h-dvh max-h-dvh w-[92vw] max-w-md flex-col border-l border-mathua-border bg-mathua-surface p-0"
                >
                  <SheetTitle className="sr-only">Course syllabus and topics</SheetTitle>
                  <div className="flex h-12 shrink-0 items-center justify-between border-b border-mathua-border px-4">
                    <span className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
                      Course syllabus
                    </span>
                    <SheetClose
                      aria-label="Close course syllabus rail"
                      className="flex h-8 w-8 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
                    >
                      <Close size={15} />
                    </SheetClose>
                  </div>
                  <div className="min-h-0 flex-1 overflow-y-auto p-4">{mobileRailContent}</div>
                </SheetContent>
              </Sheet>
            )}
          </div>
        )}
      </header>

      <main className="flex flex-1 flex-col min-w-0">{children}</main>
      </div>
    </AppShell>
  )
}
