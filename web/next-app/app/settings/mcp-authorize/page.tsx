'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import AppShell from '../../../components/app-shell'
import SectionHeader from '../../../components/SectionHeader'
import Footer from '../../../components/Footer'
import Loading from '../../../components/Loading'
import {
  decideMcpOAuthAuthorization,
  getErrorMessage,
  inspectMcpOAuthClient,
  type McpOAuthClientInfo,
} from '../../../lib/api'
import { isLoggedIn } from '../../../lib/auth'

interface AuthQuery {
  clientId: string
  redirectUri: string
  state: string
  codeChallenge: string
  codeChallengeMethod: string
  scope: string
  resource: string
}

export default function McpAuthorizePage() {
  const [signedIn, setSignedIn] = useState<boolean | null>(null)
  const [returnTarget, setReturnTarget] = useState('')
  const [query, setQuery] = useState<AuthQuery | null>(null)
  const [client, setClient] = useState<McpOAuthClientInfo | null>(null)
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState<'approve' | 'deny' | ''>('')
  const [error, setError] = useState('')

  useEffect(() => {
    const logged = isLoggedIn()
    setSignedIn(logged)
    setReturnTarget(`${window.location.pathname}${window.location.search}`)
    const params = new URLSearchParams(window.location.search)
    const q: AuthQuery = {
      clientId: params.get('client_id') || '',
      redirectUri: params.get('redirect_uri') || '',
      state: params.get('state') || '',
      codeChallenge: params.get('code_challenge') || '',
      codeChallengeMethod: params.get('code_challenge_method') || (params.get('code_challenge') ? 'S256' : ''),
      scope: params.get('scope') || 'read:study',
      resource: params.get('resource') || '',
    }
    setQuery(q)

    if (!logged) {
      setLoading(false)
      return
    }
    if (!q.clientId || !q.redirectUri) {
      setError('This authorization link is missing required client details.')
      setLoading(false)
      return
    }
    inspectMcpOAuthClient(q.clientId, q.redirectUri)
      .then((info) => setClient(info))
      .catch((err) => setError(getErrorMessage(err)))
      .finally(() => setLoading(false))
  }, [])

  const submitDecision = async (approve: boolean) => {
    if (!query || busy) return
    setBusy(approve ? 'approve' : 'deny')
    setError('')
    try {
      const res = await decideMcpOAuthAuthorization({
        client_id: query.clientId,
        redirect_uri: query.redirectUri,
        state: query.state,
        code_challenge: query.codeChallenge,
        code_challenge_method: query.codeChallengeMethod,
        scope: query.scope,
        ...(query.resource ? { resource: query.resource } : {}),
        approve,
      })
      window.location.assign(res.redirect_url)
    } catch (err) {
      setError(getErrorMessage(err))
      setBusy('')
    }
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0">
          <span className="flex justify-between items-center mb-4">
            <Link href="/settings" className="text-mathua-secondary text-sm hover:text-mathua-primary">
              ← Settings
            </Link>
          </span>

          <div className="max-w-lg mx-auto mt-8 sm:mt-12 w-full min-w-0">
            <SectionHeader label="Connect AI tool" title="Authorize read-only access" />

            {loading ? (
              <Loading label="VERIFYING REQUEST" />
            ) : !signedIn ? (
              <div className="mt-6 bg-mathua-surface border border-mathua-border p-5 text-center space-y-4">
                <p className="font-mono text-xs text-mathua-secondary">
                  Sign in to your Mathua account to approve or deny this connection.
                </p>
                <Link
                  href={returnTarget ? `/login?return=${encodeURIComponent(returnTarget)}` : '/login'}
                  className="inline-flex min-h-[40px] items-center justify-center border border-mathua-blue px-5 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                >
                  Sign in
                </Link>
              </div>
            ) : error && !client ? (
              <div className="mt-6 bg-mathua-surface border border-mathua-border p-5 space-y-3">
                <p className="font-mono text-xs text-mathua-red" role="alert">
                  {error}
                </p>
                <Link href="/settings" className="inline-block font-mono text-xs text-mathua-blue hover:underline">
                  Return to Settings
                </Link>
              </div>
            ) : client ? (
              <div className="mt-6 bg-mathua-surface border border-mathua-border p-5 space-y-4">
                <div>
                  <p className="font-mono text-sm text-mathua-primary">{client.client_name}</p>
                  <p className="text-xs text-mathua-muted mt-1">
                    This app is requesting read-only access to your Mathua study data through MCP.
                  </p>
                  <p className="font-mono text-[11px] text-mathua-secondary mt-2 break-all">
                    Callback URL: <span className="text-mathua-primary">{client.redirect_uri}</span>
                  </p>
                </div>

                <div className="border border-mathua-border bg-mathua-bg p-3 space-y-1.5">
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                    Scope: read:study
                  </p>
                  <ul className="list-disc pl-4 text-xs text-mathua-secondary space-y-1">
                    <li>Read your study profile, XP goal, mastery counts and weak concepts</li>
                    <li>Read your Course Mapper courses, missing prerequisites and study plans</li>
                    <li>Read your due spaced-repetition reviews and recent learning history</li>
                    <li>Look up curriculum prerequisites, practice hints and worked examples</li>
                  </ul>
                  <p className="text-[11px] text-mathua-muted pt-1">
                    This connection can never edit your account, change progress or view your password. You can revoke it anytime from Settings.
                  </p>
                </div>

                {error ? (
                  <p className="font-mono text-xs text-mathua-red" role="alert">
                    {error}
                  </p>
                ) : null}

                <div className="flex flex-wrap gap-2">
                  <button
                    type="button"
                    disabled={busy !== ''}
                    onClick={() => void submitDecision(true)}
                    className="min-h-[42px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                  >
                    {busy === 'approve' ? 'Approving...' : 'Approve read-only access'}
                  </button>
                  <button
                    type="button"
                    disabled={busy !== ''}
                    onClick={() => void submitDecision(false)}
                    className="min-h-[42px] border border-mathua-border px-4 font-mono text-xs text-mathua-secondary hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
                  >
                    {busy === 'deny' ? 'Cancelling...' : 'Deny'}
                  </button>
                </div>
              </div>
            ) : null}
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
