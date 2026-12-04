import { concepts } from '../lib/conceptData'
import { LESSON_ATTRIBUTION } from '../lib/lessonAttribution'

/**
 * One compact credit line for the textbook a lesson comes from.
 *
 * The long ORCCA sentence used to open the lesson prose and then appear again
 * here. It now appears once, in the site footer, which every page renders, and
 * the lesson carries the same short line as every other source. ORCCA's licence
 * fixes that sentence; the other licences leave the manner of attribution open.
 */
const ORCCA = { source: 'ORCCA', url: 'https://pcc.edu/orcca', license: 'CC BY 4.0' }

export default function LessonCredits({
  conceptId,
  className = '',
}: {
  conceptId: string
  className?: string
}) {
  const table = LESSON_ATTRIBUTION[conceptId]
  const orcca = concepts.find((c) => c.id === conceptId)?.lesson_credit === 'orcca'
  const credit = table ?? (orcca ? ORCCA : null)
  if (!credit) return null
  return (
    <p className={`mt-3 font-mono text-[11px] leading-relaxed text-mathua-muted ${className}`}>
      Source:{' '}
      <a href={credit.url} className="text-mathua-blue hover:underline">
        {credit.source}
      </a>{' '}
      ({credit.license})
    </p>
  )
}
