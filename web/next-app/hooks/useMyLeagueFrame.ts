'use client'

import { useEffect, useState } from 'react'
import { getMyLeague, type MyLeague } from '../lib/api'
import type { UserInfo } from '../lib/auth'

export interface LeagueFrameState {
  tier: string | null
  xp: number | null
}

type CacheEntry = {
  tier: string | null
  xp: number | null
  fetchedAt: number
}

const CACHE_TTL_MS = 60_000
const cache = new Map<string, CacheEntry>()
const inflight = new Map<string, Promise<CacheEntry>>()

function initialFromUser(user: UserInfo | null): LeagueFrameState {
  const tier = user?.league_tier || null
  const xp = typeof user?.xp_total === 'number' ? user.xp_total : null
  if (tier && xp && xp > 0) {
    return { tier, xp }
  }
  if (user?.student_id) {
    const hit = cache.get(user.student_id)
    if (hit && Date.now() - hit.fetchedAt < CACHE_TTL_MS) {
      return { tier: hit.tier, xp: hit.xp }
    }
  }
  return { tier, xp }
}

function loadLeagueFrame(studentId: string, fallbackXp: number | null): Promise<CacheEntry> {
  const hit = cache.get(studentId)
  if (hit && Date.now() - hit.fetchedAt < CACHE_TTL_MS) {
    return Promise.resolve(hit)
  }
  const existing = inflight.get(studentId)
  if (existing) return existing

  const promise = Promise.resolve()
    .then(() => (typeof getMyLeague === 'function' ? getMyLeague() : null))
    .then((league: MyLeague | null | undefined): CacheEntry => {
      const tier = league?.tier || null
      const weeklyXp = typeof league?.me?.xp === 'number' ? league.me.xp : 0
      const resolvedXp = Math.max(fallbackXp ?? 0, weeklyXp)
      // A seated tier above Bronze proves prior earned XP even if the current week
      // just rolled over and mathua_user in localStorage pre-dates xp_total.
      const effectiveXp =
        resolvedXp > 0
          ? resolvedXp
          : tier && tier !== 'bronze'
            ? 1
            : null
      const entry: CacheEntry = { tier, xp: effectiveXp, fetchedAt: Date.now() }
      cache.set(studentId, entry)
      return entry
    })
    .catch((): CacheEntry => ({ tier: null, xp: fallbackXp, fetchedAt: 0 }))
    .finally(() => {
      inflight.delete(studentId)
    })

  inflight.set(studentId, promise)
  return promise
}

export function resetMyLeagueFrameCache(): void {
  cache.clear()
  inflight.clear()
}

// Shared league frame state for the signed-in learner across Header, AppShell,
// BottomTabs, Profile and Settings. Deduplicates /api/leagues so mounting
// multiple chrome surfaces on one page makes at most one request per minute.
export function useMyLeagueFrame(loggedIn: boolean, user: UserInfo | null): LeagueFrameState {
  const [state, setState] = useState<LeagueFrameState>(() =>
    loggedIn ? initialFromUser(user) : { tier: null, xp: null },
  )

  useEffect(() => {
    if (!loggedIn || !user?.student_id) {
      setState({ tier: null, xp: null })
      return
    }
    const immediate = initialFromUser(user)
    setState(immediate)

    let live = true
    const fallbackXp = typeof user.xp_total === 'number' ? user.xp_total : null
    void loadLeagueFrame(user.student_id, fallbackXp).then((entry) => {
      if (!live) return
      if (entry.tier) {
        setState({
          tier: entry.tier,
          xp: Math.max(entry.xp ?? 0, immediate.xp ?? 0) || null,
        })
      }
    })
    return () => {
      live = false
    }
  }, [loggedIn, user])

  return state
}
