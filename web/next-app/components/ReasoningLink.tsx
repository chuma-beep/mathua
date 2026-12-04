'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { getReasoningIndex } from '../lib/api'

// One shared index fetch for the whole page: the counts never change during a
// session, and every concept link on a page would otherwise ask again.
let indexPromise: Promise<Record<string, number>> | null = null

function loadCounts(): Promise<Record<string, number>> {
  if (!indexPromise) {
    indexPromise = getReasoningIndex()
      .then((res) => res.by_concept)
      .catch(() => {
        // A transient failure must not disable every link for the session.
        indexPromise = null
        return {}
      })
  }
  return indexPromise
}

// ReasoningLink appears only when the concept has drills, so a subject without
// exercises never shows a link to an empty page.
export default function ReasoningLink({
  conceptId,
  className = '',
}: {
  conceptId: string
  className?: string
}) {
  const [count, setCount] = useState(0)

  useEffect(() => {
    let live = true
    loadCounts().then((counts) => {
      if (live) setCount(counts[conceptId] ?? 0)
    })
    return () => {
      live = false
    }
  }, [conceptId])

  if (count === 0) return null

  return (
    <Link
      href={`/reasoning?concept=${encodeURIComponent(conceptId)}`}
      className={`inline-flex min-h-[44px] items-center font-mono text-[11px] text-mathua-blue underline ${className}`}
    >
      Practice reasoning ({count})
    </Link>
  )
}
