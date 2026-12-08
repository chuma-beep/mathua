'use client'

import { useCallback, useEffect, useState } from 'react'
import {
  deleteByokKey,
  getErrorMessage,
  listByokKeys,
  saveByokKey,
  type ByokKeyMetadata,
  type ByokProviderSpec,
} from '../../lib/api'

function formatUpdated(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

export default function ByokKeysSection() {
  const [providers, setProviders] = useState<ByokProviderSpec[]>([])
  const [keys, setKeys] = useState<ByokKeyMetadata[]>([])
  const [loading, setLoading] = useState(true)
  const [editing, setEditing] = useState('')
  const [apiKeyInput, setApiKeyInput] = useState('')
  const [modelInput, setModelInput] = useState('')
  const [confirmRemove, setConfirmRemove] = useState('')
  const [busy, setBusy] = useState('')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await listByokKeys()
      setProviders(data.providers)
      setKeys(data.keys)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const openEditor = (spec: ByokProviderSpec, existing?: ByokKeyMetadata) => {
    setEditing(spec.name)
    setApiKeyInput('')
    setModelInput(existing?.model || spec.default_model)
    setConfirmRemove('')
    setError('')
    setNotice('')
  }

  const handleSave = async (event: React.FormEvent, spec: ByokProviderSpec) => {
    event.preventDefault()
    const trimmedKey = apiKeyInput.trim()
    if (!trimmedKey) {
      setError('Paste an API key first.')
      return
    }
    setBusy(`save:${spec.name}`)
    setError('')
    setNotice('')
    try {
      const saved = await saveByokKey(spec.name, trimmedKey, modelInput.trim())
      setKeys((current) => [saved, ...current.filter((item) => item.provider !== spec.name)])
      setEditing('')
      setApiKeyInput('')
      setNotice(`Saved encrypted ${spec.label} key (${saved.key_hint}).`)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setBusy('')
    }
  }

  const handleDelete = async (spec: ByokProviderSpec) => {
    setBusy(`delete:${spec.name}`)
    setError('')
    setNotice('')
    try {
      await deleteByokKey(spec.name)
      setKeys((current) => current.filter((item) => item.provider !== spec.name))
      setConfirmRemove('')
      setNotice(`Removed ${spec.label} key.`)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setBusy('')
    }
  }

  return (
    <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
      <span className="font-mono text-sm text-mathua-primary">Bring your own AI key</span>
      <p className="text-mathua-muted text-xs mt-1">
        Store an encrypted Google Gemini, OpenAI, Anthropic, OpenRouter, DeepSeek, Groq, Mistral or xAI API key for Course Mapper AI assist and the document assistant. Keys are sealed with AES-256-GCM at rest and never shown again after saving.
      </p>

      {loading ? (
        <p className="font-mono text-[11px] text-mathua-muted mt-3" role="status">
          Loading saved keys...
        </p>
      ) : (
        <ul className="mt-4 grid gap-3 lg:grid-cols-2">
          {providers.map((spec) => {
            const saved = keys.find((k) => k.provider === spec.name)
            const isEditing = editing === spec.name
            const isConfirming = confirmRemove === spec.name
            return (
              <li key={spec.name} className="border border-mathua-border p-3 min-w-0">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0">
                    <p className="font-mono text-xs text-mathua-primary">{spec.label}</p>
                    {saved ? (
                      <p className="font-mono text-[10px] text-mathua-green mt-1 break-all">
                        Saved · {saved.key_hint} · {saved.model}
                        {saved.updated_at ? ` · ${formatUpdated(saved.updated_at)}` : ''}
                      </p>
                    ) : (
                      <p className="font-mono text-[10px] text-mathua-muted mt-1">
                        Not configured · default model {spec.default_model}
                      </p>
                    )}
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <button
                      type="button"
                      disabled={busy !== ''}
                      onClick={() => (isEditing ? setEditing('') : openEditor(spec, saved))}
                      className="min-h-[38px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                    >
                      {isEditing ? 'Cancel' : saved ? 'Replace key' : `Add ${spec.label} key`}
                    </button>
                    {saved && !isConfirming ? (
                      <button
                        type="button"
                        disabled={busy !== ''}
                        onClick={() => setConfirmRemove(spec.name)}
                        className="min-h-[38px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
                      >
                        Remove
                      </button>
                    ) : null}
                    {saved && isConfirming ? (
                      <>
                        <button
                          type="button"
                          disabled={busy !== ''}
                          onClick={() => void handleDelete(spec)}
                          className="min-h-[38px] border border-mathua-red px-3 font-mono text-xs text-mathua-red disabled:opacity-50"
                        >
                          {busy === `delete:${spec.name}` ? 'Removing...' : 'Confirm remove'}
                        </button>
                        <button
                          type="button"
                          disabled={busy !== ''}
                          onClick={() => setConfirmRemove('')}
                          className="min-h-[38px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary disabled:opacity-50"
                        >
                          Keep
                        </button>
                      </>
                    ) : null}
                  </div>
                </div>

                {isEditing ? (
                  <form onSubmit={(event) => void handleSave(event, spec)} className="mt-3 space-y-2.5 border-t border-mathua-border pt-3">
                    <label className="block">
                      <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                        {spec.label} API key
                      </span>
                      <input
                        type="password"
                        autoComplete="off"
                        value={apiKeyInput}
                        onChange={(event) => setApiKeyInput(event.target.value)}
                        placeholder={spec.placeholder}
                        aria-label={`${spec.label} API key`}
                        className="mt-1 min-h-[44px] sm:min-h-[40px] w-full bg-mathua-bg border border-mathua-border px-3 font-mono text-sm sm:text-xs text-mathua-primary"
                      />
                    </label>
                    <label className="block">
                      <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                        Model (optional)
                      </span>
                      <input
                        type="text"
                        value={modelInput}
                        onChange={(event) => setModelInput(event.target.value)}
                        placeholder={spec.default_model}
                        aria-label={`${spec.label} model`}
                        className="mt-1 min-h-[44px] sm:min-h-[40px] w-full bg-mathua-bg border border-mathua-border px-3 font-mono text-sm sm:text-xs text-mathua-primary"
                      />
                    </label>
                    <button
                      type="submit"
                      disabled={busy !== ''}
                      className="min-h-[38px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                    >
                      {busy === `save:${spec.name}` ? 'Encrypting...' : `Save ${spec.label} key`}
                    </button>
                  </form>
                ) : null}
              </li>
            )
          })}
        </ul>
      )}

      {notice ? (
        <p className="font-mono text-[11px] text-mathua-green mt-3 break-words" role="status">
          {notice}
        </p>
      ) : null}
      {error ? (
        <p className="font-mono text-[11px] text-mathua-red mt-3 break-words" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  )
}
