'use client'

import { useEffect, useState } from 'react'
import {
  createPersonalToken,
  getErrorMessage,
  getMcpEndpointUrl,
  listPersonalTokens,
  revokePersonalToken,
  type PersonalAccessToken,
} from '../../lib/api'
import McpClientSetupPicker from './McpClientSetupPicker'

function shortDate(value?: string): string {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

export default function McpTokensSection({ standalone = false }: { standalone?: boolean } = {}) {
  const [tokens, setTokens] = useState<PersonalAccessToken[]>([])
  const [loaded, setLoaded] = useState(false)
  const [name, setName] = useState('')
  const [expiresDays, setExpiresDays] = useState('90')
  const [busy, setBusy] = useState(false)
  const [revokingId, setRevokingId] = useState('')
  const [error, setError] = useState('')
  const [newToken, setNewToken] = useState('')
  const [copiedToken, setCopiedToken] = useState(false)
  const [copiedConfig, setCopiedConfig] = useState(false)

  useEffect(() => {
    let live = true
    if (typeof listPersonalTokens !== 'function') {
      setLoaded(true)
      return
    }
    listPersonalTokens()
      .then((list) => {
        if (live && Array.isArray(list)) setTokens(list)
      })
      .catch(() => {
        // Optional section: fail silently on load if endpoint is unreachable.
      })
      .finally(() => {
        if (live) setLoaded(true)
      })
    return () => {
      live = false
    }
  }, [])

  const handleCreate = async () => {
    const cleanName = name.trim()
    if (!cleanName) {
      setError('Enter a name for this token first (for example Claude Desktop or Cursor).')
      return
    }
    setBusy(true)
    setError('')
    setNewToken('')
    try {
      const res = await createPersonalToken({
        name: cleanName,
        expires_in_days: Number(expiresDays) || 90,
      })
      setNewToken(res.token)
      setTokens((current) => [res.record, ...current])
      setName('')
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const handleRevoke = async (id: string) => {
    setRevokingId(id)
    setError('')
    try {
      await revokePersonalToken(id)
      setTokens((current) => current.filter((tok) => tok.id !== id))
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setRevokingId('')
    }
  }

  const endpointUrl = typeof getMcpEndpointUrl === 'function' ? getMcpEndpointUrl() : 'https://mathua.com/api/mcp'
  const mcpConfigSnippet = newToken
    ? JSON.stringify(
        {
          mcpServers: {
            mathua: {
              url: endpointUrl,
              headers: {
                Authorization: `Bearer ${newToken}`,
              },
            },
          },
        },
        null,
        2,
      )
    : ''

  const copyValue = async (value: string, kind: 'token' | 'config') => {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(value)
      }
      if (kind === 'token') {
        setCopiedToken(true)
        setTimeout(() => setCopiedToken(false), 2000)
      } else {
        setCopiedConfig(true)
        setTimeout(() => setCopiedConfig(false), 2000)
      }
    } catch {
      setError('Could not copy to clipboard in this browser.')
    }
  }

  return (
    <div className={standalone ? 'min-w-0' : 'border-t border-mathua-border pt-6 min-w-0'}>
      <span className="font-mono text-sm text-mathua-primary">Connect AI tools (MCP)</span>
      <p className="text-mathua-muted text-xs mt-1">
        Connect any MCP-compatible AI tool (Gemini CLI, VS Code Copilot, Cursor, Windsurf, Claude, ChatGPT or another client) to read your course maps, study plans, missing prerequisites, practice hints, worked examples and due reviews. Remote web connectors can use OAuth 2.1 discovery automatically, or you can create a personal access token below. Access is strictly read-only and revocable anytime.
      </p>

      <div className="mt-3 grid gap-2 sm:grid-cols-[minmax(0,1fr)_auto_auto]">
        <input
          type="text"
          value={name}
          onChange={(event) => setName(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter' && !busy) {
              event.preventDefault()
              void handleCreate()
            }
          }}
          placeholder="Token label (e.g. Gemini CLI, VS Code or Cursor)"
          aria-label="MCP token label"
          maxLength={80}
          className="min-h-[44px] sm:min-h-[40px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 font-mono text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue"
        />
        <select
          value={expiresDays}
          onChange={(event) => setExpiresDays(event.target.value)}
          aria-label="MCP token expiry"
          className="min-h-[44px] sm:min-h-[40px] border border-mathua-border bg-mathua-bg px-2.5 font-mono text-sm sm:text-xs text-mathua-primary"
        >
          <option value="30">30 days</option>
          <option value="90">90 days</option>
          <option value="365">1 year</option>
        </select>
        <button
          type="button"
          onClick={() => void handleCreate()}
          disabled={busy}
          className="min-h-[40px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
        >
          {busy ? 'Creating...' : 'Create token'}
        </button>
      </div>

      {error ? (
        <p className="mt-2 font-mono text-xs text-mathua-red" role="alert">
          {error}
        </p>
      ) : null}

      {newToken ? (
        <div className="mt-3 space-y-2.5 border border-mathua-blue bg-mathua-bg p-3 min-w-0">
          <p className="font-mono text-[11px] text-mathua-blue">
            Copy this token now. It will not be shown again.
          </p>
          <div className="flex flex-wrap gap-2">
            <input
              readOnly
              value={newToken}
              aria-label="Created MCP token"
              onFocus={(event) => event.currentTarget.select()}
              className="min-h-[44px] sm:min-h-[38px] min-w-0 w-full sm:flex-1 border border-mathua-border bg-mathua-surface px-2.5 font-mono text-sm sm:text-xs text-mathua-primary"
            />
            <button
              type="button"
              onClick={() => void copyValue(newToken, 'token')}
              className="min-h-[38px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue"
            >
              {copiedToken ? 'Copied token' : 'Copy token'}
            </button>
          </div>
          <div>
            <div className="flex items-center justify-between gap-2">
              <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                MCP client configuration
              </span>
              <button
                type="button"
                onClick={() => void copyValue(mcpConfigSnippet, 'config')}
                className="font-mono text-[11px] text-mathua-blue hover:underline"
              >
                {copiedConfig ? 'Copied config' : 'Copy config'}
              </button>
            </div>
            <pre className="mt-1 overflow-x-auto border border-mathua-border bg-mathua-surface p-2 font-mono text-[11px] text-mathua-primary">
              {mcpConfigSnippet}
            </pre>
          </div>
          <McpClientSetupPicker endpointUrl={endpointUrl} token={newToken} />
        </div>
      ) : null}

      {loaded && tokens.length > 0 ? (
        <ul className="mt-3 divide-y divide-mathua-border border border-mathua-border bg-mathua-bg">
          {tokens.map((tok) => (
            <li key={tok.id} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
              <div className="min-w-0">
                <p className="truncate font-mono text-xs text-mathua-primary">{tok.name}</p>
                <p className="font-mono text-[10px] text-mathua-muted">
                  {[
                    `${tok.prefix}...`,
                    tok.scopes,
                    tok.last_used_at ? `Last used ${shortDate(tok.last_used_at)}` : 'Never used',
                    tok.expires_at ? `Expires ${shortDate(tok.expires_at)}` : '',
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
              </div>
              <button
                type="button"
                onClick={() => void handleRevoke(tok.id)}
                disabled={revokingId === tok.id}
                className="min-h-[32px] shrink-0 border border-mathua-border px-2.5 font-mono text-[11px] text-mathua-muted hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
              >
                {revokingId === tok.id ? 'Revoking...' : 'Revoke'}
              </button>
            </li>
          ))}
        </ul>
      ) : null}

      <p className="mt-2 font-mono text-[10px] text-mathua-muted break-all">
        Endpoint: {endpointUrl} ·{' '}
        <a href="/docs/connections" className="text-mathua-blue hover:underline">
          Connection guide
        </a>
      </p>
    </div>
  )
}
