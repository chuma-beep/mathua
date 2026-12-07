'use client'

import { useEffect, useMemo, useState } from 'react'
import {
  Check,
  Close,
  Globe,
  Layers,
  Network,
  Plus,
  Search,
  Shield,
} from '@/components/icons'
import {
  aiConnectionShortBadge,
  aiConnectionTypeLabel,
  createAIConnection,
  discoverAIConnectionModels,
  getAIProviderRegistry,
  testAIConnection,
  updateAIConnection,
  type AIConnectionTestResult,
  type AIConnectionView,
  type AIModelMetadata,
  type AIProviderManifest,
} from '@/lib/api'
import { discoverLocalAIModels, testLocalAIConnection } from '@/lib/localAI'

export interface AIConnectDrawerProps {
  open: boolean
  onClose: () => void
  onConnected?: (connection: AIConnectionView) => void
  initialProviderId?: string
  defaultSetAsDefault?: boolean
}

type CategoryFilter = 'all' | 'direct' | 'aggregator' | 'inference' | 'local'

const CATEGORY_TABS: Array<{ id: CategoryFilter; label: string }> = [
  { id: 'all', label: 'All' },
  { id: 'aggregator', label: 'Aggregators' },
  { id: 'direct', label: 'Direct' },
  { id: 'inference', label: 'Inference' },
  { id: 'local', label: 'Local / Self-hosted' },
]

export function emitAIConnectionsChanged() {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('mathua:ai-connections-changed'))
  }
}

