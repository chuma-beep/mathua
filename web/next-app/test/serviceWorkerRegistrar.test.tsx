import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { recoverFromStaleChunkError } from '../components/ServiceWorkerRegistrar'

describe('recoverFromStaleChunkError', () => {
  beforeEach(() => {
    sessionStorage.clear()
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-16T12:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('reloads once on a stale static asset error and enforces a 30-second cooldown', () => {
    const reload = vi.fn()

    expect(recoverFromStaleChunkError(reload)).toBe(true)
    expect(reload).toHaveBeenCalledTimes(1)

    // A second failure within 30 seconds must not trigger a reload loop.
    vi.advanceTimersByTime(10_000)
    expect(recoverFromStaleChunkError(reload)).toBe(false)
    expect(reload).toHaveBeenCalledTimes(1)

    // After the cooldown expires, recovery is allowed again.
    vi.advanceTimersByTime(25_000)
    expect(recoverFromStaleChunkError(reload)).toBe(true)
    expect(reload).toHaveBeenCalledTimes(2)
  })

  it('does not reload while offline', () => {
    const reload = vi.fn()
    vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)

    expect(recoverFromStaleChunkError(reload)).toBe(false)
    expect(reload).not.toHaveBeenCalled()
  })
})
