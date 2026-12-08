'use client'

import { useState } from 'react'
import Link from 'next/link'
import { getMcpEndpointUrl } from '../../lib/api'
import McpClientSetupPicker from '../settings/McpClientSetupPicker'

const MCP_TOOLS = [
  { name: 'get_learning_profile', detail: 'Reads your display name, username, plan tier, daily XP goal, XP totals, active destination and mastery overview.' },
  { name: 'list_course_maps', detail: 'Lists your Course Mapper courses, exam dates and readiness counts (Mathua Plus).' },
  { name: 'get_course_map_gaps', detail: 'Returns unmastered topics, missing prerequisites in DAG order, due reviews and unplaced syllabus lines (Mathua Plus).' },
  { name: 'get_study_plan', detail: 'Reads your active destination study plan or a specific Course Mapper plan with live progress.' },
  { name: 'get_concept_study_guide', detail: 'Returns knowledge-point practice hints, worked examples and prerequisite readiness for any concept.' },
  { name: 'get_due_reviews', detail: 'Lists concepts currently due for spaced-repetition review.' },
  { name: 'get_learning_progress', detail: 'Summarizes mastery counts overall and by mathematical domain.' },
  { name: 'get_weak_concepts', detail: 'Lists attempted concepts where you currently show weakness or struggle, sorted by weakness score.' },
  { name: 'get_learning_history', detail: 'Reads your sanitized recent learning events (answers recorded, mastery reached, diagnostics, mastery checks and XP adjustments).' },
  { name: 'explain_concept_prerequisites', detail: 'Shows direct prerequisites and unlocked concepts for a topic alongside your mastery state.' },
]

