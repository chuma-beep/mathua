import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const listByokKeysMock = vi.fn()
const saveByokKeyMock = vi.fn()
const deleteByokKeyMock = vi.fn()

vi.mock('../lib/api', () => ({
  listByokKeys: (...a: unknown[]) => listByokKeysMock(...a),
  saveByokKey: (...a: unknown[]) => saveByokKeyMock(...a),
  deleteByokKey: (...a: unknown[]) => deleteByokKeyMock(...a),
  getErrorMessage: (err: unknown) => (err instanceof Error ? err.message : 'Request failed'),
}))

import ByokKeysSection from '../components/settings/ByokKeysSection'

const providers = [
  { name: 'openai', label: 'OpenAI', default_model: 'gpt-4o-mini', placeholder: 'sk-...' },
  { name: 'anthropic', label: 'Anthropic', default_model: 'claude-3-5-haiku-latest', placeholder: 'sk-ant-...' },
  { name: 'groq', label: 'Groq', default_model: 'llama-3.3-70b-versatile', placeholder: 'gsk_...' },
]

describe('ByokKeysSection', () => {
  beforeEach(() => {
    listByokKeysMock.mockReset().mockResolvedValue({
      enabled: true,
      providers,
      keys: [],
    })
    saveByokKeyMock.mockReset()
    deleteByokKeyMock.mockReset()
  })

  it('lists providers, saves an encrypted key and removes it', async () => {
    saveByokKeyMock.mockResolvedValue({
      provider: 'anthropic',
      label: 'Anthropic',
      key_hint: 'sk-...7766',
      model: 'claude-3-5-haiku-latest',
      updated_at: '2026-12-04T18:00:00Z',
    })
    deleteByokKeyMock.mockResolvedValue(undefined)

    render(<ByokKeysSection />)

    expect(await screen.findByText('Anthropic')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Add Anthropic key' }))

    fireEvent.change(screen.getByLabelText('Anthropic API key'), {
      target: { value: 'sk-ant-secret-99887766' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Save Anthropic key' }))

    await waitFor(() => {
      expect(saveByokKeyMock).toHaveBeenCalledWith('anthropic', 'sk-ant-secret-99887766', 'claude-3-5-haiku-latest')
    })
    expect(await screen.findByText('Saved encrypted Anthropic key (sk-...7766).')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Remove' }))
    fireEvent.click(screen.getByRole('button', { name: 'Confirm remove' }))

    await waitFor(() => {
      expect(deleteByokKeyMock).toHaveBeenCalledWith('anthropic')
    })
    expect(await screen.findByText('Removed Anthropic key.')).toBeInTheDocument()
  })
})
