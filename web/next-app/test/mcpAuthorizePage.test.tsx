import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const inspectMock = vi.fn()
const decideMock = vi.fn()

vi.mock('../lib/api', () => ({
  inspectMcpOAuthClient: (...a: unknown[]) => inspectMock(...a),
  decideMcpOAuthAuthorization: (...a: unknown[]) => decideMock(...a),
  getErrorMessage: (err: unknown) => (err instanceof Error ? err.message : 'Request failed'),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div /> }))

import McpAuthorizePage from '../app/settings/mcp-authorize/page'

describe('McpAuthorizePage', () => {
  beforeEach(() => {
    inspectMock.mockReset().mockResolvedValue({
      client_id: 'mth_cli_abc.sig',
      client_name: 'Claude Web',
      redirect_uri: 'https://claude.ai/api/mcp/auth_callback',
      scopes: ['read:study'],
    })
    decideMock.mockReset().mockResolvedValue({
      redirect_url: 'https://claude.ai/api/mcp/auth_callback?code=xyz&state=s1',
    })
    window.history.replaceState(
      {},
      '',
      '/settings/mcp-authorize?client_id=mth_cli_abc.sig&redirect_uri=https%3A%2F%2Fclaude.ai%2Fapi%2Fmcp%2Fauth_callback&state=s1&code_challenge=challenge-12345678901234567890123456789012&code_challenge_method=S256&scope=read%3Astudy',
    )
  })

  it('verifies client metadata and submits approval decision', async () => {
    const assignSpy = vi.fn()
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { ...window.location, search: window.location.search, assign: assignSpy },
    })

    render(<McpAuthorizePage />)

    expect(await screen.findByText('Claude Web')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Approve read-only access' }))

    await waitFor(() => {
      expect(decideMock).toHaveBeenCalledWith(
        expect.objectContaining({
          client_id: 'mth_cli_abc.sig',
          approve: true,
          code_challenge_method: 'S256',
        }),
      )
    })
    await waitFor(() => {
      expect(assignSpy).toHaveBeenCalledWith('https://claude.ai/api/mcp/auth_callback?code=xyz&state=s1')
    })
  })
})