const AI_ECOSYSTEM_GROUPS = [
  {
    name: 'Major direct providers',
    detail: 'OpenAI, Anthropic, Google Gemini, DeepSeek, xAI (Grok), Mistral AI and Cohere via official APIs.',
  },
  {
    name: 'International providers',
    detail: 'Alibaba Cloud Model Studio (Qwen), Z.ai (GLM), MiniMax, Moonshot AI (Kimi), Baidu Qianfan (ERNIE), Tencent Cloud and NVIDIA NIM.',
  },
  {
    name: 'Aggregators and inference platforms',
    detail: 'OpenRouter (first-class discovery and provider attribution), LiteLLM gateways, Groq, Together AI, Fireworks AI, Cerebras, DeepInfra, Novita AI, SiliconFlow, Replicate and Hugging Face.',
  },
  {
    name: 'Self-hosted and local runtimes',
    detail: 'Ollama, vLLM, LM Studio, SGLang and OpenAI-compatible endpoints with custom base URLs, HTTPS enforcement on remote hosts and server-side SSRF protection.',
  },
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
      <section aria-labelledby="remote-mcp" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Remote MCP · OAuth 2.1</p>
          <h2 id="remote-mcp" className="mt-1 text-xl font-normal text-mathua-primary">
            Web AI connectors (OAuth 2.1)
          </h2>
        </div>
        <p className="text-sm text-mathua-secondary leading-relaxed">
          Mathua implements the open Model Context Protocol (MCP) over Streamable HTTP (negotiating protocol versions <code className="font-mono text-xs">2025-11-25</code> through <code className="font-mono text-xs">2024-11-05</code>) with OAuth 2.1 discovery (RFC 9728 and RFC 8414), PKCE S256, RFC 8707 resource indicator checks and RFC 7009 token revocation. Any web AI app that supports remote MCP connectors can connect without manually copying tokens.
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

        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>Open your AI app&apos;s Connectors or MCP settings (for example ChatGPT under Settings / Apps and Connectors, Claude under Customize / Connectors, Mistral Le Chat under Connectors or Manus under Settings / Connectors).</li>
          <li>Add a custom remote MCP server and paste the endpoint URL above.</li>
          <li>Choose OAuth authentication and start connecting. Your browser opens Mathua&apos;s read-only approval screen.</li>
          <li>Sign in if prompted, confirm the callback URL and <code className="font-mono text-xs">read:study</code> scope and click Approve read-only access.</li>
        </ol>

        <p className="text-xs text-mathua-muted">
          Every approved web connector appears in <Link href="/settings?tab=connections#setting-mcp-tokens" className="text-mathua-blue hover:underline">Settings → Connections &amp; AI</Link> so you can inspect last-used dates or revoke access in one click.
        </p>
      </section>

      <section aria-labelledby="local-mcp" className="space-y-4 scroll-mt-24">
        <div className="border-b border-mathua-border pb-2">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Local MCP · Personal access token</p>
          <h2 id="local-mcp" className="mt-1 text-xl font-normal text-mathua-primary">
            Desktop, IDE and CLI AI tools
          </h2>
        </div>
        <p className="text-sm text-mathua-secondary leading-relaxed">
          Use a scoped personal access token to connect any local or international MCP client: Claude Code, Gemini CLI, VS Code (GitHub Copilot), Cursor, Windsurf, OpenCode, Cline, Roo Code, Continue, Goose, Qwen Code, Tongyi Lingma, Kimi Code CLI, Trae or Cherry Studio (for DeepSeek, GLM, MiniMax, ERNIE and Tencent models).
        </p>
        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>
            Open <Link href="/settings?tab=connections#setting-mcp-tokens" className="text-mathua-blue hover:underline">Settings → Connections &amp; AI</Link> and go to Connect AI tools (MCP).
          </li>
          <li>Enter a label (such as Qwen Code, Kimi Code, VS Code or Cursor), pick an expiry (30, 90 or 365 days) and click Create token.</li>
          <li>Pick your client in the setup switcher or click Copy config while the token is displayed. Mathua stores only a SHA-256 hash and cannot show the token again.</li>
          <li>Paste the entry into your client&apos;s MCP config file and reload:
            <ul className="mt-1.5 list-disc pl-5 text-xs text-mathua-muted space-y-1">
              <li>Gemini CLI and Qwen Code: <code className="font-mono text-mathua-primary">~/.gemini/settings.json</code> or <code className="font-mono text-mathua-primary">~/.qwen/settings.json</code> (using <code className="font-mono">httpUrl</code>)</li>
              <li>VS Code (GitHub Copilot): <code className="font-mono text-mathua-primary">.vscode/mcp.json</code> (under <code className="font-mono">servers</code> with <code className="font-mono">type: &quot;http&quot;</code>)</li>
              <li>Cursor and Kimi Code CLI: <code className="font-mono text-mathua-primary">.cursor/mcp.json</code> or <code className="font-mono text-mathua-primary">~/.kimi-code/mcp.json</code></li>
              <li>Trae and Tongyi Lingma: <code className="font-mono text-mathua-primary">.trae/mcp.json</code> or extension MCP settings (<code className="font-mono">type: &quot;http&quot;</code>)</li>
              <li>OpenCode: <code className="font-mono text-mathua-primary">opencode.json</code> (under <code className="font-mono">mcp</code> with <code className="font-mono">type: &quot;remote&quot;</code>)</li>
              <li>Windsurf: <code className="font-mono text-mathua-primary">~/.codeium/windsurf/mcp_config.json</code> (using <code className="font-mono">serverUrl</code>)</li>
              <li>Cline, Roo Code, Cherry Studio, Continue and Goose: add a Streamable HTTP server with the endpoint URL and <code className="font-mono">Authorization: Bearer &lt;token&gt;</code> header.</li>
            </ul>
          </li>
        </ol>

        <McpClientSetupPicker endpointUrl={endpointUrl} />

        <div className="border border-mathua-border bg-mathua-surface p-3.5 space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Standard MCP config template</span>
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
            Open <Link href="/settings?tab=connections#setting-connected-apps" className="text-mathua-blue hover:underline">Settings → Connections &amp; AI</Link> or click Add course inside <Link href="/course-mapper" className="text-mathua-blue hover:underline">Course Mapper</Link> and switch to Cloud / Library.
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
            Open <Link href="/settings?tab=connections#setting-connected-apps" className="text-mathua-blue hover:underline">Settings → Connections &amp; AI</Link> and connect Google Classroom or Canvas LMS.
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
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Encrypted vault · 30 AI providers, aggregators and local runtimes</p>
          <h2 id="byok" className="mt-1 text-xl font-normal text-mathua-primary">
            Bring your own AI key
          </h2>
        </div>
        <p className="text-sm text-mathua-secondary leading-relaxed">
          Connect your own API keys, OpenRouter or LiteLLM gateways or self-hosted endpoints to power the Socratic Tutor, optional Course Mapper AI matching suggestions and the Document Assistant. You can manage providers in Settings or switch models directly from the inline AI model button inside Socratic Tutor and Course Mapper.
        </p>
        <div className="grid gap-2.5 sm:grid-cols-2">
          {AI_ECOSYSTEM_GROUPS.map((g) => (
            <div key={g.name} className="border border-mathua-border bg-mathua-surface p-3">
              <span className="font-mono text-xs text-mathua-primary">{g.name}</span>
              <p className="mt-1 text-xs text-mathua-muted leading-relaxed">{g.detail}</p>
            </div>
          ))}
        </div>
        <ol className="list-decimal pl-5 space-y-2 text-sm text-mathua-secondary leading-relaxed">
          <li>Generate an API key in your chosen provider or aggregator dashboard (or prepare your local runtime endpoint).</li>
          <li>
            Open <Link href="/settings?tab=connections#setting-ai-providers" className="text-mathua-blue hover:underline">Settings → Connections &amp; AI</Link> (or click the inline AI model button where AI is offered).
          </li>
          <li>Choose a provider, save your credentials, test the connection and assign preferred models per task.</li>
        </ol>
        <p className="text-xs text-mathua-muted">
          Keys are sealed with AES-256-GCM bound to your account, never returned to your browser after saving and sent only to the configured endpoint. Mathua enforces strict capability checks and never silently substitutes a different provider without your consent.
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
              Copy your unmastered topics, missing prerequisites and exam date to paste into Gemini, Perplexity, DeepSeek, Grok, NotebookLM, Mistral Le Chat, ChatGPT, Claude or a human tutor.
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
          <li>Disconnecting an app or revoking a token in <Link href="/settings?tab=connections" className="text-mathua-blue hover:underline">Settings → Connections &amp; AI</Link> takes effect immediately.</li>
        </ul>
      </section>
    </div>
  )
}
