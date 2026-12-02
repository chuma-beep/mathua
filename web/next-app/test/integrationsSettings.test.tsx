import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const getConfigMock = vi.fn()
const listIntegrationsMock = vi.fn()
const listIntegrationFilesMock = vi.fn()
const listIntegrationCoursesMock = vi.fn()
const listIntegrationCourseworkMock = vi.fn()
const startIntegrationMock = vi.fn()
const disconnectIntegrationMock = vi.fn()
const importIntegrationFileMock = vi.fn()
const importIntegrationFilesMock = vi.fn()
const extractDocumentMock = vi.fn()

vi.mock('../lib/api', () => ({
  getConfig: (...a: unknown[]) => getConfigMock(...a),
  listIntegrations: (...a: unknown[]) => listIntegrationsMock(...a),
  listIntegrationFiles: (...a: unknown[]) => listIntegrationFilesMock(...a),
  listIntegrationCourses: (...a: unknown[]) => listIntegrationCoursesMock(...a),
  listIntegrationCoursework: (...a: unknown[]) => listIntegrationCourseworkMock(...a),
  startIntegration: (...a: unknown[]) => startIntegrationMock(...a),
  disconnectIntegration: (...a: unknown[]) => disconnectIntegrationMock(...a),
  importIntegrationFile: (...a: unknown[]) => importIntegrationFileMock(...a),
  importIntegrationFiles: (...a: unknown[]) => importIntegrationFilesMock(...a),
  extractDocument: (...a: unknown[]) => extractDocumentMock(...a),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div data-testid="footer-stub" /> }))

import IntegrationsPage from '../app/settings/integrations/page'

const provider = {
  name: 'google',
  label: 'Google Drive',
  scopes: ['https://www.googleapis.com/auth/drive.file', 'openid'],
  configured: true,
}

const connection = {
  provider: 'google',
  external_account_id: 'acct-1',
  scopes: ['https://www.googleapis.com/auth/drive.file'],
  updated_at: '2026-11-30T10:00:00Z',
}

