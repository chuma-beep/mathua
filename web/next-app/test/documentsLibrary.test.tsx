import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const getConfigMock = vi.fn()
const listDocumentsMock = vi.fn()
const deleteDocumentMock = vi.fn()
const importCourseMapMock = vi.fn()
const extractDocumentMock = vi.fn()
const getDocumentExtractionMock = vi.fn()
const enqueueDocumentExtractionMock = vi.fn()
const getDocumentExtractionJobMock = vi.fn()

vi.mock('../lib/api', () => ({
  getConfig: (...a: unknown[]) => getConfigMock(...a),
  listDocuments: (...a: unknown[]) => listDocumentsMock(...a),
  deleteDocument: (...a: unknown[]) => deleteDocumentMock(...a),
  importCourseMap: (...a: unknown[]) => importCourseMapMock(...a),
  extractDocument: (...a: unknown[]) => extractDocumentMock(...a),
  getDocumentExtraction: (...a: unknown[]) => getDocumentExtractionMock(...a),
  enqueueDocumentExtraction: (...a: unknown[]) => enqueueDocumentExtractionMock(...a),
  getDocumentExtractionJob: (...a: unknown[]) => getDocumentExtractionJobMock(...a),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div data-testid="footer-stub" /> }))

import DocumentsPage from '../app/documents/page'

const documentRow = {
  id: 'doc-1',
  name: 'syllabus.pdf',
  provider: 'google',
  external_id: 'drive-file-1',
  content_type: 'application/pdf',
  size: 2048,
  sha256: 'a'.repeat(64),
  state: 'library',
  created_at: '2026-11-30T10:00:00Z',
  updated_at: '2026-11-30T10:00:00Z',
}

const extraction = {
  id: 'ext-1',
  document_id: 'doc-1',
  version: 1,
  algorithm: 'mathua-extract/1',
  content_type: 'application/pdf',
  page_count: 1,
  sha256: 'b'.repeat(64),
  created_at: '2026-11-30T10:05:00Z',
  pages: [
    {
      number: 1,
      ordinal: 1,
      heading: 'Syllabus',
      text: 'Week 1 covers limits and continuity.',
      sha256: 'c'.repeat(64),
    },
  ],
}

