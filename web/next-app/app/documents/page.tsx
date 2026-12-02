'use client'

import { useCallback, useEffect, useState } from 'react'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import {
  deleteDocument,
  enqueueDocumentExtraction,
  extractDocument,
  getConfig,
  getDocumentExtraction,
  getDocumentExtractionJob,
  importCourseMap,
  listDocuments,
  type DocumentExtraction,
  type IntegrationDocument,
} from '../../lib/api'
import { isLoggedIn } from '../../lib/auth'

function typeLabel(contentType: string): string {
  switch (contentType) {
    case 'application/pdf':
      return 'PDF'
    case 'application/vnd.openxmlformats-officedocument.wordprocessingml.document':
      return 'Word'
    case 'text/markdown':
      return 'Markdown'
    case 'text/plain':
      return 'Text'
    default:
      return contentType
  }
}

function sizeLabel(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return ''
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

/**
 * The server enforces the Course Mapper capability on the library, so a Free
 * learner gets a 403 with a terse wire message. Name the plan instead, because
 * the learner can act on a plan and cannot act on an error code.
 */
function libraryError(e: unknown, fallback: string): string {
  const message = e instanceof Error ? e.message : ''
  if (message.includes('capability not available')) {
    return 'The document library needs Mathua Plus. Open the upgrade page to see plans.'
  }
  return message || fallback
}

function dateLabel(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

export default function DocumentsPage() {
  const [restricted, setRestricted] = useState(false)
  const [loading, setLoading] = useState(true)
  const [enabled, setEnabled] = useState(true)
  const [documents, setDocuments] = useState<IntegrationDocument[]>([])
  const [busy, setBusy] = useState('')
  const [confirming, setConfirming] = useState('')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [extraction, setExtraction] = useState<DocumentExtraction | null>(null)
  const [extractionFor, setExtractionFor] = useState('')
  const [jobsEnabled, setJobsEnabled] = useState(false)
  const [pageIndex, setPageIndex] = useState(0)

  const load = useCallback(async () => {
    const rows = await listDocuments()
    setDocuments(rows)
  }, [])

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    getConfig()
      .then(cfg => {
        setJobsEnabled(cfg?.jobs_enabled === true)
        if (cfg && cfg.documents_enabled === false) {
          setEnabled(false)
          setLoading(false)
          return
        }
        load()
          .catch(e => setError(libraryError(e, 'Could not load your documents.')))
          .finally(() => setLoading(false))
      })
      .catch(() => {
        setError('Could not load the document settings.')
        setLoading(false)
      })
  }, [load])

  const showResult = (doc: IntegrationDocument, result: DocumentExtraction) => {
    setExtraction(result)
    setPageIndex(0)
    setExtractionFor(doc.id)
    setDocuments(current =>
      current.map(row =>
        row.id === doc.id ? { ...row, extraction_version: `v${result.version}` } : row,
      ),
    )
    setNotice(`Read ${doc.name}. Version ${result.version}, ${result.page_count} page(s).`)
  }

  // The background form queues the run and waits for the worker. It is only
  // offered when the server reports a worker, because an unclaimed job would
  // look like a stalled page.
  const readInBackground = async (doc: IntegrationDocument) => {
    setBusy(`queue:${doc.id}`)
    setError('')
    setNotice('')
    try {
      let job = await enqueueDocumentExtraction(doc.id)
      const deadline = Date.now() + 120_000
      while (job.status !== 'succeeded' && job.status !== 'dead') {
        if (Date.now() > deadline) {
          setNotice(`${doc.name} is still being read. It will finish in the background; open it again later.`)
          return
        }
        await new Promise(resolve => setTimeout(resolve, 1500))
        const next = await getDocumentExtractionJob(doc.id)
        if (!next) break
        job = next
      }
      if (job.status === 'dead') {
        setError(job.last_error ? `The background read stopped: ${job.last_error}` : 'The background read stopped.')
        return
      }
      const result = await getDocumentExtraction(doc.id)
      if (!result) {
        setError('The read finished but its text is not available. Read the text again.')
        return
      }
      showResult(doc, result)
    } catch (e) {
      setError(libraryError(e, 'Could not read that file in the background.'))
    } finally {
      setBusy('')
    }
  }

  const mapAsCourse = async (doc: IntegrationDocument) => {
    setBusy(`map:${doc.id}`)
    setError('')
    setNotice('')
    try {
      const result = await importCourseMap(doc.id)
      setNotice(
        result.created
          ? `Course map created from ${doc.name}. Open Courses to check the topics.`
          : `A course map for ${doc.name} already exists. It was left unchanged.`,
      )
    } catch (e) {
      setError(libraryError(e, 'Could not build a course map from this file.'))
    } finally {
      setBusy('')
    }
  }

  const readDocument = async (doc: IntegrationDocument) => {
    setBusy(`read:${doc.id}`)
    setError('')
    setNotice('')
    try {
      const result = doc.extraction_version
        ? await getDocumentExtraction(doc.id)
        : await extractDocument(doc.id)
      if (!result) {
        setError('That read is not available any more. Read the text again.')
        return
      }
      showResult(doc, result)
    } catch (e) {
      setError(libraryError(e, 'Could not read that file.'))
    } finally {
      setBusy('')
    }
  }

  const removeDocument = async (doc: IntegrationDocument) => {
    setBusy(`delete:${doc.id}`)
    setError('')
    setNotice('')
    try {
      await deleteDocument(doc.id)
      setDocuments(current => current.filter(row => row.id !== doc.id))
      if (extractionFor === doc.id) {
        setExtraction(null)
        setExtractionFor('')
      }
      setConfirming('')
      setNotice(`Deleted ${doc.name}. Its stored copy is gone.`)
    } catch (e) {
      setError(libraryError(e, 'Could not delete that document.'))
    } finally {
      setBusy('')
    }
  }

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-hidden min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">Your documents belong to your account.</p>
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
          <Loading label="LOADING DOCUMENTS" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <div className="max-w-2xl mx-auto mt-4 sm:mt-8 w-full max-w-full min-w-0">
            <SectionHeader label="Documents" title="Your library" />
            <p className="text-mathua-secondary text-sm text-center mt-2 mb-8">
              Files you imported from a connected account. Mathua keeps its own copy, so a later change in the source cannot alter what you already read.
            </p>

            {!enabled ? (
              <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                <p className="font-mono text-sm text-mathua-primary">The library is not enabled here.</p>
                <p className="text-mathua-muted text-xs mt-2">
                  This deployment has no document storage configured. Nothing can be imported and nothing is stored.
                </p>
              </div>
            ) : documents.length === 0 ? (
              <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                <p className="font-mono text-sm text-mathua-primary">No document yet.</p>
                <p className="text-mathua-muted text-xs mt-2">
                  Import a file from a connected account and it appears here.
                </p>
                <Link
                  href="/settings/integrations"
                  className="mt-3 inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                >
                  Connect an account
                </Link>
              </div>
            ) : (
              <div className="space-y-3">
                {documents.map(doc => {
                  const key = doc.id
                  const busyRead = busy === `read:${key}`
                  const busyDelete = busy === `delete:${key}`
                  const meta = [typeLabel(doc.content_type), sizeLabel(doc.size), dateLabel(doc.updated_at)]
                    .filter(Boolean)
                    .join(' · ')
                  return (
                    <div key={key} className="bg-mathua-surface border border-mathua-border rounded-none p-4 min-w-0">
                      <div className="flex flex-wrap items-start justify-between gap-3">
                        <div className="min-w-0">
                          <p className="font-mono text-xs text-mathua-primary break-words">{doc.name}</p>
                          <p className="text-mathua-muted text-[11px] mt-0.5 break-words">{meta}</p>
                          <p className="font-mono text-[10px] text-mathua-muted mt-1 break-all">
                            {doc.provider} · {doc.external_id}
                          </p>
                          <p className="font-mono text-[10px] mt-1">
                            {doc.extraction_version ? (
                              <span className="text-mathua-green">Text read: {doc.extraction_version}</span>
                            ) : (
                              <span className="text-mathua-muted">Not read yet</span>
                            )}
                          </p>
                        </div>
                        <div className="flex flex-wrap gap-2">
                          <button
                            type="button"
                            onClick={() => void readDocument(doc)}
                            disabled={busy !== ''}
                            className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                          >
                            {busyRead ? 'Reading…' : doc.extraction_version ? 'Show the text' : 'Read the text'}
                          </button>
                          {jobsEnabled && !doc.extraction_version ? (
                            <button
                              type="button"
                              onClick={() => void readInBackground(doc)}
                              disabled={busy !== ''}
                              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                            >
                              {busy === `queue:${key}` ? 'Queueing…' : 'Read in the background'}
                            </button>
                          ) : null}
                          {doc.extraction_version ? (
                            <button
                              type="button"
                              onClick={() => void mapAsCourse(doc)}
                              disabled={busy !== ''}
                              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                            >
                              {busy === `map:${key}` ? 'Building…' : 'Map as a course'}
                            </button>
                          ) : null}
                          {confirming === key ? (
                            <>
                              <button
                                type="button"
                                onClick={() => void removeDocument(doc)}
                                disabled={busyDelete}
                                className="min-h-[44px] border border-mathua-red px-3 font-mono text-xs text-mathua-red hover:bg-mathua-red hover:text-white disabled:opacity-50"
                              >
                                {busyDelete ? 'Deleting…' : 'Confirm delete'}
                              </button>
                              <button
                                type="button"
                                onClick={() => setConfirming('')}
                                disabled={busyDelete}
                                className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                              >
                                Cancel
                              </button>
                            </>
                          ) : (
                            <button
                              type="button"
                              onClick={() => setConfirming(key)}
                              disabled={busy !== ''}
                              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
                            >
                              Delete
                            </button>
                          )}
                        </div>
                      </div>
                    </div>
                  )
                })}
              </div>
            )}

            {extraction && extraction.pages.length > 0 ? (
              <div className="mt-4 bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 min-w-0">
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                  <span className="font-mono text-sm text-mathua-primary">Extracted text</span>
                  <span className="font-mono text-[10px] text-mathua-muted">
                    Version {extraction.version} · {extraction.page_count} page(s) · {extraction.algorithm}
                  </span>
                </div>

                {(() => {
                  const page = extraction.pages[Math.min(pageIndex, extraction.pages.length - 1)]
                  const label = page.heading
                    ? page.heading
                    : page.number > 0
                      ? `Page ${page.number}`
                      : `Section ${page.ordinal}`
                  return (
                    <div className="mt-3 min-w-0">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <p className="font-mono text-[10px] text-mathua-muted">{label}</p>
                        <p className="font-mono text-[10px] text-mathua-muted">
                          {pageIndex + 1} of {extraction.pages.length}
                        </p>
                      </div>
                      <div
                        className="mt-2 border border-mathua-border p-3 max-h-[60vh] overflow-y-auto min-w-0"
                        role="region"
                        aria-label={`Extracted text, ${label}`}
                      >
                        <p className="text-mathua-primary text-sm whitespace-pre-line break-words">{page.text}</p>
                      </div>
                      <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
                        <button
                          type="button"
                          onClick={() => setPageIndex(index => Math.max(0, index - 1))}
                          disabled={pageIndex === 0}
                          className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                        >
                          Previous
                        </button>
                        <button
                          type="button"
                          onClick={() => setPageIndex(index => Math.min(extraction.pages.length - 1, index + 1))}
                          disabled={pageIndex >= extraction.pages.length - 1}
                          className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                        >
                          Next
                        </button>
                      </div>
                    </div>
                  )
                })()}

                <p className="text-mathua-muted text-[11px] mt-3">
                  Every read is stored as its own version, and each page keeps the digest of the text it was read from. A scanned file needs OCR before it has any text.
                </p>
              </div>
            ) : null}

            <div role="status" aria-live="polite" className="min-h-[24px] mt-3">
              {notice ? <p className="font-mono text-[11px] text-mathua-green break-words">{notice}</p> : null}
              {error ? <p className="font-mono text-[11px] text-mathua-red break-words">{error}</p> : null}
            </div>

            {enabled ? (
              <p className="text-mathua-muted text-[11px] px-1 mt-2">
                Deleting removes Mathua&apos;s copy and the text read from it. The file in your own account is untouched.{' '}
                <Link href="/settings/integrations" className="text-mathua-blue hover:text-mathua-blue-hover">
                  Import another file
                </Link>
                .
              </p>
            ) : null}
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
