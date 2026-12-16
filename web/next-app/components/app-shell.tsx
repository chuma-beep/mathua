'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { AppSidebar, type AppSidebarProps } from './app-sidebar'
import { Bell, ChevronsRight } from './icons'
import BottomTabs from './BottomTabs'
import { SidebarInset, SidebarProvider, SidebarTrigger } from './ui/sidebar'
import { useAuthState } from '../hooks/useAuthState'
import { useMyLeagueFrame } from '../hooks/useMyLeagueFrame'
import { canOpenAdminConsole } from '../lib/auth'
import { adminOverview, getConfig, getDueReviews, getEntitlements, getNotificationUnreadCount, getSettings, listAnnouncements, listMyReports, type AccountBadgeKind } from '../lib/api'
import { resolveAccountBadge } from './AccountBadge'
import { ensureGuestToken } from '../lib/auth'
import { resolveAvatar } from '../lib/dicebear'

type AppShellProps = {
  children: React.ReactNode
  defaultSidebarOpen?: boolean
  hideMobileHeader?: boolean
  hideBottomTabs?: boolean
} & Partial<AppSidebarProps>

// The product chrome. Public pages keep Header; the signed-in app uses the
// sidebar that /profile already proved. Every page that adopts this shell gets
// the same mobile trigger, the same rail and the same bottom tabs, so no branch
// can quietly ship without navigation.
export default function AppShell({
  children,
  defaultSidebarOpen,
  hideMobileHeader = false,
  hideBottomTabs = false,
  ...overrides
}: AppShellProps) {
  const { loggedIn, user } = useAuthState()
  const leagueFrame = useMyLeagueFrame(loggedIn, user)
  const [dueReviews, setDueReviews] = useState<number | undefined>(undefined)
  const [avatarUrl, setAvatarUrl] = useState<string | undefined>(undefined)
  const [avatarPreset, setAvatarPreset] = useState<number | null>(null)
  // Leaderboard navigation follows the same setting the server reads to anonymise
  // the rows. Default true so a slow or failed settings call never removes a
  // destination the learner has not actually turned off.
  const [showLeaderboards, setShowLeaderboards] = useState(true)
  const [showFriends, setShowFriends] = useState(false)
  const [notificationUnread, setNotificationUnread] = useState(0)
  const [adminReports, setAdminReports] = useState(0)
  const [hasPlus, setHasPlus] = useState<boolean | undefined>(undefined)
  const [rawBadge, setRawBadge] = useState<AccountBadgeKind | null>(null)
  const [showBadges, setShowBadges] = useState(true)

  useEffect(() => {
    if (!loggedIn || !user) {
      setAvatarUrl(undefined)
      setAvatarPreset(null)
      setShowLeaderboards(true)
      setShowBadges(true)
      return
    }
    let live = true
    const load = () => {
      getSettings()
        .then((settings) => {
          if (!live) return
          const resolved = resolveAvatar(user, settings)
          setAvatarPreset(resolved.preset ?? null)
          setAvatarUrl(resolved.url)
          setShowLeaderboards(settings.leaderboard_privacy !== 'hidden')
          setShowBadges(settings.show_badges !== false)
        })
        .catch(() => {
          // The generated seed avatar is still a usable fallback, and a failed
          // settings read cannot be evidence that leaderboards were turned off.
          if (live) setShowLeaderboards(true)
        })
    }
    load()
    window.addEventListener('settings-changed', load)
    return () => {
      live = false
      window.removeEventListener('settings-changed', load)
    }
  }, [loggedIn, user])

  useEffect(() => {
    // The friends surface is server-gated. A failed read must not be treated as
    // "disabled" for the rest of the session: a challenge page, a sleeping
    // connection or a deploy in progress would then hide the entry until the
    // next full reload. Retry on failure and re-check when the tab returns.
    let live = true
    let timer: ReturnType<typeof setTimeout> | undefined
    const load = () => {
      getConfig()
        .then((cfg) => {
          if (!live || !cfg) {
            if (live) timer = setTimeout(load, 3000)
            return
          }
          setShowFriends(cfg.friends_enabled === true)
        })
        .catch(() => {
          if (live) timer = setTimeout(load, 3000)
        })
    }
    load()
    const onVisible = () => {
      if (document.visibilityState === 'visible') load()
    }
    window.addEventListener('focus', load)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      live = false
      if (timer) clearTimeout(timer)
      window.removeEventListener('focus', load)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [])

  useEffect(() => {
    if (!loggedIn) {
      setHasPlus(false)
      setRawBadge(null)
      return
    }
    let live = true
    getEntitlements()
      .then((ent) => {
        if (!live) return
        setHasPlus(Boolean(ent?.premium))
        setRawBadge(resolveAccountBadge(ent))
      })
      .catch(() => {
        // Leave undefined on transient failure so subscribers do not see upgrade chrome.
      })
    return () => {
      live = false
    }
  }, [loggedIn])

  useEffect(() => {
    if (!loggedIn) {
      setDueReviews(0)
      return
    }
    let live = true
    getDueReviews()
      .then((data) => {
        if (live) setDueReviews(data.count)
      })
      .catch(() => {
        // The badge is an extra. A failed count must not take the shell down.
      })
    return () => {
      live = false
    }
  }, [loggedIn])

  useEffect(() => {
    // A push opens with ?ntf=<id> so the worker does not need to know which
    // learner is signed in. A signed-out click is kept in session storage and
    // reported after sign-in, which is the only way that click is ever counted.
    let id = ''
    try {
      id = new URLSearchParams(window.location.search).get('ntf') ?? ''
    } catch { /* no window in some test harnesses */ }
    if (!loggedIn) {
      if (id) {
        try {
          sessionStorage.setItem('mathua_pending_ntf', id)
        } catch { /* storage can be disabled */ }
      }
      return
    }
    if (!id) {
      try {
        id = sessionStorage.getItem('mathua_pending_ntf') ?? ''
      } catch { /* storage can be disabled */ }
    }
    if (!id) return
    try {
      sessionStorage.removeItem('mathua_pending_ntf')
    } catch { /* storage can be disabled */ }
    void import('../lib/api')
      .then(api => api.reportNotificationClick(id))
      .then(() => {
        // The report returns the remaining unread count. The badge effect reads
        // it only when something tells it to, so say so.
        window.dispatchEvent(new Event('notifications-changed'))
      })
      .catch(() => {})
      .finally(() => {
        // Drop the parameter after the report settles so a refresh cannot count
        // the same click twice, and so a failure can still be retried by hand.
        try {
          const url = new URL(window.location.href)
          url.searchParams.delete('ntf')
          window.history.replaceState({}, '', url.toString())
        } catch { /* history is best effort */ }
      })
  }, [loggedIn])

  useEffect(() => {
    // Guests hold a guest token, so the announcement feed and the counts are
    // reachable for them too. Skipping this when not logged in meant a guest
    // never saw a product announcement.
    let live = true
    const load = async () => {
      const [reports, announcements, notifications] = await Promise.allSettled([
        listMyReports(),
        listAnnouncements().catch(async (cause) => {
          const minted = await ensureGuestToken().catch(() => false)
          if (!minted) throw cause
          return listAnnouncements()
        }),
        getNotificationUnreadCount(),
      ])
      if (!live) return
      let total = 0
      let loaded = false
      if (reports.status === 'fulfilled') {
        total += reports.value.unread
        loaded = true
      }
      if (announcements.status === 'fulfilled') {
        total += announcements.value.unread
        loaded = true
      }
      if (notifications.status === 'fulfilled') {
        total += notifications.value
        loaded = true
      }
      // A failed count must not take the shell down.
      if (loaded) setNotificationUnread(total)
    }
    void load()
    const onVisible = () => {
      if (document.visibilityState === 'visible') void load()
    }
    window.addEventListener('report-updates-changed', load)
    window.addEventListener('announcements-changed', load)
    window.addEventListener('notifications-changed', load)
    window.addEventListener('focus', load)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      live = false
      window.removeEventListener('report-updates-changed', load)
      window.removeEventListener('announcements-changed', load)
      window.removeEventListener('notifications-changed', load)
      window.removeEventListener('focus', load)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [loggedIn])

  useEffect(() => {
    if (!loggedIn || !user || !canOpenAdminConsole(user.role)) {
      setAdminReports(0)
      return
    }
    let live = true
    const load = () => {
      adminOverview()
        .then((data) => {
          if (live) setAdminReports(data.reports.outstanding)
        })
        .catch(() => {
          // The moderation count is an extra. A failed call must not take the
          // shell down or leave a stale dot on screen.
          if (live) setAdminReports(0)
        })
    }
    void load()
    const onVisible = () => {
      if (document.visibilityState === 'visible') void load()
    }
    window.addEventListener('focus', load)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      live = false
      window.removeEventListener('focus', load)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [loggedIn, user])

  return (
    <>
      <SidebarProvider defaultOpen={defaultSidebarOpen}>
        <AppSidebar
          name={overrides.name ?? user?.name ?? 'Guest'}
          studentId={overrides.studentId ?? user?.student_id ?? 'guest'}
          isAdmin={overrides.isAdmin ?? canOpenAdminConsole(user?.role)}
          username={overrides.username ?? user?.username}
          level={overrides.level ?? user?.level}
          streak={overrides.streak ?? user?.current_streak}
          avatarUrl={overrides.avatarUrl ?? avatarUrl}
          avatarPreset={overrides.avatarPreset !== undefined ? overrides.avatarPreset : avatarPreset}
          leagueTier={overrides.leagueTier !== undefined ? overrides.leagueTier : leagueFrame.tier}
          leagueWeeklyXp={overrides.leagueWeeklyXp !== undefined ? overrides.leagueWeeklyXp : leagueFrame.xp}
          dueReviews={overrides.dueReviews ?? dueReviews}
          showLeaderboards={overrides.showLeaderboards ?? showLeaderboards}
          showFriends={overrides.showFriends ?? showFriends}
          notificationUnread={overrides.notificationUnread ?? notificationUnread}
          adminReports={overrides.adminReports ?? adminReports}
          hasPlus={overrides.hasPlus !== undefined ? overrides.hasPlus : hasPlus}
          accountBadge={
            overrides.accountBadge !== undefined
              ? overrides.accountBadge
              : showBadges
                ? rawBadge
                : null
          }
        />
        <SidebarInset>
          {!hideMobileHeader && (
            <div className="mb-2 flex items-center justify-between md:hidden px-4 sm:px-6 pt-8">
              <SidebarTrigger variant="ghost" className="flex-col gap-0.5">
                <span aria-hidden="true" className="font-mono text-sm text-mathua-blue">λ</span>
                <ChevronsRight size={10} className="text-mathua-muted" />
              </SidebarTrigger>
              <Link
                href="/my-reports"
                aria-label={
                  notificationUnread === 0
                    ? 'Notifications'
                    : notificationUnread === 1
                      ? '1 unread notification'
                      : `${notificationUnread} unread notifications`
                }
                title="Open notifications"
                className="relative flex h-11 w-11 items-center justify-center text-mathua-muted hover:text-mathua-blue"
              >
                <Bell />
                {notificationUnread > 0 && (
                  <span
                    className="absolute right-2 top-2 h-2 w-2 rounded-full bg-mathua-red"
                    aria-hidden="true"
                  />
                )}
              </Link>
            </div>
          )}
          {/* A block child keeps page wrappers with mx-auto centred and full
              width. As flex items their auto margins would shrink-wrap them.
              It also fills the inset and pushes a direct footer to the bottom,
              so a short page never leaves empty background under the footer.
              The content grows, rather than the footer's margin being auto,
              because auto margin would swallow the footer's own top margin on
              a tall page and leave the footer touching the last section. */}
          <div className="flex w-full min-w-0 flex-1 flex-col [&>*]:w-full [&>*:first-child:not(footer)]:grow">{children}</div>
        </SidebarInset>
      </SidebarProvider>
      {!hideBottomTabs && <BottomTabs />}
    </>
  )
}
