'use client'

import { useState } from 'react'
import Link from 'next/link'
import { getMcpEndpointUrl } from '../../lib/api'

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
    <div className="space-y-10 min-w-0">
      <section aria-labelledby="claude-web-chatgpt" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Remote MCP · OAuth 2.1</p>
          <h2 id="claude-web-chatgpt" className="mt-1 text-xl font-normal text-mathua-primary">
            Claude Web and ChatGPT
          </h2>
        </div>
        <p className="text-sm text-mathua-secondary leading-relaxed">
          Mathua publishes OAuth 2.1 discovery metadata, so remote web connectors sign you in without manually copying tokens. Access is strictly read-only.
        </p>

        <div className="border border-mathua-border bg-mathua-surface p-3.5 space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Mathua MCP endpoint URL</span>
            <button
              type="button"
              onClick={() => void copyText('endpoint', endpointUrl)}
              className="min-h-[32px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint"
            >
              {copiedKey === 'endpoint' ? 'Copied URL' : 'Copy URL'}
            </button>
          </div>
          <p className="font-mono text-xs text-mathua-primary break-all">{endpointUrl}</p>
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div className="border border-mathua-border bg-mathua-surface p-4 space-y-2">
            <h3 className="font-mono text-xs text-mathua-primary">Claude Web</h3>
            <ol className="list-decimal pl-4 space-y-1.5 text-xs text-mathua-secondary leading-relaxed">
              <li>Open Claude and go to Settings, then Connectors.</li>
              <li>Click Add custom connector and paste the Mathua MCP endpoint URL above.</li>
              <li>Click Connect. Your browser opens Mathua&apos;s approval screen.</li>
              <li>Sign in if prompted, review the read-only scope and click Approve read-only access.</li>
            </ol>
          </div>
          <div className="border border-mathua-border bg-mathua-surface p-4 space-y-2">
            <h3 className="font-mono text-xs text-mathua-primary">ChatGPT</h3>
            <ol className="list-decimal pl-4 space-y-1.5 text-xs text-mathua-secondary leading-relaxed">
              <li>Open ChatGPT and go to Settings, then Apps and Connectors.</li>
              <li>Add a new MCP connector and paste the Mathua MCP endpoint URL above.</li>
              <li>Choose OAuth authentication and start the connection.</li>
              <li>Approve read-only access on Mathua to return to ChatGPT.</li>
            </ol>
          </div>
        </div>
        <p className="text-xs text-mathua-muted">
          Approved web connectors appear in <Link href="/settings" className="text-mathua-blue hover:underline">Settings</Link> as revocable tokens.
        </p>
      </section>

      <section aria-labelledby="claude-desktop-cursor" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Local MCP · Personal access token</p>
          <h2 id="claude-desktop-cursor" className="mt-1 text-xl font-normal text-mathua-primary">
            Claude Desktop and Cursor
          </h2>
        </div>
        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>
            Open <Link href="/settings" className="text-mathua-blue hover:underline">Settings</Link> and scroll to Connect AI tools (MCP).
          </li>
          <li>Enter a label (such as Claude Desktop or Cursor), pick an expiry (30, 90 or 365 days) and click Create token.</li>
          <li>Click Copy config while the token is shown. Mathua stores only a SHA-256 hash and never displays the token again.</li>
          <li>Paste the JSON block into your client config file and restart the app:
            <ul className="mt-1.5 list-disc pl-5 text-xs text-mathua-muted space-y-1">
              <li>Claude Desktop (macOS): <code className="font-mono text-mathua-primary">~/Library/Application Support/Claude/claude_desktop_config.json</code></li>
              <li>Claude Desktop (Windows): <code className="font-mono text-mathua-primary">%APPDATA%\Claude\claude_desktop_config.json</code></li>
              <li>Cursor: <code className="font-mono text-mathua-primary">.cursor/mcp.json</code> or <code className="font-mono text-mathua-primary">~/.cursor/mcp.json</code></li>
            </ul>
          </li>
        </ol>

        <div className="border border-mathua-border bg-mathua-surface p-3.5 space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Config template</span>
            <button
              type="button"
              onClick={() => void copyText('desktop-config', desktopConfigTemplate)}
              className="min-h-[32px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint"
            >
              {copiedKey === 'desktop-config' ? 'Copied template' : 'Copy template'}
            </button>
          </div>
          <pre className="overflow-x-auto font-mono text-[11px] text-mathua-primary">{desktopConfigTemplate}</pre>
        </div>
      </section>

      <section aria-labelledby="google-drive-onedrive" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Cloud files · Read only</p>
          <h2 id="google-drive-onedrive" className="mt-1 text-xl font-normal text-mathua-primary">
            Google Drive and OneDrive
          </h2>
        </div>
        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>
            Open <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> or click Add course inside <Link href="/course-mapper" className="text-mathua-blue hover:underline">Course Mapper</Link> and switch to Cloud / Library.
          </li>
          <li>Click Connect Google Drive or Connect OneDrive and sign in on the provider&apos;s own page.</li>
          <li>For Google Drive, click Pick from Google Drive to choose any PDF, DOCX or Google Doc. Under the narrow <code className="font-mono text-xs">drive.file</code> scope, Mathua can only see files you explicitly pick.</li>
          <li>Mathua copies the file to your private library, exports native Google Docs as DOCX automatically and builds your course map.</li>
        </ol>
      </section>

      <section aria-labelledby="classroom-canvas" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Classes · One-click syllabus map</p>
          <h2 id="classroom-canvas" className="mt-1 text-xl font-normal text-mathua-primary">
            Google Classroom and Canvas
          </h2>
        </div>
        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>
            Open <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> and connect Google Classroom or Canvas LMS.
          </li>
          <li>
            Open <Link href="/course-mapper" className="text-mathua-blue hover:underline">Course Mapper</Link>, click Add course and open the Cloud / Library tab.
          </li>
          <li>Click Browse classes next to Classroom or Canvas, then click Import and map beside any active class.</li>
        </ol>
        <p className="text-xs text-mathua-muted">
          Mathua reads only class titles, Canvas syllabus text and published coursework titles. It never reads rosters, grades or submissions.
        </p>
      </section>

      <section aria-labelledby="byok" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Encrypted vault · OpenAI, Anthropic or Groq</p>
          <h2 id="byok" className="mt-1 text-xl font-normal text-mathua-primary">
            Bring your own AI key
          </h2>
        </div>
        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>Generate an API key from your OpenAI, Anthropic or Groq account.</li>
          <li>
            Open <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> and scroll to Bring your own AI key.
          </li>
          <li>Click Add key for your provider, paste the key, optionally set a model name and click Save.</li>
        </ol>
        <p className="text-xs text-mathua-muted">
          Keys are sealed with AES-256-GCM bound to your account, never returned to your browser after saving, used only for Course Mapper AI assist and the Document Assistant and sent only to the provider&apos;s official API endpoint.
        </p>
      </section>

      <section aria-labelledby="no-account" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Zero setup · Works anywhere</p>
          <h2 id="no-account" className="mt-1 text-xl font-normal text-mathua-primary">
            Links, paste and study brief
          </h2>
        </div>
        <div className="grid gap-3 sm:grid-cols-3">
          <div className="border border-mathua-border bg-mathua-surface p-3.5">
            <p className="font-mono text-xs text-mathua-primary">From link</p>
            <p className="mt-1 text-xs text-mathua-muted leading-relaxed">
              Paste a public HTTPS PDF, DOCX, shared Google Docs link, GitHub raw link or syllabus webpage in Course Mapper.
            </p>
          </div>
          <div className="border border-mathua-border bg-mathua-surface p-3.5">
            <p className="font-mono text-xs text-mathua-primary">Paste text</p>
            <p className="mt-1 text-xs text-mathua-muted leading-relaxed">
              Copy a syllabus outline from a PDF, portal or chat and paste it straight into Course Mapper.
            </p>
          </div>
          <div className="border border-mathua-border bg-mathua-surface p-3.5">
            <p className="font-mono text-xs text-mathua-primary">Copy study brief</p>
            <p className="mt-1 text-xs text-mathua-muted leading-relaxed">
              Copy your unmastered topics, missing prerequisites and exam date to paste into ChatGPT, Claude or any tutor.
            </p>
          </div>
        </div>
      </section>

      <section aria-labelledby="mcp-tools" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Reference</p>
          <h2 id="mcp-tools" className="mt-1 text-xl font-normal text-mathua-primary">
            What MCP clients can read
          </h2>
        </div>
        <dl className="grid gap-2.5 sm:grid-cols-2">
          {MCP_TOOLS.map((tool) => (
            <div key={tool.name} className="border border-mathua-border bg-mathua-surface p-3">
              <dt className="font-mono text-xs text-mathua-primary">{tool.name}</dt>
              <dd className="mt-1 text-xs text-mathua-muted leading-relaxed">{tool.detail}</dd>
            </div>
          ))}
        </dl>
      </section>

      <section aria-labelledby="privacy" className="space-y-3 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Security</p>
          <h2 id="privacy" className="mt-1 text-xl font-normal text-mathua-primary">
            Privacy and revocation
          </h2>
        </div>
        <ul className="list-disc pl-5 space-y-1.5 text-sm text-mathua-secondary leading-relaxed">
          <li>Every cloud and MCP grant is read-only unless you explicitly trigger an import.</li>
          <li>Uploaded syllabi, imported classes and API keys stay private to your account and never modify Mathua&apos;s shared curriculum.</li>
          <li>Disconnecting an app in <Link href="/settings/integrations" className="text-mathua-blue hover:underline">Connected apps</Link> or revoking a token in <Link href="/settings" className="text-mathua-blue hover:underline">Settings</Link> takes effect immediately.</li>
        </ul>
      </section>
    </div>
  )
}