export default function AIConnectDrawer({
  open,
  onClose,
  onConnected,
  initialProviderId,
  defaultSetAsDefault = true,
}: AIConnectDrawerProps) {
  const [providers, setProviders] = useState<AIProviderManifest[]>([])
  const [verifiedAt, setVerifiedAt] = useState('')
  const [loadingRegistry, setLoadingRegistry] = useState(false)
  const [registryError, setRegistryError] = useState<string | null>(null)

  const [query, setQuery] = useState('')
  const [category, setCategory] = useState<CategoryFilter>('all')
  const [selectedId, setSelectedId] = useState<string>(initialProviderId || 'openrouter')

  // Form fields for the chosen provider
  const [label, setLabel] = useState('')
  const [region, setRegion] = useState('')
  const [baseURL, setBaseURL] = useState('')
  const [executionMode, setExecutionMode] = useState<'server' | 'browser_local'>('server')
  const [apiKey, setApiKey] = useState('')
  const [defaultModel, setDefaultModel] = useState('')
  const [spendingLimit, setSpendingLimit] = useState('')
  const [setAsDefault, setSetAsDefault] = useState(defaultSetAsDefault)

  const [saving, setSaving] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)
  const [savedConn, setSavedConn] = useState<AIConnectionView | null>(null)
  const [testResult, setTestResult] = useState<AIConnectionTestResult | null>(null)
  const [testing, setTesting] = useState(false)
  const [discoveredModels, setDiscoveredModels] = useState<AIModelMetadata[]>([])
  const [discoverySource, setDiscoverySource] = useState<string>('')
  const [discovering, setDiscovering] = useState(false)

  useEffect(() => {
    if (!open) return
    let cancelled = false
    setLoadingRegistry(true)
    setRegistryError(null)
    getAIProviderRegistry()
      .then((res) => {
        if (cancelled) return
        setProviders(res.providers)
        setVerifiedAt(res.verified_at)
        if (initialProviderId && res.providers.some((p) => p.id === initialProviderId)) {
          setSelectedId(initialProviderId)
        } else if (res.providers.length > 0 && !res.providers.some((p) => p.id === selectedId)) {
          setSelectedId(res.providers[0].id)
        }
      })
      .catch((err) => {
        if (cancelled) return
        setRegistryError(err instanceof Error ? err.message : 'Could not load provider catalogue')
      })
      .finally(() => {
        if (!cancelled) setLoadingRegistry(false)
      })
    return () => {
      cancelled = true
    }
  }, [open, initialProviderId])

  const selectedProvider = useMemo(
    () => providers.find((p) => p.id === selectedId) ?? providers[0] ?? null,
    [providers, selectedId],
  )

  // Reset form defaults when switching providers
  useEffect(() => {
    if (!selectedProvider) return
    setLabel(selectedProvider.name)
    setRegion(selectedProvider.regions[0]?.id || 'global')
    setBaseURL(
      selectedProvider.supports_custom_base_url
        ? selectedProvider.regions[0]?.base_url || ''
        : '',
    )
    setExecutionMode(selectedProvider.supports_browser_local ? 'browser_local' : 'server')
    setApiKey('')
    setDefaultModel(selectedProvider.default_model || selectedProvider.curated_models[0]?.model_id || '')
    setSpendingLimit('')
    setFormError(null)
    setSavedConn(null)
    setTestResult(null)
    setDiscoveredModels(selectedProvider.curated_models || [])
    setDiscoverySource('curated_fallback')
  }, [selectedProvider?.id])

  const filteredProviders = useMemo(() => {
    const q = query.trim().toLowerCase()
    return providers.filter((p) => {
      if (category !== 'all' && p.category !== category) return false
      if (!q) return true
      return (
        p.name.toLowerCase().includes(q) ||
        p.id.toLowerCase().includes(q) ||
        p.category.toLowerCase().includes(q) ||
        p.region_notes.toLowerCase().includes(q) ||
        p.curated_models.some((m) => m.model_id.toLowerCase().includes(q) || m.display_name.toLowerCase().includes(q))
      )
    })
  }, [providers, category, query])

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose])

  if (!open) return null

  const activeRegionObj = selectedProvider?.regions.find((r) => r.id === region) ?? selectedProvider?.regions[0]
  const effectiveLocalURL = baseURL.trim() || activeRegionObj?.base_url || ''

  async function handleSave(e: React.FormEvent) {
    e.preventDefault()
    if (!selectedProvider) return
    setFormError(null)
    setSaving(true)
    setTestResult(null)

    const limitNum = spendingLimit.trim() ? Number(spendingLimit.trim()) : 0
    if (Number.isNaN(limitNum) || limitNum < 0) {
      setFormError('Monthly spending cap must be a non-negative number.')
      setSaving(false)
      return
    }

    try {
      const conn = await createAIConnection({
        provider_id: selectedProvider.id,
        label: label.trim() || selectedProvider.name,
        connection_type: selectedProvider.default_connection_type,
        region: region || selectedProvider.regions[0]?.id || 'global',
        base_url: selectedProvider.supports_custom_base_url ? baseURL.trim() : '',
        api_format: selectedProvider.wire_format,
        execution_mode: executionMode,
        api_key: apiKey.trim(),
        default_model: defaultModel.trim() || selectedProvider.default_model,
        spending_limit_usd: limitNum,
        set_as_default: setAsDefault,
      })
      setSavedConn(conn)
      emitAIConnectionsChanged()
      onConnected?.(conn)

      // Automatically run connection test and live discovery so learners get instant confirmation.
      setTesting(true)
      try {
        const res =
          conn.execution_mode === 'browser_local'
            ? await testLocalAIConnection(effectiveLocalURL, apiKey.trim())
            : await testAIConnection(conn.id)
        setTestResult(res)
      } finally {
        setTesting(false)
      }

      if (selectedProvider.supports_discovery) {
        setDiscovering(true)
        try {
          const disc =
            conn.execution_mode === 'browser_local'
              ? await discoverLocalAIModels(selectedProvider.id, effectiveLocalURL, apiKey.trim())
              : await discoverAIConnectionModels(conn.id)
          if (disc.models.length > 0) {
            setDiscoveredModels(disc.models)
            setDiscoverySource(disc.source)
          }
        } finally {
          setDiscovering(false)
        }
      }
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Could not save connection')
    } finally {
      setSaving(false)
    }
  }

  async function handleModelPickAfterSave(modelId: string) {
    setDefaultModel(modelId)
    if (!savedConn) return
    try {
      const updated = await updateAIConnection(savedConn.id, { default_model: modelId })
      setSavedConn(updated)
      emitAIConnectionsChanged()
      onConnected?.(updated)
    } catch {
      // Keep selection visible even if update fails
    }
  }

  async function handleLocalPreviewTest() {
    setTesting(true)
    setTestResult(null)
    try {
      const res = await testLocalAIConnection(effectiveLocalURL, apiKey.trim())
      setTestResult(res)
      if (res.ok && selectedProvider) {
        const disc = await discoverLocalAIModels(selectedProvider.id, effectiveLocalURL, apiKey.trim())
        if (disc.models.length > 0) {
          setDiscoveredModels(disc.models)
          setDiscoverySource(disc.source)
          if (!defaultModel) setDefaultModel(disc.models[0].model_id)
        }
      }
    } finally {
      setTesting(false)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-stretch justify-end bg-black/50"
      role="dialog"
      aria-modal="true"
      aria-label="Connect an AI model provider"
    >
      <div
        className="flex-1"
        onClick={onClose}
        aria-hidden="true"
      />
      <div className="relative flex w-full max-w-4xl flex-col border-l border-mathua-border bg-mathua-bg text-mathua-primary shadow-2xl">
        {/* Header */}
        <div className="flex items-center justify-between gap-4 border-b border-mathua-border bg-mathua-surface px-5 py-4">
          <div className="min-w-0">
            <h2 className="text-base font-semibold text-mathua-primary">Connect an AI provider</h2>
            <p className="mt-0.5 text-xs text-mathua-muted">
              Connect direct providers, aggregators like OpenRouter, inference platforms or self-hosted endpoints.
              {verifiedAt ? ` Catalogue verified ${verifiedAt}.` : ''}
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close provider drawer"
            className="inline-flex h-8 w-8 items-center justify-center rounded-md border border-mathua-border bg-mathua-bg text-mathua-muted hover:bg-mathua-surface-elevated hover:text-mathua-primary"
          >
            <Close size={16} />
          </button>
        </div>

        {/* Body: 2 columns on md+ */}
        <div className="grid min-h-0 flex-1 grid-cols-1 overflow-y-auto md:grid-cols-12">
          {/* Left rail: searchable 30-provider catalogue */}
          <div className="flex flex-col border-b border-mathua-border bg-mathua-surface md:col-span-5 md:border-b-0 md:border-r md:overflow-y-auto">
            <div className="sticky top-0 z-10 space-y-2.5 border-b border-mathua-border bg-mathua-surface p-3.5">
              <div className="relative">
                <span className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-mathua-muted">
                  <Search size={14} />
                </span>
                <input
                  type="text"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Search 30 providers or models..."
                  aria-label="Search AI providers"
                  className="w-full rounded-md border border-mathua-border bg-mathua-bg py-1.5 pl-8 pr-3 text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                />
              </div>
              <div className="flex flex-wrap gap-1.5">
                {CATEGORY_TABS.map((tab) => {
                  const active = category === tab.id
                  return (
                    <button
                      key={tab.id}
                      type="button"
                      onClick={() => setCategory(tab.id)}
                      className={`rounded-md border px-2 py-1 text-[11px] font-medium transition-colors ${
                        active
                          ? 'border-mathua-blue bg-mathua-blue text-white'
                          : 'border-mathua-border bg-mathua-bg text-mathua-muted hover:bg-mathua-surface-elevated hover:text-mathua-primary'
                      }`}
                    >
                      {tab.label}
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="flex-1 divide-y divide-mathua-border overflow-y-auto">
              {loadingRegistry && (
                <div className="p-4 text-xs text-mathua-muted">Loading global provider catalogue...</div>
              )}
              {registryError && (
                <div className="p-4 text-xs text-mathua-red">{registryError}</div>
              )}
              {!loadingRegistry && filteredProviders.length === 0 && (
                <div className="p-4 text-xs text-mathua-muted">No providers match that filter.</div>
              )}
              {filteredProviders.map((prov) => {
                const isSelected = selectedProvider?.id === prov.id
                const badge = aiConnectionShortBadge(prov.category, prov.default_connection_type)
                return (
                  <button
                    key={prov.id}
                    type="button"
                    onClick={() => setSelectedId(prov.id)}
                    className={`flex w-full items-start justify-between gap-2 px-3.5 py-2.5 text-left transition-colors ${
                      isSelected
                        ? 'bg-mathua-surface-elevated text-mathua-primary'
                        : 'bg-mathua-surface text-mathua-primary hover:bg-mathua-surface-elevated'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-1.5">
                        <span className="truncate text-xs font-semibold">{prov.name}</span>
                        {prov.id === 'openrouter' && (
                          <span className="rounded bg-mathua-blue px-1.5 py-0.5 text-[10px] font-medium text-white">
                            Multi-model
                          </span>
                        )}
                      </div>
                      <p className="mt-0.5 line-clamp-1 text-[11px] text-mathua-muted">
                        {prov.default_model || prov.region_notes}
                      </p>
                    </div>
                    <span className="shrink-0 rounded border border-mathua-border bg-mathua-bg px-1.5 py-0.5 text-[10px] font-medium text-mathua-muted">
                      {badge}
                    </span>
                  </button>
                )
              })}
            </div>
          </div>

          {/* Right pane: connection configuration, disclosures and live model picker */}
          <div className="flex flex-col overflow-y-auto p-5 md:col-span-7">
            {selectedProvider ? (
              <form onSubmit={handleSave} className="space-y-4">
                <div className="flex flex-wrap items-start justify-between gap-2 border-b border-mathua-border pb-3">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <h3 className="text-sm font-semibold text-mathua-primary">{selectedProvider.name}</h3>
                      <span className="rounded border border-mathua-border bg-mathua-surface px-2 py-0.5 text-[11px] font-medium text-mathua-muted">
                        {aiConnectionTypeLabel(selectedProvider.default_connection_type, executionMode)}
                      </span>
                    </div>
                    <p className="mt-1 text-xs text-mathua-muted">{selectedProvider.region_notes}</p>
                  </div>
                  {selectedProvider.docs_url && (
                    <a
                      href={selectedProvider.docs_url}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1 rounded-md border border-mathua-border bg-mathua-surface px-2.5 py-1 text-[11px] font-medium text-mathua-blue hover:bg-mathua-surface-elevated"
                    >
                      <Globe size={12} />
                      Official docs
                    </a>
                  )}
                </div>

                {/* Honest billing & privacy disclosure */}
                <div className="space-y-1.5 rounded-lg border border-mathua-border bg-mathua-surface p-3 text-xs">
                  <div className="flex items-start gap-2">
                    <Shield size={14} className="mt-0.5 shrink-0 text-mathua-blue" />
                    <div className="space-y-1 text-mathua-muted">
                      <p>
                        <strong className="font-medium text-mathua-primary">Billing:</strong>{' '}
                        {selectedProvider.billing_note}
                      </p>
                      <p>
                        <strong className="font-medium text-mathua-primary">Privacy & isolation:</strong>{' '}
                        {selectedProvider.privacy_note} Your key is encrypted in Mathua&apos;s vault and never shared with other accounts.
                      </p>
                    </div>
                  </div>
                </div>

                {/* Account label (supports connecting multiple accounts of the same provider) */}
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <label className="block space-y-1">
                    <span className="text-xs font-medium text-mathua-primary">Account label</span>
                    <input
                      type="text"
                      value={label}
                      onChange={(e) => setLabel(e.target.value)}
                      placeholder={`${selectedProvider.name} (Personal)`}
                      className="w-full rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                    />
                  </label>

                  {selectedProvider.regions.length > 0 && (
                    <label className="block space-y-1">
                      <span className="text-xs font-medium text-mathua-primary">Region / Endpoint</span>
                      <select
                        value={region}
                        onChange={(e) => {
                          setRegion(e.target.value)
                          const chosen = selectedProvider.regions.find((r) => r.id === e.target.value)
                          if (chosen && selectedProvider.supports_custom_base_url) {
                            setBaseURL(chosen.base_url)
                          }
                        }}
                        className="w-full rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                      >
                        {selectedProvider.regions.map((r) => (
                          <option key={r.id} value={r.id}>
                            {r.label}
                          </option>
                        ))}
                      </select>
                    </label>
                  )}
                </div>

                {/* Browser-local vs server execution mode for local runtimes */}
                {selectedProvider.supports_browser_local && (
                  <div className="space-y-1.5">
                    <span className="text-xs font-medium text-mathua-primary">Execution path</span>
                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                      <button
                        type="button"
                        onClick={() => setExecutionMode('browser_local')}
                        className={`rounded-md border p-2.5 text-left text-xs transition-colors ${
                          executionMode === 'browser_local'
                            ? 'border-mathua-blue bg-mathua-surface-elevated text-mathua-primary'
                            : 'border-mathua-border bg-mathua-surface text-mathua-muted hover:bg-mathua-surface-elevated'
                        }`}
                      >
                        <div className="font-semibold text-mathua-primary">Browser-local connector</div>
                        <div className="mt-0.5 text-[11px] text-mathua-muted">
                          Browser talks directly to localhost. Prompts stay on your device.
                        </div>
                      </button>
                      <button
                        type="button"
                        onClick={() => setExecutionMode('server')}
                        className={`rounded-md border p-2.5 text-left text-xs transition-colors ${
                          executionMode === 'server'
                            ? 'border-mathua-blue bg-mathua-surface-elevated text-mathua-primary'
                            : 'border-mathua-border bg-mathua-surface text-mathua-muted hover:bg-mathua-surface-elevated'
                        }`}
                      >
                        <div className="font-semibold text-mathua-primary">Remote HTTPS endpoint</div>
                        <div className="mt-0.5 text-[11px] text-mathua-muted">
                          Mathua server connects to your public HTTPS endpoint (SSRF protected).
                        </div>
                      </button>
                    </div>
                  </div>
                )}

                {/* Custom base URL when supported */}
                {selectedProvider.supports_custom_base_url && (
                  <label className="block space-y-1">
                    <span className="text-xs font-medium text-mathua-primary">Endpoint base URL</span>
                    <div className="flex gap-2">
                      <input
                        type="url"
                        value={baseURL}
                        onChange={(e) => setBaseURL(e.target.value)}
                        placeholder={selectedProvider.regions[0]?.base_url || 'https://your-gateway.example.com/v1'}
                        required
                        className="flex-1 rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 font-mono text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                      />
                      {executionMode === 'browser_local' && (
                        <button
                          type="button"
                          onClick={handleLocalPreviewTest}
                          disabled={testing}
                          className="rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 text-xs font-medium text-mathua-primary hover:bg-mathua-surface-elevated disabled:opacity-50"
                        >
                          {testing ? 'Checking...' : 'Check local'}
                        </button>
                      )}
                    </div>
                  </label>
                )}

                {/* API key */}
                <label className="block space-y-1">
                  <span className="text-xs font-medium text-mathua-primary">
                    API key {selectedProvider.requires_api_key ? '(required)' : '(optional for local runtimes)'}
                  </span>
                  <input
                    type="password"
                    value={apiKey}
                    onChange={(e) => setApiKey(e.target.value)}
                    placeholder={selectedProvider.key_placeholder || 'Paste API key'}
                    required={selectedProvider.requires_api_key}
                    autoComplete="off"
                    className="w-full rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 font-mono text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                  />
                </label>

                {/* Model selector + custom model input */}
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-medium text-mathua-primary">Default model</span>
                    <span className="text-[11px] text-mathua-muted">
                      {discovering
                        ? 'Discovering live models...'
                        : discoverySource === 'live_discovery'
                          ? `${discoveredModels.length} live models discovered`
                          : `Curated list (${discoveredModels.length})`}
                    </span>
                  </div>
                  <input
                    type="text"
                    value={defaultModel}
                    onChange={(e) => setDefaultModel(e.target.value)}
                    placeholder={selectedProvider.default_model || 'Enter model identifier'}
                    className="w-full rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 font-mono text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                  />
                  {discoveredModels.length > 0 && (
                    <div className="flex max-h-36 flex-wrap gap-1.5 overflow-y-auto rounded-md border border-mathua-border bg-mathua-surface p-2">
                      {discoveredModels.slice(0, 24).map((m) => {
                        const active = defaultModel === m.model_id
                        return (
                          <button
                            key={m.model_id}
                            type="button"
                            onClick={() => handleModelPickAfterSave(m.model_id)}
                            title={`${m.display_name}${m.context_window ? ` (${Math.round(m.context_window / 1000)}k ctx)` : ''}`}
                            className={`inline-flex items-center gap-1 rounded border px-2 py-1 text-[11px] transition-colors ${
                              active
                                ? 'border-mathua-blue bg-mathua-blue text-white'
                                : 'border-mathua-border bg-mathua-bg text-mathua-primary hover:bg-mathua-surface-elevated'
                            }`}
                          >
                            <span className="max-w-[200px] truncate font-mono">{m.model_id}</span>
                            {m.supports_reasoning && (
                              <span className="text-[10px] opacity-80">reason</span>
                            )}
                          </button>
                        )
                      })}
                    </div>
                  )}
                </div>

                {/* Spending limit & set default */}
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <label className="block space-y-1">
                    <span className="text-xs font-medium text-mathua-primary">Monthly cap (USD, optional)</span>
                    <input
                      type="number"
                      min="0"
                      step="0.5"
                      value={spendingLimit}
                      onChange={(e) => setSpendingLimit(e.target.value)}
                      placeholder="No cap (0)"
                      className="w-full rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                    />
                  </label>
                  <label className="flex items-center gap-2 self-end pb-1.5 text-xs text-mathua-primary">
                    <input
                      type="checkbox"
                      checked={setAsDefault}
                      onChange={(e) => setSetAsDefault(e.target.checked)}
                      className="h-3.5 w-3.5 rounded border-mathua-border"
                    />
                    <span>Use as my default AI connection</span>
                  </label>
                </div>

                {formError && (
                  <div className="rounded-md border border-mathua-red bg-mathua-surface px-3 py-2 text-xs text-mathua-red">
                    {formError}
                  </div>
                )}

                {testResult && (
                  <div
                    className={`rounded-md border px-3 py-2 text-xs ${
                      testResult.ok
                        ? 'border-mathua-green bg-mathua-surface text-mathua-green'
                        : 'border-mathua-red bg-mathua-surface text-mathua-red'
                    }`}
                  >
                    <div className="flex items-center gap-1.5 font-medium">
                      {testResult.ok ? <Check size={14} /> : <Network size={14} />}
                      <span>
                        {testResult.ok
                          ? testResult.message || 'Connection verified'
                          : testResult.error || 'Connection test failed'}
                      </span>
                    </div>
                    {testResult.latency_ms ? (
                      <div className="mt-0.5 text-[11px] text-mathua-muted">
                        Latency: {testResult.latency_ms} ms
                      </div>
                    ) : null}
                  </div>
                )}

                <div className="flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border pt-3">
                  <div className="flex items-center gap-1.5 text-[11px] text-mathua-muted">
                    <Layers size={12} />
                    <span>Mathua never silently switches providers if a request fails.</span>
                  </div>
                  <div className="flex items-center gap-2">
                    {savedConn ? (
                      <button
                        type="button"
                        onClick={onClose}
                        className="inline-flex items-center gap-1.5 rounded-md bg-mathua-green px-3.5 py-1.5 text-xs font-medium text-white hover:opacity-90"
                      >
                        <Check size={14} />
                        Done
                      </button>
                    ) : (
                      <>
                        <button
                          type="button"
                          onClick={onClose}
                          className="rounded-md border border-mathua-border bg-mathua-surface px-3 py-1.5 text-xs font-medium text-mathua-primary hover:bg-mathua-surface-elevated"
                        >
                          Cancel
                        </button>
                        <button
                          type="submit"
                          disabled={saving}
                          className="inline-flex items-center gap-1.5 rounded-md bg-mathua-blue px-3.5 py-1.5 text-xs font-medium text-white hover:opacity-90 disabled:opacity-50"
                        >
                          <Plus size={14} />
                          {saving ? 'Connecting...' : 'Save & test connection'}
                        </button>
                      </>
                    )}
                  </div>
                </div>
              </form>
            ) : (
              <div className="text-xs text-mathua-muted">Select a provider from the list.</div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
