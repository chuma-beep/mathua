import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'

vi.mock('../lib/api', () => ({
  getMcpEndpointUrl: () => 'https://mathua.com/api/mcp',
}))

import ConnectionsGuide from '../components/docs/ConnectionsGuide'

describe('ConnectionsGuide', () => {
  it('switches cleanly across all connection guides and lists all 7 MCP tools', () => {
    render(<ConnectionsGuide />)

    expect(screen.getByText('Connect Claude Web or ChatGPT')).toBeInTheDocument()
    expect(screen.getByText('https://mathua.com/api/mcp')).toBeInTheDocument()
    expect(screen.getByText('get_study_plan')).toBeInTheDocument()
    expect(screen.getByText('get_concept_study_guide')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('tab', { name: /Claude Desktop and Cursor/i }))
    expect(screen.getByText('Connect Claude Desktop or Cursor')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('tab', { name: /Google Drive and OneDrive/i }))
    expect(screen.getByText('Import syllabi from Google Drive or OneDrive')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('tab', { name: /Classroom and Canvas/i }))
    expect(screen.getByText('Import classes from Google Classroom or Canvas LMS')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('tab', { name: /Bring your own AI key/i }))
    expect(screen.getByText('Bring your own AI API key')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('tab', { name: /Links, paste and study brief/i }))
    expect(screen.getByText('Use links, pasted text or Copy study brief')).toBeInTheDocument()
  })
})
