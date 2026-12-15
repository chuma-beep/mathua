'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import Link from 'next/link'
import {
  Check,
  ChevronDown,
  ChevronUp,
  Layers,
  Network,
  Plus,
  Shield,
} from '../icons'
import * as api from '../../lib/api'
import type {
  AIConnectionTestResult,
  AIConnectionView,
  AIDiscoveryResult,
  AIRoutingView,
  AITaskSpec,
  AIUsageEvent,
  AIUsageSummary,
} from '../../lib/api'
import { discoverLocalAIModels, testLocalAIConnection } from '../../lib/localAI'
import AIConnectDrawer, { emitAIConnectionsChanged } from '../ai/AIConnectDrawer'

export default function AIConnectionsSection() {
  const [loading, setLoading] = useState(true)
  const [vaultEnabled, setVaultEnabled] = useState(true)
  const [connections, setConnections] = useState<AIConnectionView[]>([])
  const [routing, setRouting] = useState<AIRoutingView | null>(null)
  const [tasks, setTasks] = useState<AITaskSpec[]>([])
  const [usageSummary, setUsageSummary] = useState<AIUsageSummary[]>([])
  const [usageEvents, setUsageEvents] = useState<AIUsageEvent[]>([])
  const [verifiedAt, setVerifiedAt] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [plusRequired, setPlusRequired] = useState(false)

  const [drawerOpen, setDrawerOpen] = useState(false)
  const [busyId, setBusyId] = useState<string | null>(null)
  const [testResults, setTestResults] = useState<Record<string, AIConnectionTestResult>>({})
  const [expandedModelsId, setExpandedModelsId] = useState<string | null>(null)
  const [discoveryByConn, setDiscoveryByConn] = useState<Record<string, AIDiscoveryResult>>({})
  const [discoveringId, setDiscoveringId] = useState<string | null>(null)

  // Explicit fallback consent workflow
  const [fallbackDraftEnabled, setFallbackDraftEnabled] = useState(false)
  const [fallbackConsentChecked, setFallbackConsentChecked] = useState(false)
  const [fallbackIdsDraft, setFallbackIdsDraft] = useState<string[]>([])
  const [savingRouting, setSavingRouting] = useState(false)
  const [showUsageEvents, setShowUsageEvents] = useState(false)

  const loadAll = useCallback(async () => {
    setError(null)
    setPlusRequired(false)
    try {
      const fetchRegistry = api.getAIProviderRegistry
      const fetchList = api.listAIConnections
      if (typeof fetchRegistry !== 'function' || typeof fetchList !== 'function') {
        setLoading(false)
        return
      }
      const fetchUsage = typeof api.getAIUsage === 'function' ? api.getAIUsage : null
      const [reg, list, usage] = await Promise.all([
        fetchRegistry(),
        fetchList(),
        fetchUsage
          ? fetchUsage().catch(() => ({ month_start: '', summary: [], events: [] }))
          : Promise.resolve({ month_start: '', summary: [], events: [] }),
      ])
      setTasks(reg.tasks)
      setVerifiedAt(reg.verified_at)
      setVaultEnabled(list.enabled)
      setConnections(list.connections)
      setRouting(list.routing)
      setUsageSummary(usage.summary.length > 0 ? usage.summary : list.usage)
      setUsageEvents(usage.events)
      setFallbackDraftEnabled(Boolean(list.routing.explicit_fallback_enabled))
      setFallbackConsentChecked(Boolean(list.routing.fallback_consent_at))
      setFallbackIdsDraft(list.routing.fallback_connection_ids || [])
    } catch (err) {
      if ((err as { status?: number }).status === 403) {
        setPlusRequired(true)
        return
      }
      setError(err instanceof Error ? err.message : 'Could not load AI connections')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadAll()
    const onChanged = () => {
      void loadAll()
    }
    window.addEventListener('mathua:ai-connections-changed', onChanged)
    return () => window.removeEventListener('mathua:ai-connections-changed', onChanged)
  }, [loadAll])

  const usageByConn = useMemo(() => {
    const map = new Map<string, AIUsageSummary>()
    for (const row of usageSummary) {
      map.set(row.connection_id, row)
    }
    return map
  }, [usageSummary])

  async function handleTest(conn: AIConnectionView) {
    setBusyId(conn.id)
    setNotice(null)
    setError(null)
    try {
      const res =
        conn.execution_mode === 'browser_local' && conn.base_url
          ? await testLocalAIConnection(conn.base_url)
          : await api.testAIConnection(conn.id)
      setTestResults((prev) => ({ ...prev, [conn.id]: res }))
      await loadAll()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Connection test failed')
    } finally {
      setBusyId(null)
    }
  }

  async function handleToggleModels(conn: AIConnectionView) {
    if (expandedModelsId === conn.id) {
      setExpandedModelsId(null)
      return
    }
    setExpandedModelsId(conn.id)
    if (discoveryByConn[conn.id]) return
    setDiscoveringId(conn.id)
    try {
      const res =
        conn.execution_mode === 'browser_local' && conn.base_url
          ? await discoverLocalAIModels(conn.provider_id, conn.base_url)
          : await api.discoverAIConnectionModels(conn.id)
      setDiscoveryByConn((prev) => ({ ...prev, [conn.id]: res }))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not discover models')
    } finally {
      setDiscoveringId(null)
    }
  }

  async function handleSwitchDefaultModel(conn: AIConnectionView, modelId: string) {
    setBusyId(conn.id)
    setNotice(null)
    try {
      await api.updateAIConnection(conn.id, { default_model: modelId })
      if (routing && routing.default_connection_id === conn.id) {
        await api.updateAIRouting({
          default_connection_id: conn.id,
          default_model: modelId,
          task_routes: routing.task_routes,
          explicit_fallback_enabled: routing.explicit_fallback_enabled,
          fallback_connection_ids: routing.fallback_connection_ids,
        })
      }
      setNotice(`Updated default model for ${conn.label} to ${modelId}.`)
      emitAIConnectionsChanged()
      await loadAll()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not update model')
    } finally {
      setBusyId(null)
    }
  }

  async function handleSetDefaultConnection(conn: AIConnectionView) {
    if (!routing) return
    setSavingRouting(true)
    setNotice(null)
    setError(null)
    try {
      const updated = await api.updateAIRouting({
        default_connection_id: conn.id,
        default_model: conn.default_model,
        task_routes: routing.task_routes,
        explicit_fallback_enabled: routing.explicit_fallback_enabled,
        fallback_connection_ids: routing.fallback_connection_ids.filter((id) => id !== conn.id),
      })
      setRouting(updated)
      setNotice(`${conn.label} is now your default AI connection.`)
      emitAIConnectionsChanged()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not update default connection')
    } finally {
      setSavingRouting(false)
    }
  }

  async function handleDelete(conn: AIConnectionView) {
    setBusyId(conn.id)
    setNotice(null)
    setError(null)
    try {
      await api.deleteAIConnection(conn.id)
      setNotice(`Disconnected ${conn.label} and deleted its stored credential.`)
      emitAIConnectionsChanged()
      await loadAll()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not disconnect provider')
    } finally {
      setBusyId(null)
    }
  }

  async function handleTaskRouteChange(taskKey: string, connectionId: string) {
    if (!routing) return
    setSavingRouting(true)
    setNotice(null)
    setError(null)
    try {
      const nextRoutes = { ...(routing.task_routes || {}) }
      if (!connectionId) {
        delete nextRoutes[taskKey]
      } else {
        const target = connections.find((c) => c.id === connectionId)
        nextRoutes[taskKey] = {
          connection_id: connectionId,
          model: target?.default_model || '',
        }
      }
      const updated = await api.updateAIRouting({
        default_connection_id: routing.default_connection_id,
        default_model: routing.default_model,
        task_routes: nextRoutes,
        explicit_fallback_enabled: routing.explicit_fallback_enabled,
        fallback_connection_ids: routing.fallback_connection_ids,
      })
      setRouting(updated)
      setNotice('Saved per-task routing preference.')
      emitAIConnectionsChanged()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not save task route')
    } finally {
      setSavingRouting(false)
    }
  }

  async function handleSaveFallbackPolicy() {
    if (!routing) return
    if (fallbackDraftEnabled && !fallbackConsentChecked) {
      setError('Check the explicit consent box before enabling cross-provider fallback.')
      return
    }
    setSavingRouting(true)
    setNotice(null)
    setError(null)
    try {
      const updated = await api.updateAIRouting({
        default_connection_id: routing.default_connection_id,
        default_model: routing.default_model,
        task_routes: routing.task_routes,
        explicit_fallback_enabled: fallbackDraftEnabled,
        fallback_connection_ids: fallbackDraftEnabled ? fallbackIdsDraft : [],
        ack_fallback_consent: fallbackDraftEnabled && fallbackConsentChecked,
      })
      setRouting(updated)
      setNotice(
        fallbackDraftEnabled
          ? 'Saved explicit fallback order with your consent.'
          : 'Cross-provider fallback is disabled. Requests stay strictly on your chosen provider.',
      )
      emitAIConnectionsChanged()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not save fallback settings')
    } finally {
      setSavingRouting(false)
    }
  }

  function toggleFallbackCandidate(connId: string) {
    setFallbackIdsDraft((prev) =>
      prev.includes(connId) ? prev.filter((id) => id !== connId) : [...prev, connId],
    )
  }

  if (plusRequired) {
    return (
      <div id="setting-byok-keys" className="space-y-3">
        <div className="border border-mathua-border bg-mathua-surface p-5 space-y-3">
          <p className="text-sm font-medium text-mathua-primary">Bring your own AI is part of Mathua Plus</p>
          <p className="text-xs text-mathua-secondary leading-relaxed">
            Mathua Plus connects your own provider keys, routes each task to the model you choose and keeps usage on your account.
          </p>
          <Link
            href="/upgrade"
            className="inline-flex min-h-[38px] items-center border border-mathua-blue px-3.5 py-1.5 font-mono text-xs text-mathua-blue no-underline hover:bg-mathua-blue-faint"
          >
            See what Plus includes
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div id="setting-byok-keys" className="space-y-5">
      {/* Header action strip */}
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 space-y-1">
          <div className="flex items-center gap-2">
            <Layers size={15} className="text-mathua-blue" isAnimated={false} />
            <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-primary">
              Connected AI providers ({connections.length})
            </h3>
          </div>
          <p className="text-xs text-mathua-secondary">
            Connect direct providers, OpenRouter or other aggregators, international inference platforms or local runtimes (Ollama, LM Studio, vLLM, SGLang).
            {verifiedAt ? ` Catalogue verified ${verifiedAt}.` : ''}
          </p>
        </div>
        <button
          type="button"
          onClick={() => setDrawerOpen(true)}
          className="inline-flex min-h-[38px] shrink-0 items-center gap-1.5 bg-mathua-blue px-3.5 py-1.5 font-mono text-xs text-white hover:bg-mathua-blue-hover"
        >
          <Plus size={14} isAnimated={false} />
          <span>Connect AI provider</span>
        </button>
      </div>

      {!vaultEnabled && (
        <div className="border border-mathua-red-faint bg-mathua-surface p-3 text-xs text-mathua-red">
          Encrypted key storage is not configured on this server. Browser-local connections can still be saved.
        </div>
      )}

      {notice && (
        <div role="status" className="border border-mathua-green-faint bg-mathua-surface px-3 py-2 text-xs text-mathua-green">
          {notice}
        </div>
      )}
      {error && (
        <div role="alert" className="border border-mathua-red-faint bg-mathua-surface px-3 py-2 text-xs text-mathua-red">
          {error}
        </div>
      )}

      {/* Connected accounts list */}
      {loading ? (
        <div className="border border-mathua-border bg-mathua-surface p-4 text-xs text-mathua-muted">
          Loading your AI connections...
        </div>
      ) : connections.length === 0 ? (
        <div className="border border-mathua-border bg-mathua-surface p-5 space-y-3">
          <p className="text-sm font-medium text-mathua-primary">No AI providers connected yet</p>
          <p className="text-xs text-mathua-secondary leading-relaxed">
            Connect one or more accounts to run Socratic Tutor, Socratic Reasoning and Course Mapper on your own model.
            Consumer web subscriptions (ChatGPT Plus, Claude Pro or Gemini Advanced) do not automatically include API access; use an API key, an aggregator like OpenRouter or a local model.
          </p>
          <button
            type="button"
            onClick={() => setDrawerOpen(true)}
            className="inline-flex min-h-[38px] items-center gap-1.5 border border-mathua-blue px-3.5 py-1.5 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
          >
            <Plus size={14} isAnimated={false} />
            <span>Connect your first provider</span>
          </button>
        </div>
      ) : (
        <div className="space-y-3">
          {connections.map((conn) => {
            const isDefault = routing?.default_connection_id === conn.id
            const usage = usageByConn.get(conn.id)
            const liveTest = testResults[conn.id]
            const modelsExpanded = expandedModelsId === conn.id
            const discovery = discoveryByConn[conn.id]
            const isBusy = busyId === conn.id
            return (
              <div
                key={conn.id}
                className="border border-mathua-border bg-mathua-surface p-4 space-y-3"
              >
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm font-semibold text-mathua-primary">{conn.label}</span>
                      <span className="border border-mathua-border bg-mathua-bg px-1.5 py-0.5 font-mono text-[10px] text-mathua-secondary">
                        {api.aiConnectionTypeLabel(conn.connection_type, conn.execution_mode)}
                      </span>
                      <span className="border border-mathua-border bg-mathua-code px-1.5 py-0.5 font-mono text-[10px] text-mathua-muted">
                        {api.aiConnectionShortBadge(conn.category, conn.connection_type, conn.execution_mode)}
                      </span>
                      {isDefault && (
                        <span className="bg-mathua-blue px-1.5 py-0.5 font-mono text-[10px] text-white">
                          Default
                        </span>
                      )}
                    </div>
                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 font-mono text-[11px] text-mathua-muted">
                      <span>Model: {conn.default_model || 'not set'}</span>
                      <span>Region: {conn.region}</span>
                      {conn.key_hint && <span>Key: {conn.key_hint}</span>}
                      {conn.base_url && <span className="truncate max-w-xs">{conn.base_url}</span>}
                    </div>
                    <p className="text-[11px] text-mathua-secondary">
                      {conn.billing_note}
                    </p>
                  </div>

                  <div className="flex flex-wrap items-center gap-1.5 shrink-0">
                    {!isDefault && (
                      <button
                        type="button"
                        disabled={savingRouting || isBusy}
                        onClick={() => void handleSetDefaultConnection(conn)}
                        className="border border-mathua-border bg-mathua-bg px-2.5 py-1 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                      >
                        Set default
                      </button>
                    )}
                    <button
                      type="button"
                      disabled={isBusy}
                      onClick={() => void handleTest(conn)}
                      className="inline-flex items-center gap-1 border border-mathua-border bg-mathua-bg px-2.5 py-1 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                    >
                      <Network size={12} isAnimated={false} />
                      {isBusy ? 'Working...' : 'Test'}
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleToggleModels(conn)}
                      className="inline-flex items-center gap-1 border border-mathua-border bg-mathua-bg px-2.5 py-1 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue"
                    >
                      <span>Models</span>
                      {modelsExpanded ? (
                        <ChevronUp size={12} isAnimated={false} />
                      ) : (
                        <ChevronDown size={12} isAnimated={false} />
                      )}
                    </button>
                    <button
                      type="button"
                      disabled={isBusy}
                      onClick={() => void handleDelete(conn)}
                      className="border border-mathua-red-faint bg-mathua-bg px-2.5 py-1 font-mono text-[11px] text-mathua-red hover:bg-mathua-surface-elevated disabled:opacity-50"
                    >
                      Disconnect
                    </button>
                  </div>
                </div>

                {/* Usage + Cap + Last Test bar */}
                <div className="flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border pt-2 text-[11px] text-mathua-muted">
                  <div className="flex flex-wrap items-center gap-3 font-mono">
                    <span>
                      This month: {usage?.requests ?? 0} req · {((usage?.prompt_tokens ?? 0) + (usage?.output_tokens ?? 0)).toLocaleString()} tok
                    </span>
                    <span>
                      Est. spend: ${(usage?.estimated_cost_usd ?? 0).toFixed(4)}
                      {conn.spending_limit_usd > 0 ? ` / $${conn.spending_limit_usd.toFixed(2)} cap` : ''}
                    </span>
                  </div>
                  <div>
                    {liveTest ? (
                      <span className={liveTest.ok ? 'text-mathua-green' : 'text-mathua-red'}>
                        {liveTest.ok
                          ? liveTest.message || `Connected (${liveTest.latency_ms ?? 0} ms)`
                          : liveTest.error || 'Test failed'}
                      </span>
                    ) : conn.last_test_status === 'ok' ? (
                      <span className="text-mathua-green">Last test passed</span>
                    ) : conn.last_test_status === 'error' ? (
                      <span className="text-mathua-red">Last error: {conn.last_test_error}</span>
                    ) : (
                      <span>Not tested yet</span>
                    )}
                  </div>
                </div>

                {/* Dynamic model discovery panel */}
                {modelsExpanded && (
                  <div className="border-t border-mathua-border pt-3 space-y-2">
                    <div className="flex items-center justify-between text-[11px] text-mathua-muted">
                      <span>
                        {discoveringId === conn.id
                          ? 'Querying provider model catalogue...'
                          : discovery
                            ? `${discovery.models.length} models (${discovery.source === 'live_discovery' ? 'live API discovery' : 'verified curated catalogue'}, ${discovery.verified_at})`
                            : 'Available models'}
                      </span>
                      {discovery?.error && <span className="text-mathua-red">{discovery.error}</span>}
                    </div>
                    {discovery && discovery.models.length > 0 && (
                      <div className="grid max-h-56 grid-cols-1 gap-1.5 overflow-y-auto sm:grid-cols-2">
                        {discovery.models.slice(0, 40).map((m) => {
                          const isActive = conn.default_model === m.model_id
                          return (
                            <button
                              key={m.model_id}
                              type="button"
                              disabled={isBusy}
                              onClick={() => void handleSwitchDefaultModel(conn, m.model_id)}
                              className={`flex items-center justify-between gap-2 border px-2.5 py-2 text-left text-xs transition-colors ${
                                isActive
                                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-primary'
                                  : 'border-mathua-border bg-mathua-bg text-mathua-primary hover:bg-mathua-surface-elevated'
                              }`}
                            >
                              <div className="min-w-0">
                                <div className="truncate font-mono text-[11px] font-medium">
                                  {m.model_id}
                                </div>
                                <div className="mt-0.5 flex flex-wrap gap-1.5 text-[10px] text-mathua-muted">
                                  {m.context_window > 0 && (
                                    <span>{Math.round(m.context_window / 1000)}k ctx</span>
                                  )}
                                  {m.supports_reasoning && <span>reasoning</span>}
                                  {m.supports_vision && <span>vision</span>}
                                  {m.pricing_input_per_1m !== undefined && (
                                    <span>${m.pricing_input_per_1m}/1M in</span>
                                  )}
                                </div>
                              </div>
                              {isActive && <Check size={13} className="shrink-0 text-mathua-blue" isAnimated={false} />}
                            </button>
                          )
                        })}
                      </div>
                    )}
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}

      {/* Per-task routing & explicit fallback consent */}
      {connections.length > 0 && routing && (
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          {/* Per-task routing table */}
          <div className="border border-mathua-border bg-mathua-surface p-4 space-y-3">
            <div>
              <h4 className="font-mono text-xs uppercase tracking-wide text-mathua-primary">
                Per-task provider routing
              </h4>
              <p className="mt-0.5 text-[11px] text-mathua-secondary">
                Choose a specific connection for each Mathua feature or follow your default connection.
              </p>
            </div>
            <div className="space-y-2.5">
              {tasks.map((task) => {
                const current = routing.task_routes?.[task.key]?.connection_id || ''
                return (
                  <div key={task.key} className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
                    <div className="min-w-0">
                      <div className="text-xs font-medium text-mathua-primary">{task.label}</div>
                      <div className="text-[11px] text-mathua-muted">{task.description}</div>
                    </div>
                    <select
                      value={current}
                      disabled={savingRouting}
                      aria-label={`Provider for ${task.label}`}
                      onChange={(e) => void handleTaskRouteChange(task.key, e.target.value)}
                      className="min-h-[44px] sm:min-h-[36px] w-full shrink-0 border border-mathua-border bg-mathua-bg px-2.5 py-2 sm:py-1.5 font-mono text-sm sm:text-xs text-mathua-primary sm:w-48 focus:border-mathua-blue focus:outline-none"
                    >
                      <option value="">Use default</option>
                      {connections.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.label}
                        </option>
                      ))}
                    </select>
                  </div>
                )
              })}
            </div>
          </div>

          {/* Explicit fallback consent */}
          <div className="border border-mathua-border bg-mathua-surface p-4 space-y-3">
            <div className="flex items-start gap-2">
              <Shield size={15} className="mt-0.5 shrink-0 text-mathua-blue" isAnimated={false} />
              <div>
                <h4 className="font-mono text-xs uppercase tracking-wide text-mathua-primary">
                  Fallback &amp; data-processing control
                </h4>
                <p className="mt-0.5 text-[11px] text-mathua-secondary leading-relaxed">
                  Mathua never silently sends your educational documents or questions to a different provider when your selected provider fails.
                </p>
              </div>
            </div>

            <label className="flex items-start gap-2 text-xs text-mathua-primary">
              <input
                type="checkbox"
                checked={fallbackDraftEnabled}
                onChange={(e) => setFallbackDraftEnabled(e.target.checked)}
                className="mt-0.5 h-3.5 w-3.5"
              />
              <span>Allow explicit fallback to backup connections I choose below</span>
            </label>

            {fallbackDraftEnabled && (
              <div className="space-y-3 border border-mathua-border bg-mathua-bg p-3">
                {connections.length < 2 ? (
                  <p className="text-[11px] text-mathua-muted">
                    Connect at least two providers to select a backup connection.
                  </p>
                ) : (
                  <div className="space-y-1.5">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                      Permitted backup providers
                    </p>
                    {connections
                      .filter((c) => c.id !== routing.default_connection_id)
                      .map((c) => (
                        <label key={c.id} className="flex items-center gap-2 text-xs text-mathua-primary">
                          <input
                            type="checkbox"
                            checked={fallbackIdsDraft.includes(c.id)}
                            onChange={() => toggleFallbackCandidate(c.id)}
                            className="h-3.5 w-3.5"
                          />
                          <span>
                            {c.label} ({api.aiConnectionShortBadge(c.category, c.connection_type, c.execution_mode)})
                          </span>
                        </label>
                      ))}
                  </div>
                )}

                <label className="flex items-start gap-2 border-t border-mathua-border pt-2.5 text-[11px] text-mathua-secondary">
                  <input
                    type="checkbox"
                    checked={fallbackConsentChecked}
                    onChange={(e) => setFallbackConsentChecked(e.target.checked)}
                    className="mt-0.5 h-3.5 w-3.5"
                  />
                  <span>
                    I understand that failing over to a backup provider changes data-processing location, privacy policy and billing to that provider.
                  </span>
                </label>
              </div>
            )}

            <button
              type="button"
              disabled={savingRouting}
              onClick={() => void handleSaveFallbackPolicy()}
              className="border border-mathua-blue bg-mathua-bg px-3 py-1.5 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
            >
              {savingRouting ? 'Saving...' : 'Save fallback policy'}
            </button>
          </div>
        </div>
      )}

      {/* Recent attributed usage ledger */}
      {usageEvents.length > 0 && (
        <div className="border border-mathua-border bg-mathua-surface p-4 space-y-2.5">
          <button
            type="button"
            onClick={() => setShowUsageEvents((v) => !v)}
            className="flex w-full items-center justify-between text-left"
          >
            <span className="font-mono text-xs uppercase tracking-wide text-mathua-primary">
              Recent attributed requests ({usageEvents.length})
            </span>
            {showUsageEvents ? (
              <ChevronUp size={14} className="text-mathua-muted" isAnimated={false} />
            ) : (
              <ChevronDown size={14} className="text-mathua-muted" isAnimated={false} />
            )}
          </button>
          {showUsageEvents && (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left font-mono text-[11px]">
                <thead>
                  <tr className="border-b border-mathua-border text-mathua-muted">
                    <th className="py-1.5 pr-3">Task</th>
                    <th className="py-1.5 pr-3">Provider</th>
                    <th className="py-1.5 pr-3">Model</th>
                    <th className="py-1.5 pr-3">Tokens</th>
                    <th className="py-1.5 pr-3">Est. USD</th>
                    <th className="py-1.5">Status</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-mathua-border">
                  {usageEvents.slice(0, 20).map((ev) => (
                    <tr key={ev.id} className="text-mathua-primary">
                      <td className="py-1.5 pr-3">{ev.task_key}</td>
                      <td className="py-1.5 pr-3">
                        {ev.provider_id}
                        {ev.underlying_provider ? ` → ${ev.underlying_provider}` : ''}
                      </td>
                      <td className="py-1.5 pr-3">{ev.model_id}</td>
                      <td className="py-1.5 pr-3">{(ev.prompt_tokens + ev.output_tokens).toLocaleString()}</td>
                      <td className="py-1.5 pr-3">${ev.estimated_cost_usd.toFixed(5)}</td>
                      <td className={ev.status === 'ok' ? 'py-1.5 text-mathua-green' : 'py-1.5 text-mathua-red'}>
                        {ev.status}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}

      <AIConnectDrawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        onConnected={() => {
          void loadAll()
        }}
      />
    </div>
  )
}
