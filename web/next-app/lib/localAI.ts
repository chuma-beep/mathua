import type { AIConnectionTestResult, AIDiscoveryResult, AIModelMetadata } from './api'

/**
 * Browser-direct local AI connector for Ollama, LM Studio, vLLM, SGLang and
 * other user-controlled local endpoints. Requests go directly from the
 * learner's browser to localhost so cloud backends never attempt to dial
 * private networks.
 */

export function isLoopbackEndpoint(rawUrl: string): boolean {
  try {
    const u = new URL(rawUrl.trim())
    const host = u.hostname.toLowerCase()
    return (
      (u.protocol === 'http:' || u.protocol === 'https:') &&
      (host === 'localhost' || host === '127.0.0.1' || host === '::1' || host === '[::1]')
    )
  } catch {
    return false
  }
}

function normalizeBase(rawUrl: string): string {
  return rawUrl.trim().replace(/\/+$/, '')
}

export async function testLocalAIConnection(
  baseURL: string,
  apiKey?: string,
): Promise<AIConnectionTestResult> {
  const clean = normalizeBase(baseURL)
  if (!clean) {
    return { ok: false, error: 'Enter a local endpoint URL first.' }
  }
  const headers: Record<string, string> = {}
  if (apiKey?.trim()) {
    headers.Authorization = `Bearer ${apiKey.trim()}`
  }
  const started = Date.now()
  try {
    const res = await fetch(`${clean}/models`, {
      method: 'GET',
      headers,
      signal: AbortSignal.timeout(8000),
    })
    const latency = Date.now() - started
    if (!res.ok) {
      return {
        ok: false,
        latency_ms: latency,
        error: `Endpoint returned HTTP ${res.status}. Check CORS settings on your local runtime.`,
      }
    }
    const payload = (await res.json().catch(() => ({}))) as { data?: unknown[]; models?: unknown[] }
    const count = Array.isArray(payload.data)
      ? payload.data.length
      : Array.isArray(payload.models)
        ? payload.models.length
        : 0
    return {
      ok: true,
      latency_ms: latency,
      model_count: count,
      message:
        count > 0
          ? `Connected directly from your browser (${count} local models detected).`
          : 'Connected directly from your browser.',
    }
  } catch (err) {
    return {
      ok: false,
      error:
        err instanceof Error
          ? `Could not reach ${clean} from your browser (${err.message}). Make sure the runtime is running and CORS allows this origin.`
          : `Could not reach ${clean} from your browser.`,
    }
  }
}

export async function discoverLocalAIModels(
  providerId: string,
  baseURL: string,
  apiKey?: string,
): Promise<AIDiscoveryResult> {
  const clean = normalizeBase(baseURL)
  const verifiedAt = new Date().toISOString().slice(0, 10)
  const headers: Record<string, string> = {}
  if (apiKey?.trim()) {
    headers.Authorization = `Bearer ${apiKey.trim()}`
  }
  try {
    const res = await fetch(`${clean}/models`, {
      method: 'GET',
      headers,
      signal: AbortSignal.timeout(8000),
    })
    if (!res.ok) {
      return {
        provider_id: providerId,
        source: 'browser_local_error',
        verified_at: verifiedAt,
        models: [],
        error: `Local endpoint returned HTTP ${res.status}`,
      }
    }
    const payload = (await res.json()) as {
      data?: Array<{ id?: string; name?: string }>
      models?: Array<{ id?: string; name?: string }>
    }
    const rawList = Array.isArray(payload.data)
      ? payload.data
      : Array.isArray(payload.models)
        ? payload.models
        : []
    const models: AIModelMetadata[] = rawList
      .map((item): AIModelMetadata | null => {
        const id = (item.id || item.name || '').trim()
        if (!id) return null
        return {
          provider: providerId,
          model_id: id,
          display_name: item.name?.trim() || id,
          context_window: 0,
          max_output_tokens: 0,
          input_modalities: ['text'],
          output_modalities: ['text'],
          supports_tools: true,
          supports_structured_output: true,
          supports_streaming: true,
          supports_reasoning: false,
          supports_vision: false,
          supports_files: false,
          availability_status: 'active',
          verified_at: verifiedAt,
          source: 'live_discovery',
        }
      })
      .filter((m): m is AIModelMetadata => m !== null)

    return {
      provider_id: providerId,
      source: 'live_discovery',
      verified_at: verifiedAt,
      models,
    }
  } catch (err) {
    return {
      provider_id: providerId,
      source: 'browser_local_error',
      verified_at: verifiedAt,
      models: [],
      error: err instanceof Error ? err.message : 'Could not discover local models',
    }
  }
}

export async function completeLocalAIChat(
  baseURL: string,
  model: string,
  messages: Array<{ role: 'system' | 'user' | 'assistant'; content: string }>,
  opts?: { apiKey?: string; temperature?: number; maxTokens?: number },
): Promise<{ text: string; model: string }> {
  const clean = normalizeBase(baseURL)
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (opts?.apiKey?.trim()) {
    headers.Authorization = `Bearer ${opts.apiKey.trim()}`
  }
  const res = await fetch(`${clean}/chat/completions`, {
    method: 'POST',
    headers,
    body: JSON.stringify({
      model,
      messages,
      temperature: opts?.temperature ?? 0.4,
      max_tokens: opts?.maxTokens ?? 700,
    }),
  })
  if (!res.ok) {
    throw new Error(`Local model request failed (${res.status})`)
  }
  const data = (await res.json()) as {
    model?: string
    choices?: Array<{ message?: { content?: string } }>
  }
  const text = data.choices?.[0]?.message?.content?.trim() || ''
  return { text, model: data.model || model }
}
