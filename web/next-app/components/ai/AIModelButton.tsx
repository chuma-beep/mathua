'use client'

import Link from 'next/link'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  Check,
  ChevronDown,
  Layers,
  Network,
  Plus,
  Settings,
} from '@/components/icons'
import * as api from '@/lib/api'
import type {
  AIConnectionTestResult,
  AIConnectionView,
  AIModelMetadata,
  AIRoutingView,
} from '@/lib/api'
import { isLoggedIn } from '@/lib/auth'
import { discoverLocalAIModels, testLocalAIConnection } from '@/lib/localAI'
import AIConnectDrawer, { emitAIConnectionsChanged } from './AIConnectDrawer'

export interface AIModelButtonProps {
  taskKey:
    | 'socratic_tutor'
    | 'reasoning_coach'
    | 'course_map_extract'
    | 'course_map_structure'
    | 'concept_explain'
    | 'study_feedback'
  taskLabel?: string
  compact?: boolean
  className?: string
  onChanged?: (state: { connection: AIConnectionView | null; model: string }) => void
}

export default function AIModelButton({
  taskKey,
  taskLabel,
  compact = false,
  className = '',
  onChanged,
}: AIModelButtonProps) {
  const [signedIn, setSignedIn] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const [connections, setConnections] = useState<AIConnectionView[]>([])
  const [routing, setRouting] = useState<AIRoutingView | null>(null)
  const [popoverOpen, setPopoverOpen] = useState(false)
  const [drawerOpen, setDrawerOpen] = useState(false)

  const [models, setModels] = useState<AIModelMetadata[]>([])
  const [modelsLoading, setModelsLoading] = useState(false)
  const [savingRoute, setSavingRoute] = useState(false)
  const [testStatus, setTestStatus] = useState<AIConnectionTestResult | null>(null)
  const [testing, setTesting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const rootRef = useRef<HTMLDivElement | null>(null)

  const refresh = useCallback(async () => {
    const authed = typeof window !== 'undefined' && isLoggedIn()
    if (!authed) {
      setSignedIn(false)
      setConnections([])
      setRouting(null)
      setLoaded(true)
      return
    }
    try {
      const fetchList = api.listAIConnections
      if (typeof fetchList !== 'function') {
        setSignedIn(false)
        setConnections([])
        setRouting(null)
        return
      }
      setSignedIn(true)
      const res = await fetchList()
      setConnections(res.connections)
      setRouting(res.routing)
    } catch {
      // Guest accounts return 403 on /api/ai/connections; keep graceful fallback state.
      setConnections([])
      setRouting(null)
    } finally {
      setLoaded(true)
    }
  }, [])

  useEffect(() => {
    void refresh()
    const onUpdated = () => {
      void refresh()
    }
    window.addEventListener('mathua:ai-connections-changed', onUpdated)
    return () => window.removeEventListener('mathua:ai-connections-changed', onUpdated)
  }, [refresh])

  useEffect(() => {
    if (!popoverOpen) return
    const onDocClick = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setPopoverOpen(false)
      }
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setPopoverOpen(false)
    }
    document.addEventListener('mousedown', onDocClick)
    window.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDocClick)
      window.removeEventListener('keydown', onKey)
    }
  }, [popoverOpen])

  const activeSelection = useMemo(() => {
    if (connections.length === 0) return { connection: null as AIConnectionView | null, model: '' }
    const taskOverride = routing?.task_routes?.[taskKey]
    if (taskOverride?.connection_id) {
      const found = connections.find((c) => c.id === taskOverride.connection_id)
      if (found) {
        return { connection: found, model: taskOverride.model || found.default_model }
      }
    }
    if (routing?.default_connection_id) {
      const found = connections.find((c) => c.id === routing.default_connection_id)
      if (found) {
        return { connection: found, model: routing.default_model || found.default_model }
      }
    }
    return { connection: connections[0], model: connections[0].default_model }
  }, [connections, routing, taskKey])

  useEffect(() => {
    onChanged?.(activeSelection)
  }, [activeSelection.connection?.id, activeSelection.model])

  async function loadModelsFor(conn: AIConnectionView) {
    setModelsLoading(true)
    setError(null)
    try {
      const res =
        conn.execution_mode === 'browser_local' && conn.base_url
          ? await discoverLocalAIModels(conn.provider_id, conn.base_url)
          : await api.discoverAIConnectionModels(conn.id)
      setModels(res.models)
      if (res.error && res.models.length === 0) {
        setError(res.error)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not load models')
    } finally {
      setModelsLoading(false)
    }
  }

  async function handleSelectForTask(conn: AIConnectionView, modelId?: string) {
    if (!routing) return
    setSavingRoute(true)
    setError(null)
    try {
      const nextRoutes = { ...(routing.task_routes || {}) }
      nextRoutes[taskKey] = {
        connection_id: conn.id,
        model: modelId || conn.default_model,
      }
      const updated = await api.updateAIRouting({
        default_connection_id: routing.default_connection_id || conn.id,
        default_model: routing.default_model || conn.default_model,
        task_routes: nextRoutes,
        explicit_fallback_enabled: routing.explicit_fallback_enabled,
        fallback_connection_ids: routing.fallback_connection_ids,
      })
      setRouting(updated)
      emitAIConnectionsChanged()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not update model selection')
    } finally {
      setSavingRoute(false)
    }
  }

  async function handleTestActive() {
    if (!activeSelection.connection) return
    setTesting(true)
    setTestStatus(null)
    try {
      const conn = activeSelection.connection
      const res =
        conn.execution_mode === 'browser_local' && conn.base_url
          ? await testLocalAIConnection(conn.base_url)
          : await api.testAIConnection(conn.id)
      setTestStatus(res)
    } finally {
      setTesting(false)
    }
  }

  if (!loaded || !signedIn) {
    return null
  }

  const activeConn = activeSelection.connection

  return (
    <div ref={rootRef} className={`relative inline-flex items-center ${className}`}>
      {!activeConn ? (
        <button
          type="button"
          onClick={() => setDrawerOpen(true)}
          className={`inline-flex items-center gap-1.5 rounded-md border border-mathua-blue bg-mathua-surface font-medium text-mathua-blue transition-colors hover:bg-mathua-surface-elevated ${
            compact ? 'px-2.5 py-1 text-[11px]' : 'px-3 py-1.5 text-xs'
          }`}
        >
          <Plus size={13} />
          <span>Connect AI model</span>
        </button>
      ) : (
        <button
          type="button"
          onClick={() => {
            const next = !popoverOpen
            setPopoverOpen(next)
            setTestStatus(null)
            if (next && activeConn) {
              void loadModelsFor(activeConn)
            }
          }}
          aria-expanded={popoverOpen}
          aria-haspopup="menu"
          className={`inline-flex max-w-[280px] items-center gap-1.5 rounded-md border border-mathua-border bg-mathua-surface font-medium text-mathua-primary transition-colors hover:bg-mathua-surface-elevated ${
            compact ? 'px-2.5 py-1 text-[11px]' : 'px-3 py-1.5 text-xs'
          }`}
        >
          <Layers size={13} className="shrink-0 text-mathua-blue" />
          <span className="truncate">
            {activeConn.label}
            {activeSelection.model ? ` · ${activeSelection.model}` : ''}
          </span>
          <span className="hidden shrink-0 rounded border border-mathua-border bg-mathua-bg px-1 py-0.5 text-[10px] font-normal text-mathua-muted sm:inline">
            {api.aiConnectionShortBadge(activeConn.category, activeConn.connection_type, activeConn.execution_mode)}
          </span>
          <ChevronDown size={13} className="shrink-0 text-mathua-muted" />
        </button>
      )}

      {popoverOpen && activeConn && (
        <div
          role="menu"
          className="absolute right-0 top-full z-40 mt-1.5 w-80 rounded-lg border border-mathua-border bg-mathua-bg p-3 text-left shadow-xl"
        >
          <div className="flex items-center justify-between gap-2 border-b border-mathua-border pb-2">
            <div className="min-w-0">
              <div className="text-[11px] font-semibold uppercase tracking-wide text-mathua-muted">
                {taskLabel ? `Model for ${taskLabel}` : 'Active AI model'}
              </div>
              <div className="truncate text-xs font-medium text-mathua-primary">
                {activeConn.label} ({api.aiConnectionShortBadge(activeConn.category, activeConn.connection_type, activeConn.execution_mode)})
              </div>
            </div>
            <button
              type="button"
              onClick={handleTestActive}
              disabled={testing}
              className="inline-flex shrink-0 items-center gap-1 rounded border border-mathua-border bg-mathua-surface px-2 py-1 text-[11px] text-mathua-primary hover:bg-mathua-surface-elevated disabled:opacity-50"
            >
              <Network size={12} />
              {testing ? 'Testing...' : 'Test'}
            </button>
          </div>

          {testStatus && (
            <div
              className={`mt-2 rounded border px-2.5 py-1.5 text-[11px] ${
                testStatus.ok
                  ? 'border-mathua-green bg-mathua-surface text-mathua-green'
                  : 'border-mathua-red bg-mathua-surface text-mathua-red'
              }`}
            >
              {testStatus.ok
                ? testStatus.message || `Verified (${testStatus.latency_ms ?? 0} ms)`
                : testStatus.error || 'Connection test failed'}
            </div>
          )}

          {/* Switch connected accounts */}
          <div className="mt-2.5 space-y-1">
            <div className="text-[11px] font-medium text-mathua-muted">Connected accounts</div>
            <div className="max-h-32 space-y-1 overflow-y-auto">
              {connections.map((conn) => {
                const isSelected = conn.id === activeConn.id
                return (
                  <button
                    key={conn.id}
                    type="button"
                    disabled={savingRoute}
                    onClick={() => {
                      void handleSelectForTask(conn, conn.default_model)
                      void loadModelsFor(conn)
                    }}
                    className={`flex w-full items-center justify-between gap-2 rounded-md border px-2.5 py-1.5 text-left text-xs transition-colors ${
                      isSelected
                        ? 'border-mathua-blue bg-mathua-surface-elevated text-mathua-primary'
                        : 'border-mathua-border bg-mathua-surface text-mathua-primary hover:bg-mathua-surface-elevated'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="truncate font-medium">{conn.label}</div>
                      <div className="truncate font-mono text-[10px] text-mathua-muted">
                        {conn.default_model || conn.provider_name}
                      </div>
                    </div>
                    {isSelected && <Check size={13} className="shrink-0 text-mathua-blue" />}
                  </button>
                )
              })}
            </div>
          </div>

          {/* Model picker for active connection */}
          <div className="mt-2.5 space-y-1">
            <div className="flex items-center justify-between text-[11px]">
              <span className="font-medium text-mathua-muted">Model</span>
              {modelsLoading && <span className="text-mathua-muted">Refreshing...</span>}
            </div>
            {models.length > 0 ? (
              <select
                value={activeSelection.model}
                disabled={savingRoute}
                onChange={(e) => void handleSelectForTask(activeConn, e.target.value)}
                aria-label="Select model for this task"
                className="w-full rounded-md border border-mathua-border bg-mathua-surface px-2.5 py-1.5 font-mono text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
              >
                {!models.some((m) => m.model_id === activeSelection.model) && activeSelection.model && (
                  <option value={activeSelection.model}>{activeSelection.model}</option>
                )}
                {models.slice(0, 60).map((m) => (
                  <option key={m.model_id} value={m.model_id}>
                    {m.model_id}
                  </option>
                ))}
              </select>
            ) : (
              <div className="rounded border border-mathua-border bg-mathua-surface px-2.5 py-1.5 font-mono text-[11px] text-mathua-muted">
                {activeSelection.model || 'Default model'}
              </div>
            )}
          </div>

          {error && (
            <div className="mt-2 text-[11px] text-mathua-red">{error}</div>
          )}

          <div className="mt-3 flex items-center justify-between gap-2 border-t border-mathua-border pt-2.5">
            <button
              type="button"
              onClick={() => {
                setPopoverOpen(false)
                setDrawerOpen(true)
              }}
              className="inline-flex items-center gap-1 text-xs font-medium text-mathua-blue hover:underline"
            >
              <Plus size={13} />
              Add provider
            </button>
            <Link
              href="/settings?tab=connections"
              onClick={() => setPopoverOpen(false)}
              className="inline-flex items-center gap-1 text-xs text-mathua-muted hover:text-mathua-primary"
            >
              <Settings size={13} />
              Manage all
            </Link>
          </div>
        </div>
      )}

      <AIConnectDrawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        onConnected={(conn) => {
          void refresh().then(() => {
            if (routing) {
              void handleSelectForTask(conn, conn.default_model)
            }
          })
        }}
      />
    </div>
  )
}
