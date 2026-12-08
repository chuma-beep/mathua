'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import Link from 'next/link'
import {
  extractDocument,
  getErrorMessage,
  importCourseMap,
  importCourseMapFromLMS,
  importIntegrationFile,
  listDocuments,
  listIntegrationCourses,
  listIntegrationFiles,
  listIntegrations,
  startIntegration,
  type GooglePickerConfig,
  type IntegrationConnection,
  type IntegrationCourse,
  type IntegrationDocument,
  type IntegrationFile,
  type IntegrationProvider,
} from '../../lib/api'
import { openGoogleDrivePicker } from '../../lib/googlePicker'
import PaginationBar from './PaginationBar'

export interface CloudLibraryPanelProps {
  integrationsEnabled: boolean
  documentsEnabled: boolean
  googlePicker?: GooglePickerConfig | null
  busy: boolean
  onImportedMap: (result: { mapId: string; created: boolean; filename: string }) => Promise<void> | void
  onError: (message: string) => void
}

type SubView = 'cloud' | 'library'

const FOLDER_MIME = 'application/vnd.google-apps.folder'

function fileKindLabel(mime: string): string {
  switch (mime) {
    case 'application/pdf':
      return 'PDF'
    case 'application/vnd.openxmlformats-officedocument.wordprocessingml.document':
      return 'Word'
    case 'text/markdown':
      return 'Markdown'
    case 'text/plain':
      return 'Text'
    case 'application/vnd.google-apps.document':
      return 'Google Doc'
    case FOLDER_MIME:
      return 'Folder'
    default:
      return mime || 'File'
  }
}

