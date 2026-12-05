'use client'

import { useEffect, useState, type ReactNode } from 'react'
import Link from 'next/link'
import { useTheme } from '../../hooks/useTheme'
import {
  Bell,
  BookOpen,
  ChevronsLeft,
  ChevronsRight,
  Close,
  FileText,
  House,
  Network,
  Settings,
  Shield,
  SunMoon,
  User,
  type IconComponent,
} from '../icons'
import { Sheet, SheetClose, SheetContent, SheetTitle, SheetTrigger } from '../ui/sheet'
import SettingsSearch from './SettingsSearch'
import {
  SETTINGS_GROUPS,
  SETTINGS_TABS,
  type SettingsSearchItem,
  type SettingsTabKey,
} from '../../lib/settingsIndex'

const TAB_ICONS: Record<SettingsTabKey, IconComponent> = {
  learning: BookOpen,
  notifications: Bell,
  profile: User,
  privacy: Shield,
  account: Settings,
  connections: Network,
  billing: FileText,
}

interface SidebarContentProps {
  activeTab: SettingsTabKey
  onSelectTab: (tab: SettingsTabKey) => void
  collapsed: boolean
  onToggleCollapse?: () => void
  onNavigate?: () => void
  mounted: boolean
  toggleTheme: () => void
  userName?: string
  userHandle?: string
}

