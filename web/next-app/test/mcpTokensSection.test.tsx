import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import McpTokensSection from '../components/settings/McpTokensSection'

const api = vi.hoisted(() => ({
  listPersonalTokens: vi.fn(),
  createPersonalToken: vi.fn(),
  revokePersonalToken: vi.fn(),
  getMcpEndpointUrl: vi.fn(() => 'https://mathua.com/api/mcp'),
}))

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, ...api }
})

beforeEach(() => {
  vi.clearAllMocks()
  api.listPersonalTokens.mockResolvedValue([])
})

describe('McpTokensSection', () => {
  it('creates a read-only MCP token, shows the config snippet once and revokes it', async () => {
    api.createPersonalToken.mockResolvedValue({
      token: 'mth_pat_secretvalue1234567890',
      record: {
        id: 'tok-1',
        name: 'Claude Desktop',
        prefix: 'mth_pat_secretva',
        scopes: 'read:study',
        created_at: '2026-12-04T00:00:00Z',
        expires_at: '2027-03-04T00:00:00Z',
      },
    })
    api.revokePersonalToken.mockResolvedValue(undefined)

    render(<McpTokensSection />)
    fireEvent.change(screen.getByLabelText('MCP token label'), { target: { value: 'Claude Desktop' } })
    fireEvent.click(screen.getByRole('button', { name: 'Create token' }))

    await waitFor(() => {
      expect(api.createPersonalToken).toHaveBeenCalledWith({
        name: 'Claude Desktop',
        expires_in_days: 90,
      })
    })
    expect(await screen.findByDisplayValue('mth_pat_secretvalue1234567890')).toBeTruthy()
    expect(screen.getByText(/mcpServers/)).toBeTruthy()
    expect(screen.getByText('Claude Desktop')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Revoke' }))
    await waitFor(() => expect(api.revokePersonalToken).toHaveBeenCalledWith('tok-1'))
    expect(screen.queryByText('Claude Desktop')).toBeNull()
  })
})
