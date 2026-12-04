'use client'

import { useState } from 'react'
import Link from 'next/link'
import { getMcpEndpointUrl } from '../../lib/api'

type GuideTab = 'web-mcp' | 'desktop-mcp' | 'cloud-files' | 'lms' | 'byok' | 'no-account'

const TABS: { id: GuideTab; label: string; badge: string }[] = [
  { id: 'web-mcp', label: 'Claude Web and ChatGPT', badge: 'OAuth 2.1' },
  { id: 'desktop-mcp', label: 'Claude Desktop and Cursor', badge: 'Access token' },
  { id: 'cloud-files', label: 'Google Drive and OneDrive', badge: 'Files' },
  { id: 'lms', label: 'Classroom and Canvas', badge: 'Classes' },
  { id: 'byok', label: 'Bring your own AI key', badge: 'BYOK' },
  { id: 'no-account', label: 'Links, paste and study brief', badge: 'No login' },
]

const MCP_TOOLS = [
  { name: 'list_course_maps', detail: 'Lists your Course Mapper courses, exam dates and readiness counts (Mathua Plus).' },
  { name: 'get_course_map_gaps', detail: 'Returns unmastered topics, missing prerequisites in DAG order, due reviews and unplaced syllabus lines (Mathua Plus).' },
  { name: 'get_study_plan', detail: 'Reads your active destination study plan or a specific Course Mapper plan with live progress.' },
  { name: 'get_concept_study_guide', detail: 'Returns knowledge-point practice hints, worked examples and prerequisite readiness for any concept.' },
  { name: 'get_due_reviews', detail: 'Lists concepts currently due for spaced-repetition review.' },
  { name: 'get_learning_progress', detail: 'Summarizes mastery counts overall and by mathematical domain.' },
  { name: 'explain_concept_prerequisites', detail: 'Shows direct prerequisites and unlocked concepts for a topic alongside your mastery state.' },
]

