'use client'

import { useEffect, useRef, useState, type RefObject } from 'react'
import { createPortal } from 'react-dom'
import type { GooglePickerConfig } from '../../lib/api'
import { Close } from '../icons'
import CloudLibraryPanel from './CloudLibraryPanel'

export type UploadSourceTab = 'file' | 'url' | 'text' | 'cloud'

export interface UploadFormProps {
  file: File | null
  onFileChange: (file: File | null) => void
  fileInputRef: RefObject<HTMLInputElement | null>
  sourceUrl?: string
  onSourceUrlChange?: (value: string) => void
  pastedTitle?: string
  onPastedTitleChange?: (value: string) => void
  pastedText?: string
  onPastedTextChange?: (value: string) => void
  integrationsEnabled?: boolean
  documentsEnabled?: boolean
  googlePicker?: GooglePickerConfig | null
  initialTab?: UploadSourceTab
  goalExamDate: string
  onGoalExamDateChange: (value: string) => void
  goalMinutes: string
  onGoalMinutesChange: (value: string) => void
  uploading: boolean
  uploadError: string
  limitText: string
  onUpload: () => void
  onImportUrl?: () => void
  onImportText?: () => void
  onImportedCloudMap?: (result: { mapId: string; created: boolean; filename: string }) => Promise<void> | void
  onSetUploadError?: (message: string) => void
  onClearError?: () => void
  inline?: boolean
  open?: boolean
  onClose?: () => void
}

