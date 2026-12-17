'use client'

import { useEffect, useState } from 'react'
import { Switch } from '../ui/switch'
import SettingsCard from './SettingsCard'
import {
  listPushDevices,
  revokePushDevice,
  updateNotificationPreferences,
  type NotificationDevice,
  type NotificationPreferences,
} from '../../lib/api'
import { browserPushSupported, subscribeBrowserPush, unsubscribeBrowserPush } from '../../lib/push'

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
  const clamped = Math.max(0, Math.min(1439, Math.floor(min)))
  const hh = String(Math.floor(clamped / 60)).padStart(2, '0')
  const mm = String(clamped % 60).padStart(2, '0')
  return `${hh}:${mm}`
}

function clockToMinute(value: string): number {
  const [h, m] = value.split(':').map(Number)
  if (!Number.isFinite(h) || !Number.isFinite(m)) return 1080
  return Math.max(0, Math.min(1439, h * 60 + m))
}

function toggleStudyDay(days: string, day: string): string {
  const current = new Set(days.split(',').map((d) => d.trim()).filter(Boolean))
  if (current.has(day)) current.delete(day)
  else current.add(day)
  return STUDY_DAYS.map((d) => d.value).filter((d) => current.has(d)).join(',')
}

interface NotificationsSettingsProps {
  notificationPrefs: NotificationPreferences | null
  initialMsg: string
  pushDevices: NotificationDevice[]
  onPrefsChange: (next: NotificationPreferences | null) => void
  onDevicesChange: (next: NotificationDevice[]) => void
  highlightedId: string
}

