'use client'

import { useState } from 'react'
import DangerZone from '../DangerZone'
import DeleteAccount from '../DeleteAccount'
import Loading from '../Loading'
import SettingsCard from './SettingsCard'
import {
  changePassword,
  createLinkToken,
  deleteIdentity,
  getIdentities,
  OAUTH_LABELS,
  startOAuthLogin,
  type OAuthProvider,
} from '../../lib/api'

interface AccountSecuritySettingsProps {
  identities: { provider: string; email: string }[]
  providers: OAuthProvider[]
  onIdentitiesChange: (next: { provider: string; email: string }[]) => void
  highlightedId: string
}

export default function AccountSecuritySettings({
  identities,
  providers,
  onIdentitiesChange,
  highlightedId,
}: AccountSecuritySettingsProps) {
  const [cpCurrent, setCpCurrent] = useState('')
  const [cpNew, setCpNew] = useState('')
  const [cpBusy, setCpBusy] = useState(false)
  const [cpMsg, setCpMsg] = useState('')
  const [idBusy, setIdBusy] = useState(false)
  const [idMsg, setIdMsg] = useState('')

  const connectedSet = new Set(identities.map((id) => id.provider))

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
      getIdentities().then(onIdentitiesChange).catch(() => {})
    } catch (e: unknown) {
      setIdMsg(e instanceof Error ? e.message : 'Disconnect failed, try again.')
    } finally {
      setIdBusy(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="grid gap-5 lg:grid-cols-2 items-start">
      <SettingsCard
        id="setting-change-password"
        title="Change password"
        description="Needs your current password. Forgot it? Sign out and use “Forgot password?” on the login page."
        highlighted={highlightedId === 'setting-change-password'}
      >
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <input
            type="password"
            value={cpCurrent}
            onChange={(e) => setCpCurrent(e.target.value)}
            placeholder="Current password"
            autoComplete="current-password"
            aria-label="Current password"
            className="min-w-0 bg-mathua-code border border-mathua-border rounded-none min-h-[44px] sm:min-h-0 sm:h-10 px-3 font-mono text-sm text-mathua-primary placeholder:text-mathua-muted focus:outline-none focus:border-mathua-blue"
          />
          <input
            type="password"
            value={cpNew}
            onChange={(e) => setCpNew(e.target.value)}
            placeholder="New password"
            autoComplete="new-password"
            aria-label="New password"
            className="min-w-0 bg-mathua-code border border-mathua-border rounded-none min-h-[44px] sm:min-h-0 sm:h-10 px-3 font-mono text-sm text-mathua-primary placeholder:text-mathua-muted focus:outline-none focus:border-mathua-blue"
          />
        </div>
        <button
          type="button"
          onClick={() => void handleChangePassword()}
          disabled={cpBusy}
          className="mt-3 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50 inline-flex items-center gap-2"
        >
          {cpBusy ? (
            <>
              <Loading inline size={11} /> Saving…
            </>
          ) : (
            'Change password'
          )}
        </button>
        {cpMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{cpMsg}</p>}
      </SettingsCard>

      <SettingsCard
        id="setting-connected-accounts"
        title="Connected sign-in accounts"
        description="Sign in with any of these: verified emails merge into this account, never a new one."
        highlighted={highlightedId === 'setting-connected-accounts'}
      >
        <div className="space-y-2">
          {identities.map((id) => (
            <div
              key={id.provider}
              className="flex items-center justify-between gap-3 border border-mathua-border px-3 h-10 min-w-0"
            >
              <span className="font-mono text-xs text-mathua-primary truncate">
                {OAUTH_LABELS[id.provider as OAuthProvider] ?? id.provider}
                {id.email && <span className="text-mathua-muted"> · {id.email}</span>}
              </span>
              <button
                type="button"
                onClick={() => void handleDisconnect(id.provider)}
                disabled={idBusy}
                className="shrink-0 font-mono text-[11px] text-mathua-muted hover:text-mathua-red disabled:opacity-50"
              >
                Disconnect
              </button>
            </div>
          ))}
          {providers.flatMap((p) =>
            connectedSet.has(p)
              ? []
              : [
                  <button
                    type="button"
                    key={p}
                    onClick={() => void handleConnect(p)}
                    disabled={idBusy}
                    className="w-full border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50"
                  >
                    Connect {OAUTH_LABELS[p]}
                  </button>,
                ],
          )}
          {providers.length === 0 && (
            <p className="font-mono text-[11px] text-mathua-muted">
              No external login services configured on this server.
            </p>
          )}
        </div>
        {idMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{idMsg}</p>}
      </SettingsCard>
      </div>

      <div className="pt-5 border-t border-mathua-border">
        <SettingsCard
          id="setting-danger-zone"
          title="Danger zone"
          description="Irreversible actions on your learning record and account."
          danger
          bare
          highlighted={highlightedId === 'setting-danger-zone'}
        >
          <div className="grid gap-5 lg:grid-cols-2 items-start">
            <DangerZone />
            <DeleteAccount />
          </div>
        </SettingsCard>
      </div>
    </div>
  )
}
