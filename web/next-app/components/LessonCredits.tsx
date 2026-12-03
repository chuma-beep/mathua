import { concepts } from '../lib/conceptData'
import { LESSON_ATTRIBUTION } from '../lib/lessonAttribution'

/**
 * The credit for a third-party lesson, rendered once under the lesson.
 *
 * ORCCA asks a redistributor to reproduce one fixed sentence in every page view,
 * so that source keeps its sentence. The other sources require attribution but
 * leave the manner open, so they get one compact line naming the source, its
 * licence and a link. The sentence and the line are the same fact, and rendering
 * either twice, once in the footer and once at the top of the prose, is what the
 * reader used to see.
 */
export default function LessonCredits({
  conceptId,
  className = '',
}: {
  conceptId: string
  className?: string
}) {
  const credit = concepts.find(c => c.id === conceptId)?.lesson_credit
  if (credit === 'orcca') {
    return (
      <p className={`mt-3 font-mono text-[11px] leading-relaxed text-mathua-muted ${className}`}>
        Original source material, products with readable and accessible math content and other
        information are freely available at{' '}
        <a href="https://pcc.edu/orcca" className="text-mathua-blue hover:underline">
          pcc.edu/orcca
        </a>
        .
      </p>
    )
  }

  const attribution = LESSON_ATTRIBUTION[conceptId]
  if (!attribution) return null
  return (
    <p className={`mt-3 font-mono text-[11px] leading-relaxed text-mathua-muted ${className}`}>
      Source:{' '}
      <a href={attribution.url} className="text-mathua-blue hover:underline">
        {attribution.source}
      </a>{' '}
      ({attribution.license})
    </p>
  )
}
