import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'

const pushMock = vi.fn()
let currentPath = '/docs/architecture'

vi.mock('next/navigation', () => ({
  usePathname: () => currentPath,
  useRouter: () => ({ push: pushMock }),
}))

import DocsIndexPage from '../app/docs/page'
import DocsShell from '../components/docs/DocsShell'
import { searchDocs, getDocNavMeta } from '../lib/docsNav'

describe('Docs 3-column shell, overview and Cmd+K search', () => {
  beforeEach(() => {
    pushMock.mockReset()
    currentPath = '/docs/architecture'
  })

  it('organizes /docs overview into clean card groups with Guides, System and Design and Operations', () => {
    render(<DocsIndexPage />)

    const h2s = screen.getAllByRole('heading', { level: 2 }).map((el) => el.textContent)
    expect(h2s).toContain('Guides')
    expect(h2s).toContain('System and Design')
    expect(h2s).toContain('Operations and Contributing')
    expect(screen.getAllByText('Math input').length).toBeGreaterThanOrEqual(1)
    expect(screen.getByText('Connections')).toBeInTheDocument()
    expect(screen.getByText('Architecture')).toBeInTheDocument()
  })

  it('computes previous and next pagination across docs in reading order', () => {
    const meta = getDocNavMeta('/docs/connections')
    expect(meta.prev?.href).toBe('/docs/math-input')
    expect(meta.next?.href).toBe('/docs/architecture')
  })

  it('searches across titles, section headings and body excerpts', () => {
    const fsrs = searchDocs('FSRS')
    expect(fsrs.some((r) => r.href.startsWith('/docs/system-design#'))).toBe(true)

    const byok = searchDocs('AES-256-GCM')
    expect(byok.some((r) => r.href === '/docs/connections#byok')).toBe(true)

    const mcp = searchDocs('get_study_plan')
    expect(mcp.some((r) => r.href === '/docs/connections#mcp-tools')).toBe(true)

    const geminiCli = searchDocs('Gemini CLI')
    expect(geminiCli.some((r) => r.href === '/docs/connections#local-mcp')).toBe(true)

    const deepseek = searchDocs('DeepSeek')
    expect(deepseek.some((r) => r.href === '/docs/connections#byok')).toBe(true)
  })

  it('opens the global search modal via Cmd+K, filters results and navigates on Enter', () => {
    render(
      <DocsShell>
        <div>Doc body</div>
      </DocsShell>,
    )

    expect(screen.queryByRole('dialog')).toBeNull()
    fireEvent.keyDown(window, { key: 'k', metaKey: true })

    expect(screen.getByRole('dialog', { name: 'Search documentation' })).toBeInTheDocument()
    const input = screen.getByLabelText('Search docs query')
    fireEvent.change(input, { target: { value: 'BYOK' } })
    fireEvent.keyDown(input, { key: 'Enter' })

    expect(pushMock).toHaveBeenCalledWith('/docs/connections#byok')
  })
})
