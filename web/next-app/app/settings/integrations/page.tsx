'use client'

import { useCallback, useEffect, useState } from 'react'
import Link from 'next/link'
import AppShell from '../../../components/app-shell'
import SectionHeader from '../../../components/SectionHeader'
import Footer from '../../../components/Footer'
import Loading from '../../../components/Loading'
import ByokKeysSection from '../../../components/settings/ByokKeysSection'
import { getConfig, listIntegrations, listIntegrationFiles, listIntegrationCourses, listIntegrationCoursework, startIntegration, disconnectIntegration, importIntegrationFile, importIntegrationFiles, extractDocument, type IntegrationConnection, type IntegrationFile, type IntegrationProvider, type IntegrationCourse, type IntegrationCoursework, type DocumentExtraction } from '../../../lib/api'
import { isLoggedIn } from '../../../lib/auth'

function scopeLabel(scope: string): string {
  switch (scope) {
    case 'https://www.googleapis.com/auth/drive.file':
      return 'Files you choose in Google Drive'
    case 'https://www.googleapis.com/auth/drive':
      return 'All files in Google Drive'
    case 'https://www.googleapis.com/auth/drive.readonly':
      return 'Read all files in Google Drive'
    case 'openid':
      return 'Sign-in identity'
    case 'email':
      return 'Email address'
    case 'profile':
      return 'Basic profile'
    case 'Files.Read':
      return 'Read files you can see in OneDrive'
    case 'User.Read':
      return 'Basic profile'
    case 'offline_access':
      return 'Stay connected until you disconnect'
    case 'https://www.googleapis.com/auth/classroom.courses.readonly':
      return 'Read the classes you belong to'
    case 'https://www.googleapis.com/auth/classroom.coursework.me.readonly':
      return 'Read your own class assignments'
    default:
      return scope
  }
}

function providerLabel(providers: IntegrationProvider[], name: string): string {
  return providers.find(provider => provider.name === name)?.label || name
}

