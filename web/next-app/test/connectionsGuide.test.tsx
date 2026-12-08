import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'

vi.mock('../lib/api', () => ({
  getMcpEndpointUrl: () => 'https://mathua.com/api/mcp',
}))

import ConnectionsGuide from '../components/docs/ConnectionsGuide'
import { CONNECTIONS_HEADINGS } from '../lib/docsNav'

describe('ConnectionsGuide scrollable sections', () => {
  it('renders every anchored section heading and all 10 MCP tools', () => {
    render(<ConnectionsGuide />)

    for (const heading of CONNECTIONS_HEADINGS) {
      const el = document.getElementById(heading.id)
      expect(el, `missing heading anchor #${heading.id}`).not.toBeNull()
      expect(el?.textContent).toBe(heading.text)
    }

    expect(screen.getByText('https://mathua.com/api/mcp')).toBeInTheDocument()
    expect(screen.getByText('get_learning_profile')).toBeInTheDocument()
    expect(screen.getByText('get_weak_concepts')).toBeInTheDocument()
    expect(screen.getByText('get_learning_history')).toBeInTheDocument()
    expect(screen.getByText('get_study_plan')).toBeInTheDocument()
    expect(screen.getByText('get_concept_study_guide')).toBeInTheDocument()
  })
})