function sizeLabel(bytes?: number): string {
  if (!bytes || !Number.isFinite(bytes) || bytes <= 0) return ''
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

export default function CloudLibraryPanel({
  integrationsEnabled,
  documentsEnabled,
  googlePicker = null,
  busy,
  onImportedMap,
  onError,
}: CloudLibraryPanelProps) {
  const [subView, setSubView] = useState<SubView>(integrationsEnabled ? 'cloud' : 'library')

  // Connected apps state
  const [loadingCloud, setLoadingCloud] = useState(integrationsEnabled)
  const [paused, setPaused] = useState(false)
  const [providers, setProviders] = useState<IntegrationProvider[]>([])
  const [connections, setConnections] = useState<IntegrationConnection[]>([])
  const [activeProvider, setActiveProvider] = useState('')
  const [selectedAccounts, setSelectedAccounts] = useState<Record<string, string>>({})
  const [browseQuery, setBrowseQuery] = useState('')
  const [browseFiles, setBrowseFiles] = useState<IntegrationFile[]>([])
  const [browseNext, setBrowseNext] = useState('')
  const [browseLoading, setBrowseLoading] = useState(false)
  const [browseLoadedFor, setBrowseLoadedFor] = useState('')
  const [browseCourses, setBrowseCourses] = useState<IntegrationCourse[]>([])
  const [browseCoursesNext, setBrowseCoursesNext] = useState('')
  const [browseCoursesLoading, setBrowseCoursesLoading] = useState(false)
  const [coursesLoadedFor, setCoursesLoadedFor] = useState('')

  // Library state
  const [loadingLibrary, setLoadingLibrary] = useState(documentsEnabled)
  const [libraryDocs, setLibraryDocs] = useState<IntegrationDocument[]>([])
  const [libraryQuery, setLibraryQuery] = useState('')
  const [libraryPage, setLibraryPage] = useState(1)

  // Per-action progress state
  const [actionKey, setActionKey] = useState('')
  const [actionStatus, setActionStatus] = useState('')

  const fileProviders = useMemo(
    () => providers.filter((provider) => provider.kind !== 'courses'),
    [providers],
  )
  const courseProviders = useMemo(
    () => providers.filter((provider) => provider.kind === 'courses'),
    [providers],
  )
  const allCloudProviders = useMemo(
    () => [...fileProviders, ...courseProviders],
    [fileProviders, courseProviders],
  )

  const accountForProvider = useCallback(
    (providerName: string) => {
      const explicit = selectedAccounts[providerName]
      if (explicit) return explicit
      return connections.find((c) => c.provider === providerName)?.external_account_id ?? ''
    },
    [connections, selectedAccounts],
  )

  const loadProviderFiles = useCallback(
    async (providerName: string, account: string, name: string, pageToken: string, append: boolean) => {
      if (!account) return
      setBrowseLoading(true)
      onError('')
      try {
        const res = await listIntegrationFiles(providerName, {
          account,
          name: name.trim() || undefined,
          pageToken: pageToken || undefined,
        })
        const tagged = res.files.map((file) => ({ ...file, provider: providerName }))
        setBrowseFiles((current) => (append ? [...current, ...tagged] : tagged))
        setBrowseNext(res.next_page_token || '')
        setBrowseLoadedFor(`${providerName}:${account}`)
      } catch (err) {
        onError(getErrorMessage(err))
      } finally {
        setBrowseLoading(false)
      }
    },
    [onError],
  )

  const loadProviderCourses = useCallback(
    async (providerName: string, account: string, pageToken: string, append: boolean) => {
      if (!account) return
      setBrowseCoursesLoading(true)
      onError('')
      try {
        const res = await listIntegrationCourses(providerName, {
          account,
          pageToken: pageToken || undefined,
        })
        setBrowseCourses((current) => (append ? [...current, ...res.courses] : res.courses))
        setBrowseCoursesNext(res.next_page_token || '')
        setCoursesLoadedFor(`${providerName}:${account}`)
      } catch (err) {
        onError(getErrorMessage(err))
      } finally {
        setBrowseCoursesLoading(false)
      }
    },
    [onError],
  )

  useEffect(() => {
    if (!integrationsEnabled) {
      setLoadingCloud(false)
      return
    }
    let cancelled = false
    setLoadingCloud(true)
    listIntegrations()
      .then((data) => {
        if (cancelled) return
        setPaused(data.paused)
        setProviders(data.providers)
        setConnections(data.connections)
        const firstConnected = data.providers.find(
          (p) => data.connections.some((c) => c.provider === p.name),
        )
        if (firstConnected) {
          setActiveProvider(firstConnected.name)
          const firstAcc = data.connections.find((c) => c.provider === firstConnected.name)?.external_account_id ?? ''
          if (firstAcc) {
            setSelectedAccounts((current) => ({ ...current, [firstConnected.name]: firstAcc }))
          }
        }
      })
      .catch((err) => {
        if (!cancelled) onError(getErrorMessage(err))
      })
      .finally(() => {
        if (!cancelled) setLoadingCloud(false)
      })
    return () => {
      cancelled = true
    }
  }, [integrationsEnabled, onError])

  useEffect(() => {
    if (!documentsEnabled) {
      setLoadingLibrary(false)
      return
    }
    let cancelled = false
    setLoadingLibrary(true)
    listDocuments()
      .then((docs) => {
        if (!cancelled) setLibraryDocs(docs)
      })
      .catch((err) => {
        if (!cancelled) onError(getErrorMessage(err))
      })
      .finally(() => {
        if (!cancelled) setLoadingLibrary(false)
      })
    return () => {
      cancelled = true
    }
  }, [documentsEnabled, onError])

  // Auto-load files or classes when a connected provider is selected for the first time.
  useEffect(() => {
    if (subView !== 'cloud' || !activeProvider || paused) return
    const account = accountForProvider(activeProvider)
    if (!account) return
    const spec = providers.find((p) => p.name === activeProvider)
    const key = `${activeProvider}:${account}`
    if (spec?.kind === 'courses') {
      if (coursesLoadedFor === key) return
      void loadProviderCourses(activeProvider, account, '', false)
      return
    }
    if (browseLoadedFor === key) return
    void loadProviderFiles(activeProvider, account, '', '', false)
  }, [subView, activeProvider, paused, providers, accountForProvider, browseLoadedFor, coursesLoadedFor, loadProviderFiles, loadProviderCourses])

  useEffect(() => {
    setLibraryPage(1)
  }, [libraryQuery])

  const filteredLibraryDocs = useMemo(() => {
    const q = libraryQuery.trim().toLowerCase()
    if (!q) return libraryDocs
    return libraryDocs.filter((doc) =>
      [doc.name, doc.provider, fileKindLabel(doc.content_type)]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
        .includes(q),
    )
  }, [libraryDocs, libraryQuery])

  const libPageSize = 5
  const safeLibPage = Math.min(libraryPage, Math.max(1, Math.ceil(filteredLibraryDocs.length / libPageSize)))
  const pageLibraryDocs = filteredLibraryDocs.slice((safeLibPage - 1) * libPageSize, safeLibPage * libPageSize)

  const connectProvider = async (provider: IntegrationProvider) => {
    setActionKey(`connect:${provider.name}`)
    setActionStatus(`Opening ${provider.label}...`)
    onError('')
    try {
      const res = await startIntegration(provider.name, '/course-mapper')
      window.location.assign(res.url)
    } catch (err) {
      onError(getErrorMessage(err))
      setActionKey('')
      setActionStatus('')
    }
  }

  const pickFromGoogleDrive = async () => {
    if (!googlePicker) return
    const account = accountForProvider('google')
    if (!account) {
      onError('Connect Google Drive before picking a file.')
      return
    }
    setActionKey('picker:google')
    setActionStatus('Opening Google Drive Picker...')
    onError('')
    try {
      const picked = await openGoogleDrivePicker(googlePicker, account)
      if (!picked) {
        setActionKey('')
        setActionStatus('')
        return
      }
      setActionStatus(`Importing ${picked.name}...`)
      const imported = await importIntegrationFile('google', {
        account,
        fileID: picked.id,
        name: picked.name,
      })
      setLibraryDocs((current) => [imported, ...current.filter((d) => d.id !== imported.id)])
      if (!imported.extraction_version) {
        setActionStatus(`Reading text from ${imported.name}...`)
        await extractDocument(imported.id)
      }
      setActionStatus(`Building course map from ${imported.name}...`)
      const result = await importCourseMap(imported.id)
      await onImportedMap({ mapId: result.mapId, created: result.created, filename: imported.name })
    } catch (err) {
      onError(getErrorMessage(err))
    } finally {
      setActionKey('')
      setActionStatus('')
    }
  }

  const importCloudFile = async (providerName: string, file: IntegrationFile) => {
    const account = accountForProvider(providerName)
    if (!account) {
      onError('Connect an account before importing files.')
      return
    }
    setActionKey(`cloud:${file.id}`)
    setActionStatus(`Importing ${file.name}...`)
    onError('')
    try {
      const imported = await importIntegrationFile(providerName, {
        account,
        fileID: file.id,
        name: file.name,
      })
      setLibraryDocs((current) => [imported, ...current.filter((d) => d.id !== imported.id)])
      if (!imported.extraction_version) {
        setActionStatus(`Reading text from ${imported.name}...`)
        await extractDocument(imported.id)
      }
      setActionStatus(`Building course map from ${imported.name}...`)
      const result = await importCourseMap(imported.id)
      await onImportedMap({ mapId: result.mapId, created: result.created, filename: imported.name })
    } catch (err) {
      onError(getErrorMessage(err))
    } finally {
      setActionKey('')
      setActionStatus('')
    }
  }

  const importLMSCourse = async (providerName: string, course: IntegrationCourse) => {
    const account = accountForProvider(providerName)
    if (!account) {
      onError('Connect an account before importing classes.')
      return
    }
    setActionKey(`course:${providerName}:${course.id}`)
    setActionStatus(`Importing syllabus and coursework from ${course.name}...`)
    onError('')
    try {
      const result = await importCourseMapFromLMS({
        provider: providerName,
        account,
        courseID: course.id,
        courseName: course.name,
        courseSection: course.section,
      })
      await onImportedMap({ mapId: result.mapId, created: result.created, filename: result.filename })
    } catch (err) {
      onError(getErrorMessage(err))
    } finally {
      setActionKey('')
      setActionStatus('')
    }
  }

  const mapLibraryDoc = async (doc: IntegrationDocument) => {
    setActionKey(`lib:${doc.id}`)
    onError('')
    try {
      if (!doc.extraction_version) {
        setActionStatus(`Reading text from ${doc.name}...`)
        await extractDocument(doc.id)
      }
      setActionStatus(`Building course map from ${doc.name}...`)
      const result = await importCourseMap(doc.id)
      await onImportedMap({ mapId: result.mapId, created: result.created, filename: doc.name })
    } catch (err) {
      onError(getErrorMessage(err))
    } finally {
      setActionKey('')
      setActionStatus('')
    }
  }

  const isBusy = busy || actionKey !== ''

  return (
    <div className="mt-3 space-y-3 border border-mathua-border bg-mathua-bg p-3 min-w-0">
      {integrationsEnabled && documentsEnabled ? (
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border pb-2">
          <div className="flex flex-wrap gap-1.5" role="group" aria-label="Cloud or library source">
            <button
              type="button"
              onClick={() => setSubView('cloud')}
              disabled={isBusy}
              className={`min-h-[34px] border px-2.5 font-mono text-[11px] ${
                subView === 'cloud' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
              }`}
            >
              Cloud apps ({connections.length})
            </button>
            <button
              type="button"
              onClick={() => setSubView('library')}
              disabled={isBusy}
              className={`min-h-[34px] border px-2.5 font-mono text-[11px] ${
                subView === 'library' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
              }`}
            >
              Document library ({libraryDocs.length})
            </button>
          </div>
          <Link href="/settings/integrations" className="font-mono text-[10px] text-mathua-blue hover:underline">
            Manage connections
          </Link>
        </div>
      ) : null}

      {actionStatus ? (
        <p className="font-mono text-[11px] text-mathua-blue" role="status">
          {actionStatus}
        </p>
      ) : null}

      {subView === 'cloud' && integrationsEnabled ? (
        loadingCloud ? (
          <p className="py-3 font-mono text-xs text-mathua-muted" role="status">
            Loading connected apps...
          </p>
        ) : paused ? (
          <p className="text-xs text-mathua-muted">
            External connections are paused right now. Already-imported files remain available in your Document library.
          </p>
        ) : allCloudProviders.length === 0 ? (
          <div className="space-y-2 text-xs text-mathua-muted">
            <p>No cloud provider is configured on this server yet.</p>
            <Link href="/settings/integrations" className="inline-block font-mono text-[11px] text-mathua-blue hover:underline">
              Open Connected apps
            </Link>
          </div>
        ) : (
          <div className="space-y-3 min-w-0">
            <ul className="space-y-2">
              {allCloudProviders.map((provider) => {
                const providerConns = connections.filter((c) => c.provider === provider.name)
                const isSelected = activeProvider === provider.name
                const isCourseProvider = provider.kind === 'courses'
                return (
                  <li key={provider.name} className="border border-mathua-border bg-mathua-surface p-2.5">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="min-w-0">
                        <p className="font-mono text-xs text-mathua-primary">{provider.label}</p>
                        <p className="font-mono text-[10px] text-mathua-muted">
                          {providerConns.length > 0
                            ? providerConns.length === 1
                              ? 'Connected'
                              : `${providerConns.length} accounts connected`
                            : 'Not connected'}
                        </p>
                      </div>
                      <div className="flex flex-wrap gap-1.5">
                        {providerConns.length > 0 && provider.name === 'google' && googlePicker ? (
                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => void pickFromGoogleDrive()}
                            className="min-h-[34px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue disabled:opacity-50"
                          >
                            {actionKey === 'picker:google' ? 'Opening Picker...' : 'Pick from Google Drive'}
                          </button>
                        ) : null}
                        {providerConns.length > 0 ? (
                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => {
                              if (isSelected) {
                                setActiveProvider('')
                              } else {
                                setActiveProvider(provider.name)
                                if (isCourseProvider) {
                                  setCoursesLoadedFor('')
                                } else {
                                  setBrowseLoadedFor('')
                                }
                              }
                            }}
                            className={`min-h-[34px] border px-2.5 font-mono text-[11px] ${
                              isSelected ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-primary hover:border-mathua-blue'
                            }`}
                          >
                            {isCourseProvider
                              ? isSelected
                                ? 'Hide classes'
                                : 'Browse classes'
                              : isSelected
                                ? 'Hide files'
                                : 'Browse files'}
                          </button>
                        ) : null}
                        <button
                          type="button"
                          disabled={isBusy || !provider.configured}
                          onClick={() => void connectProvider(provider)}
                          className="min-h-[34px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue disabled:opacity-50"
                        >
                          {actionKey === `connect:${provider.name}`
                            ? 'Starting...'
                            : providerConns.length > 0
                              ? 'Connect another'
                              : `Connect ${provider.label}`}
                        </button>
                      </div>
                    </div>

                    {isSelected && providerConns.length > 0 && isCourseProvider ? (
                      <div className="mt-2.5 space-y-2 border-t border-mathua-border pt-2.5">
                        {providerConns.length > 1 ? (
                          <label className="block">
                            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Account</span>
                            <select
                              value={accountForProvider(provider.name)}
                              onChange={(event) => {
                                const nextAccount = event.target.value
                                setSelectedAccounts((current) => ({ ...current, [provider.name]: nextAccount }))
                                setCoursesLoadedFor('')
                                void loadProviderCourses(provider.name, nextAccount, '', false)
                              }}
                              className="mt-1 min-h-[44px] sm:min-h-[36px] w-full border border-mathua-border bg-mathua-bg px-2 font-mono text-sm sm:text-xs text-mathua-primary"
                            >
                              {providerConns.map((conn) => (
                                <option key={conn.external_account_id} value={conn.external_account_id}>
                                  {conn.external_account_id}
                                </option>
                              ))}
                            </select>
                          </label>
                        ) : null}

                        {browseCoursesLoading && browseCourses.length === 0 ? (
                          <p className="py-2 font-mono text-[11px] text-mathua-muted">Reading your classes...</p>
                        ) : browseCourses.length === 0 ? (
                          <p className="py-2 text-xs text-mathua-muted">
                            No active classes are visible in this account.
                          </p>
                        ) : (
                          <ul className="max-h-56 divide-y divide-mathua-border overflow-y-auto border border-mathua-border bg-mathua-bg">
                            {browseCourses.map((course) => (
                              <li key={course.id} className="flex items-center justify-between gap-2 px-2.5 py-2">
                                <div className="min-w-0">
                                  <p className="truncate text-xs text-mathua-primary">{course.name}</p>
                                  {course.section || course.room ? (
                                    <p className="font-mono text-[10px] text-mathua-muted">
                                      {[course.section, course.room].filter(Boolean).join(' · ')}
                                    </p>
                                  ) : null}
                                </div>
                                <button
                                  type="button"
                                  disabled={isBusy}
                                  onClick={() => void importLMSCourse(provider.name, course)}
                                  className="min-h-[32px] shrink-0 border border-mathua-blue px-2.5 font-mono text-[10px] text-mathua-blue disabled:opacity-50"
                                >
                                  {actionKey === `course:${provider.name}:${course.id}` ? 'Importing...' : 'Import and map'}
                                </button>
                              </li>
                            ))}
                          </ul>
                        )}

                        {browseCoursesNext ? (
                          <button
                            type="button"
                            disabled={browseCoursesLoading || isBusy}
                            onClick={() =>
                              void loadProviderCourses(provider.name, accountForProvider(provider.name), browseCoursesNext, true)
                            }
                            className="min-h-[34px] border border-mathua-border px-3 font-mono text-[11px] text-mathua-muted hover:text-mathua-primary disabled:opacity-50"
                          >
                            {browseCoursesLoading ? 'Loading...' : 'Load more classes'}
                          </button>
                        ) : null}
                      </div>
                    ) : null}

                    {isSelected && providerConns.length > 0 && !isCourseProvider ? (
                      <div className="mt-2.5 space-y-2 border-t border-mathua-border pt-2.5">
                        {providerConns.length > 1 ? (
                          <label className="block">
                            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Account</span>
                            <select
                              value={accountForProvider(provider.name)}
                              onChange={(event) => {
                                const nextAccount = event.target.value
                                setSelectedAccounts((current) => ({ ...current, [provider.name]: nextAccount }))
                                setBrowseLoadedFor('')
                                void loadProviderFiles(provider.name, nextAccount, browseQuery, '', false)
                              }}
                              className="mt-1 min-h-[44px] sm:min-h-[36px] w-full border border-mathua-border bg-mathua-bg px-2 font-mono text-sm sm:text-xs text-mathua-primary"
                            >
                              {providerConns.map((conn) => (
                                <option key={conn.external_account_id} value={conn.external_account_id}>
                                  {conn.external_account_id}
                                </option>
                              ))}
                            </select>
                          </label>
                        ) : null}

                        <div className="flex flex-wrap gap-2">
                          <input
                            type="search"
                            value={browseQuery}
                            onChange={(event) => setBrowseQuery(event.target.value)}
                            onKeyDown={(event) => {
                              if (event.key === 'Enter') {
                                event.preventDefault()
                                void loadProviderFiles(provider.name, accountForProvider(provider.name), browseQuery, '', false)
                              }
                            }}
                            placeholder={`Search ${provider.label} files...`}
                            aria-label={`Search ${provider.label} files`}
                            className="min-h-[44px] sm:min-h-[36px] min-w-0 flex-1 border border-mathua-border bg-mathua-bg px-2.5 text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue"
                          />
                          <button
                            type="button"
                            disabled={browseLoading || isBusy}
                            onClick={() =>
                              void loadProviderFiles(provider.name, accountForProvider(provider.name), browseQuery, '', false)
                            }
                            className="min-h-[36px] border border-mathua-border px-3 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                          >
                            {browseLoading ? 'Loading...' : 'Search'}
                          </button>
                        </div>

                        {browseLoading && browseFiles.length === 0 ? (
                          <p className="py-2 font-mono text-[11px] text-mathua-muted">Reading file list...</p>
                        ) : browseFiles.length === 0 ? (
                          <p className="py-2 text-xs text-mathua-muted">
                            {provider.name === 'google'
                              ? googlePicker
                                ? 'Google Drive only lists files you have chosen for Mathua. Use Pick from Google Drive to choose any PDF, DOCX or Google Doc from your Drive.'
                                : 'Google Drive only lists files previously opened with Mathua. You can also import a publicly shared Google Docs link in the From link tab.'
                              : 'No matching files found in this account.'}
                          </p>
                        ) : (
                          <ul className="max-h-56 divide-y divide-mathua-border overflow-y-auto border border-mathua-border bg-mathua-bg">
                            {browseFiles.map((file) => {
                              const isFolder = file.mime_type === FOLDER_MIME
                              return (
                                <li key={file.id} className="flex items-center justify-between gap-2 px-2.5 py-2">
                                  <div className="min-w-0">
                                    <p className="truncate text-xs text-mathua-primary">{file.name}</p>
                                    <p className="font-mono text-[10px] text-mathua-muted">
                                      {[fileKindLabel(file.mime_type), sizeLabel(file.size)].filter(Boolean).join(' · ')}
                                    </p>
                                  </div>
                                  {isFolder ? (
                                    <span className="shrink-0 font-mono text-[10px] text-mathua-muted">Folder</span>
                                  ) : (
                                    <button
                                      type="button"
                                      disabled={isBusy}
                                      onClick={() => void importCloudFile(provider.name, file)}
                                      className="min-h-[32px] shrink-0 border border-mathua-blue px-2.5 font-mono text-[10px] text-mathua-blue disabled:opacity-50"
                                    >
                                      {actionKey === `cloud:${file.id}` ? 'Importing...' : 'Import and map'}
                                    </button>
                                  )}
                                </li>
                              )
                            })}
                          </ul>
                        )}

                        {browseNext ? (
                          <button
                            type="button"
                            disabled={browseLoading || isBusy}
                            onClick={() =>
                              void loadProviderFiles(provider.name, accountForProvider(provider.name), browseQuery, browseNext, true)
                            }
                            className="min-h-[34px] border border-mathua-border px-3 font-mono text-[11px] text-mathua-muted hover:text-mathua-primary disabled:opacity-50"
                          >
                            {browseLoading ? 'Loading...' : 'Load more files'}
                          </button>
                        ) : null}
                      </div>
                    ) : null}
                  </li>
                )
              })}
            </ul>
          </div>
        )
      ) : null}

      {subView === 'library' && documentsEnabled ? (
        loadingLibrary ? (
          <p className="py-3 font-mono text-xs text-mathua-muted" role="status">
            Loading your document library...
          </p>
        ) : libraryDocs.length === 0 ? (
          <div className="space-y-2 py-2 text-xs text-mathua-muted">
            <p>Your document library is empty. Import a file from Cloud apps or manage files in Documents.</p>
            <Link href="/documents" className="inline-block font-mono text-[11px] text-mathua-blue hover:underline">
              Open Document library
            </Link>
          </div>
        ) : (
          <div className="space-y-2.5 min-w-0">
            <input
              type="search"
              value={libraryQuery}
              onChange={(event) => setLibraryQuery(event.target.value)}
              placeholder="Filter library documents..."
              aria-label="Filter library documents"
              className="min-h-[44px] sm:min-h-[36px] w-full border border-mathua-border bg-mathua-surface px-2.5 text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue"
            />

            {pageLibraryDocs.length === 0 ? (
              <p className="py-2 text-xs text-mathua-muted">No library documents match that filter.</p>
            ) : (
              <ul className="divide-y divide-mathua-border border border-mathua-border bg-mathua-surface">
                {pageLibraryDocs.map((doc) => (
                  <li key={doc.id} className="flex items-center justify-between gap-2 px-2.5 py-2">
                    <div className="min-w-0">
                      <p className="truncate text-xs text-mathua-primary">{doc.name}</p>
                      <p className="font-mono text-[10px] text-mathua-muted">
                        {[
                          fileKindLabel(doc.content_type),
                          sizeLabel(doc.size),
                          doc.provider,
                          doc.extraction_version ? 'Text ready' : 'Needs text read',
                        ]
                          .filter(Boolean)
                          .join(' · ')}
                      </p>
                    </div>
                    <button
                      type="button"
                      disabled={isBusy}
                      onClick={() => void mapLibraryDoc(doc)}
                      className="min-h-[32px] shrink-0 border border-mathua-blue px-2.5 font-mono text-[10px] text-mathua-blue disabled:opacity-50"
                    >
                      {actionKey === `lib:${doc.id}` ? 'Mapping...' : 'Map as course'}
                    </button>
                  </li>
                ))}
              </ul>
            )}

            <PaginationBar
              page={safeLibPage}
              pageSize={libPageSize}
              total={filteredLibraryDocs.length}
              onPageChange={setLibraryPage}
              compact
              itemLabel="documents"
            />
          </div>
        )
      ) : null}
    </div>
  )
}
