import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const listIntegrationsMock = vi.fn()
const listIntegrationCoursesMock = vi.fn()
const importCourseMapFromLMSMock = vi.fn()
const listDocumentsMock = vi.fn()

vi.mock('../lib/api', () => ({
  listIntegrations: (...a: unknown[]) => listIntegrationsMock(...a),
  listIntegrationFiles: vi.fn().mockResolvedValue({ files: [] }),
  listIntegrationCourses: (...a: unknown[]) => listIntegrationCoursesMock(...a),
  importIntegrationFile: vi.fn(),
  importCourseMap: vi.fn(),
  importCourseMapFromLMS: (...a: unknown[]) => importCourseMapFromLMSMock(...a),
  extractDocument: vi.fn(),
  listDocuments: (...a: unknown[]) => listDocumentsMock(...a),
  startIntegration: vi.fn(),
  getErrorMessage: (err: unknown) => (err instanceof Error ? err.message : 'Request failed'),
}))

import CloudLibraryPanel from '../components/course-mapper/CloudLibraryPanel'

describe('CloudLibraryPanel LMS course import', () => {
  beforeEach(() => {
    listIntegrationsMock.mockReset().mockResolvedValue({
      enabled: true,
      paused: false,
      providers: [
        { name: 'classroom', label: 'Google Classroom', kind: 'courses', scopes: [], configured: true },
        { name: 'canvas', label: 'Canvas LMS', kind: 'courses', scopes: [], configured: true },
      ],
      connections: [{ provider: 'canvas', external_account_id: 'acct-9', scopes: [] }],
    })
    listIntegrationCoursesMock.mockReset().mockResolvedValue({
      courses: [{ id: '101', name: 'Linear Algebra I', section: 'MATH 201' }],
      next_page_token: '',
    })
    importCourseMapFromLMSMock.mockReset().mockResolvedValue({
      mapId: 'map-lms-1',
      created: true,
      filename: 'Linear-Algebra-I.md',
    })
    listDocumentsMock.mockReset().mockResolvedValue([])
  })

  it('lists connected Canvas classes and imports a class directly into Course Mapper', async () => {
    const onImportedMap = vi.fn()
    const onError = vi.fn()

    render(
      <CloudLibraryPanel
        integrationsEnabled
        documentsEnabled={false}
        busy={false}
        onImportedMap={onImportedMap}
        onError={onError}
      />,
    )

    expect(await screen.findByText('Linear Algebra I')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Import and map' }))

    await waitFor(() => {
      expect(importCourseMapFromLMSMock).toHaveBeenCalledWith({
        provider: 'canvas',
        account: 'acct-9',
        courseID: '101',
        courseName: 'Linear Algebra I',
        courseSection: 'MATH 201',
      })
    })
    await waitFor(() => {
      expect(onImportedMap).toHaveBeenCalledWith({
        mapId: 'map-lms-1',
        created: true,
        filename: 'Linear-Algebra-I.md',
      })
    })
  })
})
