import { describe, it, expect } from 'vitest'
import { desktopLinks, overflowLinks, TAB_HREFS, LEARN_LINKS } from '../lib/nav'

// These assertions are about a product decision, not a rendering detail: Learn is the only
// surface that asks a question, grades it and explains it, and nothing may offer the learner a
// second way to approach the same mathematics.
//
// The one that used to fail here is the reference library. `/study` was a peer of Learn in
// every navigation surface, which made reading look like an alternative to being taught and
// reading is not evidence, so a learner who found it had found a way around the only thing that
// counts. It is closed; its material lives inside `/learn` as a reference panel.
describe('navigation order', () => {
  const order = (links: { href: string }[]) => links.map(l => l.href)

  it('offers Learn to a guest, who can answer questions', () => {
    // Learn was previously logged-in-only, which meant a signed-out visitor
    // had no route to anything they could actually do.
    expect(desktopLinks(false).map(l => l.href)).toContain('/learn')
    expect(order(desktopLinks(false))).toEqual(['/learn', '/graph', '/domains', '/leaderboard', '/glossary', '/upgrade', '/contact', '/login'])
  })

  it('leads every surface with Learn', () => {
    expect(desktopLinks(true)[0].href).toBe('/learn')
    expect(desktopLinks(false)[0].href).toBe('/learn')
  })

  it('offers the Reasoning Lab to a signed-in learner', () => {
    expect(desktopLinks(true).map(l => l.href)).toContain('/reasoning')
    expect(desktopLinks(false).map(l => l.href)).not.toContain('/reasoning')
    expect(TAB_HREFS.has('/reasoning')).toBe(false)
  })

  it('offers Courses only to a signed-in learner', () => {
    expect(desktopLinks(true).map(l => l.href)).toContain('/course-mapper')
    expect(desktopLinks(false).map(l => l.href)).not.toContain('/course-mapper')
  })

  it('shows Review beside Learn for a signed-in learner', () => {
    // Review grades, awards XP and reschedules memory: it is a Learn sub-mode
    // and had no navigation entry at all, reachable only from Profile.
    const links = desktopLinks(true).map(l => l.href)
    const learn = links.indexOf('/learn')
    const review = links.indexOf('/review')
    expect(review).toBeGreaterThan(learn)
  })

  it('hides Review from a guest, whose review request would 401', () => {
    expect(desktopLinks(false).map(l => l.href)).not.toContain('/review')
  })

  it('keeps the bottom tab bar at five so Review reaches the compass', () => {
    expect(TAB_HREFS.size).toBe(5)
    expect(TAB_HREFS.has('/review')).toBe(false)
    // …and therefore does show up in the mobile overflow.
    expect(overflowLinks(true).map(l => l.href)).toContain('/review')
  })

  it('never repeats a destination in the compass overflow', () => {
    for (const loggedIn of [true, false]) {
      const shown = overflowLinks(loggedIn)
      expect(new Set(shown.map(l => l.href)).size).toBe(shown.length)
      for (const link of shown) {
        expect(TAB_HREFS.has(link.href)).toBe(false)
      }
    }
  })

  it('gives every link a label', () => {
    for (const loggedIn of [true, false]) {
      for (const link of desktopLinks(loggedIn)) {
        expect(link.label.length).toBeGreaterThan(0)
      }
    }
  })

  it('keeps the orientation surfaces in the tab bar, since Learn has no browse', () => {
    // Domains took the slot Study held here. It is the honest replacement: it orients a learner
    // across the curriculum and links every row onward into /learn, where it is orientation
    // rather than a second curriculum.
    expect(TAB_HREFS.has('/domains')).toBe(true)
    expect(TAB_HREFS.has('/learn')).toBe(true)
  })

  it('exposes Learn as its own group for callers that want just it', () => {
    expect(LEARN_LINKS.map(l => l.href)).toEqual(['/learn'])
  })
})

// The admin console is not in the compass. It reaches staff only through the profile photo
// menu, so a learner, a guest and a staff account all get the same compass destinations.
describe('the compass does not carry the Admin entry', () => {
  it('omits /admin for every caller', () => {
    for (const loggedIn of [true, false]) {
      expect(overflowLinks(loggedIn).map(l => l.href)).not.toContain('/admin')
    }
  })

  it('does not reserve a bottom tab for it', () => {
    expect(TAB_HREFS.has('/admin')).toBe(false)
  })
})

// The mathematical glossary is a standalone reference: it grades nothing, tracks nothing
// and gates nothing, so it sits with the orientation surfaces (header + compass overflow)
// rather than beside Learn and it is not a bottom tab, so the tab bar stays at five.
describe('the glossary is an orientation surface', () => {
  it('appears in the desktop header for guests and learners', () => {
    expect(desktopLinks(false).map(l => l.href)).toContain('/glossary')
    expect(desktopLinks(true).map(l => l.href)).toContain('/glossary')
  })

  it('reaches mobile through the compass overflow, not the tab bar', () => {
    expect(TAB_HREFS.has('/glossary')).toBe(false)
    expect(overflowLinks(false).map(l => l.href)).toContain('/glossary')
    expect(overflowLinks(true).map(l => l.href)).toContain('/glossary')
  })
})

describe('Mathua Plus is reachable across public and mobile navigation', () => {
  it('appears in the desktop header and compass overflow while keeping five bottom tabs', () => {
    expect(TAB_HREFS.size).toBe(5)
    expect(TAB_HREFS.has('/upgrade')).toBe(false)
    expect(desktopLinks(false).map(l => l.href)).toContain('/upgrade')
    expect(desktopLinks(true).map(l => l.href)).toContain('/upgrade')
    expect(overflowLinks(false).map(l => l.href)).toContain('/upgrade')
    expect(overflowLinks(true).map(l => l.href)).toContain('/upgrade')
  })
})

// The decision, asserted on every function that builds a navigation surface. It is separated
// from the ordering tests above because a revert here is invisible in a snapshot and obvious in
// this list: the route still works, it just starts being linked again.
describe('the closed reference library stays closed', () => {
  it('is in no navigation surface at all', () => {
    for (const loggedIn of [true, false]) {
      expect(desktopLinks(loggedIn).map(l => l.href)).not.toContain('/study')
      expect(overflowLinks(loggedIn).map(l => l.href)).not.toContain('/study')
    }
    expect(TAB_HREFS.has('/study')).toBe(false)
    expect(LEARN_LINKS.map(l => l.href)).not.toContain('/study')
  })

  it('is labelled nowhere', () => {
    // Catches a link that was retargeted to /learn but kept its old wording, which is the
    // half-finished version of this change: the route is unused, the invitation is not.
    for (const loggedIn of [true, false]) {
      for (const link of desktopLinks(loggedIn)) {
        expect(link.label).not.toMatch(/study/i)
      }
    }
  })
})