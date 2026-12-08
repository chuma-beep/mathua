'use client'

import { useEffect, useMemo, useState } from 'react'
import { createPortal } from 'react-dom'
import {
  Check,
  ChevronRight,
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
  { id: 'local', label: 'Local' },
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
  const [mobileStep, setMobileStep] = useState<'pick' | 'configure'>(
    initialProviderId ? 'configure' : 'pick',
  )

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

  // Lock background page scroll while drawer is open
  useEffect(() => {
    if (!open || typeof document === 'undefined') return
    const prevOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = prevOverflow
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    setMobileStep(initialProviderId ? 'configure' : 'pick')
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

  const applyProviderDefaults = (prov: AIProviderManifest) => {
    setLabel(prov.name)
    setRegion(prov.regions[0]?.id || 'global')
    setBaseURL(prov.supports_custom_base_url ? prov.regions[0]?.base_url || '' : '')
    setExecutionMode(prov.supports_browser_local ? 'browser_local' : 'server')
    setApiKey('')
    setDefaultModel(prov.default_model || prov.curated_models[0]?.model_id || '')
    setSpendingLimit('')
    setFormError(null)
    setSavedConn(null)
    setTestResult(null)
    setDiscoveredModels(prov.curated_models || [])
    setDiscoverySource('curated_fallback')
  }

  // Reset form defaults when initial provider resolves
  useEffect(() => {
    if (!selectedProvider) return
    applyProviderDefaults(selectedProvider)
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
        p.curated_models.some(
          (m) => m.model_id.toLowerCase().includes(q) || m.display_name.toLowerCase().includes(q),
        )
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

  const activeRegionObj =
    selectedProvider?.regions.find((r) => r.id === region) ?? selectedProvider?.regions[0]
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

  const drawerContent = (
    <div
      className="fixed inset-0 z-[100] flex items-stretch justify-end bg-black/50"
      role="dialog"
      aria-modal="true"
      aria-label="Connect an AI model provider"
    >
      <div className="hidden md:block flex-1" onClick={onClose} aria-hidden="true" />
      <div className="relative flex h-dvh w-full max-w-4xl flex-col border-l border-mathua-border bg-mathua-bg text-mathua-primary shadow-2xl">
        {/* Header */}
        <div className="flex shrink-0 items-center justify-between gap-3 border-b border-mathua-border bg-mathua-surface px-4 py-3 sm:px-5 sm:py-4">
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2 min-w-0">
              {mobileStep === 'configure' && (
                <button
                  type="button"
                  onClick={() => setMobileStep('pick')}
                  className="md:hidden inline-flex h-8 shrink-0 whitespace-nowrap items-center border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
                >
                  ← Providers
                </button>
              )}
              <h2 className="truncate font-mono text-xs sm:text-sm uppercase tracking-wider text-mathua-primary">
                {mobileStep === 'configure' && selectedProvider
                  ? selectedProvider.name
                  : 'Connect an AI provider'}
              </h2>
            </div>
            <p className="mt-0.5 hidden sm:block text-xs text-mathua-muted">
              Direct providers, aggregators like OpenRouter, inference platforms or self-hosted endpoints.
              {verifiedAt ? ` Catalogue verified ${verifiedAt}.` : ''}
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close provider drawer"
            title="Close"
            className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
          >
            <Close size={16} />
          </button>
        </div>

        {/* Body: 2-step on mobile (< md), 2-column side-by-side on desktop (md+) */}
        <div className="flex min-h-0 flex-1 flex-col overflow-hidden md:grid md:grid-cols-12">
          {/* Step 1 / Left rail: searchable 30-provider catalogue */}
          <div
            className={`${
              mobileStep === 'pick' ? 'flex' : 'hidden'
            } min-h-0 flex-1 flex-col bg-mathua-surface md:flex md:col-span-5 md:border-r md:border-mathua-border`}
          >
            <div className="shrink-0 space-y-2 border-b border-mathua-border bg-mathua-surface p-3.5">
              <div className="relative">
                <span className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-mathua-muted">
                  <Search size={14} isAnimated={false} />
                </span>
                <input
                  type="text"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Search 30 providers or models..."
                  aria-label="Search AI providers"
                  className="min-h-[44px] sm:min-h-0 sm:h-9 w-full border border-mathua-border bg-mathua-bg pl-8 pr-3 text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                />
              </div>
              <div className="flex flex-wrap gap-1">
                {CATEGORY_TABS.map((tab) => {
                  const active = category === tab.id
                  return (
                    <button
                      key={tab.id}
                      type="button"
                      onClick={() => setCategory(tab.id)}
                      className={`border px-2 py-1 font-mono text-[10px] uppercase tracking-wider transition-colors ${
                        active
                          ? 'border-mathua-blue bg-mathua-blue text-white'
                          : 'border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary'
                      }`}
                    >
                      {tab.label}
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="min-h-0 flex-1 divide-y divide-mathua-border overflow-y-auto">
              {loadingRegistry && (
                <div className="p-4 text-xs text-mathua-muted">Loading global provider catalogue...</div>
              )}
              {registryError && <div className="p-4 text-xs text-mathua-red">{registryError}</div>}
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
                    onClick={() => {
                      setSelectedId(prov.id)
                      applyProviderDefaults(prov)
                      setMobileStep('configure')
                    }}
                    className={`flex w-full items-center justify-between gap-2 px-3.5 py-3 text-left transition-colors ${
                      isSelected
                        ? 'bg-mathua-surface-elevated text-mathua-primary'
                        : 'bg-mathua-surface text-mathua-primary hover:bg-mathua-surface-elevated'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-1.5">
                        <span className="truncate text-xs font-semibold">{prov.name}</span>
                        {prov.id === 'openrouter' && (
                          <span className="bg-mathua-blue px-1.5 py-0.5 font-mono text-[9px] uppercase tracking-wide text-white">
                            Multi-model
                          </span>
                        )}
                      </div>
                      <p className="mt-0.5 truncate font-mono text-[10px] text-mathua-muted">
                        {prov.default_model || prov.region_notes}
                      </p>
                    </div>
                    <div className="flex shrink-0 items-center gap-1.5">
                      <span className="border border-mathua-border bg-mathua-bg px-1.5 py-0.5 font-mono text-[10px] text-mathua-muted">
                        {badge}
                      </span>
                      <ChevronRight size={13} isAnimated={false} className="md:hidden text-mathua-muted" />
                    </div>
                  </button>
                )
              })}
            </div>
          </div>

          {/* Step 2 / Right pane: connection configuration, disclosures and live model picker */}
          <form
            onSubmit={handleSave}
            className={`${
              mobileStep === 'configure' ? 'flex' : 'hidden'
            } min-h-0 flex-1 flex-col md:flex md:col-span-7`}
          >
            {selectedProvider ? (
              <>
                <div className="min-h-0 flex-1 overflow-y-auto p-4 sm:p-5 space-y-4">
                  <div className="flex flex-wrap items-start justify-between gap-2 border-b border-mathua-border pb-3">
                    <div>
                      <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-sm font-semibold text-mathua-primary">
                          {selectedProvider.name}
                        </h3>
                        <span className="border border-mathua-border bg-mathua-surface px-2 py-0.5 font-mono text-[10px] text-mathua-muted">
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
                        className="inline-flex items-center gap-1 border border-mathua-border bg-mathua-surface px-2.5 py-1 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue"
                      >
                        <Globe size={12} isAnimated={false} />
                        Official docs
                      </a>
                    )}
                  </div>

                  {/* Honest billing & privacy disclosure */}
                  <div className="border border-mathua-border bg-mathua-surface p-3 text-xs">
                    <div className="flex items-start gap-2">
                      <Shield size={14} isAnimated={false} className="mt-0.5 shrink-0 text-mathua-blue" />
                      <div className="space-y-1 text-mathua-muted">
                        <p>
                          <strong className="font-medium text-mathua-primary">Billing:</strong>{' '}
                          {selectedProvider.billing_note}
                        </p>
                        <p>
                          <strong className="font-medium text-mathua-primary">Privacy &amp; isolation:</strong>{' '}
                          {selectedProvider.privacy_note} Your key is encrypted in Mathua&apos;s vault and never shared with other accounts.
                        </p>
                      </div>
                    </div>
                  </div>

                  {/* Account label */}
                  <label className="block space-y-1">
                    <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                      Account label
                    </span>
                    <input
                      type="text"
                      value={label}
                      onChange={(e) => setLabel(e.target.value)}
                      placeholder={`${selectedProvider.name} (Personal)`}
                      className="min-h-[44px] sm:min-h-0 sm:h-10 w-full border border-mathua-border bg-mathua-surface px-3 text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                    />
                  </label>

                  {/* Region / Endpoint selector as crisp square button pills (never blocks mobile screen) */}
                  {selectedProvider.regions.length > 1 && (
                    <div className="space-y-1.5">
                      <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                        Region / Endpoint
                      </span>
                      <div className="flex flex-wrap gap-1.5">
                        {selectedProvider.regions.map((r) => {
                          const active = region === r.id
                          return (
                            <button
                              key={r.id}
                              type="button"
                              onClick={() => {
                                setRegion(r.id)
                                if (selectedProvider.supports_custom_base_url) {
                                  setBaseURL(r.base_url)
                                }
                              }}
                              className={`border px-2.5 py-1.5 font-mono text-[11px] transition-colors ${
                                active
                                  ? 'border-mathua-blue bg-mathua-blue text-white'
                                  : 'border-mathua-border bg-mathua-surface text-mathua-primary hover:border-mathua-blue'
                              }`}
                            >
                              {r.label}
                            </button>
                          )
                        })}
                      </div>
                    </div>
                  )}

                  {/* Browser-local vs server execution mode for local runtimes */}
                  {selectedProvider.supports_browser_local && (
                    <div className="space-y-1.5">
                      <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                        Execution path
                      </span>
                      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                        <button
                          type="button"
                          onClick={() => setExecutionMode('browser_local')}
                          className={`border p-2.5 text-left text-xs transition-colors ${
                            executionMode === 'browser_local'
                              ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-primary'
                              : 'border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue'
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
                          className={`border p-2.5 text-left text-xs transition-colors ${
                            executionMode === 'server'
                              ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-primary'
                              : 'border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue'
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
                      <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                        Endpoint base URL
                      </span>
                      <div className="flex gap-2">
                        <input
                          type="url"
                          value={baseURL}
                          onChange={(e) => setBaseURL(e.target.value)}
                          placeholder={
                            selectedProvider.regions[0]?.base_url || 'https://your-gateway.example.com/v1'
                          }
                          required
                          className="min-h-[44px] sm:min-h-0 sm:h-10 flex-1 min-w-0 border border-mathua-border bg-mathua-surface px-3 font-mono text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                        />
                        {executionMode === 'browser_local' && (
                          <button
                            type="button"
                            onClick={handleLocalPreviewTest}
                            disabled={testing}
                            className="h-9 shrink-0 border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                          >
                            {testing ? 'Checking...' : 'Check local'}
                          </button>
                        )}
                      </div>
                    </label>
                  )}

                  {/* API key */}
                  <label className="block space-y-1">
                    <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                      API key{' '}
                      {selectedProvider.requires_api_key ? '(required)' : '(optional for local runtimes)'}
                    </span>
                    <input
                      type="password"
                      value={apiKey}
                      onChange={(e) => setApiKey(e.target.value)}
                      placeholder={selectedProvider.key_placeholder || 'Paste API key'}
                      required={selectedProvider.requires_api_key}
                      autoComplete="off"
                      className="min-h-[44px] sm:min-h-0 sm:h-10 w-full border border-mathua-border bg-mathua-surface px-3 font-mono text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                    />
                  </label>

                  {/* Model selector + custom model input */}
                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                        Default model
                      </span>
                      <span className="font-mono text-[10px] text-mathua-muted">
                        {discovering
                          ? 'Discovering live models...'
                          : discoverySource === 'live_discovery'
                            ? `${discoveredModels.length} live models`
                            : `Curated (${discoveredModels.length})`}
                      </span>
                    </div>
                    <input
                      type="text"
                      value={defaultModel}
                      onChange={(e) => setDefaultModel(e.target.value)}
                      placeholder={selectedProvider.default_model || 'Enter model identifier'}
                      className="min-h-[44px] sm:min-h-0 sm:h-10 w-full border border-mathua-border bg-mathua-surface px-3 font-mono text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                    />
                    {discoveredModels.length > 0 && (
                      <div className="flex max-h-36 flex-wrap gap-1.5 overflow-y-auto border border-mathua-border bg-mathua-surface p-2">
                        {discoveredModels.slice(0, 24).map((m) => {
                          const active = defaultModel === m.model_id
                          return (
                            <button
                              key={m.model_id}
                              type="button"
                              onClick={() => handleModelPickAfterSave(m.model_id)}
                              title={`${m.display_name}${m.context_window ? ` (${Math.round(m.context_window / 1000)}k ctx)` : ''}`}
                              className={`inline-flex items-center gap-1 border px-2 py-1 font-mono text-[11px] transition-colors ${
                                active
                                  ? 'border-mathua-blue bg-mathua-blue text-white'
                                  : 'border-mathua-border bg-mathua-bg text-mathua-primary hover:border-mathua-blue'
                              }`}
                            >
                              <span className="max-w-[190px] truncate">{m.model_id}</span>
                              {m.supports_reasoning && (
                                <span className="text-[9px] uppercase opacity-80">reason</span>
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
                      <span className="font-mono text-[11px] uppercase tracking-wide text-mathua-muted">
                        Monthly cap (USD, optional)
                      </span>
                      <input
                        type="number"
                        min="0"
                        step="0.5"
                        value={spendingLimit}
                        onChange={(e) => setSpendingLimit(e.target.value)}
                        placeholder="No cap (0)"
                        className="min-h-[44px] sm:min-h-0 sm:h-10 w-full border border-mathua-border bg-mathua-surface px-3 text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                      />
                    </label>
                    <label className="flex items-center gap-2 self-end pb-2 text-xs text-mathua-primary">
                      <input
                        type="checkbox"
                        checked={setAsDefault}
                        onChange={(e) => setSetAsDefault(e.target.checked)}
                        className="h-3.5 w-3.5"
                      />
                      <span>Use as my default AI connection</span>
                    </label>
                  </div>

                  {formError && (
                    <div className="border border-mathua-red bg-mathua-surface px-3 py-2 text-xs text-mathua-red">
                      {formError}
                    </div>
                  )}

                  {testResult && (
                    <div
                      className={`border px-3 py-2 text-xs ${
                        testResult.ok
                          ? 'border-mathua-green bg-mathua-surface text-mathua-green'
                          : 'border-mathua-red bg-mathua-surface text-mathua-red'
                      }`}
                    >
                      <div className="flex items-center gap-1.5 font-medium">
                        {testResult.ok ? (
                          <Check size={14} isAnimated={false} />
                        ) : (
                          <Network size={14} isAnimated={false} />
                        )}
                        <span>
                          {testResult.ok
                            ? testResult.message || 'Connection verified'
                            : testResult.error || 'Connection test failed'}
                        </span>
                      </div>
                      {testResult.latency_ms ? (
                        <div className="mt-0.5 font-mono text-[10px] text-mathua-muted">
                          Latency: {testResult.latency_ms} ms
                        </div>
                      ) : null}
                    </div>
                  )}
                </div>

                {/* Sticky bottom action bar */}
                <div className="shrink-0 flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border bg-mathua-surface px-4 py-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:px-5">
                  <div className="hidden sm:flex items-center gap-1.5 text-[11px] text-mathua-muted">
                    <Layers size={12} isAnimated={false} />
                    <span>Mathua never silently switches providers if a request fails.</span>
                  </div>
                  <div className="flex w-full sm:w-auto items-center justify-end gap-2">
                    {savedConn ? (
                      <button
                        type="button"
                        onClick={onClose}
                        className="inline-flex h-9 items-center gap-1.5 bg-mathua-green px-4 font-mono text-xs text-white hover:opacity-90"
                      >
                        <Check size={14} isAnimated={false} />
                        Done
                      </button>
                    ) : (
                      <>
                        <button
                          type="button"
                          onClick={onClose}
                          className="h-9 border border-mathua-border bg-mathua-bg px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
                        >
                          Cancel
                        </button>
                        <button
                          type="submit"
                          disabled={saving}
                          className="inline-flex h-9 flex-1 sm:flex-initial items-center justify-center gap-1.5 bg-mathua-blue px-4 font-mono text-xs text-white hover:bg-mathua-blue-hover disabled:opacity-50"
                        >
                          <Plus size={14} isAnimated={false} />
                          <span>{saving ? 'Connecting...' : 'Save & test connection'}</span>
                        </button>
                      </>
                    )}
                  </div>
                </div>
              </>
            ) : (
              <div className="p-5 text-xs text-mathua-muted">Select a provider from the list.</div>
            )}
          </form>
        </div>
      </div>
    </div>
  )

  return typeof document !== 'undefined' ? createPortal(drawerContent, document.body) : drawerContent
}
