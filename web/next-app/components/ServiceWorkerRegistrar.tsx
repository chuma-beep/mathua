'use client'

import { useEffect } from 'react'

const RELOAD_COOLDOWN_MS = 30_000
const RELOAD_STORAGE_KEY = 'mathua_chunk_reload_at'

function isStaleStaticAssetError(target: EventTarget | null): boolean {
  if (!target || typeof window === 'undefined') return false
  let rawUrl = ''
  if (typeof HTMLLinkElement !== 'undefined' && target instanceof HTMLLinkElement) {
    if (target.rel !== 'stylesheet') return false
    rawUrl = target.href
  } else if (typeof HTMLScriptElement !== 'undefined' && target instanceof HTMLScriptElement) {
    rawUrl = target.src
  } else {
    return false
  }
  if (!rawUrl) return false
  try {
    const parsed = new URL(rawUrl, window.location.href)
    return parsed.origin === window.location.origin && parsed.pathname.startsWith('/_next/static/')
  } catch {
    return false
  }
}

export function recoverFromStaleChunkError(reload: () => void = () => window.location.reload()): boolean {
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return false
  const now = Date.now()
  try {
    const last = Number(sessionStorage.getItem(RELOAD_STORAGE_KEY) || '0')
    if (Number.isFinite(last) && last > 0 && now - last < RELOAD_COOLDOWN_MS) {
      return false
    }
    sessionStorage.setItem(RELOAD_STORAGE_KEY, String(now))
  } catch {
    // Private browsing or disabled storage: skip reload to avoid an unbounded loop.
    return false
  }
  reload()
  return true
}

export default function ServiceWorkerRegistrar() {
  useEffect(() => {
    if (process.env.NODE_ENV !== 'production') return

    const onAssetError = (event: Event) => {
      if (!isStaleStaticAssetError(event.target)) return
      recoverFromStaleChunkError()
    }
    window.addEventListener('error', onAssetError, true)

    if (!('serviceWorker' in navigator)) {
      return () => {
        window.removeEventListener('error', onAssetError, true)
      }
    }

    let registration: ServiceWorkerRegistration | null = null
    const register = () => {
      navigator.serviceWorker
        .register('/sw.js', { updateViaCache: 'none' })
        .then(reg => {
          registration = reg
        })
        .catch(() => {})
    }
    const onVisibilityChange = () => {
      if (document.visibilityState === 'visible') {
        registration?.update().catch(() => {})
      }
    }
    document.addEventListener('visibilitychange', onVisibilityChange)

    if (document.readyState === 'complete') {
      register()
    } else {
      window.addEventListener('load', register, { once: true })
    }

    return () => {
      window.removeEventListener('error', onAssetError, true)
      document.removeEventListener('visibilitychange', onVisibilityChange)
      window.removeEventListener('load', register)
    }
  }, [])

  return null
}