export default function NotificationsSettings({
  notificationPrefs,
  initialMsg,
  pushDevices,
  onPrefsChange,
  onDevicesChange,
  highlightedId,
}: NotificationsSettingsProps) {
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState(initialMsg)
  const [timezoneDraft, setTimezoneDraft] = useState(notificationPrefs?.timezone ?? '')
  const [pushSupported, setPushSupported] = useState<boolean | null>(null)
  const [revokingDevice, setRevokingDevice] = useState('')

  useEffect(() => {
    setPushSupported(browserPushSupported())
  }, [])

  useEffect(() => {
    if (notificationPrefs?.timezone !== undefined) {
      setTimezoneDraft(notificationPrefs.timezone)
    }
  }, [notificationPrefs?.timezone])

  useEffect(() => {
    if (initialMsg) setMsg(initialMsg)
  }, [initialMsg])

  const savePrefs = async (next: NotificationPreferences) => {
    const previous = notificationPrefs
    onPrefsChange(next)
    setBusy(true)
    setMsg('')
    try {
      const saved = await updateNotificationPreferences(next)
      onPrefsChange(saved)
      setTimezoneDraft(saved.timezone)
      setMsg('Saved.')
      window.dispatchEvent(new Event('notifications-changed'))
      setTimeout(() => setMsg(''), 2000)
    } catch (e) {
      onPrefsChange(previous)
      setMsg(e instanceof Error ? e.message : 'Could not save notification preferences.')
      setTimeout(() => setMsg(''), 4000)
    } finally {
      setBusy(false)
    }
  }

  const patchPrefs = (patch: Partial<NotificationPreferences>) => {
    if (!notificationPrefs || busy) return
    void savePrefs({ ...notificationPrefs, ...patch })
  }

  const toggleBrowserPush = async (checked: boolean) => {
    if (!notificationPrefs || busy) return
    setBusy(true)
    setMsg('')
    try {
      if (checked) {
        const result = await subscribeBrowserPush()
        if (result === 'subscribed') {
          await savePrefs({ ...notificationPrefs, push_enabled: true })
        } else if (result === 'unavailable') {
          setMsg('Browser push is not configured on this deployment.')
        } else if (result === 'denied') {
          setMsg('Notifications are blocked in this browser. Allow them in site settings, then try again.')
        } else {
          setMsg('This browser cannot receive push messages.')
        }
      } else {
        await unsubscribeBrowserPush()
        await savePrefs({ ...notificationPrefs, push_enabled: false })
        onDevicesChange([])
      }
      listPushDevices()
        .then(onDevicesChange)
        .catch(() => setMsg('Push devices could not be loaded.'))
    } catch (e) {
      setMsg(e instanceof Error ? e.message : 'Could not change browser push.')
    } finally {
      setBusy(false)
    }
  }

  if (!notificationPrefs) {
    return (
      <div id="notifications" className="space-y-4">
        <SettingsCard
          id="setting-notification-channels"
          title="Notifications"
          description="Choose what Mathua may remind you about."
        >
          <p className="font-mono text-[11px] text-mathua-muted">
            {msg || 'Loading notification preferences.'}
          </p>
        </SettingsCard>
      </div>
    )
  }

  return (
    <div id="notifications" className="space-y-5">
      <div className="grid gap-5 lg:grid-cols-12 items-start">
        <div className="lg:col-span-5 space-y-5 min-w-0">
          <SettingsCard
            id="setting-notification-channels"
            title="Notification channels"
            description="In-app items appear in your notifications centre. Email reminders are on by default for verified addresses and can be turned off here."
            highlighted={highlightedId === 'setting-notification-channels'}
          >
        <div className="space-y-4">
          <div className="flex items-center justify-between gap-4 min-w-0">
            <div className="min-w-0">
              <span className="font-mono text-xs text-mathua-primary">In-app notifications</span>
              <p className="text-mathua-muted text-[11px] mt-0.5">
                Reminders and updates in your notifications centre.
              </p>
            </div>
            <Switch
              checked={notificationPrefs.in_app_enabled}
              disabled={busy}
              onCheckedChange={(checked) => patchPrefs({ in_app_enabled: checked })}
              aria-label="Toggle in-app notifications"
            />
          </div>

          <div className="border-t border-mathua-border pt-4 flex items-center justify-between gap-4 min-w-0">
            <div className="min-w-0">
              <span className="font-mono text-xs text-mathua-primary">Email</span>
              <p className="text-mathua-muted text-[11px] mt-0.5">
                On by default when your account has a verified email. Review reminders arrive at your preferred time below.
              </p>
            </div>
            <Switch
              checked={notificationPrefs.email_enabled}
              disabled={busy}
              onCheckedChange={(checked) => patchPrefs({ email_enabled: checked })}
              aria-label="Toggle email notifications"
            />
          </div>

          <div className="border-t border-mathua-border pt-4 flex items-center justify-between gap-4 min-w-0">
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
              disabled={busy || pushSupported === false}
              onCheckedChange={(checked) => void toggleBrowserPush(checked)}
              aria-label="Toggle browser push"
            />
          </div>
        </div>
      </SettingsCard>

      <SettingsCard
        id="setting-quiet-hours"
        title="Quiet hours and push devices"
        description="Pause notifications overnight or temporarily, and manage browsers subscribed to push."
        highlighted={highlightedId === 'setting-quiet-hours'}
      >
        <div className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3 min-w-0">
            <span className="font-mono text-xs text-mathua-secondary">Quiet hours</span>
            <div className="flex items-center gap-2">
              <input
                type="time"
                aria-label="Quiet hours start"
                value={minuteToClock(notificationPrefs.quiet_start_min)}
                disabled={busy}
                onChange={(e) => patchPrefs({ quiet_start_min: clockToMinute(e.target.value) })}
                className="bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-9 px-2 font-mono text-sm sm:text-xs text-mathua-primary disabled:opacity-50"
              />
              <span className="font-mono text-[11px] text-mathua-muted">to</span>
              <input
                type="time"
                aria-label="Quiet hours end"
                value={minuteToClock(notificationPrefs.quiet_end_min)}
                disabled={busy}
                onChange={(e) => patchPrefs({ quiet_end_min: clockToMinute(e.target.value) })}
                className="bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-9 px-2 font-mono text-sm sm:text-xs text-mathua-primary disabled:opacity-50"
              />
            </div>
          </div>

          <label className="flex items-center justify-between gap-4 min-w-0">
            <span className="font-mono text-xs text-mathua-secondary">Pause notifications until</span>
            <input
              type="date"
              value={notificationPrefs.paused_until ? notificationPrefs.paused_until.slice(0, 10) : ''}
              disabled={busy}
              onChange={(e) =>
                patchPrefs({
                  paused_until: e.target.value ? `${e.target.value}T23:59:00Z` : null,
                })
              }
              className="bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-9 px-2 font-mono text-sm sm:text-xs text-mathua-primary disabled:opacity-50"
            />
          </label>

          {notificationPrefs.paused_until && (
            <button
              type="button"
              disabled={busy}
              onClick={() => patchPrefs({ paused_until: null })}
              className="font-mono text-[11px] text-mathua-muted underline underline-offset-2 hover:text-mathua-blue disabled:opacity-50"
            >
              Resume notifications now
            </button>
          )}

          {notificationPrefs.push_enabled && pushDevices.length === 0 && (
            <p className="border-t border-mathua-border pt-3 font-mono text-[10px] text-mathua-muted">
              No device is registered for push on this account.
            </p>
          )}

          {pushDevices.length > 0 && (
            <div className="border-t border-mathua-border pt-4">
              <p className="font-mono text-[11px] uppercase text-mathua-muted mb-2">Registered push devices</p>
              <ul className="space-y-2">
                {pushDevices.map((device) => (
                  <li
                    key={device.id}
                    className="flex items-center justify-between gap-3 border border-mathua-border bg-mathua-code px-3 py-2"
                  >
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
                        setMsg('')
                        setRevokingDevice(device.id)
                        revokePushDevice(device.id)
                          .then(() => {
                            onDevicesChange(pushDevices.filter((row) => row.id !== device.id))
                            setMsg('Device revoked.')
                          })
                          .catch((e) => setMsg(e instanceof Error ? e.message : 'Could not revoke the device.'))
                          .finally(() => setRevokingDevice(''))
                      }}
                      className="shrink-0 border border-mathua-border px-2 h-8 font-mono text-[10px] uppercase tracking-wider text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                    >
                      Revoke
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      </SettingsCard>
        </div>

        <div className="lg:col-span-7 min-w-0">
      <SettingsCard
        id="setting-notification-schedule"
        title="Reminders, study schedule and digests"
        description="Control which events trigger reminders and how often digests arrive."
        highlighted={highlightedId === 'setting-notification-schedule'}
      >
        <div className="space-y-4">
          <div className="flex items-center justify-between gap-4 min-w-0">
            <div className="min-w-0">
              <span className="font-mono text-xs text-mathua-primary">Reviews due</span>
              <p className="text-mathua-muted text-[11px] mt-0.5">A nudge when spaced review is waiting.</p>
            </div>
            <Switch
              checked={notificationPrefs.reviews_enabled}
              disabled={busy}
              onCheckedChange={(checked) => patchPrefs({ reviews_enabled: checked })}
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
              disabled={busy}
              onCheckedChange={(checked) => patchPrefs({ milestones_enabled: checked })}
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
              disabled={busy}
              onCheckedChange={(checked) => patchPrefs({ inactivity_enabled: checked })}
              aria-label="Toggle inactivity notifications"
            />
          </div>

          <div className="border-t border-mathua-border pt-4">
            <div className="flex items-center justify-between gap-4 min-w-0">
              <div className="min-w-0">
                <span className="font-mono text-xs text-mathua-primary">Study reminders</span>
                <p className="text-mathua-muted text-[11px] mt-0.5">A reminder on the days you choose.</p>
              </div>
              <Switch
                checked={notificationPrefs.study_enabled}
                disabled={busy}
                onCheckedChange={(checked) =>
                  patchPrefs({
                    study_enabled: checked,
                    ...(checked && !notificationPrefs.study_days ? { study_days: 'mon,tue,wed,thu,fri' } : {}),
                  })
                }
                aria-label="Toggle study reminders"
              />
            </div>

            {notificationPrefs.study_enabled && (
              <div className="mt-3 space-y-3">
                <div>
                  <span className="font-mono text-[11px] text-mathua-muted">Days</span>
                  <div className="mt-1 flex flex-wrap gap-1.5">
                    {STUDY_DAYS.map((day) => {
                      const selected = notificationPrefs.study_days.split(',').includes(day.value)
                      return (
                        <button
                          key={day.value}
                          type="button"
                          aria-pressed={selected}
                          disabled={busy}
                          onClick={() =>
                            patchPrefs({ study_days: toggleStudyDay(notificationPrefs.study_days, day.value) })
                          }
                          className={`border px-2.5 h-8 font-mono text-[11px] disabled:opacity-50 ${
                            selected
                              ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                              : 'border-mathua-border text-mathua-secondary'
                          }`}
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
                    disabled={busy}
                    onChange={(e) => patchPrefs({ study_time_min: clockToMinute(e.target.value) })}
                    className="bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-9 px-2 font-mono text-sm sm:text-xs text-mathua-primary disabled:opacity-50"
                  />
                </label>
              </div>
            )}
          </div>

          <div className="border-t border-mathua-border pt-4 space-y-3">
            <label className="flex items-center justify-between gap-4 min-w-0">
              <span className="font-mono text-xs text-mathua-secondary">Review reminder time</span>
              <input
                type="time"
                value={minuteToClock(notificationPrefs.preferred_time_min)}
                disabled={busy}
                onChange={(e) => patchPrefs({ preferred_time_min: clockToMinute(e.target.value) })}
                className="bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-9 px-2 font-mono text-sm sm:text-xs text-mathua-primary disabled:opacity-50"
              />
            </label>

            <label className="flex items-center justify-between gap-4 min-w-0">
              <span className="font-mono text-xs text-mathua-secondary">Email and push digest</span>
              <select
                value={notificationPrefs.digest || 'immediate'}
                disabled={busy}
                onChange={(e) => patchPrefs({ digest: e.target.value })}
                className="bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-9 px-2 font-mono text-sm sm:text-xs text-mathua-primary disabled:opacity-50"
              >
                <option value="immediate">Send each one</option>
                <option value="daily">One daily digest</option>
                <option value="weekly">One weekly digest</option>
              </select>
            </label>

            <label className="block min-w-0">
              <span className="font-mono text-xs text-mathua-secondary">Timezone</span>
              <input
                type="text"
                value={timezoneDraft}
                disabled={busy}
                onChange={(e) => setTimezoneDraft(e.target.value)}
                onBlur={() => {
                  if (timezoneDraft.trim() && timezoneDraft !== notificationPrefs.timezone) {
                    patchPrefs({ timezone: timezoneDraft.trim() })
                  }
                }}
                placeholder="America/New_York"
                className="mt-1 w-full bg-mathua-code border border-mathua-border min-h-[44px] sm:min-h-0 sm:h-10 px-3 font-mono text-sm sm:text-xs text-mathua-primary focus:outline-none focus:border-mathua-blue disabled:opacity-50"
              />
            </label>
          </div>
        </div>
      </SettingsCard>
        </div>
      </div>

      {msg && (
        <p role="status" aria-live="polite" className="font-mono text-[11px] text-mathua-secondary">
          {msg}
        </p>
      )}
    </div>
  )
}
