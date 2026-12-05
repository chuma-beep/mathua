'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import SettingsSearch from '../../components/settings/SettingsSearch'
import SettingsTabs from '../../components/settings/SettingsTabs'
import LearningSettings from '../../components/settings/LearningSettings'
import ProfileSettings from '../../components/settings/ProfileSettings'
import NotificationsSettings from '../../components/settings/NotificationsSettings'
import PrivacySettings from '../../components/settings/PrivacySettings'
import ConnectionsSettings from '../../components/settings/ConnectionsSettings'
import AccountSecuritySettings from '../../components/settings/AccountSecuritySettings'
import BillingSettings from '../../components/settings/BillingSettings'
import {
  getBillingStatus,
  getConfig,
  getIdentities,
  getNotificationPreferences,
  getScores,
  getSettings,
  listPushDevices,
  OAUTH_LABELS,
  updateSettings,
  type BillingStatus,
  type NotificationDevice,
  type NotificationPreferences,
  type OAuthProvider,
  type UserSettings,
} from '../../lib/api'
import { getUserInfo, isLoggedIn } from '../../lib/auth'
import {
  resolveInitialTab,
  SETTINGS_TABS,
  type SettingsSearchItem,
  type SettingsTabKey,
} from '../../lib/settingsIndex'

type LeaderboardPrivacy = NonNullable<UserSettings['leaderboard_privacy']>
type FriendsVisibility = NonNullable<UserSettings['friends_visibility']>

function scrollToTarget(id: string) {
  const el = document.getElementById(id)
  if (!el) return
  const reduced =
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const top = el.getBoundingClientRect().top + window.scrollY - 96
  window.scrollTo({ top: Math.max(0, top), behavior: reduced ? 'auto' : 'smooth' })
}