function dateLabel(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

function connectionKey(connection: IntegrationConnection): string {
  return `${connection.provider}:${connection.external_account_id}`
}

function sizeLabel(size?: number): string {
  if (!size || size <= 0) return ''
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${Math.round(size / 1024)} KB`
  return `${(size / (1024 * 1024)).toFixed(1)} MB`
}

function fileKind(mime: string): string {
  switch (mime) {
    case 'application/pdf':
      return 'PDF'
    case 'application/vnd.openxmlformats-officedocument.wordprocessingml.document':
      return 'Word'
    case 'text/plain':
      return 'Text'
    case 'application/vnd.google-apps.folder':
      return 'Folder'
    case 'application/vnd.google-apps.document':
      return 'Google Doc'
    default:
      return mime || 'File'
  }
}

export default function IntegrationsPage() {
  const [enabled, setEnabled] = useState<boolean | null>(null)
  const [byokEnabled, setByokEnabled] = useState(false)
  const [providers, setProviders] = useState<IntegrationProvider[]>([])
  const [connections, setConnections] = useState<IntegrationConnection[]>([])
  const [paused, setPaused] = useState(false)
  const [restricted, setRestricted] = useState(false)
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState('')
  const [confirming, setConfirming] = useState('')
  const [coursesOpen, setCoursesOpen] = useState('')
  const [notice, setNotice] = useState('')
  const [imported, setImported] = useState<{ id: string; name: string } | null>(null)
  const [extracting, setExtracting] = useState(false)
  const [extraction, setExtraction] = useState<DocumentExtraction | null>(null)
  const [error, setError] = useState('')
  const [browsing, setBrowsing] = useState('')
  const [browseName, setBrowseName] = useState('')
  const [browseFiles, setBrowseFiles] = useState<IntegrationFile[]>([])
  const [browseNext, setBrowseNext] = useState('')
  const [browseLoading, setBrowseLoading] = useState(false)
  const [browseError, setBrowseError] = useState('')
  // picked is the batch selection. One file keeps the single-import path so the
  // response still hands back the document the reader card attaches to.
  const [picked, setPicked] = useState<IntegrationFile[]>([])
  const [importing, setImporting] = useState(false)

  const load = useCallback(async () => {
    const data = await listIntegrations()
    setEnabled(data.enabled)
    setPaused(data.paused)
    setProviders(data.providers)
    setConnections(data.connections)
  }, [])

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    const params = new URLSearchParams(window.location.search)
    const connected = params.get('connected')
    if (connected) setNotice(`Connected ${connected}.`)
    const failure = params.get('error')
    if (failure === 'paused') setError('External connections are paused right now. Try again later.')
    else if (failure) setError('The connection did not finish. Nothing was added.')
    getConfig()
      .then(cfg => {
        setByokEnabled(cfg?.byok_enabled === true)
        if (!cfg?.integrations_enabled) {
          setEnabled(false)
          setLoading(false)
          return
        }
        setEnabled(true)
        load()
          .catch(e => setError(e instanceof Error ? e.message : 'Could not load connected apps.'))
          .finally(() => setLoading(false))
      })
      .catch(() => {
        setError('Could not load the connection settings.')
        setLoading(false)
      })
  }, [load])

  const connect = async (provider: IntegrationProvider) => {
    setBusy(`connect:${provider.name}`)
    setError('')
    setNotice('')
    try {
      const result = await startIntegration(provider.name, '/settings/integrations')
      window.location.assign(result.url)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not start the connection.')
      setBusy('')
    }
  }

  const loadFiles = useCallback(
    async (providerName: string, name: string, pageToken: string, append: boolean) => {
      const account = connections.find(row => row.provider === providerName)?.external_account_id
      if (!account) {
        setBrowseError('Connect an account before browsing its files.')
        return
      }
      setBrowseLoading(true)
      setBrowseError('')
      try {
        const data = await listIntegrationFiles(providerName, {
          account,
          name: name.trim() || undefined,
          pageToken: pageToken || undefined,
        })
        const tagged = data.files.map(file => ({ ...file, provider: providerName }))
        setBrowseFiles(current => (append ? [...current, ...tagged] : tagged))
        setBrowseNext(data.next_page_token || '')
      } catch (e) {
        setBrowseError(e instanceof Error ? e.message : 'Could not read the files.')
      } finally {
        setBrowseLoading(false)
      }
    },
    [connections],
  )

  const showBrowse = (providerName: string) => {
    setBrowsing(providerName)
    setPicked([])
    setBrowseName('')
    setBrowseFiles([])
    setBrowseNext('')
    void loadFiles(providerName, '', '', false)
  }

  // togglePicked adds or removes one file from the batch selection. The cap
  // matches the server's limit so the tenth file is the last one accepted.
  const togglePicked = (file: IntegrationFile) => {
    setPicked(current => {
      const already = current.some(row => row.id === file.id)
      if (already) {
        return current.filter(row => row.id !== file.id)
      }
      if (current.length >= 10) return current
      return [...current, file]
    })
  }

  const importSelected = async () => {
    if (picked.length === 0) return
    const providerName = picked[0].provider
    const account = connections.find(row => row.provider === providerName)?.external_account_id
    setImporting(true)
    setError('')
    setNotice('')
    try {
      if (picked.length === 1) {
        const file = picked[0]
        const document = await importIntegrationFile(providerName, {
          account,
          fileID: file.id,
          name: file.name,
        })
        setImported({ id: document.id, name: document.name })
        setExtraction(null)
        setNotice(`Imported ${document.name}. It is in your library.`)
      } else {
        const result = await importIntegrationFiles(providerName, {
          account,
          files: picked.map(file => ({ fileID: file.id, name: file.name })),
        })
        const failed = result.failed.length
        setNotice(
          `Imported ${result.imported.length} of ${picked.length} files.` +
            (failed > 0 ? ` ${failed} could not be imported: ${result.failed.map(row => row.error).join('; ')}` : ''),
        )
        if (result.imported.length > 0) {
          setImported({ id: result.imported[0].id, name: result.imported[0].name })
          setExtraction(null)
        }
      }
      setPicked([])
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not import the files.')
    } finally {
      setImporting(false)
    }
  }

  const extractImported = async () => {
    if (!imported) return
    setExtracting(true)
    setError('')
    try {
      const result = await extractDocument(imported.id)
      setExtraction(result)
      setNotice(
        `Read ${result.page_count} citable ${result.page_count === 1 ? 'page' : 'pages'} from ${imported.name}, version ${result.version}.`,
      )
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not read the text of that document.')
    } finally {
      setExtracting(false)
    }
  }

  const disconnect = async (connection: IntegrationConnection) => {
    const key = connectionKey(connection)
    setBusy(`disconnect:${key}`)
    setError('')
    setNotice('')
    try {
      await disconnectIntegration(connection.provider, connection.external_account_id)
      setConnections(current => current.filter(row => connectionKey(row) !== key))
      setConfirming('')
      setNotice(`Disconnected ${providerLabel(providers, connection.provider)}. It can no longer read your files.`)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not disconnect the account.')
    } finally {
      setBusy('')
    }
  }

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-hidden min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">Connected apps need an account: access is stored per learner.</p>
          <Link href="/login" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Sign in</Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0">
          <Loading label="LOADING CONNECTED APPS" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <span className="flex justify-between items-center mb-4">
            <Link href="/settings" className="text-mathua-secondary text-sm hover:text-mathua-primary">← Settings</Link>
            <Link href="/docs/connections" className="font-mono text-xs text-mathua-blue hover:underline">Connection guide</Link>
          </span>

          <div className="max-w-lg mx-auto mt-8 sm:mt-12 w-full max-w-full min-w-0 px-2 sm:px-0">
            <SectionHeader label="Connected apps" title="Files and courses" />
            <p className="text-mathua-secondary text-sm text-center mt-2 mb-8">
              Connect an account so Mathua can read only the files you choose. Connecting never starts an import by itself.
            </p>

            {!enabled ? (
              <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                <p className="font-mono text-sm text-mathua-primary">Connections are not enabled here.</p>
                <p className="text-mathua-muted text-xs mt-2">
                  This deployment has no external provider configured. Nothing is connected and no account can be read.
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {paused ? (
                  <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                    <p className="font-mono text-sm text-mathua-primary">External connections are paused.</p>
                    <p className="text-mathua-muted text-xs mt-2">
                      This deployment has paused provider access. Nothing you already imported is affected, and stored grants are kept. Actions resume when the pause is lifted.
                    </p>
                  </div>
                ) : null}
                <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Available providers</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    You sign in on the provider&apos;s own page. Mathua never sees your provider password.
                  </p>
                  {providers.length === 0 ? (
                    <p className="font-mono text-[11px] text-mathua-muted mt-3">No provider is configured on this server.</p>
                  ) : (
                    <ul className="mt-3 space-y-3">
                      {providers.map(provider => {
                        const connectedCount = connections.filter(row => row.provider === provider.name).length
                        const key = `connect:${provider.name}`
                        return (
                          <li key={provider.name} className="border border-mathua-border p-3 min-w-0">
                            <div className="flex flex-wrap items-start justify-between gap-3">
                              <div className="min-w-0">
                                <p className="font-mono text-xs text-mathua-primary">{provider.label}</p>
                                <p className="text-mathua-muted text-[11px] mt-0.5 break-words">
                                  {provider.scopes.length > 0
                                    ? provider.scopes.map(scopeLabel).join(' · ')
                                    : provider.kind === 'courses'
                                      ? 'Class list and assignment titles, read only'
                                      : 'Files you choose, read only'}
                                </p>
                                {connectedCount > 0 ? (
                                  <p className="font-mono text-[10px] text-mathua-green mt-1">
                                    {connectedCount === 1 ? 'One account connected' : `${connectedCount} accounts connected`}
                                  </p>
                                ) : null}
                              </div>
                              <div className="flex flex-wrap gap-2">
                                {connectedCount > 0 && provider.kind !== 'courses' ? (
                                  <button
                                    type="button"
                                    onClick={() => showBrowse(provider.name)}
                                    disabled={busy !== ''}
                                    aria-expanded={browsing === provider.name}
                                    className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                                  >
                                    {browsing === provider.name ? 'Hide files' : 'Browse files'}
                                  </button>
                                ) : null}
                                {connectedCount > 0 && provider.kind === 'courses' ? (
                                  <button
                                    type="button"
                                    onClick={() => setCoursesOpen(current => (current === provider.name ? '' : provider.name))}
                                    disabled={busy !== ''}
                                    aria-expanded={coursesOpen === provider.name}
                                    className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                                  >
                                    {coursesOpen === provider.name ? 'Hide classes' : 'Browse classes'}
                                  </button>
                                ) : null}
                                <button
                                  type="button"
                                  onClick={() => void connect(provider)}
                                  disabled={busy !== '' || !provider.configured || paused}
                                  className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                                >
                                  {busy === key ? 'Starting…' : connectedCount > 0 ? 'Connect another account' : `Connect ${provider.label}`}
                                </button>
                              </div>
                            </div>

                            {browsing === provider.name ? (
                              <div className="mt-3 border-t border-mathua-border pt-3 min-w-0">
                                <form
                                  onSubmit={event => {
                                    event.preventDefault()
                                    void loadFiles(provider.name, browseName, '', false)
                                  }}
                                  className="flex flex-wrap gap-2"
                                >
                                  <label className="sr-only" htmlFor={`browse-${provider.name}`}>
                                    Search file names
                                  </label>
                                  <input
                                    id={`browse-${provider.name}`}
                                    value={browseName}
                                    onChange={event => setBrowseName(event.target.value)}
                                    placeholder="Search file names"
                                    className="min-w-0 flex-1 min-h-[44px] bg-mathua-bg border border-mathua-border px-3 font-mono text-xs text-mathua-primary"
                                  />
                                  <button
                                    type="submit"
                                    disabled={browseLoading}
                                    className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                                  >
                                    {browseLoading ? 'Searching…' : 'Search'}
                                  </button>
                                </form>

                                {browseError ? (
                                  <p className="font-mono text-[11px] text-mathua-red mt-2 break-words">{browseError}</p>
                                ) : null}

                                {!browseError && !browseLoading && browseFiles.length === 0 ? (
                                  <p className="font-mono text-[11px] text-mathua-muted mt-3">
                                    No file is visible to this connection. Mathua can see only files you have picked or created through it.
                                  </p>
                                ) : null}

                                {browseFiles.length > 0 ? (
                                  <ul className="mt-3 space-y-1">
                                    {browseFiles.map(file => {
                                      const isSelected = picked.some(row => row.id === file.id)
                                      return (
                                        <li key={file.id}>
                                          <button
                                            type="button"
                                            onClick={() => togglePicked(file)}
                                            aria-pressed={isSelected}
                                            className={`w-full min-h-[44px] text-left border px-3 py-2 min-w-0 ${
                                              isSelected
                                                ? 'border-mathua-blue bg-mathua-blue-faint'
                                                : 'border-mathua-border hover:border-mathua-blue'
                                            }`}
                                          >
                                            <span className="block font-mono text-xs text-mathua-primary break-words">{file.name}</span>
                                            <span className="block font-mono text-[10px] text-mathua-muted mt-0.5">
                                              {[fileKind(file.mime_type), sizeLabel(file.size), dateLabel(file.modified_time)]
                                                .filter(Boolean)
                                                .join(' · ')}
                                            </span>
                                          </button>
                                        </li>
                                      )
                                    })}
                                  </ul>
                                ) : null}

                                {browseNext ? (
                                  <button
                                    type="button"
                                    onClick={() => void loadFiles(provider.name, browseName, browseNext, true)}
                                    disabled={browseLoading}
                                    className="mt-2 min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                                  >
                                    {browseLoading ? 'Loading…' : 'Load more'}
                                  </button>
                                ) : null}

                                {picked.length > 0 ? (
                                  <div className="mt-3 flex flex-wrap items-center gap-3">
                                    <p className="font-mono text-[11px] text-mathua-secondary break-words">
                                      {picked.length === 1 ? `Selected ${picked[0].name}.` : `${picked.length} files selected.`}
                                    </p>
                                    <button
                                      type="button"
                                      onClick={() => void importSelected()}
                                      disabled={importing || busy !== ''}
                                      className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                                    >
                                      {importing
                                        ? 'Importing…'
                                        : picked.length === 1
                                          ? 'Import to library'
                                          : `Import ${picked.length} files`}
                                    </button>
                                  </div>
                                ) : null}

                                {imported ? (
                                  <div className="mt-3 border border-mathua-border p-3 min-w-0">
                                    <p className="font-mono text-xs text-mathua-primary break-words">{imported.name}</p>
                                    <div className="mt-2 flex flex-wrap items-center gap-3">
                                      <button
                                        type="button"
                                        onClick={() => void extractImported()}
                                        disabled={extracting || importing}
                                        className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                                      >
                                        {extracting ? 'Reading…' : 'Read the text'}
                                      </button>
                                      {extraction ? (
                                        <span className="font-mono text-[10px] text-mathua-muted">
                                          Version {extraction.version} · {extraction.page_count}{' '}
                                          {extraction.page_count === 1 ? 'page' : 'pages'} · {extraction.algorithm}
                                        </span>
                                      ) : null}
                                    </div>
                                    {extraction && extraction.pages.length > 0 ? (
                                      <div className="mt-2 min-w-0">
                                        <p className="font-mono text-[10px] text-mathua-muted">
                                          {extraction.pages[0].heading ? `${extraction.pages[0].heading} · ` : ''}
                                          {extraction.pages[0].number > 0 ? `page ${extraction.pages[0].number}` : `section ${extraction.pages[0].ordinal}`}
                                        </p>
                                        <p className="text-mathua-secondary text-[11px] mt-1 break-words">
                                          {extraction.pages[0].text.length > 400
                                            ? `${extraction.pages[0].text.slice(0, 400)}…`
                                            : extraction.pages[0].text}
                                        </p>
                                      </div>
                                    ) : null}
                                    <p className="text-mathua-muted text-[11px] mt-2">
                                      Reading keeps every attempt as its own version, so a later run never replaces text you have already used. A scanned file has no selectable text and needs OCR first.
                                    </p>
                                  </div>
                                ) : null}

                                <p className="text-mathua-muted text-[11px] mt-3">
                                  This list is read-only. Mathua does not open, change or download a file until you import it. An imported file is a copy in your library; the original stays in your drive.
                                </p>
                              </div>
                            ) : null}

                            {coursesOpen === provider.name ? (
                              <CoursesPanel provider={provider} connections={connections} />
                            ) : null}
                          </li>
                        )
                      })}
                    </ul>
                  )}
                </div>

                <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                  <span className="font-mono text-sm text-mathua-primary">Connected accounts</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Disconnecting removes the stored access immediately. Files already imported stay in your library until you delete them.
                  </p>
                  {connections.length === 0 ? (
                    <p className="font-mono text-[11px] text-mathua-muted mt-3">No account is connected.</p>
                  ) : (
                    <ul className="mt-3 space-y-2">
                      {connections.map(connection => {
                        const key = connectionKey(connection)
                        const busyKey = `disconnect:${key}`
                        return (
                          <li key={key} className="border border-mathua-border p-3 min-w-0">
                            <div className="flex flex-wrap items-start justify-between gap-3">
                              <div className="min-w-0">
                                <p className="font-mono text-xs text-mathua-primary">{providerLabel(providers, connection.provider)}</p>
                                <p className="font-mono text-[10px] text-mathua-muted mt-0.5 break-all">Account {connection.external_account_id}</p>
                                <p className="text-mathua-muted text-[11px] mt-1 break-words">
                                  {connection.scopes.length > 0
                                    ? connection.scopes.map(scopeLabel).join(' · ')
                                    : 'Read-only class access'}
                                </p>
                                {connection.updated_at ? (
                                  <p className="font-mono text-[10px] text-mathua-muted mt-1">
                                    Connected {dateLabel(connection.updated_at)}
                                    {connection.expires_at ? ` · Access expires ${dateLabel(connection.expires_at)}` : ''}
                                  </p>
                                ) : null}
                              </div>
                              {confirming === key ? (
                                <div className="flex flex-wrap gap-2">
                                  <button
                                    type="button"
                                    onClick={() => void disconnect(connection)}
                                    disabled={busy === busyKey}
                                    className="min-h-[44px] border border-mathua-red px-3 font-mono text-xs text-mathua-red hover:bg-mathua-red hover:text-white disabled:opacity-50"
                                  >
                                    {busy === busyKey ? 'Disconnecting…' : 'Confirm disconnect'}
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => setConfirming('')}
                                    disabled={busy === busyKey}
                                    className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                                  >
                                    Cancel
                                  </button>
                                </div>
                              ) : (
                                <button
                                  type="button"
                                  onClick={() => setConfirming(key)}
                                  disabled={busy !== ''}
                                  className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
                                >
                                  Disconnect
                                </button>
                              )}
                            </div>
                          </li>
                        )
                      })}
                    </ul>
                  )}
                </div>

                <p className="text-mathua-muted text-[11px] px-1">
                  Mathua reads only the files you select and the classes you choose to view. It does not change anything in your account, and an import is always a separate action.
                </p>
              </div>
            )}

            {byokEnabled ? (
              <div className="mt-6">
                <ByokKeysSection />
              </div>
            ) : null}

            <div role="status" aria-live="polite" className="min-h-[24px] mt-3">
              {notice ? <p className="font-mono text-[11px] text-mathua-green break-words">{notice}</p> : null}
              {error ? <p className="font-mono text-[11px] text-mathua-red break-words">{error}</p> : null}
            </div>
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}

/**
 * CoursesPanel lists the classes one connected account can see, then the
 * published titles in a chosen class. It is read-only on purpose: Classroom
 * materials point at Drive files, and Mathua does not request a Drive scope for
 * this provider, so there is no download or import action here.
 */
function CoursesPanel({ provider, connections }: { provider: IntegrationProvider; connections: IntegrationConnection[] }) {
  const accounts = connections.filter(row => row.provider === provider.name)
  const [account, setAccount] = useState(accounts[0]?.external_account_id ?? '')
  const [courses, setCourses] = useState<IntegrationCourse[]>([])
  const [coursesNext, setCoursesNext] = useState('')
  const [loadingCourses, setLoadingCourses] = useState(true)
  const [courseID, setCourseID] = useState('')
  const [coursework, setCoursework] = useState<IntegrationCoursework[]>([])
  const [courseworkNext, setCourseworkNext] = useState('')
  const [loadingWork, setLoadingWork] = useState(false)
  const [error, setError] = useState('')

  const loadCourses = useCallback(
    async (pageToken: string, append: boolean) => {
      if (!account) return
      setLoadingCourses(true)
      setError('')
      try {
        const page = await listIntegrationCourses(provider.name, {
          account,
          pageToken: pageToken || undefined,
        })
        setCourses(current => (append ? [...current, ...page.courses] : page.courses))
        setCoursesNext(page.next_page_token ?? '')
      } catch (e) {
        setError(e instanceof Error ? e.message : 'Could not read the classes.')
      } finally {
        setLoadingCourses(false)
      }
    },
    [account, provider.name],
  )

  useEffect(() => {
    void loadCourses('', false)
  }, [loadCourses])

  const openCourse = async (course: IntegrationCourse) => {
    setCourseID(course.id)
    setCoursework([])
    setCourseworkNext('')
    setLoadingWork(true)
    setError('')
    try {
      const page = await listIntegrationCoursework(provider.name, { course: course.id, account })
      setCoursework(page.coursework)
      setCourseworkNext(page.next_page_token ?? '')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not read the class work.')
    } finally {
      setLoadingWork(false)
    }
  }

  const moreWork = async () => {
    if (!courseID || !courseworkNext) return
    setLoadingWork(true)
    setError('')
    try {
      const page = await listIntegrationCoursework(provider.name, {
        course: courseID,
        account,
        pageToken: courseworkNext,
      })
      setCoursework(current => [...current, ...page.coursework])
      setCourseworkNext(page.next_page_token ?? '')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not read the class work.')
    } finally {
      setLoadingWork(false)
    }
  }

  const selectedCourse = courses.find(course => course.id === courseID)

  return (
    <div className="mt-3 border-t border-mathua-border pt-3 min-w-0">
      {accounts.length > 1 ? (
        <label className="block font-mono text-[11px] text-mathua-secondary">
          Account
          <select
            value={account}
            onChange={event => {
              setAccount(event.target.value)
              setCourseID('')
              setCoursework([])
            }}
            className="mt-1 block w-full min-h-[44px] bg-mathua-bg border border-mathua-border px-3 font-mono text-xs text-mathua-primary"
          >
            {accounts.map(row => (
              <option key={row.external_account_id} value={row.external_account_id}>
                {row.external_account_id}
              </option>
            ))}
          </select>
        </label>
      ) : null}

      {loadingCourses ? (
        <p className="font-mono text-[11px] text-mathua-muted mt-2">Reading your classes…</p>
      ) : courses.length === 0 ? (
        <p className="font-mono text-[11px] text-mathua-muted mt-2">
          No active class is visible to this connection. Join a class on Classroom and connect the account again.
        </p>
      ) : (
        <ul className="mt-2 space-y-2">
          {courses.map(course => (
            <li key={course.id}>
              <button
                type="button"
                onClick={() => void openCourse(course)}
                aria-pressed={courseID === course.id}
                className={`w-full min-h-[44px] border px-3 py-2 text-left font-mono text-xs ${
                  courseID === course.id
                    ? 'border-mathua-blue text-mathua-blue'
                    : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                }`}
              >
                <span className="block break-words">{course.name}</span>
                {course.section || course.room ? (
                  <span className="block text-[10px] text-mathua-muted mt-0.5 break-words">
                    {[course.section, course.room].filter(Boolean).join(' · ')}
                  </span>
                ) : null}
              </button>
            </li>
          ))}
        </ul>
      )}

      {coursesNext && !loadingCourses ? (
        <button
          type="button"
          onClick={() => void loadCourses(coursesNext, true)}
          className="mt-2 min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
        >
          Load more classes
        </button>
      ) : null}

      {selectedCourse ? (
        <div className="mt-3 border border-mathua-border p-3 min-w-0">
          <p className="font-mono text-[11px] text-mathua-primary break-words">{selectedCourse.name}</p>
          {loadingWork ? (
            <p className="font-mono text-[10px] text-mathua-muted mt-2">Reading the class work…</p>
          ) : coursework.length === 0 ? (
            <p className="font-mono text-[10px] text-mathua-muted mt-2">No published work is visible in this class.</p>
          ) : (
            <ul className="mt-2 space-y-2">
              {coursework.map(work => (
                <li key={work.id} className="min-w-0">
                  <p className="font-mono text-[11px] text-mathua-secondary break-words">{work.title}</p>
                  <p className="font-mono text-[10px] text-mathua-muted mt-0.5 break-words">
                    {[courseworkKind(work.work_type), work.due_date ? `due ${work.due_date}` : '']
                      .filter(Boolean)
                      .join(' · ')}
                  </p>
                  {work.description ? (
                    <p className="text-mathua-muted text-[11px] mt-1 break-words">{work.description}</p>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
          {courseworkNext && !loadingWork ? (
            <button
              type="button"
              onClick={() => void moreWork()}
              className="mt-2 min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
            >
              Load more work
            </button>
          ) : null}
        </div>
      ) : null}

      <p className="text-mathua-muted text-[11px] mt-3">
        Class work is read-only here. Mathua lists titles; it does not open an attachment, read a submission or see a grade.
      </p>

      <div role="status" aria-live="polite" className="min-h-[20px] mt-2">
        {error ? <p className="font-mono text-[11px] text-mathua-red break-words">{error}</p> : null}
      </div>
    </div>
  )
}

function courseworkKind(kind?: string): string {
  switch (kind) {
    case 'ASSIGNMENT':
      return 'Assignment'
    case 'SHORT_ANSWER_QUESTION':
      return 'Short answer'
    case 'MULTIPLE_CHOICE_QUESTION':
      return 'Multiple choice'
    case 'COURSE_WORK_TYPE_UNSPECIFIED':
      return 'Class work'
    case '':
    case undefined:
      return ''
    default:
      return kind
  }
}
