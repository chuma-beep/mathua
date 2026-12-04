import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import ReasoningLink from '../components/ReasoningLink'

const getReasoningIndex = vi.fn()

vi.mock('../lib/api', () => ({
  getReasoningIndex: () => getReasoningIndex(),
}))

vi.mock('next/link', () => ({
  default: ({ href, children, ...props }: { href: string; children: ReactNode }) => (
    <a href={href} {...props}>{children}</a>
  ),
}))

describe('ReasoningLink', () => {
  beforeEach(() => {
    getReasoningIndex.mockReset()
  })

  it('retries after a failed index fetch instead of staying silent', async () => {
    getReasoningIndex.mockRejectedValueOnce(new Error('offline'))
    const first = render(<ReasoningLink conceptId="calc.deriv.mvt" />)
    await Promise.resolve()
    await Promise.resolve()
    expect(first.container).toBeEmptyDOMElement()
    first.unmount()

    getReasoningIndex.mockResolvedValue({ by_concept: { 'calc.deriv.mvt': 3 } })
    render(<ReasoningLink conceptId="calc.deriv.mvt" />)
    expect(await screen.findByText('Practice reasoning (3)')).toBeTruthy()
  })

  it('renders nothing for a concept without drills', async () => {
    getReasoningIndex.mockResolvedValue({ by_concept: {} })
    const { container } = render(<ReasoningLink conceptId="calc.deriv.ftc" />)
    await Promise.resolve()
    await Promise.resolve()
    expect(container).toBeEmptyDOMElement()
  })
})
