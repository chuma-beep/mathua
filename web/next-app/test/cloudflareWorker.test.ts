import { afterEach, describe, expect, it, vi } from 'vitest'
import worker from '../cloudflare/worker.js'

describe('Cloudflare Worker MCP and OAuth discovery routing', () => {
  const originalFetch = globalThis.fetch

  afterEach(() => {
    globalThis.fetch = originalFetch
    vi.restoreAllMocks()
  })

  it('proxies /api/mcp and OAuth well-known metadata paths to mathua.fly.dev', async () => {
    const fetchSpy = vi.fn(async (url: string) => new Response(JSON.stringify({ proxied: url }), { status: 200 }))
    globalThis.fetch = fetchSpy as unknown as typeof fetch
    const assetsFetch = vi.fn(async () => new Response('static', { status: 200 }))
    const env = { EDGE_SECRET: 'edge-test-secret', ASSETS: { fetch: assetsFetch } }

    const paths = [
      '/api/mcp',
      '/.well-known/oauth-protected-resource',
      '/.well-known/oauth-protected-resource/api/mcp',
      '/.well-known/oauth-authorization-server',
      '/.well-known/oauth-authorization-server/api/mcp',
      '/.well-known/openid-configuration',
    ]
    for (const p of paths) {
      const req = new Request(`https://mathua.com${p}`, { method: 'GET' })
      const res = await worker.fetch(req, env)
      expect(res.status).toBe(200)
      expect(fetchSpy).toHaveBeenCalledWith(
        `https://mathua.fly.dev${p}`,
        expect.objectContaining({ method: 'GET' }),
      )
    }
    expect(assetsFetch).not.toHaveBeenCalled()
  })

  it('serves /settings/mcp-authorize from static assets instead of proxying to origin', async () => {
    const fetchSpy = vi.fn()
    globalThis.fetch = fetchSpy as unknown as typeof fetch
    const assetsFetch = vi.fn(async () => new Response('<html>consent</html>', { status: 200 }))
    const env = { EDGE_SECRET: 'edge-test-secret', ASSETS: { fetch: assetsFetch } }

    const req = new Request('https://mathua.com/settings/mcp-authorize?client_id=mth_cli_1', { method: 'GET' })
    const res = await worker.fetch(req, env)
    expect(res.status).toBe(200)
    expect(assetsFetch).toHaveBeenCalledTimes(1)
    expect(fetchSpy).not.toHaveBeenCalled()
  })
})
