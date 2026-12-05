'use client'

import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import DangerZone from '../../components/DangerZone'
import DeleteAccount from '../../components/DeleteAccount'
import DailyGoalControl from '../../components/DailyGoalControl'
import PlanEditor from '../../components/PlanEditor'
import { Input } from '@/components/ui/input'
import Footer from '../../components/Footer'
import { getSettings, getScores, updateSettings, updateProfileName, changePassword, uploadAvatar, deleteAvatar, avatarImageUrl, getIdentities, deleteIdentity, createLinkToken, requestEmailVerification, startOAuthLogin, getConfig, OAUTH_LABELS, type OAuthProvider, enableShare, disableShare, type UserSettings, getNotificationPreferences, updateNotificationPreferences, listPushDevices, revokePushDevice, type NotificationPreferences, type NotificationDevice, getBillingStatus, cancelSubscription, getBillingPortal, type BillingStatus } from '../../lib/api'
import { browserPushSupported, subscribeBrowserPush, unsubscribeBrowserPush } from '../../lib/push'
import { isLoggedIn, getUserInfo, setUserInfo } from '../../lib/auth'
import { DICEBEAR_STYLES, dicebearUrl, randomDicebear, type DicebearPick } from '../../lib/dicebear'
import { Switch } from '../../components/ui/switch'
import { Dices } from '../../components/icons'
import Loading from '../../components/Loading'
import Avatar from '../../components/Avatar'
import McpTokensSection from '../../components/settings/McpTokensSection'
import SettingsNav from '../../components/settings/SettingsNav'
import SettingsSearch from '../../components/settings/SettingsSearch'
import SettingsSectionCard from '../../components/settings/SettingsSectionCard'
import { SETTINGS_SECTIONS, filterSettingsSections } from '../../lib/settingsSearch'

type LeaderboardPrivacy = NonNullable<UserSettings['leaderboard_privacy']>
type FriendsVisibility = NonNullable<UserSettings['friends_visibility']>

const FRIENDS_VISIBILITY_CHOICES: { value: FriendsVisibility; label: string }[] = [
  { value: 'friends', label: 'Visible to friends' },
  { value: 'nobody', label: 'Turn off friends' },
]

// Three explicit choices, because the middle one is the point: a learner who
// wants to compete but not be named should not have to disappear from the board
// to get that. `named` is first so the default reads as the normal state.
const LEADERBOARD_PRIVACY_CHOICES: { value: LeaderboardPrivacy; label: string }[] = [
  { value: 'named', label: 'Show my name' },
  { value: 'anonymous', label: 'Show as anonymous' },
  { value: 'hidden', label: 'Turn off leaderboards' },
]

const STUDY_DAYS = [
  { value: 'mon', label: 'Mon' },
  { value: 'tue', label: 'Tue' },
  { value: 'wed', label: 'Wed' },
  { value: 'thu', label: 'Thu' },
  { value: 'fri', label: 'Fri' },
  { value: 'sat', label: 'Sat' },
  { value: 'sun', label: 'Sun' },
]

function minuteToClock(min: number): string {
  const hour = Math.floor(min / 60)
  const minute = min % 60
  return `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`
}

function clockToMinute(value: string): number {
  const [hour, minute] = value.split(':').map(Number)
  if (!Number.isFinite(hour) || !Number.isFinite(minute)) return 0
  return Math.max(0, Math.min(1439, hour * 60 + minute))
}

function toggleStudyDay(days: string, day: string): string {
  const current = new Set(days.split(',').map(d => d.trim()).filter(Boolean))
  if (current.has(day)) current.delete(day)
  else current.add(day)
  return STUDY_DAYS.map(d => d.value).filter(d => current.has(d)).join(',')
}

function billingDate(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' })
}

// The API reports "unknown" for a learner with no subscription record, which is
// the normal state of a free account rather than a fault. Naming it for what it
// is avoids showing a free learner a word that reads like a data problem.
function billingStatusLabel(billing: BillingStatus): string {
  if (!billing.status || billing.status === 'unknown') {
    return billing.plan === 'premium' ? 'active' : 'No subscription'
  }
  return billing.status.replace(/_/g, ' ')
}

