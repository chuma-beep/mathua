'use client'

import type { CourseEmptyReason } from '../../lib/api'

interface EmptyMapProps {
  emptyReason?: CourseEmptyReason
  needsOcr?: boolean
  busy?: boolean
  onAddTopics: () => void
  onDiscard: () => void
}

export default function EmptyMap({
  emptyReason,
  needsOcr,
  busy,
  onAddTopics,
  onDiscard,
}: EmptyMapProps) {
  const isNoText = emptyReason === 'no_text' || needsOcr === true
  const primaryLine = isNoText
    ? 'This document has no readable text. It may be a scan or a photograph.'
    : 'No course topics or corpus concepts were found.'

  return (
    <div
      data-testid="course-empty-map"
      className="mt-4 border border-mathua-border bg-mathua-surface p-4"
      role="status"
    >
      <p className="text-sm text-mathua-primary">{primaryLine}</p>
      <p className="mt-1 text-sm text-mathua-muted">
        Do you want to map it anyway and add topics yourself?
      </p>
      <div className="mt-4 flex flex-wrap gap-2">
        <button
          type="button"
          onClick={onAddTopics}
          disabled={busy}
          className="min-h-[44px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue disabled:opacity-50"
        >
          Add topics
        </button>
        <button
          type="button"
          onClick={onDiscard}
          disabled={busy}
          className="min-h-[44px] border border-mathua-border px-4 font-mono text-xs text-mathua-muted hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
        >
          Discard
        </button>
      </div>
    </div>
  )
}