describe('Documents library page', () => {
  beforeEach(() => {
    getConfigMock.mockReset().mockResolvedValue({ documents_enabled: true })
    listDocumentsMock.mockReset().mockResolvedValue([])
    importCourseMapMock.mockReset().mockResolvedValue({ mapId: 'map-1', created: true })
    deleteDocumentMock.mockReset().mockResolvedValue(undefined)
    extractDocumentMock.mockReset().mockResolvedValue(extraction)
    getDocumentExtractionMock.mockReset().mockResolvedValue(extraction)
    enqueueDocumentExtractionMock.mockReset().mockResolvedValue({ job_id: 'job-1', status: 'queued', attempts: 0 })
    getDocumentExtractionJobMock.mockReset().mockResolvedValue({ job_id: 'job-1', status: 'succeeded', attempts: 1 })
  })

  it('explains when the deployment has no document storage', async () => {
    getConfigMock.mockResolvedValue({ documents_enabled: false })
    render(<DocumentsPage />)
    expect(await screen.findByText('The library is not enabled here.')).toBeInTheDocument()
    expect(listDocumentsMock).not.toHaveBeenCalled()
  })

  it('states that an empty library is empty rather than broken', async () => {
    render(<DocumentsPage />)
    expect(await screen.findByText('No document yet.')).toBeInTheDocument()
  })

  it('lists an imported document with its type and unread state', async () => {
    listDocumentsMock.mockResolvedValue([documentRow])
    render(<DocumentsPage />)
    expect(await screen.findByText('syllabus.pdf')).toBeInTheDocument()
    expect(screen.getByText(/PDF · 2 KB/)).toBeInTheDocument()
    expect(screen.getByText('Not read yet')).toBeInTheDocument()
  })

  it('reads the text of a document that has never been read', async () => {
    listDocumentsMock.mockResolvedValue([documentRow])
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Read the text' }))

    await waitFor(() => expect(extractDocumentMock).toHaveBeenCalledWith('doc-1'))
    expect(await screen.findByText(/Version 1 · 1 page\(s\) · mathua-extract\/1/)).toBeInTheDocument()
    expect(screen.getByText('Syllabus')).toBeInTheDocument()
    expect(screen.getByText('Text read: v1')).toBeInTheDocument()
  })

  it('shows the stored version instead of extracting again', async () => {
    listDocumentsMock.mockResolvedValue([{ ...documentRow, extraction_version: 'v1' }])
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Show the text' }))

    await waitFor(() => expect(getDocumentExtractionMock).toHaveBeenCalledWith('doc-1'))
    expect(extractDocumentMock).not.toHaveBeenCalled()
  })

  it('deletes a document only after confirmation', async () => {
    listDocumentsMock.mockResolvedValue([documentRow])
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Delete' }))
    expect(deleteDocumentMock).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: 'Confirm delete' }))
    await waitFor(() => expect(deleteDocumentMock).toHaveBeenCalledWith('doc-1'))
    expect(await screen.findByText(/Deleted syllabus.pdf/)).toBeInTheDocument()
    expect(screen.queryByText('syllabus.pdf')).toBeNull()
  })

  it('reports a refused read without pretending the file is unreadable', async () => {
    listDocumentsMock.mockResolvedValue([documentRow])
    extractDocumentMock.mockRejectedValue(new Error('This file is a scan. It needs OCR before it has any text.'))
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Read the text' }))

    expect(await screen.findByText(/needs OCR/)).toBeInTheDocument()
    expect(screen.getByText('Not read yet')).toBeInTheDocument()
  })
  it('queues a read in the background and shows the finished version', async () => {
    getConfigMock.mockResolvedValue({ documents_enabled: true, jobs_enabled: true })
    listDocumentsMock.mockResolvedValue([documentRow])
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Read in the background' }))
    await waitFor(() => expect(enqueueDocumentExtractionMock).toHaveBeenCalledWith('doc-1'))
    expect(await screen.findByText(/Version 1 · 1 page/, undefined, { timeout: 6000 })).toBeInTheDocument()
    expect(getDocumentExtractionMock).toHaveBeenCalledWith('doc-1')
    expect(extractDocumentMock).not.toHaveBeenCalled()
    expect(screen.getByText('Text read: v1')).toBeInTheDocument()
  })

  it('does not offer a background read when no worker is running', async () => {
    listDocumentsMock.mockResolvedValue([documentRow])
    render(<DocumentsPage />)
    expect(await screen.findByText('syllabus.pdf')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Read in the background' })).toBeNull()
  })

  it('reports a background read that ended without a version', async () => {
    getConfigMock.mockResolvedValue({ documents_enabled: true, jobs_enabled: true })
    listDocumentsMock.mockResolvedValue([documentRow])
    getDocumentExtractionJobMock.mockResolvedValue({ job_id: 'job-1', status: 'dead', attempts: 5, last_error: 'job timed out' })
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Read in the background' }))
    expect(await screen.findByText(/The background read stopped: job timed out/, undefined, { timeout: 6000 })).toBeInTheDocument()
    expect(screen.getByText('Not read yet')).toBeInTheDocument()
  })
  it('reads a document page by page with Previous and Next', async () => {
    const twoPages = {
      ...extraction,
      page_count: 2,
      pages: [
        { number: 1, ordinal: 1, heading: 'Week 1', text: 'Limits and continuity.', sha256: 'd'.repeat(64) },
        { number: 2, ordinal: 2, heading: 'Week 2', text: 'Derivatives.', sha256: 'e'.repeat(64) },
      ],
    }
    extractDocumentMock.mockResolvedValue(twoPages)
    listDocumentsMock.mockResolvedValue([documentRow])
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Read the text' }))

    expect(await screen.findByText('Limits and continuity.')).toBeInTheDocument()
    expect(screen.getByText('1 of 2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()

    fireEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect(screen.getByText('Derivatives.')).toBeInTheDocument()
    expect(screen.getByText('2 of 2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()

    fireEvent.click(screen.getByRole('button', { name: 'Previous' }))
    expect(screen.getByText('Limits and continuity.')).toBeInTheDocument()
  })

  it('builds a course map from a read file and says when one already exists', async () => {
    listDocumentsMock.mockResolvedValue([{ ...documentRow, extraction_version: 'v1' }])
    render(<DocumentsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Map as a course' }))
    await waitFor(() => expect(importCourseMapMock).toHaveBeenCalledWith('doc-1'))
    expect(await screen.findByText(/Course map created from syllabus\.pdf/)).toBeInTheDocument()

    importCourseMapMock.mockResolvedValue({ mapId: 'map-1', created: false })
    fireEvent.click(screen.getByRole('button', { name: 'Map as a course' }))
    expect(await screen.findByText(/already exists\. It was left unchanged/)).toBeInTheDocument()
  })

  it('names the plan when the library is refused on a Free account', async () => {
    listDocumentsMock.mockRejectedValue(new Error('capability not available on this plan'))
    render(<DocumentsPage />)
    expect(await screen.findByText(/The document library needs Mathua Plus/)).toBeInTheDocument()
  })
})