export default function SettingsPage() {
  const { push } = useRouter()
  const [searchQuery, setSearchQuery] = useState('')
  const [settings, setSettings] = useState<UserSettings>({})
  const [dailyGoal, setDailyGoal] = useState(10)
  const [saved, setSaved] = useState(false)
  const [loading, setLoading] = useState(true)
  const [, setShareToken] = useState('')
  const [shareUrl, setShareUrl] = useState('')
  const [shareBusy, setShareBusy] = useState(false)
  const [restricted, setRestricted] = useState(false)
  const [copied, setCopied] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [nameBusy, setNameBusy] = useState(false)
  const [nameMsg, setNameMsg] = useState('')
  const [photoBusy, setPhotoBusy] = useState(false)
  const [photoMsg, setPhotoMsg] = useState('')
  const [photoVersion, setPhotoVersion] = useState<number | null>(null)
  const [pendingDice, setPendingDice] = useState<{ style: DicebearPick['style']; seed: string } | null>(null)
  const [imageBusy, setImageBusy] = useState(false)
  const [imageMsg, setImageMsg] = useState('')
  const [recoveryEmail, setRecoveryEmail] = useState('')
  const [cpCurrent, setCpCurrent] = useState('')
  const [cpNew, setCpNew] = useState('')
  const [cpBusy, setCpBusy] = useState(false)
  const [cpMsg, setCpMsg] = useState('')
  const [identities, setIdentities] = useState<{ provider: string; email: string }[]>([])
  const [idBusy, setIdBusy] = useState(false)
  const [idMsg, setIdMsg] = useState('')
  const [providers, setProviders] = useState<OAuthProvider[]>([])
  const [friendsEnabled, setFriendsEnabled] = useState(false)
  const [verifyMsg, setVerifyMsg] = useState('')
  const [verifyBusy, setVerifyBusy] = useState(false)
  const [notificationPrefs, setNotificationPrefs] = useState<NotificationPreferences | null>(null)
  const [notificationPrefsBusy, setNotificationPrefsBusy] = useState(false)
  const [notificationPrefsMsg, setNotificationPrefsMsg] = useState('')
  const [notificationTimezoneDraft, setNotificationTimezoneDraft] = useState('')
  const [pushSupported, setPushSupported] = useState<boolean | null>(null)
  const [pushDevices, setPushDevices] = useState<NotificationDevice[]>([])
  const [revokingDevice, setRevokingDevice] = useState('')
  const [billing, setBilling] = useState<BillingStatus | null>(null)
  const [confirmingCancel, setConfirmingCancel] = useState(false)
  const [canceling, setCanceling] = useState(false)
  const [cancelMessage, setCancelMessage] = useState('')
  const [portalBusy, setPortalBusy] = useState(false)
  const [portalMessage, setPortalMessage] = useState('')

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    getSettings().then(s => {
      setSettings(s)
      setLoading(false)
    }).catch((e) => {
      console.error('getSettings failed:', e)
      setLoading(false)
    })
    getIdentities().then(setIdentities).catch(() => {})
    // Billing is a read. A learner with no subscription, or a deployment with
    // no provider configured, gets a plain Free answer, and a failure here must
    // not stop the rest of the settings page from loading.
    getBillingStatus().then(setBilling).catch(() => {})
    const info = getUserInfo()
    if (info?.student_id) {
      getScores(info.student_id).then(s => setDailyGoal(s.daily_xp_goal)).catch(() => {})
    }
    getConfig().then(cfg => {
      setFriendsEnabled(cfg?.friends_enabled === true)
      if (cfg && Array.isArray(cfg.providers)) {
        setProviders(cfg.providers.filter((p): p is OAuthProvider => p in OAUTH_LABELS))
      }
    }).catch(() => {})
    getNotificationPreferences()
      .then(prefs => {
        setNotificationPrefs(prefs)
        setNotificationTimezoneDraft(prefs.timezone)
        if (prefs.push_enabled) {
          listPushDevices()
            .then(setPushDevices)
            .catch(() => setNotificationPrefsMsg('Push devices could not be loaded.'))
        }
      })
      .catch(() => setNotificationPrefsMsg('Notification preferences could not be loaded.'))
    setPushSupported(browserPushSupported())
    setDisplayName(getUserInfo()?.name ?? '')
    setRecoveryEmail(getUserInfo()?.email ?? '')
    try {
      const savedShare = localStorage.getItem('mathua_share_url')
      if (savedShare) setShareUrl(savedShare)
    } catch { /* private mode, share link just won't persist */ }
  }, [])

  const handleCheckedChange = async (checked: boolean) => {
    const next = { ...settings, show_timer: checked }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch {
      // Keep optimistic state so the toggle still works when the API is
      // unreachable (e.g. static preview). Persist will apply on next save.
      console.error('updateSettings failed')
      setSaveError('Couldn\u2019t save, check your connection and try again.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const confirmCancelSubscription = async () => {
    setCanceling(true)
    setCancelMessage('')
    try {
      const result = await cancelSubscription()
      setCancelMessage(result.message)
      setConfirmingCancel(false)
      // The webhook carries the cancel date, so it may land a moment after the
      // provider confirms. Re-read instead of writing the date into local state.
      try {
        setBilling(await getBillingStatus())
      } catch {
        // The message already says the cancellation is scheduled; a failed
        // status read must not turn a successful cancellation into an error.
      }
    } catch (e) {
      setCancelMessage(e instanceof Error ? e.message : 'Could not cancel the subscription')
    } finally {
      setCanceling(false)
    }
  }

  // The portal is a page we do not host, so the tab is opened during the click
  // and pointed at Paddle once the server has minted the session. Opening it
  // after the await would be treated as a popup the learner never asked for.
  const openBillingPortal = async () => {
    setPortalMessage('')
    setPortalBusy(true)
    const tab = window.open('', '_blank')
    if (tab) tab.opener = null
    try {
      const url = await getBillingPortal()
      if (tab) {
        tab.location.href = url
      } else {
        window.location.href = url
      }
    } catch {
      tab?.close()
      setPortalMessage('Could not open the Paddle portal. Try again in a moment.')
    } finally {
      setPortalBusy(false)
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

  // The privacy handler reverts on failure, unlike the timer switch, because the
  // navigation itself follows this value: leaving a hidden learner with a visible
  // Leaderboard rail would disagree with the server, which has already withheld
  // their name.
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
      setSettings(current => ({ ...current, leaderboard_privacy: previous }))
      setSaveError('Couldn\u2019t save, check your connection and try again.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const leaderboardPrivacy = settings.leaderboard_privacy ?? 'named'

  // Friends visibility is the same shape of decision as leaderboard privacy:
  // the server reads the stored key on every friend read, so the control reverts
  // if the save fails rather than leaving the UI claiming a state the server
  // never accepted.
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
      setSettings(current => ({ ...current, friends_visibility: previous }))
      setSaveError('Couldn\u2019t save, check your connection and try again.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const friendsVisibility = settings.friends_visibility ?? 'friends'

  const saveNotificationPrefs = async (next: NotificationPreferences) => {
    const previous = notificationPrefs
    setNotificationPrefs(next)
    setNotificationPrefsBusy(true)
    setNotificationPrefsMsg('')
    try {
      const saved = await updateNotificationPreferences(next)
      setNotificationPrefs(saved)
      setNotificationTimezoneDraft(saved.timezone)
      setNotificationPrefsMsg('Saved.')
      window.dispatchEvent(new Event('notifications-changed'))
      setTimeout(() => setNotificationPrefsMsg(''), 2000)
    } catch (e) {
      setNotificationPrefs(previous)
      setNotificationPrefsMsg(e instanceof Error ? e.message : 'Could not save notification preferences.')
      setTimeout(() => setNotificationPrefsMsg(''), 4000)
    } finally {
      setNotificationPrefsBusy(false)
    }
  }

  const patchNotificationPrefs = (patch: Partial<NotificationPreferences>) => {
    if (!notificationPrefs || notificationPrefsBusy) return
    void saveNotificationPrefs({ ...notificationPrefs, ...patch })
  }

  // The browser owns the subscription and the server owns the preference. Both
  // must agree, so this subscribes first and records the preference only after
  // the endpoint is stored; unsubscribing does the reverse.
  const toggleBrowserPush = async (checked: boolean) => {
    if (!notificationPrefs || notificationPrefsBusy) return
    setNotificationPrefsBusy(true)
    setNotificationPrefsMsg('')
    try {
      if (checked) {
        const result = await subscribeBrowserPush()
        if (result === 'subscribed') {
          await saveNotificationPrefs({ ...notificationPrefs, push_enabled: true })
        } else if (result === 'unavailable') {
          setNotificationPrefsMsg('Browser push is not configured on this deployment.')
        } else if (result === 'denied') {
          setNotificationPrefsMsg('Notifications are blocked in this browser. Allow them in site settings, then try again.')
        } else {
          setNotificationPrefsMsg('This browser cannot receive push messages.')
        }
      } else {
        await unsubscribeBrowserPush()
        await saveNotificationPrefs({ ...notificationPrefs, push_enabled: false })
        setPushDevices([])
      }
      listPushDevices()
        .then(setPushDevices)
        .catch(() => setNotificationPrefsMsg('Push devices could not be loaded.'))
    } catch (e) {
      setNotificationPrefsMsg(e instanceof Error ? e.message : 'Could not change browser push.')
    } finally {
      setNotificationPrefsBusy(false)
    }
  }

  const paused = !!settings.pause_until
  const pausedLabel = (() => {
    if (!settings.pause_until) return ''
    const d = new Date(settings.pause_until + 'T00:00:00Z')
    return isNaN(d.getTime()) ? settings.pause_until : d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
  })()

  const handleShare = async (enable: boolean) => {
    setShareBusy(true)
    try {
      if (enable) {
        const res = await enableShare()
        setShareToken(res.token)
        const url = `${window.location.origin}/share?token=${res.token}`
        setShareUrl(url)
        try { localStorage.setItem('mathua_share_url', url) } catch { /* ignore */ }
      } else {
        await disableShare()
        setShareToken('')
        setShareUrl('')
        try { localStorage.removeItem('mathua_share_url') } catch { /* ignore */ }
      }
    } catch {
      console.error('share toggle failed')
    } finally {
      setShareBusy(false)
    }
  }

  // Profile helpers: every save strips the legacy avatar_preset key (quiet
  // migration to the DiceBear model, presets are no longer offered).
  const stripPreset = (s: UserSettings): UserSettings => {
    const next = { ...s }
    delete next.avatar_preset
    return next
  }

  const gallerySeed = (typeof window !== 'undefined' ? getUserInfo()?.student_id : undefined) ?? 'guest'

  // One effective seed everywhere: a staged surprise re-seeds the whole
  // grid (new character, different outfits); otherwise the saved pick's
  // seed; otherwise the stable per-user seed. After Save, pending clears
  // and the grid falls back to the just-saved seed, no visual jump.
  const gridSeed = pendingDice?.seed ?? settings.avatar_dicebear?.seed ?? gallerySeed

  const handleSaveName = async () => {
    const name = displayName.trim()
    if (!name) {
      setNameMsg('Name can’t be empty.')
      return
    }
    setNameBusy(true)
    setNameMsg('')
    try {
      const res = await updateProfileName(name, recoveryEmail.trim())
      const info = getUserInfo()
      if (info) setUserInfo({ ...info, name: res.name, email: res.email || info.email })
      setDisplayName(res.name)
      setNameMsg('Profile saved.')
    } catch (e) {
      // Surface friendly server messages (e.g. "email already in use");
      // fall back to the generic notice for network failures.
      const serverMessage = (e as { serverMessage?: string })?.serverMessage
      setNameMsg(serverMessage || 'Couldn’t save, check your connection and try again.')
    } finally {
      setNameBusy(false)
    }
  }

  // Gallery picks and Surprise only stage a preview, Save image persists.
  const handlePickStyle = (style: DicebearPick['style']) => {
    const seed = pendingDice?.seed ?? settings.avatar_dicebear?.seed ?? gallerySeed
    setPendingDice({ style, seed })
    setImageMsg('')
  }

  const handleSurprise = () => {
    const pick = randomDicebear()
    setPendingDice({ style: pick.style, seed: pick.seed })
    setImageMsg('')
  }

  const pendingDiffers =
    pendingDice !== null &&
    (pendingDice.style !== settings.avatar_dicebear?.style ||
      pendingDice.seed !== settings.avatar_dicebear?.seed ||
      settings.avatar_custom === true)

  const handleSaveImage = async () => {
    if (!pendingDice) return
    setImageBusy(true)
    setImageMsg('')
    try {
      const next = stripPreset({ ...settings, avatar_custom: false, avatar_dicebear: { style: pendingDice.style, seed: pendingDice.seed } })
      setSettings(next)
      await updateSettings(next)
      if (settings.avatar_custom) await deleteAvatar().catch(() => {})
      setPhotoVersion(null)
      setPendingDice(null)
      setImageMsg('Image saved.')
      // Broadcast so the Header picture refreshes in-tab (same object, 
      // setUserInfo always dispatches auth-changed).
      const savedInfo = getUserInfo()
      if (savedInfo) setUserInfo({ ...savedInfo })
    } catch {
      setImageMsg('Couldn’t save, check your connection and try again.')
    } finally {
      setImageBusy(false)
    }
  }

  const handleUpload = async (file: File | undefined) => {
    if (!file) return
    if (file.size > 512 * 1024) {
      setPhotoMsg('Photo must be 512KB or smaller.')
      return
    }
    setPhotoBusy(true)
    setPhotoMsg('')
    try {
      await uploadAvatar(file)
      const next = stripPreset({ ...settings, avatar_custom: true, avatar_version: Date.now() })
      setSettings(next)
      setPendingDice(null)
      setPhotoVersion(Date.now())
      setPhotoMsg('Photo updated.')
      const uploadedInfo = getUserInfo()
      if (uploadedInfo) setUserInfo({ ...uploadedInfo })
    } catch {
      setPhotoMsg('Upload failed, use PNG, JPEG, GIF or WebP up to 512KB.')
    } finally {
      setPhotoBusy(false)
    }
  }

  const handleRemovePhoto = async () => {
    setPhotoBusy(true)
    try {
      await deleteAvatar()
      const next = stripPreset({ ...settings, avatar_custom: false, avatar_version: Date.now() })
      setSettings(next)
      setPendingDice(null)
      setPhotoVersion(null)
      const removedInfo = getUserInfo()
      if (removedInfo) setUserInfo({ ...removedInfo })
    } catch { console.error('deleteAvatar failed') }
    finally { setPhotoBusy(false) }
  }

  const handleChangePassword = async () => {
    if (!cpCurrent || !cpNew) {
      setCpMsg('Enter your current and a new password.')
      return
    }
    setCpBusy(true)
    setCpMsg('')
    try {
      await changePassword(cpCurrent, cpNew)
      setCpCurrent('')
      setCpNew('')
      setCpMsg('Password changed.')
    } catch (e: unknown) {
      setCpMsg(e instanceof Error ? e.message : 'Change failed, try again.')
    } finally {
      setCpBusy(false)
    }
  }

  const currentPhotoUrl = settings.avatar_custom ? avatarImageUrl(photoVersion ?? undefined) : undefined
  const currentDice = settings.avatar_dicebear

  const refreshIdentities = () => {
    getIdentities().then(setIdentities).catch(() => {})
  }

  const handleVerifyEmail = async () => {
    setVerifyBusy(true)
    setVerifyMsg('')
    try {
      await requestEmailVerification()
      setVerifyMsg('Verification link sent, check your inbox.')
      const info = getUserInfo()
      if (info) setUserInfo({ ...info })
    } catch (e: unknown) {
      setVerifyMsg(e instanceof Error ? e.message : 'Request failed, try again.')
    } finally {
      setVerifyBusy(false)
    }
  }

  const handleConnect = async (provider: string) => {
    setIdBusy(true)
    setIdMsg('')
    try {
      const linkToken = await createLinkToken()
      startOAuthLogin(provider, { intent: 'link', linkToken })
    } catch {
      setIdMsg('Couldn’t start connecting, try again.')
      setIdBusy(false)
    }
  }

  const handleDisconnect = async (provider: string) => {
    setIdBusy(true)
    setIdMsg('')
    try {
      await deleteIdentity(provider)
      refreshIdentities()
    } catch (e: unknown) {
      setIdMsg(e instanceof Error ? e.message : 'Disconnect failed, try again.')
    } finally {
      setIdBusy(false)
    }
  }

  // Single-pass lookup for the connect-button list below.
  const connectedSet = new Set(identities.map(id => id.provider))

  const userEmail = typeof window !== 'undefined' ? getUserInfo()?.email ?? '' : ''
  const userEmailVerified = typeof window !== 'undefined' ? getUserInfo()?.email_verified ?? false : false

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-hidden min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">Settings needs an account: your preferences are stored per account.</p>
          <Link href="/login" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Sign in</Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0">
          <Loading label="LOADING SETTINGS" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  const visibleSections = filterSettingsSections(searchQuery)
  const visibleSectionIds = new Set(visibleSections.map((section) => section.id))

  return (
    <AppShell>
      <div className="max-w-5xl mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-16 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0">
          <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
            <button
              type="button"
              onClick={() => { if (window.history.length > 1) window.history.back(); else push('/profile') }}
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

          <header className="border-b border-mathua-border pb-5 mb-6 lg:mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
            <div className="min-w-0">
              <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-blue">Settings</p>
              <h1 className="mt-1 text-2xl sm:text-3xl font-normal tracking-tight text-mathua-primary">
                Preferences
              </h1>
              <p className="mt-1.5 text-sm text-mathua-muted">
                Manage your study schedule, profile, notifications, connections, security and billing.
              </p>
            </div>
            <SettingsSearch
              query={searchQuery}
              onChange={setSearchQuery}
              matchCount={visibleSections.length}
              totalCount={SETTINGS_SECTIONS.length}
              firstMatchId={visibleSections[0]?.id}
            />
          </header>

          <div className="lg:flex lg:items-start lg:gap-10 min-w-0">
            <SettingsNav sections={visibleSections} />

            <div className="flex-1 min-w-0 max-w-2xl space-y-10">
              {visibleSections.length === 0 && (
                <div className="border border-mathua-border bg-mathua-surface p-6 space-y-3">
                  <p className="font-mono text-sm text-mathua-primary">
                    No settings match &ldquo;{searchQuery.trim()}&rdquo;.
                  </p>
                  <p className="text-xs text-mathua-muted">
                    Try searching for timer, avatar, quiet hours, leaderboard, BYOK, MCP, password, billing or delete.
                  </p>
                  <button
                    type="button"
                    onClick={() => setSearchQuery('')}
                    className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono"
                  >
                    Clear search
                  </button>
                </div>
              )}

              {visibleSectionIds.has('learning') && (
              <SettingsSectionCard
                id="learning"
                title="Learning"
                description="Timer, daily XP target, study plan and scheduled breaks."
              >
                <div className="flex items-center justify-between gap-4 min-w-0">
                  <div className="min-w-0 flex-1">
                    <span className="font-mono text-sm text-mathua-primary">Show answer timer</span>
                    <p className="text-mathua-muted text-xs mt-1">
                      Display elapsed time while answering questions.
                    </p>
                  </div>
                  <Switch
                    checked={!!settings.show_timer}
                    onCheckedChange={handleCheckedChange}
                    aria-label="Toggle answer timer"
                  />
                </div>

                <div className="border-t border-mathua-border pt-6 min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Daily XP target</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    How much you aim to earn each day. See finish-date estimates in <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">Plan</Link>.
                  </p>
                  <div className="mt-3">
                    <DailyGoalControl current={dailyGoal} onSaved={setDailyGoal} bare />
                  </div>
                </div>

                <div className="border-t border-mathua-border pt-6 min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Learning plan</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Destination, pace and rest days. Full workload estimates live in <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">Plan</Link>.
                  </p>
                  <div className="mt-2">
                    <PlanEditor compact />
                  </div>
                </div>

                <div className="border-t border-mathua-border pt-6 min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Pause learning</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    {paused
                      ? `Paused until ${pausedLabel}. Due reviews are hidden while paused. Pick another duration to change it, or resume.`
                      : 'Take a break for 30, 60 or 90 days. Due reviews are hidden while paused.'}
                  </p>
                  <div className="flex flex-wrap gap-2 mt-3">
                    {[30, 60, 90].map(d => (
                      <button
                        type="button"
                        key={d}
                        onClick={() => handlePause(d)}
                        className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                      >
                        Pause {d} days
                      </button>
                    ))}
                    {paused && (
                      <button
                        type="button"
                        onClick={() => handlePause(null)}
                        className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono"
                      >
                        Resume now
                      </button>
                    )}
                  </div>
                </div>
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('profile') && (
              <SettingsSectionCard
                id="profile"
                title="Profile"
                description="Your display name, recovery email and profile picture. Username stays the same."
              >
                <div className="min-w-0">
                  <label htmlFor="display-name" className="font-mono text-[11px] uppercase text-mathua-muted block">Display name</label>
                  <form onSubmit={e => { e.preventDefault(); handleSaveName() }} className="flex flex-col sm:flex-row gap-2 mt-2">
                    <Input
                      id="display-name"
                      type="text"
                      value={displayName}
                      maxLength={50}
                      onChange={(e) => setDisplayName(e.target.value)}
                      placeholder="Your name"
                      enterKeyHint="done"
                      className="flex-1 h-14"
                    />
                    <button
                      type="submit"
                      disabled={nameBusy}
                      className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50 shrink-0 inline-flex items-center gap-2"
                    >
                      {nameBusy ? (<><Loading inline size={11} /> Saving…</>) : 'Save profile'}
                    </button>
                  </form>
                  {nameMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{nameMsg}</p>}

                  <label htmlFor="recovery-email" className="font-mono text-[11px] uppercase text-mathua-muted mt-4 block">Recovery email (optional)</label>
                  <p className="text-mathua-muted text-xs mt-1">Used only for password reset. Empty clears it.</p>
                  <div className="flex flex-col sm:flex-row gap-2 mt-2">
                    <Input
                      id="recovery-email"
                      type="email"
                      value={recoveryEmail}
                      onChange={(e) => setRecoveryEmail(e.target.value)}
                      placeholder="you@example.com"
                      autoComplete="email"
                      className="flex-1 h-14"
                    />
                  </div>
                  {userEmail !== '' && !userEmailVerified && (
                    <div className="mt-2 flex flex-wrap items-center gap-2">
                      <span className="font-mono text-[11px] text-mathua-muted">Email unverified: logins won’t merge until you verify.</span>
                      <button
                        type="button"
                        onClick={handleVerifyEmail}
                        disabled={verifyBusy}
                        className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-3 h-8 text-[11px] font-mono disabled:opacity-50"
                      >
                        {verifyBusy ? 'Sending…' : 'Verify email'}
                      </button>
                    </div>
                  )}
                  {verifyMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{verifyMsg}</p>}

                  <div className="flex items-center gap-4 mt-6">
                    <Avatar
                      seed={gridSeed}
                      name={displayName || 'You'}
                      size={56}
                      url={pendingDice ? dicebearUrl(pendingDice.style, pendingDice.seed) : currentPhotoUrl ?? (currentDice ? dicebearUrl(currentDice.style as DicebearPick['style'], currentDice.seed) : undefined)}
                    />
                    <div className="min-w-0">
                      <p className="font-mono text-[11px] uppercase text-mathua-muted">Current picture</p>
                      <p className="text-mathua-muted text-xs mt-1 break-words">
                        {pendingDice
                          ? 'New preview, not saved yet.'
                          : settings.avatar_custom ? 'Your uploaded photo.' : currentDice ? 'Your DiceBear character.' : 'Automatic, pick a character or upload a photo.'}
                      </p>
                    </div>
                  </div>

                  <p className="font-mono text-[11px] uppercase text-mathua-muted mt-6 mb-2">Pick a character</p>
                  <div className="grid grid-cols-4 sm:grid-cols-6 gap-2">
                    {DICEBEAR_STYLES.map((style) => {
                      const shown = pendingDice ?? currentDice
                      const selected = !settings.avatar_custom && shown?.style === style
                      return (
                        <button
                          type="button"
                          key={style}
                          onClick={() => handlePickStyle(style)}
                          title={style}
                          aria-label={`Pick ${style} character`}
                          className={`p-1 border rounded-none transition-colors bg-mathua-code ${selected ? 'border-mathua-blue' : 'border-transparent hover:border-mathua-border'}`}
                        >
                          {/* eslint-disable-next-line @next/next/no-img-element */}
                          <img src={dicebearUrl(style, gridSeed)} alt={`${style} avatar character`} width={64} height={64} loading="lazy" className="w-full h-auto" />
                        </button>
                      )
                    })}
                  </div>
                  <div className="flex flex-wrap gap-2 mt-3">
                    <button
                      type="button"
                      onClick={handleSurprise}
                      className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono inline-flex items-center gap-2"
                    >
                      <Dices className="size-4" aria-hidden />
                      Surprise me
                    </button>
                    <button
                      type="button"
                      onClick={handleSaveImage}
                      disabled={!pendingDiffers || imageBusy}
                      className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50 inline-flex items-center gap-2"
                    >
                      {imageBusy ? (<><Loading inline size={11} /> Saving…</>) : 'Save image'}
                    </button>
                    <label className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono inline-flex items-center gap-2 cursor-pointer focus-within:border-mathua-blue focus-within:text-mathua-blue">
                      {photoBusy ? (<><Loading inline size={11} /> Uploading…</>) : 'Upload photo'}
                      <input
                        type="file"
                        accept="image/png,image/jpeg,image/gif,image/webp"
                        aria-label="Upload profile photo"
                        aria-describedby="photo-limits"
                        className="hidden"
                        disabled={photoBusy}
                        onChange={(e) => { handleUpload(e.target.files?.[0]); e.target.value = '' }}
                      />
                    </label>
                    {settings.avatar_custom && (
                      <button
                        type="button"
                        onClick={handleRemovePhoto}
                        disabled={photoBusy}
                        className="border border-mathua-border text-mathua-secondary hover:border-mathua-red hover:text-mathua-red rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
                      >
                        Remove photo
                      </button>
                    )}
                  </div>
                  {photoMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{photoMsg}</p>}
                  {imageMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{imageMsg}</p>}
                  <p id="photo-limits" className="text-mathua-muted text-[11px] mt-3">
                    Characters by <a href="https://www.dicebear.com" target="_blank" rel="noreferrer" className="text-mathua-blue hover:text-mathua-blue-hover">DiceBear</a>. Photos up to 512KB.
                  </p>
                </div>
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('notifications') && (
              <SettingsSectionCard
                id="notifications"
                title="Notifications"
                description="Review reminders, study schedules, email digests, quiet hours and browser push."
              >
                <div className="min-w-0">
                  <p className="text-mathua-muted text-xs">
                    Choose what Mathua may remind you about. In-app items appear in your notifications centre. Email requires a verified address and is off until you turn it on.
                  </p>
                  {!notificationPrefs ? (
                    <p className="mt-3 font-mono text-[11px] text-mathua-muted">
                      {notificationPrefsMsg || 'Loading notification preferences.'}
                    </p>
                  ) : (
                    <div className="mt-3 space-y-3">
                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">In-app notifications</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">Reminders and updates in your notifications centre.</p>
                        </div>
                        <Switch
                          checked={notificationPrefs.in_app_enabled}
                          disabled={notificationPrefsBusy}
                          onCheckedChange={checked => patchNotificationPrefs({ in_app_enabled: checked })}
                          aria-label="Toggle in-app notifications"
                        />
                      </div>

                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">Reviews due</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">A nudge when spaced review is waiting.</p>
                        </div>
                        <Switch
                          checked={notificationPrefs.reviews_enabled}
                          disabled={notificationPrefsBusy}
                          onCheckedChange={checked => patchNotificationPrefs({ reviews_enabled: checked })}
                          aria-label="Toggle review reminders"
                        />
                      </div>

                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">Milestones</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">Mastery thresholds and goal completion.</p>
                        </div>
                        <Switch
                          checked={notificationPrefs.milestones_enabled}
                          disabled={notificationPrefsBusy}
                          onCheckedChange={checked => patchNotificationPrefs({ milestones_enabled: checked })}
                          aria-label="Toggle milestone notifications"
                        />
                      </div>

                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">Inactivity</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">A return reminder after a few quiet days.</p>
                        </div>
                        <Switch
                          checked={notificationPrefs.inactivity_enabled}
                          disabled={notificationPrefsBusy}
                          onCheckedChange={checked => patchNotificationPrefs({ inactivity_enabled: checked })}
                          aria-label="Toggle inactivity notifications"
                        />
                      </div>

                      <div className="border-t border-mathua-border pt-3">
                        <div className="flex items-center justify-between gap-4 min-w-0">
                          <div className="min-w-0">
                            <span className="font-mono text-xs text-mathua-primary">Study reminders</span>
                            <p className="text-mathua-muted text-[11px] mt-0.5">A reminder on the days you choose.</p>
                          </div>
                          <Switch
                            checked={notificationPrefs.study_enabled}
                            disabled={notificationPrefsBusy}
                            onCheckedChange={checked => patchNotificationPrefs({
                              study_enabled: checked,
                              ...(checked && !notificationPrefs.study_days ? { study_days: 'mon,tue,wed,thu,fri' } : {}),
                            })}
                            aria-label="Toggle study reminders"
                          />
                        </div>
                        {notificationPrefs.study_enabled && (
                          <div className="mt-3 space-y-3">
                            <div>
                              <span className="font-mono text-[11px] text-mathua-muted">Days</span>
                              <div className="mt-1 flex flex-wrap gap-1.5">
                                {STUDY_DAYS.map(day => {
                                  const selected = notificationPrefs.study_days.split(',').includes(day.value)
                                  return (
                                    <button
                                      key={day.value}
                                      type="button"
                                      aria-pressed={selected}
                                      disabled={notificationPrefsBusy}
                                      onClick={() => patchNotificationPrefs({ study_days: toggleStudyDay(notificationPrefs.study_days, day.value) })}
                                      className={`border px-2.5 h-8 font-mono text-[11px] disabled:opacity-50 ${selected ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint' : 'border-mathua-border text-mathua-secondary'}`}
                                    >
                                      {day.label}
                                    </button>
                                  )
                                })}
                              </div>
                            </div>
                            <label className="flex items-center justify-between gap-4 min-w-0">
                              <span className="font-mono text-xs text-mathua-secondary">Study time</span>
                              <input
                                type="time"
                                value={minuteToClock(notificationPrefs.study_time_min)}
                                disabled={notificationPrefsBusy}
                                onChange={e => patchNotificationPrefs({ study_time_min: clockToMinute(e.target.value) })}
                                className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                              />
                            </label>
                          </div>
                        )}
                      </div>

                      <div className="border-t border-mathua-border pt-3 space-y-3">
                        <div className="flex items-center justify-between gap-4 min-w-0">
                          <div className="min-w-0">
                            <span className="font-mono text-xs text-mathua-primary">Email</span>
                            <p className="text-mathua-muted text-[11px] mt-0.5">Requires a verified email. Review reminders arrive at the time below.</p>
                          </div>
                          <Switch
                            checked={notificationPrefs.email_enabled}
                            disabled={notificationPrefsBusy}
                            onCheckedChange={checked => patchNotificationPrefs({ email_enabled: checked })}
                            aria-label="Toggle email notifications"
                          />
                        </div>
                        <label className="flex items-center justify-between gap-4 min-w-0">
                          <span className="font-mono text-xs text-mathua-secondary">Review reminder time</span>
                          <input
                            type="time"
                            value={minuteToClock(notificationPrefs.preferred_time_min)}
                            disabled={notificationPrefsBusy}
                            onChange={e => patchNotificationPrefs({ preferred_time_min: clockToMinute(e.target.value) })}
                            className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                          />
                        </label>
                        <label className="flex items-center justify-between gap-4 min-w-0">
                          <span className="font-mono text-xs text-mathua-secondary">Email and push digest</span>
                          <select
                            value={notificationPrefs.digest || 'immediate'}
                            disabled={notificationPrefsBusy}
                            onChange={e => patchNotificationPrefs({ digest: e.target.value })}
                            className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                          >
                            <option value="immediate">Send each one</option>
                            <option value="daily">One daily digest</option>
                            <option value="weekly">One weekly digest</option>
                          </select>
                        </label>
                        <div className="flex flex-wrap items-center justify-between gap-3 min-w-0">
                          <span className="font-mono text-xs text-mathua-secondary">Quiet hours</span>
                          <div className="flex items-center gap-2">
                            <input
                              type="time"
                              aria-label="Quiet hours start"
                              value={minuteToClock(notificationPrefs.quiet_start_min)}
                              disabled={notificationPrefsBusy}
                              onChange={e => patchNotificationPrefs({ quiet_start_min: clockToMinute(e.target.value) })}
                              className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                            />
                            <span className="font-mono text-[11px] text-mathua-muted">to</span>
                            <input
                              type="time"
                              aria-label="Quiet hours end"
                              value={minuteToClock(notificationPrefs.quiet_end_min)}
                              disabled={notificationPrefsBusy}
                              onChange={e => patchNotificationPrefs({ quiet_end_min: clockToMinute(e.target.value) })}
                              className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                            />
                          </div>
                        </div>
                        <label className="block min-w-0">
                          <span className="font-mono text-xs text-mathua-secondary">Timezone</span>
                          <input
                            type="text"
                            value={notificationTimezoneDraft}
                            disabled={notificationPrefsBusy}
                            onChange={e => setNotificationTimezoneDraft(e.target.value)}
                            onBlur={() => {
                              if (notificationTimezoneDraft.trim() && notificationTimezoneDraft !== notificationPrefs.timezone) {
                                patchNotificationPrefs({ timezone: notificationTimezoneDraft.trim() })
                              }
                            }}
                            placeholder="America/New_York"
                            className="mt-1 w-full bg-mathua-code border border-mathua-border h-9 px-3 font-mono text-xs text-mathua-primary focus:outline-none focus:border-mathua-blue disabled:opacity-50"
                          />
                        </label>
                        <label className="flex items-center justify-between gap-4 min-w-0">
                          <span className="font-mono text-xs text-mathua-secondary">Pause notifications until</span>
                          <input
                            type="date"
                            value={notificationPrefs.paused_until ? notificationPrefs.paused_until.slice(0, 10) : ''}
                            disabled={notificationPrefsBusy}
                            onChange={e => patchNotificationPrefs({
                              paused_until: e.target.value ? `${e.target.value}T23:59:00Z` : null,
                            })}
                            className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                          />
                        </label>
                        {notificationPrefs.paused_until && (
                          <button
                            type="button"
                            disabled={notificationPrefsBusy}
                            onClick={() => patchNotificationPrefs({ paused_until: null })}
                            className="font-mono text-[11px] text-mathua-muted underline underline-offset-2 hover:text-mathua-blue disabled:opacity-50"
                          >
                            Resume notifications now
                          </button>
                        )}
                      </div>

                      <div className="border-t border-mathua-border pt-3">
                        <div className="flex items-center justify-between gap-4 min-w-0">
                          <div className="min-w-0">
                            <span className="font-mono text-xs text-mathua-primary">Browser push</span>
                            <p className="text-mathua-muted text-[11px] mt-0.5">
                              {pushSupported === false
                                ? 'This browser cannot receive push messages.'
                                : 'The same reminders on this device, even when Mathua is closed.'}
                            </p>
                          </div>
                          <Switch
                            checked={notificationPrefs.push_enabled}
                            disabled={notificationPrefsBusy || pushSupported === false}
                            onCheckedChange={checked => void toggleBrowserPush(checked)}
                            aria-label="Toggle browser push"
                          />
                        </div>
                        {notificationPrefs.push_enabled && pushDevices.length === 0 && (
                          <p className="mt-3 font-mono text-[10px] text-mathua-muted">
                            No device is registered for push on this account.
                          </p>
                        )}
                        {pushDevices.length > 0 && (
                          <ul className="mt-3 space-y-2">
                            {pushDevices.map(device => (
                              <li key={device.id} className="flex items-center justify-between gap-3 border border-mathua-border bg-mathua-code px-3 py-2">
                                <div className="min-w-0">
                                  <p className="font-mono text-[11px] text-mathua-primary truncate">
                                    {device.user_agent || 'Unknown browser'}
                                  </p>
                                  <p className="font-mono text-[10px] text-mathua-muted">
                                    Added {device.created_at.slice(0, 10)}
                                    {device.last_success_at ? ` · Last used ${device.last_success_at.slice(0, 10)}` : ''}
                                    {device.failures > 0 ? ` · ${device.failures} failed sends` : ''}
                                  </p>
                                </div>
                                <button
                                  type="button"
                                  disabled={revokingDevice === device.id}
                                  onClick={() => {
                                    setNotificationPrefsMsg('')
                                    setRevokingDevice(device.id)
                                    revokePushDevice(device.id)
                                      .then(() => {
                                        setPushDevices(current => current.filter(row => row.id !== device.id))
                                        setNotificationPrefsMsg('Device revoked.')
                                      })
                                      .catch(e => setNotificationPrefsMsg(e instanceof Error ? e.message : 'Could not revoke the device.'))
                                      .finally(() => setRevokingDevice(''))
                                  }}
                                  className="shrink-0 border border-mathua-border px-2 h-8 font-mono text-[10px] uppercase tracking-wider text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                                >
                                  Revoke
                                </button>
                              </li>
                            ))}
                          </ul>
                        )}
                      </div>
                    </div>
                  )}
                  {notificationPrefsMsg && (
                    <p className="mt-3 font-mono text-[11px] text-mathua-secondary">{notificationPrefsMsg}</p>
                  )}
                </div>
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('privacy') && (
              <SettingsSectionCard
                id="privacy"
                title="Privacy and sharing"
                description="Control public leaderboard visibility, friends and read-only progress links."
              >
                <div className="min-w-0">
                  <span id="leaderboard-privacy-label" className="font-mono text-sm text-mathua-primary">Leaderboard privacy</span>
                  <p id="leaderboard-privacy-help" className="text-mathua-muted text-xs mt-1">
                    Anonymous gives you a random name on the public board. Turning leaderboards off also removes the leaderboard from navigation. You can turn them back on here at any time.
                  </p>
                  <div
                    role="group"
                    aria-labelledby="leaderboard-privacy-label"
                    aria-describedby="leaderboard-privacy-help"
                    className="flex flex-wrap gap-2 mt-3"
                  >
                    {LEADERBOARD_PRIVACY_CHOICES.map(choice => {
                      const selected = leaderboardPrivacy === choice.value
                      const isOffToggle = choice.value === 'hidden'
                      const label = isOffToggle && selected ? 'Turn on leaderboards' : choice.label
                      const nextValue = isOffToggle && selected ? 'named' : choice.value
                      return (
                        <button
                          key={choice.value}
                          type="button"
                          aria-pressed={isOffToggle ? undefined : selected}
                          onClick={() => handleLeaderboardPrivacy(nextValue)}
                          className={`border rounded-none px-4 h-9 text-xs font-mono transition-colors ${
                            selected
                              ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                              : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                          }`}
                        >
                          {label}
                        </button>
                      )
                    })}
                  </div>
                </div>

                {friendsEnabled && (
                  <div className="border-t border-mathua-border pt-6 min-w-0">
                    <span id="friends-visibility-label" className="font-mono text-sm text-mathua-primary">Friends</span>
                    <p id="friends-visibility-help" className="text-mathua-muted text-xs mt-1">
                      Friends see your name and a shared view of mastered concepts. Turning friends off hides you from their lists and stops new requests. Nothing about answers, attempts or weaknesses is shared either way.
                    </p>
                    <div
                      role="group"
                      aria-labelledby="friends-visibility-label"
                      aria-describedby="friends-visibility-help"
                      className="flex flex-wrap gap-2 mt-3"
                    >
                      {FRIENDS_VISIBILITY_CHOICES.map(choice => {
                        const selected = friendsVisibility === choice.value
                        return (
                          <button
                            key={choice.value}
                            type="button"
                            aria-pressed={selected}
                            onClick={() => handleFriendsVisibility(choice.value)}
                            className={`border rounded-none px-4 h-9 text-xs font-mono transition-colors ${
                              selected
                                ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                                : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                            }`}
                          >
                            {choice.label}
                          </button>
                        )
                      })}
                    </div>
                  </div>
                )}

                <div className="border-t border-mathua-border pt-6 min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Share with parent / teacher</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Generate a read-only link to this student&apos;s progress, activity and weak spots.
                  </p>
                  {shareUrl ? (
                    <div className="mt-3 min-w-0">
                      <input
                        readOnly
                        value={shareUrl}
                        aria-label="Share link"
                        onFocus={e => e.currentTarget.select()}
                        className="w-full bg-mathua-code border border-mathua-border rounded-none h-10 px-3 font-mono text-xs text-mathua-primary focus:outline-none focus:border-mathua-blue min-w-0"
                      />
                      <div className="flex gap-2 mt-2">
                        <button
                          type="button"
                          onClick={() => {
                            const done = () => { setCopied(true); setTimeout(() => setCopied(false), 2000) }
                            if (navigator.clipboard?.writeText) {
                              navigator.clipboard.writeText(shareUrl).then(done).catch(() => done())
                            } else { done() }
                          }}
                          className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono"
                        >
                          {copied ? 'Copied!' : 'Copy link'}
                        </button>
                        <button
                          type="button"
                          onClick={() => handleShare(false)}
                          disabled={shareBusy}
                          className="border border-mathua-red text-mathua-red hover:bg-mathua-red hover:text-white rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
                        >
                          Disable share
                        </button>
                      </div>
                    </div>
                  ) : (
                    <button
                      type="button"
                      onClick={() => handleShare(true)}
                      disabled={shareBusy}
                      className="mt-3 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
                    >
                      {shareBusy ? 'Generating…' : 'Enable share link'}
                    </button>
                  )}
                </div>
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('connections') && (
              <SettingsSectionCard
                id="connections"
                title="Connections and AI"
                description="Cloud drives, classes, encrypted BYOK AI keys and MCP access tokens."
              >
                <div className="min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Connected apps, files and AI keys</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Connect Google Drive, OneDrive, Google Classroom or Canvas LMS, or store your own encrypted API key (Gemini, OpenAI, Anthropic, OpenRouter, DeepSeek, Groq, Mistral or xAI).
                  </p>
                  <div className="mt-3 flex flex-wrap items-center gap-3">
                    <Link
                      href="/settings/integrations"
                      className="inline-flex min-h-[40px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                    >
                      Manage connected apps
                    </Link>
                    <Link
                      href="/docs/connections"
                      className="font-mono text-xs text-mathua-muted hover:text-mathua-blue hover:underline"
                    >
                      Read connections guide
                    </Link>
                  </div>
                </div>

                <McpTokensSection />
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('account') && (
              <SettingsSectionCard
                id="account"
                title="Account and security"
                description="Password and linked sign-in providers."
              >
                <div className="min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Change password</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Needs your current password. Forgot it? Sign out and use “Forgot password?” on the login page.
                  </p>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 mt-3">
                    <input
                      type="password"
                      value={cpCurrent}
                      onChange={(e) => setCpCurrent(e.target.value)}
                      placeholder="Current password"
                      autoComplete="current-password"
                      aria-label="Current password"
                      className="min-w-0 bg-mathua-code border border-mathua-border rounded-none h-10 px-3 font-mono text-sm text-mathua-primary placeholder:text-mathua-muted focus:outline-none focus:border-mathua-blue"
                    />
                    <input
                      type="password"
                      value={cpNew}
                      onChange={(e) => setCpNew(e.target.value)}
                      placeholder="New password"
                      autoComplete="new-password"
                      aria-label="New password"
                      className="min-w-0 bg-mathua-code border border-mathua-border rounded-none h-10 px-3 font-mono text-sm text-mathua-primary placeholder:text-mathua-muted focus:outline-none focus:border-mathua-blue"
                    />
                  </div>
                  <button
                    type="button"
                    onClick={handleChangePassword}
                    disabled={cpBusy}
                    className="mt-3 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50 inline-flex items-center gap-2"
                  >
                    {cpBusy ? (<><Loading inline size={11} /> Saving…</>) : 'Change password'}
                  </button>
                  {cpMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{cpMsg}</p>}
                </div>

                <div className="border-t border-mathua-border pt-6 min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Connected accounts</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Sign in with any of these: verified emails merge into this account, never a new one.
                  </p>
                  <div className="mt-3 space-y-2">
                    {identities.map(id => (
                      <div key={id.provider} className="flex items-center justify-between gap-3 border border-mathua-border px-3 h-10 min-w-0">
                        <span className="font-mono text-xs text-mathua-primary truncate">
                          {OAUTH_LABELS[id.provider as OAuthProvider] ?? id.provider}
                          {id.email && <span className="text-mathua-muted"> · {id.email}</span>}
                        </span>
                        <button
                          type="button"
                          onClick={() => handleDisconnect(id.provider)}
                          disabled={idBusy}
                          className="shrink-0 font-mono text-[11px] text-mathua-muted hover:text-mathua-red disabled:opacity-50"
                        >
                          Disconnect
                        </button>
                      </div>
                    ))}
                    {providers.flatMap(p => connectedSet.has(p) ? [] : [
                      <button
                        type="button"
                        key={p}
                        onClick={() => handleConnect(p)}
                        disabled={idBusy}
                        className="w-full border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50"
                      >
                        Connect {OAUTH_LABELS[p]}
                      </button>
                    ])}
                    {providers.length === 0 && (
                      <p className="font-mono text-[11px] text-mathua-muted">No external login services configured on this server.</p>
                    )}
                  </div>
                  {idMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{idMsg}</p>}
                </div>
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('subscription') && (
              <SettingsSectionCard
                id="subscription"
                title="Plan and billing"
                description="Current plan, receipts, payment method and subscription status."
              >
                <div className="min-w-0">
                  <p className="text-mathua-muted text-xs">
                    The server decides your plan from Mathua&apos;s own records. A cancellation takes effect at the end of the paid period.
                  </p>
                  {billing === null ? (
                    <p className="mt-3 font-mono text-[11px] text-mathua-muted">Reading your plan.</p>
                  ) : (
                    <>
                      <dl className="mt-3 grid gap-2 font-mono text-[11px] sm:grid-cols-2">
                        <div>
                          <dt className="uppercase tracking-wide text-mathua-muted">Plan</dt>
                          <dd className="mt-1 text-mathua-primary">
                            {billing.plan === 'premium' ? 'Mathua Plus' : 'Free'}
                          </dd>
                        </div>
                        <div>
                          <dt className="uppercase tracking-wide text-mathua-muted">Status</dt>
                          <dd className="mt-1 text-mathua-primary">{billingStatusLabel(billing)}</dd>
                        </div>
                        {billing.valid_until ? (
                          <div>
                            <dt className="uppercase tracking-wide text-mathua-muted">Access until</dt>
                            <dd className="mt-1 text-mathua-primary">{billingDate(billing.valid_until)}</dd>
                          </div>
                        ) : null}
                        {billing.current_period_end ? (
                          <div>
                            <dt className="uppercase tracking-wide text-mathua-muted">Paid through</dt>
                            <dd className="mt-1 text-mathua-primary">{billingDate(billing.current_period_end)}</dd>
                          </div>
                        ) : null}
                        {billing.cancel_at ? (
                          <div>
                            <dt className="uppercase tracking-wide text-mathua-muted">Cancels</dt>
                            <dd className="mt-1 text-mathua-primary">{billingDate(billing.cancel_at)}</dd>
                          </div>
                        ) : null}
                      </dl>
                      <p className="mt-3 font-mono text-[11px] leading-5 text-mathua-secondary">{billing.message}</p>
                      {billing.plan === 'premium' && billing.provider === 'paddle' && !billing.cancel_at ? (
                        <div className="mt-4">
                          {confirmingCancel ? (
                            <div className="flex flex-wrap items-center gap-2">
                              <p className="font-mono text-[11px] text-mathua-secondary">
                                {billing.current_period_end || billing.valid_until
                                  ? `Access continues until ${billingDate(billing.current_period_end || billing.valid_until)}. Cancel anyway?`
                                  : 'Access continues until the end of the paid period. Cancel anyway?'}
                              </p>
                              <button
                                type="button"
                                onClick={confirmCancelSubscription}
                                disabled={canceling}
                                className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                              >
                                {canceling ? 'Cancelling' : 'Yes, cancel'}
                              </button>
                              <button
                                type="button"
                                onClick={() => setConfirmingCancel(false)}
                                disabled={canceling}
                                className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                              >
                                Keep it
                              </button>
                            </div>
                          ) : (
                            <button
                              type="button"
                              onClick={() => {
                                setCancelMessage('')
                                setConfirmingCancel(true)
                              }}
                              className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono"
                            >
                              Cancel subscription
                            </button>
                          )}
                        </div>
                      ) : null}
                      {cancelMessage ? (
                        <p role="status" className="mt-2 font-mono text-[11px] leading-5 text-mathua-secondary">{cancelMessage}</p>
                      ) : null}
                      {billing?.provider === 'paddle' && billing?.provider_customer_id ? (
                        <div className="mt-4">
                          <button
                            type="button"
                            onClick={openBillingPortal}
                            disabled={portalBusy}
                            className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                          >
                            {portalBusy ? 'Opening Paddle' : 'Manage payment method and invoices'}
                          </button>
                          <p className="mt-2 font-mono text-[11px] leading-5 text-mathua-muted">
                            Opens Paddle, which holds the card and issues the receipts.
                          </p>
                          {portalMessage ? (
                            <p role="status" className="mt-2 font-mono text-[11px] leading-5 text-mathua-secondary">{portalMessage}</p>
                          ) : null}
                        </div>
                      ) : null}
                    </>
                  )}
                  <Link href="/upgrade" className="mt-3 inline-flex min-h-[44px] items-center font-mono text-xs text-mathua-blue hover:text-mathua-blue-hover">
                    {billing?.plan === 'premium' ? 'See what Plus includes' : 'Compare Free and Plus'}
                  </Link>
                </div>
              </SettingsSectionCard>
              )}

              {visibleSectionIds.has('danger') && (
              <SettingsSectionCard
                id="danger"
                title="Danger zone"
                description="Irreversible actions on your learning record and account."
                danger
                bare
              >
                <DangerZone />
                <DeleteAccount />
              </SettingsSectionCard>
              )}
            </div>
          </div>
        </section>
      </div>

      <Footer />
    </AppShell>
  )
}