export default function SettingsPage() {
  const { push } = useRouter()
  const [activeTab, setActiveTab] = useState<SettingsTabKey>('learning')
  const [highlightedId, setHighlightedId] = useState('')
  const highlightTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  const [settings, setSettings] = useState<UserSettings>({})
  const [dailyGoal, setDailyGoal] = useState(10)
  const [saved, setSaved] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [loading, setLoading] = useState(true)
  const [restricted, setRestricted] = useState(false)

  const [identities, setIdentities] = useState<{ provider: string; email: string }[]>([])
  const [providers, setProviders] = useState<OAuthProvider[]>([])
  const [friendsEnabled, setFriendsEnabled] = useState(false)

  const [notificationPrefs, setNotificationPrefs] = useState<NotificationPreferences | null>(null)
  const [notificationInitMsg, setNotificationInitMsg] = useState('')
  const [pushDevices, setPushDevices] = useState<NotificationDevice[]>([])

  const [billing, setBilling] = useState<BillingStatus | null>(null)

  const highlightTarget = useCallback((targetId: string) => {
    setHighlightedId(targetId)
    if (highlightTimerRef.current) clearTimeout(highlightTimerRef.current)
    highlightTimerRef.current = setTimeout(() => setHighlightedId(''), 2200)
    requestAnimationFrame(() => {
      requestAnimationFrame(() => scrollToTarget(targetId))
    })
  }, [])

  useEffect(() => {
    return () => {
      if (highlightTimerRef.current) clearTimeout(highlightTimerRef.current)
    }
  }, [])

  useEffect(() => {
    const syncFromLocation = () => {
      const resolved = resolveInitialTab(window.location.search, window.location.hash)
      setActiveTab(resolved.tab)
      if (resolved.targetId) {
        highlightTarget(resolved.targetId)
      }
    }
    syncFromLocation()
    window.addEventListener('hashchange', syncFromLocation)
    window.addEventListener('popstate', syncFromLocation)
    return () => {
      window.removeEventListener('hashchange', syncFromLocation)
      window.removeEventListener('popstate', syncFromLocation)
    }
  }, [highlightTarget])

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    getSettings()
      .then((s) => {
        setSettings(s)
        setLoading(false)
      })
      .catch((e) => {
        console.error('getSettings failed:', e)
        setLoading(false)
      })

    getIdentities().then(setIdentities).catch(() => {})
    getBillingStatus().then(setBilling).catch(() => {})

    const info = getUserInfo()
    if (info?.student_id) {
      getScores(info.student_id).then((s) => setDailyGoal(s.daily_xp_goal)).catch(() => {})
    }

    getConfig()
      .then((cfg) => {
        setFriendsEnabled(cfg?.friends_enabled === true)
        if (cfg && Array.isArray(cfg.providers)) {
          setProviders(cfg.providers.filter((p): p is OAuthProvider => p in OAUTH_LABELS))
        }
      })
      .catch(() => {})

    getNotificationPreferences()
      .then((prefs) => {
        setNotificationPrefs(prefs)
        if (prefs.push_enabled) {
          listPushDevices()
            .then(setPushDevices)
            .catch(() => setNotificationInitMsg('Push devices could not be loaded.'))
        }
      })
      .catch(() => setNotificationInitMsg('Notification preferences could not be loaded.'))
  }, [])

  const selectTab = (tab: SettingsTabKey) => {
    setActiveTab(tab)
    setHighlightedId('')
    if (typeof window !== 'undefined') {
      const nextUrl = tab === 'learning' ? '/settings' : `/settings?tab=${tab}`
      window.history.replaceState(null, '', nextUrl)
    }
  }

  const handleSearchSelect = (item: SettingsSearchItem) => {
    setActiveTab(item.tab)
    if (typeof window !== 'undefined') {
      window.history.replaceState(null, '', `/settings?tab=${item.tab}#${item.id}`)
    }
    highlightTarget(item.id)
  }

  const handleToggleTimer = async (checked: boolean) => {
    const next = { ...settings, show_timer: checked }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
      setSaveError('Couldn\u2019t save, check your connection and try again.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const handlePause = async (days: number | null) => {
    const next: UserSettings = { ...settings }
    if (days === null) {
      next.pause_until = null
    } else {
      const d = new Date()
      d.setUTCDate(d.getUTCDate() + days)
      next.pause_until = d.toISOString().slice(0, 10)
    }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
    }
  }

  const handleLeaderboardPrivacy = async (value: LeaderboardPrivacy) => {
    const previous = settings.leaderboard_privacy ?? 'named'
    if (previous === value) return
    const next: UserSettings = { ...settings, leaderboard_privacy: value }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      window.dispatchEvent(new Event('settings-changed'))
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
      setSettings((current) => ({ ...current, leaderboard_privacy: previous }))
      setSaveError('Couldn\u2019t save, check your connection and try again.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const handleFriendsVisibility = async (value: FriendsVisibility) => {
    const previous = settings.friends_visibility ?? 'friends'
    if (previous === value) return
    const next: UserSettings = { ...settings, friends_visibility: value }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      window.dispatchEvent(new Event('settings-changed'))
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
      setSettings((current) => ({ ...current, friends_visibility: previous }))
      setSaveError('Couldn\u2019t save, check your connection and try again.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-clip min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">
            Settings needs an account: your preferences are stored per account.
          </p>
          <Link
            href="/login"
            className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center"
          >
            Sign in
          </Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-clip min-w-0">
          <Loading label="LOADING SETTINGS" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  const activeMeta = SETTINGS_TABS.find((t) => t.key === activeTab) ?? SETTINGS_TABS[0]

  return (
    <AppShell>
      <div className="max-w-3xl mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-16 overflow-x-clip min-w-0">
        <section className="pt-8 min-w-0">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <button
              type="button"
              onClick={() => {
                if (window.history.length > 1) window.history.back()
                else push('/profile')
              }}
              className="text-mathua-secondary text-sm hover:text-mathua-primary"
            >
              ← Back
            </button>
            <div role="status" aria-live="polite" className="min-h-[18px]">
              {saved ? (
                <p className="text-mathua-green text-xs font-mono">Settings saved.</p>
              ) : saveError ? (
                <p className="text-mathua-red text-xs font-mono">{saveError}</p>
              ) : null}
            </div>
          </div>

          <header className="mb-5 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div className="min-w-0">
              <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-blue">Settings</p>
              <h1 className="mt-0.5 text-2xl sm:text-3xl font-normal tracking-tight text-mathua-primary">
                Preferences
              </h1>
            </div>
            <SettingsSearch onSelect={handleSearchSelect} />
          </header>

          <SettingsTabs activeTab={activeTab} onSelect={selectTab} />

          <div
            role="tabpanel"
            id={`settings-panel-${activeTab}`}
            aria-labelledby={`settings-tab-${activeTab}`}
            className="min-w-0"
          >
            <p className="mb-4 text-xs text-mathua-muted">{activeMeta.description}</p>

            {activeTab === 'learning' && (
              <LearningSettings
                settings={settings}
                dailyGoal={dailyGoal}
                onDailyGoalSaved={setDailyGoal}
                onToggleTimer={(checked) => void handleToggleTimer(checked)}
                onPause={(days) => void handlePause(days)}
                highlightedId={highlightedId}
              />
            )}

            {activeTab === 'profile' && (
              <ProfileSettings
                settings={settings}
                onSettingsChange={setSettings}
                highlightedId={highlightedId}
              />
            )}

            {activeTab === 'notifications' && (
              <NotificationsSettings
                notificationPrefs={notificationPrefs}
                initialMsg={notificationInitMsg}
                pushDevices={pushDevices}
                onPrefsChange={setNotificationPrefs}
                onDevicesChange={setPushDevices}
                highlightedId={highlightedId}
              />
            )}

            {activeTab === 'privacy' && (
              <PrivacySettings
                settings={settings}
                friendsEnabled={friendsEnabled}
                onLeaderboardPrivacy={(value) => void handleLeaderboardPrivacy(value)}
                onFriendsVisibility={(value) => void handleFriendsVisibility(value)}
                highlightedId={highlightedId}
              />
            )}

            {activeTab === 'connections' && <ConnectionsSettings highlightedId={highlightedId} />}

            {activeTab === 'account' && (
              <AccountSecuritySettings
                identities={identities}
                providers={providers}
                onIdentitiesChange={setIdentities}
                highlightedId={highlightedId}
              />
            )}

            {activeTab === 'billing' && (
              <BillingSettings
                billing={billing}
                onBillingChange={setBilling}
                highlightedId={highlightedId}
              />
            )}
          </div>
        </section>
      </div>

      <Footer />
    </AppShell>
  )
}
