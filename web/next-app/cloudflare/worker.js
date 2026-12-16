/**
 * Mathua's Cloudflare Worker.
 *
 * The static export is served from Workers static assets. Everything under
 * /api is proxied to the Fly origin, which keeps the database, the Go server
 * and the in-memory diagnostic and quiz sessions where they already run.
 *
 * The proxy adds X-Mathua-Edge-Secret. The origin refuses /api requests
 * without it once MATHUA_EDGE_SECRET is configured, so a direct request to
 * mathua.fly.dev cannot choose its own rate-limit bucket by forging
 * CF-Connecting-IP.
 */
const ORIGIN = 'https://mathua.fly.dev'
const APEX = 'mathua.com'
const EDGE_SECRET_HEADER = 'X-Mathua-Edge-Secret'
const COUNTRY_HEADER = 'X-Mathua-Country'

function isAPI(pathname) {
  return (
    pathname === '/api' ||
    pathname.startsWith('/api/') ||
    pathname.startsWith('/.well-known/oauth-') ||
    pathname === '/.well-known/openid-configuration'
  )
}

async function proxyAPI(request, env) {
  const target = new URL(request.url)
  target.protocol = 'https:'
  target.hostname = 'mathua.fly.dev'

  const headers = new Headers(request.headers)
  headers.set(EDGE_SECRET_HEADER, env.EDGE_SECRET)
  // The country is resolved by Cloudflare from the connection. Delete any
  // inbound copy first: a caller that sets this header must not be able to
  // choose the country the admin map records. An unknown country (XX) is not
  // forwarded at all, so the origin never stores a placeholder as a place.
  headers.delete(COUNTRY_HEADER)
  const country = request.cf && request.cf.country
  if (country && country !== 'XX' && country !== 'T1') {
    headers.set(COUNTRY_HEADER, String(country).toUpperCase())
  }
  // Fly's edge overwrites Fly-Client-IP with the Worker's address. The Go
  // server reads CF-Connecting-IP instead, which Cloudflare sets for the real
  // client and which the guard makes safe to trust.
  headers.delete('Fly-Client-IP')

  const init = {
    method: request.method,
    headers,
    redirect: 'manual',
  }
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    init.body = request.body
  }

  try {
    return await fetch(target.toString(), init)
  } catch {
    return new Response(JSON.stringify({ error: 'origin unavailable' }), {
      status: 502,
      headers: { 'Content-Type': 'application/json' },
    })
  }
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url)

    if (url.hostname === `www.${APEX}`) {
      url.hostname = APEX
      return Response.redirect(url.toString(), 301)
    }

    if (isAPI(url.pathname)) {
      return proxyAPI(request, env)
    }

    const response = await env.ASSETS.fetch(request)
    // public/_headers marks /_next/static/* as immutable for 1 year. Static asset
    // hosting also applies _headers to 404 responses, so a suspended tab asking for
    // a chunk from a prior deploy would otherwise cache a 404 HTML page for a year
    // and render without CSS or JS on iOS Chrome and Safari. Never cache error
    // responses for static assets.
    if (response.status >= 400) {
      const headers = new Headers(response.headers)
      headers.set('Cache-Control', 'no-store')
      return new Response(response.body, {
        status: response.status,
        statusText: response.statusText,
        headers,
      })
    }
    return response
  },
}
