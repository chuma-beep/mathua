import { describe, it, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import DocsIndexPage from '../app/docs/page'

describe('Docs index organization and search', () => {
  it('groups learner guides and engineering docs separately with Connections last in Using Mathua', () => {
    render(<DocsIndexPage />)

    const headings = screen.getAllByRole('heading', { level: 2 }).map((el) => el.textContent)
    expect(headings.slice(0, 2)).toEqual(['Using Mathua', 'Engineering and design'])

    const links = screen.getAllByRole('link').map((a) => a.getAttribute('href'))
    const howItWorksIdx = links.indexOf('/how-it-works')
    const connectionsIdx = links.indexOf('/docs/connections')
    const archIdx = links.indexOf('/docs/architecture')
    expect(howItWorksIdx).toBeGreaterThan(-1)
    expect(connectionsIdx).toBeGreaterThan(howItWorksIdx)
    expect(archIdx).toBeGreaterThan(connectionsIdx)
  })

  it('filters guides and surfaces matching deep section links when searching', () => {
    render(<DocsIndexPage />)

    const input = screen.getByLabelText('Search documentation')
    fireEvent.change(input, { target: { value: 'FSRS' } })

    expect(screen.getByText('System design')).toBeInTheDocument()
    expect(screen.queryByText('Connections')).toBeNull()
    expect(screen.getAllByText(/FSRS-6 Review/i).length).toBeGreaterThanOrEqual(2)

    fireEvent.change(input, { target: { value: 'BYOK' } })
    expect(screen.getByText('Connections')).toBeInTheDocument()
    expect(screen.queryByText('Architecture')).toBeNull()
  })
})
