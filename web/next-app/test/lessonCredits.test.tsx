import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import LessonCredits from '../components/LessonCredits'
import { LESSON_ATTRIBUTION } from '../lib/lessonAttribution'

/**
 * ORCCA's licence asks for one fixed sentence on every page view of its content. That sentence now
 * renders once from the site Footer, which the study and learn surfaces both include, so the lesson
 * credit here is the same compact line every other open textbook gets.
 */
describe('LessonCredits', () => {
  it('credits ORCCA once, compactly, with its link', () => {
    const { container } = render(<LessonCredits conceptId="alg.linear.slope" />)
    expect(container.textContent?.replace(/\s+/g, ' ').trim()).toBe('Source: ORCCA (CC BY 4.0)')
    expect(screen.getByRole('link')).toHaveAttribute('href', 'https://pcc.edu/orcca')
  })

  it('renders nothing for a lesson whose terms are stated in prose', () => {
    const { container } = render(<LessonCredits conceptId="abstract.group.def" />)
    expect(container).toBeEmptyDOMElement()
  })

  it('renders nothing for a concept with no lesson to credit', () => {
    const { container } = render(<LessonCredits conceptId="no.such.concept" />)
    expect(container).toBeEmptyDOMElement()
  })

  // The other licences leave the manner of attribution open, so a lesson from
  // Algebrica gets one line instead of a paragraph. Algebrica's credit used to
  // open the lesson prose as well, which showed it twice.
  it('credits another open textbook once, compactly, with its link', () => {
    const { container } = render(<LessonCredits conceptId="alg.conic.circle" />)
    expect(container.textContent?.replace(/\s+/g, ' ').trim()).toBe(
      'Source: Algebrica (CC BY-NC 4.0)',
    )
    expect(screen.getByRole('link')).toHaveAttribute(
      'href',
      'https://algebrica.org/circumference/',
    )
  })

  it('has a source, an https url and a licence for every credited concept', () => {
    for (const [conceptId, credit] of Object.entries(LESSON_ATTRIBUTION)) {
      expect(credit.source, conceptId).not.toBe('')
      expect(credit.url, conceptId).toMatch(/^https:\/\//)
      expect(credit.license, conceptId).toMatch(/^CC BY/)
    }
  })
})