describe('Integrations settings page', () => {
  beforeEach(() => {
    getConfigMock.mockReset().mockResolvedValue({ integrations_enabled: true })
    listIntegrationsMock.mockReset().mockResolvedValue({ enabled: true, providers: [provider], connections: [] })
    listIntegrationCoursesMock.mockReset().mockResolvedValue({ courses: [], next_page_token: undefined })
    listIntegrationCourseworkMock.mockReset().mockResolvedValue({ coursework: [], next_page_token: undefined })
    startIntegrationMock.mockReset().mockResolvedValue({ url: 'https://accounts.example/authorize' })
    disconnectIntegrationMock.mockReset().mockResolvedValue(undefined)
    importIntegrationFilesMock.mockReset().mockResolvedValue({ imported: [], failed: [] })
    importIntegrationFileMock.mockReset().mockResolvedValue({
      id: 'doc-1',
      name: 'syllabus.md',
      provider: 'google',
      external_id: 'acct-file',
      content_type: 'text/markdown',
      size: 120,
      sha256: 'a'.repeat(64),
      state: 'library',
      created_at: '2026-11-30T10:00:00Z',
      updated_at: '2026-11-30T10:00:00Z',
    })
    extractDocumentMock.mockReset().mockResolvedValue({
      id: 'ex-1',
      document_id: 'doc-1',
      version: 1,
      algorithm: 'mathua-extract/1',
      content_type: 'text/markdown',
      page_count: 2,
      sha256: 'b'.repeat(64),
      created_at: '2026-11-30T10:01:00Z',
      pages: [
        { number: 0, ordinal: 1, heading: 'Syllabus', text: 'Read chapter one.', sha256: 'c'.repeat(64) },
        { number: 0, ordinal: 2, heading: 'Week 1', text: 'Limits and continuity.', sha256: 'd'.repeat(64) },
      ],
    })
    importIntegrationFileMock.mockReset().mockResolvedValue({
      id: 'doc-1',
      name: 'Syllabus.pdf',
      provider: 'google',
      external_id: 'file-1',
      content_type: 'application/pdf',
      size: 2048,
      sha256: 'a'.repeat(64),
      state: 'library',
      created_at: '2026-11-30T10:00:00Z',
      updated_at: '2026-11-30T10:00:00Z',
    })
    listIntegrationFilesMock.mockReset().mockResolvedValue({ files: [] })
    window.history.replaceState({}, '', '/settings/integrations')
  })

  it('explains when the deployment has connections turned off', async () => {
    getConfigMock.mockResolvedValue({ integrations_enabled: false })
    render(<IntegrationsPage />)
    expect(await screen.findByText('Connections are not enabled here.')).toBeInTheDocument()
    expect(listIntegrationsMock).not.toHaveBeenCalled()
  })

  it('lists a connected account and disconnects it after confirmation', async () => {
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    render(<IntegrationsPage />)
    expect(await screen.findByText('Files you choose in Google Drive')).toBeInTheDocument()
    expect(screen.getByText(/Account acct-1/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }))
    fireEvent.click(screen.getByRole('button', { name: 'Confirm disconnect' }))

    await waitFor(() => expect(disconnectIntegrationMock).toHaveBeenCalledWith('google', 'acct-1'))
    expect(await screen.findByText(/Disconnected Google Drive/)).toBeInTheDocument()
    expect(screen.queryByText(/Account acct-1/)).toBeNull()
  })

  it('shows the callback result without inventing a connection', async () => {
    window.history.replaceState({}, '', '/settings/integrations?connected=Google%20Drive')
    render(<IntegrationsPage />)
    expect(await screen.findByText('Connected Google Drive.')).toBeInTheDocument()
  })

  it('reports an unfinished callback as an error', async () => {
    window.history.replaceState({}, '', '/settings/integrations?error=connection_failed')
    render(<IntegrationsPage />)
    expect(await screen.findByText('The connection did not finish. Nothing was added.')).toBeInTheDocument()
  })

  it('browses files and imports the selected one', async () => {
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    listIntegrationFilesMock.mockResolvedValue({
      files: [
        {
          id: 'file-1',
          name: 'Syllabus.pdf',
          mime_type: 'application/pdf',
          size: 2048,
          modified_time: '2026-11-01T10:00:00Z',
        },
      ],
    })
    render(<IntegrationsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Browse files' }))

    expect(await screen.findByText('Syllabus.pdf')).toBeInTheDocument()
    expect(listIntegrationFilesMock).toHaveBeenCalledWith('google', expect.objectContaining({ account: 'acct-1' }))

    fireEvent.click(screen.getByRole('button', { name: /Syllabus\.pdf/ }))
    fireEvent.click(await screen.findByRole('button', { name: 'Import to library' }))

    await waitFor(() =>
      expect(importIntegrationFileMock).toHaveBeenCalledWith('google', {
        account: 'acct-1',
        fileID: 'file-1',
        name: 'Syllabus.pdf',
      }),
    )
    expect(await screen.findByText('Imported Syllabus.pdf. It is in your library.')).toBeInTheDocument()
    expect(startIntegrationMock).not.toHaveBeenCalled()
  })

  it('imports several selected files in one request and names the failures', async () => {
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    listIntegrationFilesMock.mockResolvedValue({
      files: [
        { id: 'file-1', name: 'Week 1.pdf', mime_type: 'application/pdf', size: 2048, modified_time: '2026-11-01T10:00:00Z' },
        { id: 'file-2', name: 'Week 2.pdf', mime_type: 'application/pdf', size: 2048, modified_time: '2026-11-02T10:00:00Z' },
        { id: 'file-3', name: 'page.html', mime_type: 'text/html', size: 40, modified_time: '2026-11-03T10:00:00Z' },
      ],
    })
    importIntegrationFilesMock.mockResolvedValue({
      imported: [
        { id: 'doc-1', name: 'Week 1.pdf', provider: 'google', external_id: 'file-1', content_type: 'application/pdf', size: 2048, sha256: 'a'.repeat(64), state: 'library', created_at: '', updated_at: '' },
        { id: 'doc-2', name: 'Week 2.pdf', provider: 'google', external_id: 'file-2', content_type: 'application/pdf', size: 2048, sha256: 'b'.repeat(64), state: 'library', created_at: '', updated_at: '' },
      ],
      failed: [{ file_id: 'file-3', error: 'that file type is not supported' }],
    })
    render(<IntegrationsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Browse files' }))
    fireEvent.click(await screen.findByRole('button', { name: /Week 1\.pdf/ }))
    fireEvent.click(screen.getByRole('button', { name: /Week 2\.pdf/ }))
    fireEvent.click(screen.getByRole('button', { name: /page\.html/ }))

    expect(await screen.findByText('3 files selected.')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Import 3 files' }))

    await waitFor(() =>
      expect(importIntegrationFilesMock).toHaveBeenCalledWith('google', {
        account: 'acct-1',
        files: [
          { fileID: 'file-1', name: 'Week 1.pdf' },
          { fileID: 'file-2', name: 'Week 2.pdf' },
          { fileID: 'file-3', name: 'page.html' },
        ],
      }),
    )
    expect(
      await screen.findByText('Imported 2 of 3 files. 1 could not be imported: that file type is not supported'),
    ).toBeInTheDocument()
    expect(importIntegrationFileMock).not.toHaveBeenCalled()
  })

  it('reports an import failure without claiming the file was stored', async () => {
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    listIntegrationFilesMock.mockResolvedValue({
      files: [{ id: 'file-1', name: 'Syllabus.pdf', mime_type: 'application/pdf', size: 2048, modified_time: '2026-11-01T10:00:00Z' }],
    })
    importIntegrationFileMock.mockRejectedValue(new Error('that file is larger than Mathua accepts'))
    render(<IntegrationsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Browse files' }))
    fireEvent.click(await screen.findByRole('button', { name: /Syllabus\.pdf/ }))
    fireEvent.click(await screen.findByRole('button', { name: 'Import to library' }))
    expect(await screen.findByText('that file is larger than Mathua accepts')).toBeInTheDocument()
    expect(screen.queryByText(/It is in your library/)).toBeNull()
  })

  it('reports a browse failure without pretending the drive is empty', async () => {
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    listIntegrationFilesMock.mockRejectedValue(new Error('reconnect the account to continue'))
    render(<IntegrationsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Browse files' }))
    expect(await screen.findByText('reconnect the account to continue')).toBeInTheDocument()
    expect(screen.queryByText(/No file is visible to this connection/)).toBeNull()
  })
  it('reads the text of an imported file and names the version', async () => {
    importIntegrationFileMock.mockResolvedValue({
      id: 'doc-1',
      name: 'syllabus.md',
      provider: 'google',
      external_id: 'acct-file',
      content_type: 'text/markdown',
      size: 120,
      sha256: 'a'.repeat(64),
      state: 'library',
      created_at: '2026-11-30T10:00:00Z',
      updated_at: '2026-11-30T10:00:00Z',
    })
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    listIntegrationFilesMock.mockResolvedValue({
      files: [{ id: 'drive-file-1', name: 'syllabus.md', mime_type: 'text/markdown', size: 120, modified_time: '2026-11-30T09:00:00Z' }],
      next_page_token: '',
    })
    render(<IntegrationsPage />)

    fireEvent.click(await screen.findByRole('button', { name: 'Browse files' }))
    fireEvent.click(await screen.findByRole('button', { name: /syllabus\.md/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Import to library' }))
    expect(await screen.findByText('Imported syllabus.md. It is in your library.')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Read the text' }))

    await waitFor(() => expect(extractDocumentMock).toHaveBeenCalledWith('doc-1'))
    expect(await screen.findByText(/Read 2 citable pages from syllabus\.md, version 1\./)).toBeInTheDocument()
    expect(screen.getByText(/Version 1 · 2 pages · mathua-extract\/1/)).toBeInTheDocument()
    expect(screen.getByText('Syllabus · section 1')).toBeInTheDocument()
    expect(screen.getByText('Read chapter one.')).toBeInTheDocument()
    expect(screen.getByText(/never replaces text you have already used/)).toBeInTheDocument()
  })

  it('reports an extraction the server refuses', async () => {
    importIntegrationFileMock.mockResolvedValue({
      id: 'doc-2',
      name: 'scan.pdf',
      provider: 'google',
      external_id: 'acct-file',
      content_type: 'application/pdf',
      size: 120,
      sha256: 'a'.repeat(64),
      state: 'library',
      created_at: '2026-11-30T10:00:00Z',
      updated_at: '2026-11-30T10:00:00Z',
    })
    listIntegrationsMock.mockResolvedValue({ enabled: true, providers: [provider], connections: [connection] })
    listIntegrationFilesMock.mockResolvedValue({
      files: [{ id: 'drive-file-1', name: 'scan.pdf', mime_type: 'application/pdf', size: 120, modified_time: '2026-11-30T09:00:00Z' }],
      next_page_token: '',
    })
    extractDocumentMock.mockRejectedValue(new Error('that file has no selectable text; it needs OCR first'))
    render(<IntegrationsPage />)

    fireEvent.click(await screen.findByRole('button', { name: 'Browse files' }))
    fireEvent.click(await screen.findByRole('button', { name: /scan\.pdf/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Import to library' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Read the text' }))

    expect(await screen.findByText(/needs OCR first/)).toBeInTheDocument()
  })
  it('explains a paused deployment and refuses to start a connection', async () => {
    listIntegrationsMock.mockResolvedValue({ enabled: true, paused: true, providers: [provider], connections: [] })
    render(<IntegrationsPage />)
    expect(await screen.findByText('External connections are paused.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Connect Google Drive' })).toBeDisabled()
    expect(startIntegrationMock).not.toHaveBeenCalled()
  })

  it('browses classes read-only and never offers a file import', async () => {
    const classroom = {
      name: 'classroom',
      label: 'Google Classroom',
      scopes: ['https://www.googleapis.com/auth/classroom.courses.readonly'],
      kind: 'courses',
      configured: true,
    }
    listIntegrationsMock.mockResolvedValue({
      enabled: true,
      providers: [classroom],
      connections: [
        {
          provider: 'classroom',
          external_account_id: 'acct-c',
          scopes: classroom.scopes,
          updated_at: '2026-11-30T10:00:00Z',
        },
      ],
    })
    listIntegrationCoursesMock.mockResolvedValue({
      courses: [{ id: '123', name: 'Algebra I', section: 'Period 2' }],
      next_page_token: undefined,
    })
    listIntegrationCourseworkMock.mockResolvedValue({
      coursework: [
        {
          id: '555',
          course_id: '123',
          title: 'Week 1 problem set',
          work_type: 'ASSIGNMENT',
          due_date: '2026-09-14',
        },
      ],
      next_page_token: undefined,
    })
    render(<IntegrationsPage />)

    expect((await screen.findAllByText('Read the classes you belong to')).length).toBeGreaterThan(0)
    expect(screen.queryAllByRole('button', { name: 'Browse files' })).toHaveLength(0)

    fireEvent.click(screen.getAllByRole('button', { name: 'Browse classes' })[0])
    const course = await screen.findByRole('button', { name: /Algebra I/ })
    expect(listIntegrationCoursesMock).toHaveBeenCalledWith('classroom', {
      account: 'acct-c',
      pageToken: undefined,
    })

    fireEvent.click(course)
    expect(await screen.findByText('Week 1 problem set')).toBeInTheDocument()
    expect(screen.getAllByText(/Assignment . due 2026-09-14/).length).toBeGreaterThan(0)
    expect(listIntegrationCourseworkMock).toHaveBeenCalledWith('classroom', {
      course: '123',
      account: 'acct-c',
    })
    expect(screen.getAllByText(/does not open an attachment/).length).toBeGreaterThan(0)
    expect(screen.queryAllByRole('button', { name: /Import/ })).toHaveLength(0)
  })
})
