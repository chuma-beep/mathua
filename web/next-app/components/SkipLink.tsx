'use client'

import { useCallback } from 'react'

// The first focusable control on every page. It is an anchor, so it works
// without JavaScript; the click handler adds the programmatic focus that makes
// the target usable immediately, because a <main> is not focusable by default.
// One component here covers all 34 page mains instead of adding an id to each.
export default function SkipLink() {
  const focusMain = useCallback((event: React.MouseEvent<HTMLAnchorElement>) => {
    if (typeof document === 'undefined') return
    const main = document.querySelector('main')
    if (!main) return
    event.preventDefault()
    main.setAttribute('tabindex', '-1')
    main.focus({ preventScroll: false })
    main.scrollIntoView({ block: 'start' })
    window.history.replaceState(null, '', '#main-content')
  }, [])

  return (
    <a
      href="#main-content"
      onClick={focusMain}
      className="sr-only focus:not-sr-only focus:fixed focus:left-2 focus:top-2 focus:z-[100] focus:border focus:border-mathua-blue focus:bg-mathua-surface focus:px-3 focus:py-2 focus:font-mono focus:text-xs focus:text-mathua-blue focus:outline-none"
    >
      Skip to main content
    </a>
  )
}