export default function ConnectionsGuide() {
  const [active, setActive] = useState<GuideTab>('web-mcp')
  const [copiedKey, setCopiedKey] = useState('')

  const endpointUrl = typeof getMcpEndpointUrl === 'function' ? getMcpEndpointUrl() : 'https://mathua.com/api/mcp'

  const desktopConfigTemplate = JSON.stringify(
    {
      mcpServers: {
        mathua: {
          url: endpointUrl,
          headers: {
            Authorization: 'Bearer mth_pat_paste_your_token_here',
          },
        },
      },
    },
    null,
    2,
  )

  const copyText = async (key: string, value: string) => {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(value)
      }
      setCopiedKey(key)
      setTimeout(() => setCopiedKey(''), 2000)
    } catch {
      // Ignore clipboard permission denials in restricted contexts.
    }
  }

  return (
    <div className="space-y-6 min-w-0">
      <div className="flex flex-wrap gap-2" role="tablist" aria-label="Choose what to connect">
        {TABS.map((tab) => {
          const isSelected = active === tab.id
          return (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={isSelected}
              onClick={() => setActive(tab.id)}
              className={`min-h-[40px] border px-3 py-1.5 text-left font-mono text-xs ${
                isSelected
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue hover:text-mathua-primary'
              }`}
            >
              <span>{tab.label}</span>
              <span className="ml-2 text-[10px] text-mathua-muted">{tab.badge}</span>
            </button>
          )
        })}
      </div>

      {active === 'web-mcp' ? (
        <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4" aria-label="Claude Web and ChatGPT setup">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Remote MCP · OAuth 2.1</p>
            <h2 className="mt-1 text-lg text-mathua-primary">Connect Claude Web or ChatGPT</h2>
            <p className="mt-1 text-sm text-mathua-muted">
              Mathua publishes OAuth 2.1 discovery metadata, so remote web connectors sign you in without manually copying tokens. Access is strictly read-only.
            </p>
          </div>

          <div className="border border-mathua-border bg-mathua-bg p-3 space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Mathua MCP endpoint URL</span>
              <button
                type="button"
                onClick={() => void copyText('endpoint', endpointUrl)}
                className="min-h-[32px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue"
              >
                {copiedKey === 'endpoint' ? 'Copied URL' : 'Copy URL'}
              </button>
            </div>
            <p className="font-mono text-xs text-mathua-primary break-all">{endpointUrl}</p>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="border border-mathua-border bg-mathua-bg p-3.5 space-y-2">
              <h3 className="font-mono text-xs text-mathua-primary">Claude Web</h3>
              <ol className="list-decimal pl-4 space-y-1.5 text-xs text-mathua-secondary">
                <li>Open Claude and go to Settings, then Connectors.</li>
                <li>Click Add custom connector and paste the Mathua MCP endpoint URL above.</li>
                <li>Click Connect. Your browser opens Mathua&apos;s approval screen.</li>
                <li>Sign in if prompted, review the read-only scope and click Approve read-only access.</li>
              </ol>
            </div>
            <div className="border border-mathua-border bg-mathua-bg p-3.5 space-y-2">
              <h3 className="font-mono text-xs text-mathua-primary">ChatGPT</h3>
              <ol className="list-decimal pl-4 space-y-1.5 text-xs text-mathua-secondary">
                <li>Open ChatGPT and go to Settings, then Apps and Connectors.</li>
                <li>Add a new MCP connector and paste the Mathua MCP endpoint URL above.</li>
                <li>Choose OAuth authentication and start the connection.</li>
                <li>Approve read-only access on Mathua to return to ChatGPT.</li>
              </ol>
            </div>
          </div>

          <p className="text-xs text-mathua-muted">
            Every approved web connector appears under <Link href="/settings" className="text-mathua-blue hover:underline">Settings</Link> as an access token so you can see when it was last used or revoke it in one click.
          </p>
        </section>
      ) : null}

      {active === 'desktop-mcp' ? (
        <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4" aria-label="Claude Desktop and Cursor setup">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Local MCP · Personal access token</p>
            <h2 className="mt-1 text-lg text-mathua-primary">Connect Claude Desktop or Cursor</h2>
            <p className="mt-1 text-sm text-mathua-muted">
              Create a scoped personal access token in Settings and paste the generated configuration block into your desktop client.
            </p>
          </div>

          <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary">
            <li>
              Open <Link href="/settings" className="text-mathua-blue hover:underline">Settings</Link> and scroll to Connect AI tools (MCP).
            </li>
            <li>Enter a label such as Claude Desktop or Cursor, choose an expiry (30, 90 or 365 days) and click Create token.</li>
            <li>Click Copy config while the token is displayed. Mathua stores only a SHA-256 hash and cannot show the token again.</li>
            <li>Paste the JSON block into your client config file and restart the app:
              <ul className="mt-1.5 list-disc pl-5 text-xs text-mathua-muted space-y-1">
                <li>Claude Desktop (macOS): <code className="font-mono text-mathua-primary">~/Library/Application Support/Claude/claude_desktop_config.json</code></li>
                <li>Claude Desktop (Windows): <code className="font-mono text-mathua-primary">%APPDATA%\Claude\claude_desktop_config.json</code></li>
                <li>Cursor: <code className="font-mono text-mathua-primary">.cursor/mcp.json</code> (project) or <code className="font-mono text-mathua-primary">~/.cursor/mcp.json</code> (global)</li>
              </ul>
            </li>
          </ol>

          <div className="border border-mathua-border bg-mathua-bg p-3 space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Config template</span>
              <button
                type="button"
                onClick={() => void copyText('desktop-config', desktopConfigTemplate)}
                className="min-h-[32px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue"
              >
                {copiedKey === 'desktop-config' ? 'Copied template' : 'Copy template'}
              </button>
            </div>
            <pre className="overflow-x-auto font-mono text-[11px] text-mathua-primary">{desktopConfigTemplate}</pre>
          </div>

          <div>
            <Link href="/settings" className="inline-flex min-h-[40px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint">
              Open MCP tokens in Settings
            </Link>
          </div>
        </section>
      ) : null}

      {active === 'cloud-files' ? (
        <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4" aria-label="Google Drive and OneDrive setup">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Cloud files · Read only</p>
            <h2 className="mt-1 text-lg text-mathua-primary">Import syllabi from Google Drive or OneDrive</h2>
            <p className="mt-1 text-sm text-mathua-muted">
              Pick PDF, Word or native Google Docs files without downloading them to your computer first.
            </p>
          </div>

          <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary">
            <li>
              Open <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> (or click Add course inside <Link href="/course-mapper" className="text-mathua-blue hover:underline">Course Mapper</Link> and switch to the Cloud / Library tab).
            </li>
            <li>Click Connect Google Drive or Connect OneDrive and approve read-only access on the provider&apos;s own sign-in screen.</li>
            <li>For Google Drive, click Pick from Google Drive to choose any PDF, DOCX or Google Doc. Under the narrow <code className="font-mono text-xs">drive.file</code> permission, Mathua can only see files you explicitly pick.</li>
            <li>Mathua copies the file into your private Document library, reads its text (automatically exporting Google Docs as DOCX) and builds your course map.</li>
          </ol>

          <p className="text-xs text-mathua-muted">
            Your original drive file is never modified. Disconnecting an account removes the stored OAuth token immediately while keeping documents you already imported.
          </p>

          <div className="flex flex-wrap gap-2">
            <Link href="/settings/integrations" className="inline-flex min-h-[40px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint">
              Open Connected apps
            </Link>
            <Link href="/course-mapper" className="inline-flex min-h-[40px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue">
              Open Course Mapper
            </Link>
          </div>
        </section>
      ) : null}

      {active === 'lms' ? (
        <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4" aria-label="Google Classroom and Canvas setup">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Classes · One-click syllabus map</p>
            <h2 className="mt-1 text-lg text-mathua-primary">Import classes from Google Classroom or Canvas LMS</h2>
            <p className="mt-1 text-sm text-mathua-muted">
              Turn an active class syllabus and its published coursework titles straight into a Course Mapper study graph.
            </p>
          </div>

          <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary">
            <li>
              Go to <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> and connect Google Classroom or Canvas LMS.
            </li>
            <li>
              Open <Link href="/course-mapper" className="text-mathua-blue hover:underline">Course Mapper</Link>, click Add course and choose the Cloud / Library tab.
            </li>
            <li>Click Browse classes next to Google Classroom or Canvas LMS.</li>
            <li>Click Import and map beside any active class. Mathua reads the Canvas syllabus body (when available) and published coursework titles, then builds your private course map.</li>
          </ol>

          <p className="text-xs text-mathua-muted">
            Mathua never reads class rosters, grades or student submissions, and it never posts or edits anything in your class.
          </p>

          <div>
            <Link href="/settings/integrations" className="inline-flex min-h-[40px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint">
              Connect Classroom or Canvas
            </Link>
          </div>
        </section>
      ) : null}

      {active === 'byok' ? (
        <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4" aria-label="Bring your own AI key setup">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Encrypted vault · OpenAI, Anthropic or Groq</p>
            <h2 className="mt-1 text-lg text-mathua-primary">Bring your own AI API key</h2>
            <p className="mt-1 text-sm text-mathua-muted">
              Use your own OpenAI, Anthropic or Groq API key for optional Course Mapper AI matching suggestions and the Document Assistant.
            </p>
          </div>

          <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary">
            <li>Create an API key in your OpenAI, Anthropic or Groq dashboard.</li>
            <li>
              Open <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> and scroll to Bring your own AI key.
            </li>
            <li>Click Add key for your provider, paste the key and optionally pick a model name (or keep the default).</li>
            <li>Click Save. Mathua seals the key with AES-256-GCM bound to your account and displays only a short hint afterward.</li>
          </ol>

          <div className="border border-mathua-border bg-mathua-bg p-3 text-xs text-mathua-muted space-y-1">
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-primary">How your key is handled</p>
            <p>Keys are never stored in plaintext, never returned to your browser after saving and sent only to the provider&apos;s official API endpoint. Remove your key anytime with one click.</p>
          </div>

          <div>
            <Link href="/settings/integrations" className="inline-flex min-h-[40px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint">
              Manage AI keys in Connected apps
            </Link>
          </div>
        </section>
      ) : null}

      {active === 'no-account' ? (
        <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4" aria-label="Zero-account workflows">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Zero setup · Works anywhere</p>
            <h2 className="mt-1 text-lg text-mathua-primary">Use links, pasted text or Copy study brief</h2>
            <p className="mt-1 text-sm text-mathua-muted">
              You do not have to connect any external account to use Course Mapper with your syllabus or external AI tutors.
            </p>
          </div>

          <ul className="space-y-3 text-sm text-mathua-secondary">
            <li className="border border-mathua-border bg-mathua-bg p-3">
              <p className="font-mono text-xs text-mathua-primary">From link</p>
              <p className="mt-1 text-xs text-mathua-muted">
                Paste a public HTTPS link to a PDF, DOCX, Markdown file, shared Google Doc, GitHub file or university syllabus webpage inside Course Mapper&apos;s Add course modal.
              </p>
            </li>
            <li className="border border-mathua-border bg-mathua-bg p-3">
              <p className="font-mono text-xs text-mathua-primary">Paste text</p>
              <p className="mt-1 text-xs text-mathua-muted">
                Copy an outline from a PDF, university portal or AI chat and paste it directly into the Paste text tab.
              </p>
            </li>
            <li className="border border-mathua-border bg-mathua-bg p-3">
              <p className="font-mono text-xs text-mathua-primary">Copy study brief</p>
              <p className="mt-1 text-xs text-mathua-muted">
                Inside any course map, click Copy study brief to copy a structured prompt containing your unmastered topics, missing prerequisites and exam target to paste into ChatGPT, Claude or any tutor.
              </p>
            </li>
          </ul>
        </section>
      ) : null}

      <div className="border border-mathua-border bg-mathua-surface p-5 space-y-3">
        <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">What MCP clients can read (7 read-only tools)</h2>
        <dl className="grid gap-2.5 sm:grid-cols-2">
          {MCP_TOOLS.map((tool) => (
            <div key={tool.name} className="border border-mathua-border bg-mathua-bg p-2.5">
              <dt className="font-mono text-xs text-mathua-primary">{tool.name}</dt>
              <dd className="mt-0.5 text-xs text-mathua-muted">{tool.detail}</dd>
            </div>
          ))}
        </dl>
      </div>

      <div className="border border-mathua-border bg-mathua-surface p-5 space-y-2">
        <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Privacy and control</h2>
        <ul className="list-disc pl-5 space-y-1.5 text-xs text-mathua-secondary">
          <li>Every cloud and MCP connection is read-only unless you explicitly trigger an import.</li>
          <li>Your uploaded syllabi, imported classes and API keys stay private to your account and never change Mathua&apos;s shared curriculum.</li>
          <li>Disconnecting an app in <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> or revoking a token in <Link href="/settings" className="text-mathua-blue hover:underline">Settings</Link> takes effect immediately.</li>
        </ul>
      </div>
    </div>
  )
}
