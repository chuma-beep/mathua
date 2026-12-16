'use client'

import { useState } from 'react'
import LeagueAvatar from '../LeagueAvatar'
import Loading from '../Loading'
import { useAuthState } from '../../hooks/useAuthState'
import { useMyLeagueFrame } from '../../hooks/useMyLeagueFrame'
import { Dices } from '../icons'
import { Input } from '@/components/ui/input'
import SettingsCard from './SettingsCard'
import {
  avatarImageUrl,
  deleteAvatar,
  requestEmailVerification,
  updateProfileName,
  updateSettings,
  uploadAvatar,
  type UserSettings,
} from '../../lib/api'
import { getUserInfo, setUserInfo } from '../../lib/auth'
import { DICEBEAR_STYLES, dicebearUrl, randomDicebear, type DicebearPick } from '../../lib/dicebear'

interface ProfileSettingsProps {
  settings: UserSettings
  onSettingsChange: (next: UserSettings) => void
  highlightedId: string
}

const stripPreset = (s: UserSettings): UserSettings => {
  const next = { ...s }
  delete next.avatar_preset
  return next
}

export default function ProfileSettings({
  settings,
  onSettingsChange,
  highlightedId,
}: ProfileSettingsProps) {
  const { loggedIn, user } = useAuthState()
  const leagueFrame = useMyLeagueFrame(loggedIn, user)
  const [displayName, setDisplayName] = useState(() => getUserInfo()?.name ?? '')
  const [recoveryEmail, setRecoveryEmail] = useState(() => getUserInfo()?.email ?? '')
  const [nameBusy, setNameBusy] = useState(false)
  const [nameMsg, setNameMsg] = useState('')
  const [verifyMsg, setVerifyMsg] = useState('')
  const [verifyBusy, setVerifyBusy] = useState(false)
  const [photoBusy, setPhotoBusy] = useState(false)
  const [photoMsg, setPhotoMsg] = useState('')
  const [photoVersion, setPhotoVersion] = useState<number | null>(null)
  const [pendingDice, setPendingDice] = useState<DicebearPick | null>(null)
  const [imageBusy, setImageBusy] = useState(false)
  const [imageMsg, setImageMsg] = useState('')

  const gallerySeed = (typeof window !== 'undefined' ? getUserInfo()?.student_id : undefined) ?? 'guest'
  const gridSeed = pendingDice?.seed ?? settings.avatar_dicebear?.seed ?? gallerySeed
  const currentPhotoUrl = settings.avatar_custom ? avatarImageUrl(photoVersion ?? undefined) : undefined
  const currentDice = settings.avatar_dicebear
  const userEmail = typeof window !== 'undefined' ? getUserInfo()?.email ?? '' : ''
  const userEmailVerified = typeof window !== 'undefined' ? getUserInfo()?.email_verified ?? false : false

  const pendingDiffers =
    pendingDice !== null &&
    (pendingDice.style !== settings.avatar_dicebear?.style ||
      pendingDice.seed !== settings.avatar_dicebear?.seed ||
      settings.avatar_custom === true)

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
      const serverMessage = (e as { serverMessage?: string })?.serverMessage
      setNameMsg(serverMessage || 'Couldn’t save, check your connection and try again.')
    } finally {
      setNameBusy(false)
    }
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

  const handleSaveImage = async () => {
    if (!pendingDice) return
    setImageBusy(true)
    setImageMsg('')
    try {
      const next = stripPreset({
        ...settings,
        avatar_custom: false,
        avatar_dicebear: { style: pendingDice.style, seed: pendingDice.seed },
      })
      onSettingsChange(next)
      await updateSettings(next)
      if (settings.avatar_custom) await deleteAvatar().catch(() => {})
      setPhotoVersion(null)
      setPendingDice(null)
      setImageMsg('Image saved.')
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
      onSettingsChange(next)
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
      onSettingsChange(next)
      setPendingDice(null)
      setPhotoVersion(null)
      const removedInfo = getUserInfo()
      if (removedInfo) setUserInfo({ ...removedInfo })
    } catch {
      console.error('deleteAvatar failed')
    } finally {
      setPhotoBusy(false)
    }
  }

  return (
    <div className="grid gap-5 lg:grid-cols-12 items-start">
      <div className="lg:col-span-5 min-w-0">
      <SettingsCard
        id="setting-display-name"
        title="Display name and recovery email"
        description="Your display name and password-reset email. Username stays the same."
        highlighted={highlightedId === 'setting-display-name'}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault()
            void handleSaveName()
          }}
          className="space-y-4"
        >
          <div>
            <label htmlFor="display-name" className="font-mono text-[11px] uppercase text-mathua-muted block">
              Display name
            </label>
            <div className="flex flex-col sm:flex-row gap-2 mt-2">
              <Input
                id="display-name"
                type="text"
                value={displayName}
                maxLength={50}
                onChange={(e) => setDisplayName(e.target.value)}
                placeholder="Your name"
                enterKeyHint="done"
                className="flex-1 h-10"
              />
              <button
                type="submit"
                disabled={nameBusy}
                className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50 shrink-0 inline-flex items-center justify-center gap-2"
              >
                {nameBusy ? (
                  <>
                    <Loading inline size={11} /> Saving…
                  </>
                ) : (
                  'Save profile'
                )}
              </button>
            </div>
          </div>

          <div>
            <label htmlFor="recovery-email" className="font-mono text-[11px] uppercase text-mathua-muted block">
              Recovery email (optional)
            </label>
            <p className="text-mathua-muted text-xs mt-1">Used only for password reset. Empty clears it.</p>
            <Input
              id="recovery-email"
              type="email"
              value={recoveryEmail}
              onChange={(e) => setRecoveryEmail(e.target.value)}
              placeholder="you@example.com"
              autoComplete="email"
              className="mt-2 h-10"
            />
          </div>
        </form>

        {nameMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-3">{nameMsg}</p>}

        {userEmail !== '' && !userEmailVerified && (
          <div className="mt-3 flex flex-wrap items-center gap-2 border-t border-mathua-border pt-3">
            <span className="font-mono text-[11px] text-mathua-muted">
              Email unverified: logins won’t merge until you verify.
            </span>
            <button
              type="button"
              onClick={() => void handleVerifyEmail()}
              disabled={verifyBusy}
              className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-3 h-8 text-[11px] font-mono disabled:opacity-50"
            >
              {verifyBusy ? 'Sending…' : 'Verify email'}
            </button>
          </div>
        )}
        {verifyMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{verifyMsg}</p>}
      </SettingsCard>
      </div>

      <div className="lg:col-span-7 min-w-0">
      <SettingsCard
        id="setting-avatar"
        title="Profile picture"
        description="Pick a generated character or upload your own photo."
        highlighted={highlightedId === 'setting-avatar'}
      >
        <div className="flex items-center gap-4">
          <LeagueAvatar
            tier={leagueFrame.tier}
            weeklyXp={leagueFrame.xp}
            seed={gridSeed}
            name={displayName || 'You'}
            size={56}
            url={
              pendingDice
                ? dicebearUrl(pendingDice.style, pendingDice.seed)
                : currentPhotoUrl ??
                  (currentDice ? dicebearUrl(currentDice.style as DicebearPick['style'], currentDice.seed) : undefined)
            }
          />
          <div className="min-w-0">
            <p className="font-mono text-[11px] uppercase text-mathua-muted">Current picture</p>
            <p className="text-mathua-muted text-xs mt-1 break-words">
              {pendingDice
                ? 'New preview, not saved yet.'
                : settings.avatar_custom
                  ? 'Your uploaded photo.'
                  : currentDice
                    ? 'Your DiceBear character.'
                    : 'Automatic, pick a character or upload a photo.'}
            </p>
          </div>
        </div>

        <p className="font-mono text-[11px] uppercase text-mathua-muted mt-5 mb-2">Pick a character</p>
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
                className={`p-1 border rounded-none transition-colors bg-mathua-code ${
                  selected ? 'border-mathua-blue' : 'border-transparent hover:border-mathua-border'
                }`}
              >
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={dicebearUrl(style, gridSeed)}
                  alt={`${style} avatar character`}
                  width={64}
                  height={64}
                  loading="lazy"
                  className="w-full h-auto"
                />
              </button>
            )
          })}
        </div>

        <div className="flex flex-wrap gap-2 mt-4">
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
            onClick={() => void handleSaveImage()}
            disabled={!pendingDiffers || imageBusy}
            className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50 inline-flex items-center gap-2"
          >
            {imageBusy ? (
              <>
                <Loading inline size={11} /> Saving…
              </>
            ) : (
              'Save image'
            )}
          </button>
          <label className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono inline-flex items-center gap-2 cursor-pointer focus-within:border-mathua-blue focus-within:text-mathua-blue">
            {photoBusy ? (
              <>
                <Loading inline size={11} /> Uploading…
              </>
            ) : (
              'Upload photo'
            )}
            <input
              type="file"
              accept="image/png,image/jpeg,image/gif,image/webp"
              aria-label="Upload profile photo"
              aria-describedby="photo-limits"
              className="hidden"
              disabled={photoBusy}
              onChange={(e) => {
                void handleUpload(e.target.files?.[0])
                e.target.value = ''
              }}
            />
          </label>
          {settings.avatar_custom && (
            <button
              type="button"
              onClick={() => void handleRemovePhoto()}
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
          Characters by{' '}
          <a
            href="https://www.dicebear.com"
            target="_blank"
            rel="noreferrer"
            className="text-mathua-blue hover:text-mathua-blue-hover"
          >
            DiceBear
          </a>
          . Photos up to 512KB.
        </p>
      </SettingsCard>
      </div>
    </div>
  )
}
