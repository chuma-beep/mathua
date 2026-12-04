'use client'

import type { CourseOrigin } from '../../lib/api'

const ORIGIN_LABELS: Record<CourseOrigin, string> = {
  outline: 'Read from outline',
  schedule: 'Read from schedule',
  mentions: 'Found in text',
  empty: 'Nothing found',
}

export function originLabel(origin?: CourseOrigin): string | null {
  if (!origin) return null
  return ORIGIN_LABELS[origin] ?? null
}

export default function OriginBadge({ origin }: { origin?: CourseOrigin }) {
  const label = originLabel(origin)
  if (!label) return null
  return (
    <span
      data-testid="course-origin-badge"
      className="border border-mathua-border px-2 py-1 font-mono text-[10px] tracking-wide text-mathua-muted"
    >
      {label}
    </span>
  )
}