function SettingsSidebarContent({
  activeTab,
  onSelectTab,
  collapsed,
  onToggleCollapse,
  onNavigate,
  mounted,
  toggleTheme,
  userName,
  userHandle,
}: SidebarContentProps) {
  return (
    <>
      <div
        className={`flex h-16 items-center border-b border-mathua-border ${
          collapsed ? 'justify-center px-1' : 'justify-between px-4'
        }`}
      >
        <Link
          href="/profile"
          onClick={onNavigate}
          className="flex min-w-0 items-center gap-2.5 no-underline"
        >
          <span aria-hidden="true" className="font-mono text-lg text-mathua-blue">
            λ
          </span>
          {!collapsed && (
            <span className="min-w-0">
              <span className="block font-mono text-xs uppercase tracking-wider text-mathua-primary">
                Mathua
              </span>
              <span className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Settings
              </span>
            </span>
          )}
        </Link>
        {onToggleCollapse && (
          <button
            type="button"
            onClick={onToggleCollapse}
            aria-label={collapsed ? 'Expand settings navigation' : 'Collapse settings navigation'}
            aria-expanded={!collapsed}
            title={collapsed ? 'Expand settings navigation' : 'Collapse settings navigation'}
            className="flex h-8 w-8 shrink-0 items-center justify-center text-mathua-secondary hover:text-mathua-blue"
          >
            {collapsed ? (
              <ChevronsRight size={15} isAnimated={false} />
            ) : (
              <ChevronsLeft size={15} isAnimated={false} />
            )}
          </button>
        )}
      </div>

      <div className="border-b border-mathua-border px-3 py-2.5">
        <Link
          href="/profile"
          onClick={onNavigate}
          title={collapsed ? 'Back to Mathua' : undefined}
          className={`flex h-9 items-center gap-2 font-mono text-xs text-mathua-secondary hover:text-mathua-blue no-underline ${
            collapsed ? 'justify-center px-0' : 'px-2.5'
          }`}
        >
          <span aria-hidden="true">←</span>
          {!collapsed && <span>Back to Mathua</span>}
        </Link>
      </div>

      <nav
        aria-label="Settings sections"
        role="tablist"
        aria-orientation="vertical"
        className="min-h-0 flex-1 overflow-y-auto px-3 py-4"
      >
        <div className="space-y-5">
          {SETTINGS_GROUPS.map((group) => {
            const groupTabs = SETTINGS_TABS.filter((tab) => tab.group === group.key)
            return (
              <div key={group.key}>
                {!collapsed && (
                  <p className="px-2.5 pb-1.5 font-mono text-[9px] uppercase tracking-[0.18em] text-mathua-muted">
                    {group.label}
                  </p>
                )}
                <ul className="space-y-0.5">
                  {groupTabs.map((tab) => {
                    const isActive = activeTab === tab.key
                    const Icon = TAB_ICONS[tab.key]
                    return (
                      <li key={tab.key}>
                        <button
                          type="button"
                          role="tab"
                          id={`settings-tab-${tab.key}`}
                          aria-selected={isActive}
                          aria-controls={`settings-panel-${tab.key}`}
                          title={collapsed ? tab.label : undefined}
                          onClick={() => {
                            onSelectTab(tab.key)
                            onNavigate?.()
                          }}
                          className={`flex h-10 w-full items-center gap-2.5 font-mono text-xs transition-colors ${
                            collapsed ? 'justify-center px-0' : 'px-2.5 text-left'
                          } ${
                            isActive
                              ? 'bg-mathua-blue-faint text-mathua-blue border-l-2 border-mathua-blue'
                              : 'text-mathua-secondary hover:bg-mathua-surface-elevated hover:text-mathua-primary border-l-2 border-transparent'
                          }`}
                        >
                          <Icon size={15} isAnimated={false} />
                          {!collapsed && <span className="truncate">{tab.label}</span>}
                        </button>
                      </li>
                    )
                  })}
                </ul>
              </div>
            )
          })}
        </div>
      </nav>

      <div className="border-t border-mathua-border p-3 space-y-1">
        <Link
          href="/docs/connections"
          onClick={onNavigate}
          title={collapsed ? 'Connections guide' : undefined}
          className={`flex h-9 items-center gap-2.5 font-mono text-xs text-mathua-secondary hover:text-mathua-blue no-underline ${
            collapsed ? 'justify-center px-0' : 'px-2.5'
          }`}
        >
          <BookOpen size={15} isAnimated={false} />
          {!collapsed && <span>Connections guide</span>}
        </Link>
        {mounted && (
          <button
            type="button"
            onClick={toggleTheme}
            aria-label="Toggle theme"
            title={collapsed ? 'Toggle theme' : undefined}
            className={`flex h-9 w-full items-center gap-2.5 font-mono text-xs text-mathua-secondary hover:text-mathua-blue ${
              collapsed ? 'justify-center px-0' : 'px-2.5'
            }`}
          >
            <SunMoon size={15} isAnimated={false} />
            {!collapsed && <span>Toggle theme</span>}
          </button>
        )}
        {!collapsed && (userName || userHandle) && (
          <div className="pt-2 px-2.5">
            <p className="truncate font-mono text-[11px] text-mathua-primary">{userName || userHandle}</p>
            {userHandle && (
              <p className="truncate font-mono text-[10px] text-mathua-muted">@{userHandle}</p>
            )}
          </div>
        )}
      </div>
    </>
  )
}

interface SettingsShellProps {
  activeTab: SettingsTabKey
  onSelectTab: (tab: SettingsTabKey) => void
  onSearchSelect: (item: SettingsSearchItem) => void
  title: string
  description: string
  statusText?: string
  statusError?: string
  userName?: string
  userHandle?: string
  children: ReactNode
}

