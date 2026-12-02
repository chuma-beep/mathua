'use client'

import { useEffect, useState } from 'react'

// Which section is currently in view, for a table of contents to highlight.
//
// Lifted out of app/how-it-works/page.tsx, which had this inline and was the only page with a
// table of contents. The docs pages need the same behaviour, and a second copy would drift.
//
// A heading counts as active once it has passed the top of the reading area. The table of
// contents scrolls a clicked heading to 104px, so it lands inside that area and the highlight
// moves immediately; scrolling does the same check on every frame. The previous version used an
// IntersectionObserver with a ten-percent band, and a heading parked above the band was never
// reported as intersecting, so the highlight stayed on whichever section it started on.
const ACTIVE_OFFSET = 120

export function useActiveHeading(ids: string[]): string {
  const [active, setActive] = useState(ids[0] ?? '')
  const key = ids.join('|')

  useEffect(() => {
    const list = key ? key.split('|') : []
    if (list.length === 0) return

    let frame = 0

    const update = () => {
      frame = 0
      let current = list[0]
      for (const id of list) {
        const el = document.getElementById(id)
        if (el && el.getBoundingClientRect().top <= ACTIVE_OFFSET) current = id
      }
      // A short final section can sit below the offset even when the page is scrolled to the
      // end; the reader is looking at it, so highlight it.
      // Only once the page has actually moved. At scrollY 0 a document shorter
      // than the viewport satisfies the height test, which highlighted the last
      // heading on mount.
      const atBottom =
        window.scrollY > 0 &&
        window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2
      if (atBottom) current = list[list.length - 1]
      setActive(current)
    }

    const schedule = () => {
      if (frame) return
      frame = requestAnimationFrame(update)
    }

    update()
    window.addEventListener('scroll', schedule, { passive: true })
    window.addEventListener('resize', schedule)
    return () => {
      if (frame) cancelAnimationFrame(frame)
      window.removeEventListener('scroll', schedule)
      window.removeEventListener('resize', schedule)
    }
  }, [key])

  return active
}