function UploadFormBody({
  file,
  onFileChange,
  fileInputRef,
  sourceUrl = '',
  onSourceUrlChange,
  pastedTitle = '',
  onPastedTitleChange,
  pastedText = '',
  onPastedTextChange,
  integrationsEnabled = false,
  documentsEnabled = false,
  googlePicker = null,
  initialTab = 'file',
  goalExamDate,
  onGoalExamDateChange,
  goalMinutes,
  onGoalMinutesChange,
  uploading,
  uploadError,
  limitText,
  onUpload,
  onImportUrl,
  onImportText,
  onImportedCloudMap,
  onSetUploadError,
  onClearError,
  onClose,
}: Omit<UploadFormProps, 'inline' | 'open'>) {
  const [dragOver, setDragOver] = useState(false)
  const showCloudTab = Boolean((integrationsEnabled || documentsEnabled) && onImportedCloudMap)
  const [activeTab, setActiveTab] = useState<UploadSourceTab>(
    initialTab === 'cloud' && !showCloudTab ? 'file' : initialTab,
  )
  const prevInitialTab = useRef<UploadSourceTab>(initialTab)
  const userSwitchedTab = useRef(false)

  useEffect(() => {
    if (initialTab !== prevInitialTab.current) {
      prevInitialTab.current = initialTab
      userSwitchedTab.current = false
      setActiveTab(initialTab === 'cloud' && !showCloudTab ? 'file' : initialTab)
      return
    }
    if (!userSwitchedTab.current && initialTab === 'cloud' && showCloudTab) {
      setActiveTab('cloud')
    }
  }, [initialTab, showCloudTab])

  const switchTab = (next: UploadSourceTab) => {
    userSwitchedTab.current = true
    setActiveTab(next)
    onClearError?.()
  }

  const submit = () => {
    if (activeTab === 'url') {
      onImportUrl?.()
      return
    }
    if (activeTab === 'text') {
      onImportText?.()
      return
    }
    onUpload()
  }

  const submitLabel = uploading
    ? activeTab === 'url'
      ? 'Fetching and extracting...'
      : 'Extracting...'
    : activeTab === 'url'
      ? 'Fetch and extract'
      : activeTab === 'text'
        ? 'Extract from text'
        : 'Upload and extract'

  return (
    <div className="min-w-0">
      <div className="flex flex-nowrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1">
          <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Add a course outline</h2>
          <p className="mt-1.5 text-sm text-mathua-muted">
            Upload a file, import a public link or paste an outline from a syllabus or AI chat.
          </p>
        </div>
        {onClose ? (
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            title="Close"
            className="inline-flex h-9 w-9 shrink-0 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
          >
            <Close size={16} />
          </button>
        ) : null}
      </div>

      <div className="mt-3 flex flex-wrap gap-1.5" role="tablist" aria-label="Course outline source">
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'file'}
          onClick={() => switchTab('file')}
          disabled={uploading}
          className={`min-h-[38px] border px-3 font-mono text-xs ${
            activeTab === 'file' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
          }`}
        >
          Upload file
        </button>
        {onImportUrl ? (
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'url'}
            onClick={() => switchTab('url')}
            disabled={uploading}
            className={`min-h-[38px] border px-3 font-mono text-xs ${
              activeTab === 'url' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
            }`}
          >
            From link
          </button>
        ) : null}
        {onImportText ? (
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'text'}
            onClick={() => switchTab('text')}
            disabled={uploading}
            className={`min-h-[38px] border px-3 font-mono text-xs ${
              activeTab === 'text' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
            }`}
          >
            Paste text
          </button>
        ) : null}
        {showCloudTab ? (
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'cloud'}
            onClick={() => switchTab('cloud')}
            disabled={uploading}
            className={`min-h-[38px] border px-3 font-mono text-xs ${
              activeTab === 'cloud' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
            }`}
          >
            Cloud / Library
          </button>
        ) : null}
      </div>

      {activeTab === 'file' ? (
        <>
          <div className="mt-3 flex flex-wrap gap-1.5 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
            <span className="border border-mathua-border px-2 py-0.5">PDF</span>
            <span className="border border-mathua-border px-2 py-0.5">DOCX</span>
            <span className="border border-mathua-border px-2 py-0.5">Markdown</span>
            <span className="border border-mathua-border px-2 py-0.5">Plain text</span>
          </div>

          <div
            onDragOver={(event) => {
              event.preventDefault()
              setDragOver(true)
            }}
            onDragLeave={() => setDragOver(false)}
            onDrop={(event) => {
              event.preventDefault()
              setDragOver(false)
              const dropped = event.dataTransfer.files?.[0]
              if (dropped) onFileChange(dropped)
            }}
            className={`mt-3 border border-dashed p-3 transition-colors ${
              dragOver ? 'border-mathua-blue bg-mathua-bg' : 'border-mathua-border bg-mathua-bg'
            }`}
          >
            <label className="block">
              <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Course document</span>
              <input
                ref={fileInputRef}
                type="file"
                accept="application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document,text/markdown,text/plain,.pdf,.docx,.md,.txt"
                onChange={(event) => onFileChange(event.target.files?.[0] ?? null)}
                className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-surface px-3 py-2 text-sm text-mathua-primary file:mr-3 file:border-0 file:bg-transparent file:font-mono file:text-xs file:text-mathua-blue"
              />
            </label>
            <p className="mt-1.5 font-mono text-[10px] text-mathua-muted break-all">
              {file ? `${file.name} · ${Math.ceil(file.size / 1024)} KB` : 'Drop a file here or browse from your device.'}
            </p>
          </div>
        </>
      ) : null}

      {activeTab === 'url' ? (
        <div className="mt-3 border border-mathua-border bg-mathua-bg p-3">
          <label className="block">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Public HTTPS link</span>
            <input
              type="url"
              value={sourceUrl}
              onChange={(event) => onSourceUrlChange?.(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter' && !uploading) {
                  event.preventDefault()
                  submit()
                }
              }}
              placeholder="https://university.edu/courses/math201-syllabus.pdf"
              className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-surface px-3 py-2 text-sm text-mathua-primary focus:border-mathua-blue"
            />
          </label>
          <p className="mt-2 font-mono text-[10px] text-mathua-muted">
            Supports public PDF, DOCX, Markdown, syllabus webpages, GitHub links and publicly shared Google Docs or Drive links.
          </p>
        </div>
      ) : null}

      {activeTab === 'text' ? (
        <div className="mt-3 space-y-3 border border-mathua-border bg-mathua-bg p-3">
          <label className="block">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Course title (optional)</span>
            <input
              type="text"
              value={pastedTitle}
              onChange={(event) => onPastedTitleChange?.(event.target.value)}
              placeholder="MATH 240 Linear Algebra"
              className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-surface px-3 py-2 text-sm text-mathua-primary focus:border-mathua-blue"
            />
          </label>
          <label className="block">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Syllabus or study outline</span>
            <textarea
              rows={7}
              value={pastedText}
              onChange={(event) => onPastedTextChange?.(event.target.value)}
              placeholder={'# Course Outline\n- Week 1: Limits and continuity\n- Week 2: Derivatives and chain rule\n- Week 3: Definite integrals'}
              className="mt-1 block w-full min-w-0 border border-mathua-border bg-mathua-surface px-3 py-2 font-mono text-xs text-mathua-primary focus:border-mathua-blue"
            />
          </label>
          <p className="font-mono text-[10px] text-mathua-muted">
            Paste plain text, Markdown or an outline copied from ChatGPT, Claude or a course portal.
          </p>
        </div>
      ) : null}

      {activeTab === 'cloud' && showCloudTab && onImportedCloudMap ? (
        <CloudLibraryPanel
          integrationsEnabled={integrationsEnabled}
          documentsEnabled={documentsEnabled}
          googlePicker={googlePicker}
          busy={uploading}
          onImportedMap={onImportedCloudMap}
          onError={(message) => onSetUploadError?.(message)}
        />
      ) : null}

      <div className="mt-3 grid gap-3 sm:grid-cols-2">
        <label className="block">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Exam date (optional)</span>
          <input
            type="date"
            value={goalExamDate}
            onChange={(event) => onGoalExamDateChange(event.target.value)}
            className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 py-2 text-sm text-mathua-primary"
          />
        </label>
        <label className="block">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Minutes per day</span>
          <input
            type="number"
            min={15}
            max={240}
            value={goalMinutes}
            onChange={(event) => onGoalMinutesChange(event.target.value)}
            className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 py-2 text-sm text-mathua-primary"
          />
        </label>
      </div>
      <p className="mt-2 font-mono text-[10px] text-mathua-muted">Optional. You can change both later.</p>
      {uploadError ? <p className="mt-2 text-sm text-mathua-red" role="alert">{uploadError}</p> : null}

      {activeTab !== 'cloud' ? (
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={submit}
            disabled={uploading}
            className="inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue disabled:opacity-50"
          >
            {submitLabel}
          </button>
          {activeTab === 'file' && file ? (
            <button
              type="button"
              onClick={() => {
                onFileChange(null)
                if (fileInputRef.current) fileInputRef.current.value = ''
              }}
              disabled={uploading}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:text-mathua-primary disabled:opacity-50"
            >
              Clear file
            </button>
          ) : null}
          {activeTab === 'url' && sourceUrl ? (
            <button
              type="button"
              onClick={() => onSourceUrlChange?.('')}
              disabled={uploading}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:text-mathua-primary disabled:opacity-50"
            >
              Clear link
            </button>
          ) : null}
          {activeTab === 'text' && (pastedTitle || pastedText) ? (
            <button
              type="button"
              onClick={() => {
                onPastedTitleChange?.('')
                onPastedTextChange?.('')
              }}
              disabled={uploading}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:text-mathua-primary disabled:opacity-50"
            >
              Clear text
            </button>
          ) : null}
        </div>
      ) : null}

      {uploading ? (
        <p className="mt-2 font-mono text-[10px] text-mathua-muted" role="status">
          {activeTab === 'url'
            ? 'Downloading the linked document and extracting its structure. Keep this page open.'
            : 'Reading the document and extracting its structure. Keep this page open.'}
        </p>
      ) : null}
      <p className="mt-4 font-mono text-[10px] text-mathua-muted">
        Limits: {limitText}. Encrypted and macro-enabled files are refused. The file stays private and can be deleted.
      </p>
      <p className="mt-1 font-mono text-[10px] text-mathua-muted">
        With AI assistance, only a compact structural outline is sent to a zero-data-retention provider. It is never used for training, and you review every match.
      </p>
    </div>
  )
}

export default function UploadModal(props: UploadFormProps) {
  const { inline = false, open = false, onClose } = props

  useEffect(() => {
    if (inline || !open || !onClose) return
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [inline, open, onClose])

  if (inline) {
    return (
      <div className="min-w-0 border border-mathua-border bg-mathua-surface p-5">
        <UploadFormBody {...props} onClose={undefined} />
      </div>
    )
  }

  if (!open) return null

  const dialog = (
    <div
      className="fixed inset-0 z-[100] flex items-center justify-center bg-black/50 p-3 sm:p-4"
      role="dialog"
      aria-modal="true"
      aria-label="Add a course outline"
      onClick={(event) => {
        if (event.target === event.currentTarget && onClose) onClose()
      }}
    >
      <div className="max-h-[90dvh] w-full max-w-xl overflow-y-auto border border-mathua-border bg-mathua-surface p-4 sm:p-5 shadow-2xl">
        <UploadFormBody {...props} />
      </div>
    </div>
  )

  return typeof document !== 'undefined' ? createPortal(dialog, document.body) : dialog
}
