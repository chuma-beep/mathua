'use client'

import { useEffect, useState } from 'react'
import SettingsCard from './SettingsCard'
import { disableShare, enableShare, type UserSettings } from '../../lib/api'

type LeaderboardPrivacy = NonNullable<UserSettings['leaderboard_privacy']>
type FriendsVisibility = NonNullable<UserSettings['friends_visibility']>

const LEADERBOARD_PRIVACY_CHOICES: { value: LeaderboardPrivacy; label: string }[] = [
  { value: 'named', label: 'Show my name' },
  { value: 'anonymous', label: 'Show as anonymous' },
  { value: 'hidden', label: 'Turn off leaderboards' },
]

const FRIENDS_VISIBILITY_CHOICES: { value: FriendsVisibility; label: string }[] = [
  { value: 'friends', label: 'Visible to friends' },
  { value: 'nobody', label: 'Turn off friends' },
]

interface PrivacySettingsProps {
  settings: UserSettings
  friendsEnabled: boolean
  onLeaderboardPrivacy: (value: LeaderboardPrivacy) => void
  onFriendsVisibility: (value: FriendsVisibility) => void
  onShowBadges?: (show: boolean) => void
  highlightedId: string
}

export default function PrivacySettings({
  settings,
  friendsEnabled,
  onLeaderboardPrivacy,
  onFriendsVisibility,
  onShowBadges,
  highlightedId,
}: PrivacySettingsProps) {
  const [shareUrl, setShareUrl] = useState('')
  const [shareBusy, setShareBusy] = useState(false)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    try {
      const savedShare = localStorage.getItem('mathua_share_url')
      if (savedShare) setShareUrl(savedShare)
    } catch {
      /* private mode */
    }
  }, [])

  const leaderboardPrivacy = settings.leaderboard_privacy ?? 'named'
  const friendsVisibility = settings.friends_visibility ?? 'friends'
  const showBadges = settings.show_badges !== false

  const handleShare = async (enable: boolean) => {
    setShareBusy(true)
    try {
      if (enable) {
        const res = await enableShare()
        const url = `${window.location.origin}/share?token=${res.token}`
        setShareUrl(url)
        try {
          localStorage.setItem('mathua_share_url', url)
        } catch {
          /* ignore */
        }
      } else {
        await disableShare()
        setShareUrl('')
        try {
          localStorage.removeItem('mathua_share_url')
        } catch {
          /* ignore */
        }
      }
    } catch {
      console.error('share toggle failed')
    } finally {
      setShareBusy(false)
    }
  }

  return (
    <div className="grid gap-5 lg:grid-cols-2 items-start">
      <SettingsCard
        id="setting-leaderboard-privacy"
        highlighted={highlightedId === 'setting-leaderboard-privacy'}
      >
        <h2 id="leaderboard-privacy-label" className="font-mono text-sm text-mathua-primary">
          Leaderboard privacy
        </h2>
        <p id="leaderboard-privacy-help" className="text-mathua-muted text-xs mt-1">
          Anonymous gives you a random name on the public board. Turning leaderboards off also removes the leaderboard
          from navigation. You can turn them back on here at any time.
        </p>
        <div
          role="group"
          aria-labelledby="leaderboard-privacy-label"
          aria-describedby="leaderboard-privacy-help"
          className="flex flex-wrap gap-2 mt-4"
        >
          {LEADERBOARD_PRIVACY_CHOICES.map((choice) => {
            const selected = leaderboardPrivacy === choice.value
            const isOffToggle = choice.value === 'hidden'
            const label = isOffToggle && selected ? 'Turn on leaderboards' : choice.label
            const nextValue = isOffToggle && selected ? 'named' : choice.value
            return (
              <button
                key={choice.value}
                type="button"
                aria-pressed={isOffToggle ? undefined : selected}
                onClick={() => onLeaderboardPrivacy(nextValue)}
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
      </SettingsCard>

      {friendsEnabled && (
        <SettingsCard
          id="setting-friends-visibility"
          highlighted={highlightedId === 'setting-friends-visibility'}
        >
          <h2 id="friends-visibility-label" className="font-mono text-sm text-mathua-primary">
            Friends
          </h2>
          <p id="friends-visibility-help" className="text-mathua-muted text-xs mt-1">
            Friends see your name and a shared view of mastered concepts. Turning friends off hides you from their
            lists and stops new requests. Nothing about answers, attempts or weaknesses is shared either way.
          </p>
          <div
            role="group"
            aria-labelledby="friends-visibility-label"
            aria-describedby="friends-visibility-help"
            className="flex flex-wrap gap-2 mt-4"
          >
            {FRIENDS_VISIBILITY_CHOICES.map((choice) => {
              const selected = friendsVisibility === choice.value
              return (
                <button
                  key={choice.value}
                  type="button"
                  aria-pressed={selected}
                  onClick={() => onFriendsVisibility(choice.value)}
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
        </SettingsCard>
      )}

      <div className={friendsEnabled && !onShowBadges ? 'lg:col-span-2 min-w-0' : 'min-w-0'}>
      <SettingsCard
        id="setting-share-link"
        title="Share with parent or teacher"
        description="Generate a read-only link to this student's progress, activity and weak spots."
        highlighted={highlightedId === 'setting-share-link'}
      >
        {shareUrl ? (
          <div className="min-w-0">
            <input
              readOnly
              value={shareUrl}
              aria-label="Share link"
              onFocus={(e) => e.currentTarget.select()}
              className="w-full bg-mathua-code border border-mathua-border rounded-none min-h-[44px] sm:min-h-0 sm:h-10 px-3 font-mono text-sm sm:text-xs text-mathua-primary focus:outline-none focus:border-mathua-blue min-w-0"
            />
            <div className="flex gap-2 mt-3">
              <button
                type="button"
                onClick={() => {
                  const done = () => {
                    setCopied(true)
                    setTimeout(() => setCopied(false), 2000)
                  }
                  if (navigator.clipboard?.writeText) {
                    navigator.clipboard.writeText(shareUrl).then(done).catch(() => done())
                  } else {
                    done()
                  }
                }}
                className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono"
              >
                {copied ? 'Copied!' : 'Copy link'}
              </button>
              <button
                type="button"
                onClick={() => void handleShare(false)}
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
            onClick={() => void handleShare(true)}
            disabled={shareBusy}
            className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
          >
            {shareBusy ? 'Generating…' : 'Enable share link'}
          </button>
        )}
      </SettingsCard>
      </div>

      {onShowBadges && (
        <SettingsCard
          id="setting-account-badges"
          highlighted={highlightedId === 'setting-account-badges'}
        >
          <h2 id="account-badges-label" className="font-mono text-sm text-mathua-primary">
            Account badge
          </h2>
          <p id="account-badges-help" className="text-mathua-muted text-xs mt-1">
            Show or hide your Contributor (λ) or Plus (∞) emblem on your profile, sidebar and leaderboards. Anonymous
            leaderboard entries never show a badge.
          </p>
          <div
            role="group"
            aria-labelledby="account-badges-label"
            aria-describedby="account-badges-help"
            className="flex flex-wrap gap-2 mt-4"
          >
            {[
              { value: true, label: 'Show my badge' },
              { value: false, label: 'Hide my badge' },
            ].map((choice) => {
              const selected = showBadges === choice.value
              return (
                <button
                  key={choice.label}
                  type="button"
                  aria-pressed={selected}
                  onClick={() => onShowBadges(choice.value)}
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
        </SettingsCard>
      )}
    </div>
  )
}
