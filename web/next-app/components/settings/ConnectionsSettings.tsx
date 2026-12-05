'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { ChevronDown, ChevronUp } from '../icons'
import { getMcpEndpointUrl } from '../../lib/api'
import ByokKeysSection from './ByokKeysSection'
import ConnectedAppsPanel from './ConnectedAppsPanel'
import McpTokensSection from './McpTokensSection'
import SettingsCard from './SettingsCard'

interface ConnectionsSettingsProps {
  highlightedId: string
}

const ADVANCED_IDS = new Set(['setting-byok-keys', 'setting-mcp-tokens'])

export default function ConnectionsSettings({ highlightedId }: ConnectionsSettingsProps) {
  const [byokEnabled, setByokEnabled] = useState(false)
  const [advancedOpen, setAdvancedOpen] = useState(() => ADVANCED_IDS.has(highlightedId))
  const [copiedLink, setCopiedLink] = useState(false)

  useEffect(() => {
    if (ADVANCED_IDS.has(highlightedId)) {
      setAdvancedOpen(true)
    }
  }, [highlightedId])

  const connectorUrl = typeof getMcpEndpointUrl === 'function' ? getMcpEndpointUrl() : 'https://mathua.com/api/mcp'

  const copyConnectorUrl = async () => {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(connectorUrl)
      }
      setCopiedLink(true)
      setTimeout(() => setCopiedLink(false), 2000)
    } catch {
      /* ignore clipboard denial */
    }
  }

  return (
    <div id="connections" className="space-y-6">
      <SettingsCard
        id="setting-connected-apps"
        title="School files and classes"
        description="Connect Google Drive, OneDrive, Google Classroom or Canvas so Course Mapper can read the syllabi and files you choose."
        bare
        highlighted={highlightedId === 'setting-connected-apps'}
      >
        <ConnectedAppsPanel
          returnTo="/settings?tab=connections"
          renderByok={false}
          onByokEnabledChange={setByokEnabled}
        />
      </SettingsCard>

      <SettingsCard
        id="setting-ai-connectors"
        title="Connect ChatGPT or Claude"
        description="Let ChatGPT or Claude read your Mathua course maps, missing prerequisites, due reviews and study plan so their explanations match what you are studying. Access is read-only and you can disconnect anytime."
        highlighted={highlightedId === 'setting-ai-connectors'}
      >
        <div className="space-y-4">
          <ol className="list-decimal pl-5 space-y-1.5 text-xs text-mathua-secondary leading-relaxed">
            <li>Open your AI app&apos;s Apps or Connectors settings (ChatGPT or Claude).</li>
            <li>Add a custom connection and paste your Mathua connection link below.</li>
            <li>Sign in to Mathua when prompted and click Approve read-only access.</li>
          </ol>

          <div className="flex flex-wrap items-center justify-between gap-3 border border-mathua-border bg-mathua-code px-3.5 py-2.5">
            <div className="min-w-0">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                Mathua connection link
              </p>
              <p className="font-mono text-xs text-mathua-primary break-all mt-0.5">{connectorUrl}</p>
            </div>
            <button
              type="button"
              onClick={() => void copyConnectorUrl()}
              className="shrink-0 min-h-[36px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
            >
              {copiedLink ? 'Copied link' : 'Copy link'}
            </button>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
            <p className="text-[11px] text-mathua-muted">
              Already connected an app? You can view or revoke active connections under Advanced tools below.
            </p>
            <Link
              href="/docs/connections"
              className="shrink-0 font-mono text-xs text-mathua-blue hover:underline"
            >
              Step-by-step guide →
            </Link>
          </div>
        </div>
      </SettingsCard>

      <div className="border-t border-mathua-border pt-5">
        <button
          type="button"
          onClick={() => setAdvancedOpen((open) => !open)}
          aria-expanded={advancedOpen}
          aria-controls="settings-connections-advanced"
          className="flex w-full items-center justify-between gap-3 border border-mathua-border bg-mathua-surface px-4 py-3.5 text-left transition-colors hover:border-mathua-blue"
        >
          <div className="min-w-0">
            <span className="block font-mono text-xs text-mathua-primary">
              Advanced and developer tools
            </span>
            <span className="block text-[11px] text-mathua-muted mt-0.5">
              Personal access tokens for IDE and CLI tools (Gemini CLI, VS Code, Cursor, Claude Desktop) and your own AI API keys.
            </span>
          </div>
          <span className="shrink-0 text-mathua-muted" aria-hidden="true">
            {advancedOpen ? <ChevronUp size={15} isAnimated={false} /> : <ChevronDown size={15} isAnimated={false} />}
          </span>
        </button>

        {advancedOpen ? (
          <div id="settings-connections-advanced" className="mt-5 space-y-6">
            {byokEnabled ? (
              <SettingsCard
                id="setting-byok-keys"
                title="Bring your own AI key"
                description="Store your own API key for Gemini, OpenAI, Anthropic, OpenRouter, DeepSeek, Groq, Mistral or xAI."
                bare
                highlighted={highlightedId === 'setting-byok-keys'}
              >
                <ByokKeysSection />
              </SettingsCard>
            ) : null}

            <SettingsCard
              id="setting-mcp-tokens"
              highlighted={highlightedId === 'setting-mcp-tokens'}
            >
              <McpTokensSection standalone />
            </SettingsCard>
          </div>
        ) : null}
      </div>
    </div>
  )
}
