'use client'

import { useState } from 'react'
import Link from 'next/link'
import ByokKeysSection from './ByokKeysSection'
import ConnectedAppsPanel from './ConnectedAppsPanel'
import McpTokensSection from './McpTokensSection'
import SettingsCard from './SettingsCard'

interface ConnectionsSettingsProps {
  highlightedId: string
}

export default function ConnectionsSettings({ highlightedId }: ConnectionsSettingsProps) {
  const [byokEnabled, setByokEnabled] = useState(false)

  return (
    <div id="connections" className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-2 border border-mathua-border bg-mathua-code px-4 py-3">
        <p className="text-xs text-mathua-secondary">
          Connect cloud drives, classes, encrypted BYOK AI keys and MCP clients from one place.
        </p>
        <Link
          href="/docs/connections"
          className="shrink-0 font-mono text-xs text-mathua-blue hover:underline"
        >
          Read connections guide →
        </Link>
      </div>

      <SettingsCard
        id="setting-connected-apps"
        title="Connected apps and LMS"
        description="Google Drive, OneDrive, Google Classroom and Canvas LMS."
        bare
        highlighted={highlightedId === 'setting-connected-apps'}
      >
        <ConnectedAppsPanel
          returnTo="/settings?tab=connections"
          renderByok={false}
          onByokEnabledChange={setByokEnabled}
        />
      </SettingsCard>

      {byokEnabled ? (
        <SettingsCard
          id="setting-byok-keys"
          title="AI API keys (BYOK)"
          description="Encrypted keys for Gemini, OpenAI, Anthropic, OpenRouter, DeepSeek, Groq, Mistral or xAI."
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
  )
}