export default function SettingsShell({
  activeTab,
  onSelectTab,
  onSearchSelect,
  title,
  description,
  statusText,
  statusError,
  userName,
  userHandle,
  children,
}: SettingsShellProps) {
  const { mounted, toggleTheme } = useTheme()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [collapsed, setCollapsed] = useState(false)

  useEffect(() => {
    try {
      setCollapsed(localStorage.getItem('mathua_settings_sidebar') === 'collapsed')
    } catch {
      /* ignore */
    }
  }, [])

  const toggleCollapsed = () => {
    setCollapsed((current) => {
      const next = !current
      try {
        localStorage.setItem('mathua_settings_sidebar', next ? 'collapsed' : 'expanded')
      } catch {
        /* ignore */
      }
      return next
    })
  }

  return (
    <div className="min-h-screen bg-mathua-bg text-mathua-primary">
      {/* Desktop dedicated full-height Settings sidebar */}
      <aside
        className={`fixed inset-y-0 left-0 z-30 hidden flex-col border-r border-mathua-border bg-mathua-surface transition-[width] duration-150 ease-out motion-reduce:transition-none md:flex ${
          collapsed ? 'w-14' : 'w-64'
        }`}
      >
        <SettingsSidebarContent
          activeTab={activeTab}
          onSelectTab={onSelectTab}
          collapsed={collapsed}
          onToggleCollapse={toggleCollapsed}
          mounted={mounted}
          toggleTheme={toggleTheme}
          userName={userName}
          userHandle={userHandle}
        />
      </aside>

      {/* Main Settings workspace */}
      <div
        className={`min-h-screen flex flex-col transition-[padding] duration-150 ease-out motion-reduce:transition-none ${
          collapsed ? 'md:pl-14' : 'md:pl-64'
        }`}
      >
        {/* Mobile header bar */}
        <header className="sticky top-0 z-20 border-b border-mathua-border bg-mathua-surface md:hidden">
          <div className="flex h-14 items-center justify-between gap-2 px-4">
            <div className="flex items-center gap-2.5 min-w-0">
              <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
                <SheetTrigger asChild>
                  <button
                    type="button"
                    aria-label="Open settings navigation"
                    className="inline-flex h-10 items-center gap-2 border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
                  >
                    <span className="flex flex-col items-center justify-center leading-none" aria-hidden="true">
                      <span className="font-mono text-xs text-mathua-blue">λ</span>
                      <ChevronsRight size={10} isAnimated={false} className="text-mathua-muted" />
                    </span>
                    <span className="truncate">{title}</span>
                  </button>
                </SheetTrigger>
                <SheetContent side="left" className="w-64 border-r border-mathua-border bg-mathua-surface p-0">
                  <SheetTitle className="sr-only">Settings navigation</SheetTitle>
                  <SheetClose
                    aria-label="Close settings navigation"
                    className="absolute right-2 top-3 z-10 flex h-9 w-9 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
                  >
                    <Close size={16} isAnimated={false} />
                  </SheetClose>
                  <div className="flex h-full flex-col">
                    <SettingsSidebarContent
                      activeTab={activeTab}
                      onSelectTab={onSelectTab}
                      collapsed={false}
                      onNavigate={() => setMobileOpen(false)}
                      mounted={mounted}
                      toggleTheme={toggleTheme}
                      userName={userName}
                      userHandle={userHandle}
                    />
                  </div>
                </SheetContent>
              </Sheet>
            </div>
            <Link
              href="/profile"
              className="flex h-10 items-center gap-1.5 font-mono text-xs text-mathua-secondary hover:text-mathua-blue no-underline shrink-0"
            >
              <House size={14} isAnimated={false} />
              <span>App</span>
            </Link>
          </div>
        </header>

        {/* Top workspace bar with active title + setting-level search */}
        <div className="sticky top-14 md:top-0 z-10 border-b border-mathua-border bg-mathua-bg">
          <div className="mx-auto flex w-full max-w-5xl flex-col gap-3 px-4 py-4 sm:px-8 lg:flex-row lg:items-center lg:justify-between">
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-3">
                <h1 className="text-xl sm:text-2xl font-normal tracking-tight text-mathua-primary">
                  {title}
                </h1>
                <div role="status" aria-live="polite" className="min-h-[16px]">
                  {statusText ? (
                    <span className="font-mono text-xs text-mathua-green">{statusText}</span>
                  ) : statusError ? (
                    <span className="font-mono text-xs text-mathua-red">{statusError}</span>
                  ) : null}
                </div>
              </div>
              <p className="mt-0.5 text-xs text-mathua-muted">{description}</p>
            </div>
            <SettingsSearch onSelect={onSearchSelect} />
          </div>
        </div>

        {/* Wide breathable content workspace */}
        <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-6 sm:px-8 sm:py-8 min-w-0">
          {children}
        </main>
      </div>
    </div>
  )
}
