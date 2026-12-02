import { afterEach } from 'vitest'
import { cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'

class MemoryStorage {
  private map = new Map<string, string>()
  getItem(k: string) {
    return this.map.has(k) ? this.map.get(k)! : null
  }
  setItem(k: string, v: string) {
    this.map.set(k, String(v))
  }
  removeItem(k: string) {
    this.map.delete(k)
  }
  clear() {
    this.map.clear()
  }
  key(i: number) {
    return Array.from(this.map.keys())[i] ?? null
  }
  get length() {
    return this.map.size
  }
}

if (typeof globalThis.localStorage === 'undefined') {
  const store = new MemoryStorage()
  Object.defineProperty(globalThis, 'localStorage', { value: store, configurable: true })
  Object.defineProperty(globalThis, 'sessionStorage', { value: new MemoryStorage(), configurable: true })
}

// jsdom has no matchMedia, stub for components using media queries (sidebar, etc.)
if (typeof window !== 'undefined' && typeof window.matchMedia !== 'function') {
  Object.defineProperty(window, 'matchMedia', {
    value: (query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    }),
    configurable: true,
  })
}

// jsdom has no ResizeObserver. React Flow mounts one when the Course Mapper
// graph renders, and without this the page tests crash after commit.
if (typeof globalThis.ResizeObserver === 'undefined') {
  class NoopResizeObserver {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
  Object.defineProperty(globalThis, 'ResizeObserver', {
    value: NoopResizeObserver,
    configurable: true,
  })
}

// React Flow measures transforms with DOMMatrixReadOnly, which jsdom omits.
if (typeof globalThis.DOMMatrixReadOnly === 'undefined') {
  class NoopDOMMatrixReadOnly {
    m22 = 1
    constructor(_transform?: string) {}
  }
  Object.defineProperty(globalThis, 'DOMMatrixReadOnly', {
    value: NoopDOMMatrixReadOnly,
    configurable: true,
  })
}

// jsdom has no IntersectionObserver, the landing's reveal-on-scroll sections and
// the CountUp component both need one. A no-op that reports intersecting keeps
// the content rendered rather than invisible, which is what a test wants.
if (typeof globalThis.IntersectionObserver === 'undefined') {
  class NoopIntersectionObserver {
    readonly root = null
    readonly rootMargin = ''
    readonly thresholds: readonly number[] = []
    observe() {}
    unobserve() {}
    disconnect() {}
    takeRecords(): IntersectionObserverEntry[] {
      return []
    }
  }
  Object.defineProperty(globalThis, 'IntersectionObserver', {
    value: NoopIntersectionObserver,
    configurable: true,
  })
}

// The header reads the public star count through this site's API. Tests must
// not reach the network, so answer that one path locally and leave every other
// fetch alone. A suite that wants a different count replaces `fetch` itself.
const nativeFetch = globalThis.fetch
globalThis.fetch = ((input: RequestInfo | URL, init?: RequestInit) => {
  const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
  if (url.endsWith('/api/github-stars')) {
    return Promise.resolve({
      ok: true,
      json: async () => ({ count: 0 }),
    } as unknown as Response)
  }
  return nativeFetch(input, init)
}) as typeof fetch

afterEach(() => {
  cleanup()
})
