'use client'

import Link from 'next/link'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import {
  Check,
  ChevronDown,
  Close,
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
    | 'assistant'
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
  const [modelQuery, setModelQuery] = useState('')
  const [savingRoute, setSavingRoute] = useState(false)
  const [testStatus, setTestStatus] = useState<AIConnectionTestResult | null>(null)
  const [testing, setTesting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const rootRef = useRef<HTMLDivElement | null>(null)
  const panelRef = useRef<HTMLDivElement | null>(null)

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
      const target = e.target as Node
      if (
        rootRef.current &&
        !rootRef.current.contains(target) &&
        (!panelRef.current || !panelRef.current.contains(target))
      ) {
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

  const filteredModels = useMemo(() => {
    const q = modelQuery.trim().toLowerCase()
    if (!q) return models.slice(0, 30)
    return models
      .filter(
        (m) =>
          m.model_id.toLowerCase().includes(q) || m.display_name.toLowerCase().includes(q),
      )
      .slice(0, 30)
  }, [models, modelQuery])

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
          aria-label="Connect AI model"
          title="Connect AI model"
          className={`inline-flex items-center gap-1.5 border border-mathua-blue bg-mathua-bg font-mono text-mathua-blue transition-colors hover:bg-mathua-blue-faint ${
            compact ? 'h-8 px-2 sm:px-2.5 text-[11px]' : 'h-9 px-3 text-xs'
          }`}
        >
          <Plus size={13} isAnimated={false} />
          <span className={compact ? 'hidden sm:inline' : ''}>Connect AI model</span>
          {compact && <span className="sm:hidden">AI</span>}
        </button>
      ) : (
        <button
          type="button"
          onClick={() => {
            const next = !popoverOpen
            setPopoverOpen(next)
            setTestStatus(null)
            setModelQuery('')
            if (next && activeConn) {
              void loadModelsFor(activeConn)
            }
          }}
          aria-expanded={popoverOpen}
          aria-haspopup="dialog"
          className={`inline-flex items-center gap-1.5 border border-mathua-border bg-mathua-bg font-mono text-mathua-primary transition-colors hover:border-mathua-blue ${
            compact
              ? 'h-8 max-w-[116px] sm:max-w-[260px] px-2 sm:px-2.5 text-[11px]'
              : 'h-9 max-w-[280px] px-3 text-xs'
          }`}
        >
          <Layers size={13} isAnimated={false} className="shrink-0 text-mathua-blue" />
          <span className="truncate">
            {activeConn.label}
            {activeSelection.model ? ` · ${activeSelection.model}` : ''}
          </span>
          <span className="hidden shrink-0 border border-mathua-border bg-mathua-surface px-1 py-0.5 text-[10px] font-normal text-mathua-muted md:inline">
            {api.aiConnectionShortBadge(
              activeConn.category,
              activeConn.connection_type,
              activeConn.execution_mode,
            )}
          </span>
          <ChevronDown size={13} isAnimated={false} className="shrink-0 text-mathua-muted" />
        </button>
      )}

      {popoverOpen && activeConn &&
        (() => {
          const panelBody = (
            <>
              {/* Header */}
              <div className="flex shrink-0 items-center justify-between gap-2 border-b border-mathua-border bg-mathua-surface px-3 py-2.5">
                <div className="min-w-0">
                  <div className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    {taskLabel ? `Model for ${taskLabel}` : 'Active AI model'}
                  </div>
                  <div className="truncate text-xs font-medium text-mathua-primary">
                    {activeConn.label} (
                    {api.aiConnectionShortBadge(
                      activeConn.category,
                      activeConn.connection_type,
                      activeConn.execution_mode,
                    )}
                    )
                  </div>
                </div>
                <div className="flex shrink-0 items-center gap-1.5">
                  <button
                    type="button"
                    onClick={handleTestActive}
                    disabled={testing}
                    className="inline-flex h-7 items-center gap-1 border border-mathua-border bg-mathua-bg px-2 font-mono text-[10px] text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                  >
                    <Network size={12} isAnimated={false} />
                    {testing ? 'Testing...' : 'Test'}
                  </button>
                  <button
                    type="button"
                    onClick={() => setPopoverOpen(false)}
                    aria-label="Close model switcher"
                    title="Close"
                    className="inline-flex h-7 w-7 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
                  >
                    <Close size={14} />
                  </button>
                </div>
              </div>

              {/* Scrollable body */}
              <div className="min-h-0 flex-1 overflow-y-auto p-3 space-y-3">
                {testStatus && (
                  <div
                    className={`border px-2.5 py-1.5 text-[11px] ${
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
                <div className="space-y-1.5">
                  <div className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    Connected accounts
                  </div>
                  <div className="max-h-36 space-y-1 overflow-y-auto">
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
                          className={`flex w-full items-center justify-between gap-2 border px-2.5 py-2 text-left text-xs transition-colors ${
                            isSelected
                              ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-primary'
                              : 'border-mathua-border bg-mathua-surface text-mathua-primary hover:border-mathua-blue'
                          }`}
                        >
                          <div className="min-w-0">
                            <div className="truncate font-medium">{conn.label}</div>
                            <div className="truncate font-mono text-[10px] text-mathua-muted">
                              {conn.default_model || conn.provider_name}
                            </div>
                          </div>
                          {isSelected && (
                            <Check size={13} isAnimated={false} className="shrink-0 text-mathua-blue" />
                          )}
                        </button>
                      )
                    })}
                  </div>
                </div>

                {/* Searchable inline model list (no native mobile <select> blocking the screen) */}
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between">
                    <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                      Model
                    </span>
                    {modelsLoading && (
                      <span className="font-mono text-[10px] text-mathua-muted">Refreshing...</span>
                    )}
                  </div>
                  {models.length > 6 && (
                    <input
                      type="search"
                      value={modelQuery}
                      onChange={(e) => setModelQuery(e.target.value)}
                      placeholder="Filter models..."
                      aria-label="Filter models"
                      className="min-h-[44px] sm:min-h-0 sm:h-9 w-full border border-mathua-border bg-mathua-surface px-2.5 font-mono text-sm sm:text-[11px] text-mathua-primary focus:border-mathua-blue focus:outline-none"
                    />
                  )}
                  {filteredModels.length > 0 ? (
                    <div className="max-h-40 divide-y divide-mathua-border overflow-y-auto border border-mathua-border bg-mathua-surface">
                      {filteredModels.map((m) => {
                        const isCurrent = m.model_id === activeSelection.model
                        return (
                          <button
                            key={m.model_id}
                            type="button"
                            disabled={savingRoute}
                            onClick={() => void handleSelectForTask(activeConn, m.model_id)}
                            className={`flex w-full items-center justify-between gap-2 px-2.5 py-2 text-left font-mono text-[11px] transition-colors ${
                              isCurrent
                                ? 'bg-mathua-blue-faint text-mathua-blue'
                                : 'text-mathua-primary hover:bg-mathua-surface-elevated'
                            }`}
                          >
                            <span className="truncate">{m.model_id}</span>
                            {isCurrent && <Check size={12} isAnimated={false} className="shrink-0" />}
                          </button>
                        )
                      })}
                    </div>
                  ) : (
                    <div className="border border-mathua-border bg-mathua-surface px-2.5 py-2 font-mono text-[11px] text-mathua-muted">
                      {activeSelection.model || 'Default model'}
                    </div>
                  )}
                </div>

                {error && <div className="text-[11px] text-mathua-red">{error}</div>}
              </div>

              {/* Footer */}
              <div className="flex shrink-0 items-center justify-between gap-2 border-t border-mathua-border bg-mathua-surface px-3 py-2.5">
                <button
                  type="button"
                  onClick={() => {
                    setPopoverOpen(false)
                    setDrawerOpen(true)
                  }}
                  className="inline-flex items-center gap-1 font-mono text-xs text-mathua-blue hover:underline"
                >
                  <Plus size={13} isAnimated={false} />
                  <span>Add provider</span>
                </button>
                <Link
                  href="/settings?tab=connections"
                  onClick={() => setPopoverOpen(false)}
                  className="inline-flex items-center gap-1 font-mono text-xs text-mathua-muted hover:text-mathua-primary"
                >
                  <Settings size={13} isAnimated={false} />
                  <span>Manage all</span>
                </Link>
              </div>
            </>
          )

          const modalNode = (
            <div
              className="fixed inset-0 z-[100] flex items-end justify-center bg-black/50 sm:items-start sm:justify-end sm:p-4 sm:pt-16"
              onClick={(e) => {
                if (e.target === e.currentTarget) setPopoverOpen(false)
              }}
            >
              <div
                ref={panelRef}
                role="dialog"
                aria-modal="true"
                aria-label="Switch AI model"
                className="flex w-full max-h-[82dvh] flex-col border-t border-mathua-border bg-mathua-bg text-left shadow-2xl pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:pb-0 sm:w-80 sm:max-h-[75dvh] sm:border"
              >
                {panelBody}
              </div>
            </div>
          )

          return typeof document !== 'undefined' ? createPortal(modalNode, document.body) : modalNode
        })()}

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
