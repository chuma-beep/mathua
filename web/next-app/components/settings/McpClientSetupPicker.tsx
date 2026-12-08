'use client'

import { useState } from 'react'

type EcosystemGroup = 'web' | 'chinese' | 'coding'

interface McpClientSpec {
  id: string
  name: string
  group: EcosystemGroup
  authMode: 'OAuth 2.1' | 'Personal Access Token' | 'OAuth 2.1 or Token' | 'Via compatible MCP client'
  tierNote: string
  configPath?: string
  steps: string[]
  buildSnippet?: (endpointUrl: string, tokenPlaceholder: string) => string
}

const GROUPS: { id: EcosystemGroup; label: string }[] = [
  { id: 'web', label: 'Web and desktop' },
  { id: 'chinese', label: 'Chinese ecosystem' },
  { id: 'coding', label: 'Coding agents and IDEs' },
]

const CLIENTS: McpClientSpec[] = [
  {
    id: 'chatgpt',
    name: 'ChatGPT',
    group: 'web',
    authMode: 'OAuth 2.1',
    tierNote: 'Requires ChatGPT Plus, Pro, Business, Enterprise or Edu with Apps and Connectors enabled.',
    steps: [
      'Open ChatGPT Settings, then go to Apps and Connectors (enable Developer mode if prompted).',
      'Select Create or Add custom MCP server and paste the Mathua MCP URL.',
      'Choose OAuth authentication, sign in to Mathua and click Approve read-only access.',
    ],
  },
  {
    id: 'claude-web',
    name: 'Claude (Web and Desktop)',
    group: 'web',
    authMode: 'OAuth 2.1',
    tierNote: 'Requires Claude Pro, Max, Team or Enterprise for custom remote MCP connectors.',
    steps: [
      'Open Claude Settings, then Customize -> Connectors -> Add custom connector.',
      'Enter Mathua as the name and paste the Mathua MCP URL.',
      'Click Connect, sign in to Mathua and click Approve read-only access.',
    ],
  },
  {
    id: 'mistral-le-chat',
    name: 'Mistral Le Chat',
    group: 'web',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Supports custom Streamable HTTP MCP connectors directly in Le Chat.',
    steps: [
      'In Mistral Le Chat, open Connectors from the sidebar and click Add Connector.',
      'Select Custom MCP Connector and paste the Mathua MCP URL.',
      'Authorize with OAuth 2.1 or supply a Mathua personal access token as a Bearer header.',
    ],
  },
  {
    id: 'manus',
    name: 'Manus',
    group: 'web',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Supports custom remote HTTPS MCP servers in Manus workspace settings.',
    steps: [
      'Open Manus Settings -> Connectors -> Add Connectors -> Custom MCP.',
      'Paste the Mathua MCP URL and choose Streamable HTTP.',
      'Complete OAuth 2.1 sign-in or paste a Mathua personal access token.',
    ],
  },
  {
    id: 'gemini-cli',
    name: 'Google Gemini (CLI and Web)',
    group: 'web',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Gemini CLI supports remote Streamable HTTP MCP everywhere. Gemini web custom MCP is gated by account tier and region.',
    configPath: '~/.gemini/settings.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below (or use OAuth in Gemini CLI).',
      'Add the mathua entry to ~/.gemini/settings.json using httpUrl.',
      'Restart Gemini CLI and run /mcp to confirm Mathua tools are loaded.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              httpUrl: url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'qwen-code',
    name: 'Qwen Code (Alibaba)',
    group: 'chinese',
    authMode: 'Personal Access Token',
    tierNote: 'Official Alibaba Qwen developer CLI. Qwen consumer web chat does not natively accept custom remote MCP URLs.',
    configPath: '~/.qwen/settings.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Add Mathua to ~/.qwen/settings.json with httpUrl and your Bearer header.',
      'Launch qwen and run /mcp to verify the 10 Mathua study tools.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              httpUrl: url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'tongyi-lingma',
    name: 'Tongyi Lingma / Qoder (Alibaba)',
    group: 'chinese',
    authMode: 'Personal Access Token',
    tierNote: 'Supports Streamable HTTP MCP servers inside VS Code and JetBrains extensions.',
    configPath: 'MCP Settings -> Custom Server',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Open Tongyi Lingma or Qoder MCP settings and add a custom HTTP server.',
      'Paste the JSON entry below and refresh the tool list.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              type: 'http',
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'kimi-code',
    name: 'Kimi Code CLI (Moonshot AI)',
    group: 'chinese',
    authMode: 'Personal Access Token',
    tierNote: 'Official Moonshot AI CLI. Kimi consumer web chat does not natively accept custom remote MCP URLs.',
    configPath: '~/.kimi-code/mcp.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Add Mathua to ~/.kimi-code/mcp.json (or via /mcp-config inside Kimi Code).',
      'Reload Kimi Code to discover your Mathua study tools.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'trae',
    name: 'Trae (ByteDance)',
    group: 'chinese',
    authMode: 'Personal Access Token',
    tierNote: 'Official ByteDance AI IDE. Doubao consumer chat does not natively accept custom remote MCP URLs.',
    configPath: '.trae/mcp.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Open Trae Settings -> MCP -> Add manually (or edit .trae/mcp.json).',
      'Paste the Streamable HTTP configuration below and enable Mathua for your agent.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              type: 'http',
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'china-compatible',
    name: 'DeepSeek, GLM, MiniMax, ERNIE and Yuanbao',
    group: 'chinese',
    authMode: 'Via compatible MCP client',
    tierNote: 'These consumer chat apps do not natively let users add custom remote MCP URLs. Use Cherry Studio, OpenCode, Cline or Cursor with your model API key.',
    configPath: 'Cherry Studio / OpenCode / Cline',
    steps: [
      'Configure your DeepSeek, Z.ai (GLM), MiniMax, Baidu Qianfan (ERNIE) or Tencent Hunyuan API key inside Cherry Studio, OpenCode or Cline.',
      'Create a read-only Mathua personal access token under Advanced tools below.',
      'Add Mathua as a Streamable HTTP MCP server with the URL and Authorization: Bearer header.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              type: 'streamableHttp',
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'claude-code',
    name: 'Claude Code CLI',
    group: 'coding',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Official Anthropic CLI with native Streamable HTTP and OAuth 2.1 support.',
    configPath: 'Terminal command',
    steps: [
      'Run the command below in your terminal to add Mathua over Streamable HTTP.',
      'For OAuth 2.1, run /mcp inside Claude Code and approve access in your browser.',
      'Or pass --header "Authorization: Bearer <token>" to authenticate with a personal access token.',
    ],
    buildSnippet: (url, tok) =>
      `# OAuth 2.1 (interactive browser login)\nclaude mcp add --transport http mathua ${url}\n\n# Or with a Personal Access Token\nclaude mcp add --transport http mathua ${url} --header "Authorization: Bearer ${tok}"`,
  },
  {
    id: 'cursor',
    name: 'Cursor',
    group: 'coding',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Native Streamable HTTP and OAuth 2.1 support in Cursor IDE.',
    configPath: '.cursor/mcp.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below (or omit headers to trigger OAuth 2.1).',
      'Save the configuration below to .cursor/mcp.json or ~/.cursor/mcp.json.',
      'Reload Cursor MCP settings to confirm Mathua tools are enabled.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'vscode-copilot',
    name: 'VS Code (GitHub Copilot)',
    group: 'coding',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Uses the servers key with type: "http" in .vscode/mcp.json.',
    configPath: '.vscode/mcp.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below (or let VS Code prompt for OAuth 2.1).',
      'Add the servers block below to .vscode/mcp.json in your workspace.',
      'Open Copilot Chat in Agent mode and start the mathua MCP server.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          servers: {
            mathua: {
              type: 'http',
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'opencode',
    name: 'OpenCode',
    group: 'coding',
    authMode: 'OAuth 2.1 or Token',
    tierNote: 'Open-source coding agent supporting 75+ model providers and remote MCP servers.',
    configPath: 'opencode.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Add the remote mcp entry below to opencode.json in your project or config directory.',
      'Run opencode mcp list to confirm Mathua connects cleanly.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcp: {
            mathua: {
              type: 'remote',
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
              enabled: true,
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'windsurf',
    name: 'Windsurf',
    group: 'coding',
    authMode: 'Personal Access Token',
    tierNote: 'Uses serverUrl for remote Streamable HTTP MCP endpoints.',
    configPath: '~/.codeium/windsurf/mcp_config.json',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Add the mathua entry with serverUrl to ~/.codeium/windsurf/mcp_config.json.',
      'Refresh MCP servers in Windsurf Cascade settings.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              serverUrl: url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'cline-roo',
    name: 'Cline and Roo Code',
    group: 'coding',
    authMode: 'Personal Access Token',
    tierNote: 'Supports Streamable HTTP remote servers with custom Bearer headers.',
    configPath: 'MCP Servers -> Remote Servers',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Open Cline or Roo Code MCP Servers -> Configure MCP Servers.',
      'Add the streamableHttp entry below and save.',
    ],
    buildSnippet: (url, tok) =>
      JSON.stringify(
        {
          mcpServers: {
            mathua: {
              type: 'streamableHttp',
              url,
              headers: {
                Authorization: `Bearer ${tok}`,
              },
            },
          },
        },
        null,
        2,
      ),
  },
  {
    id: 'continue',
    name: 'Continue',
    group: 'coding',
    authMode: 'Personal Access Token',
    tierNote: 'Uses YAML configuration in .continue/mcpServers/ with type: streamable-http.',
    configPath: '.continue/mcpServers/mathua.yaml',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Save the YAML snippet below to .continue/mcpServers/mathua.yaml.',
      'Reload Continue in VS Code or JetBrains.',
    ],
    buildSnippet: (url, tok) =>
      `name: Mathua\nversion: 0.0.1\nschema: v1\nmcpServers:\n  - name: Mathua\n    type: streamable-http\n    url: ${url}\n    requestOptions:\n      headers:\n        Authorization: Bearer ${tok}`,
  },
  {
    id: 'goose',
    name: 'Goose',
    group: 'coding',
    authMode: 'Personal Access Token',
    tierNote: 'Block open-source agent with Streamable HTTP extension support.',
    configPath: '~/.config/goose/config.yaml',
    steps: [
      'Create a read-only personal access token under Advanced tools below.',
      'Add the extension block below under extensions in ~/.config/goose/config.yaml.',
      'Start a new Goose session to discover Mathua tools.',
    ],
    buildSnippet: (url, tok) =>
      `extensions:\n  mathua:\n    name: Mathua\n    type: streamable_http\n    uri: ${url}\n    headers:\n      Authorization: Bearer ${tok}\n    enabled: true`,
  },
]

interface McpClientSetupPickerProps {
  endpointUrl: string
  token?: string
}

export default function McpClientSetupPicker({ endpointUrl, token }: McpClientSetupPickerProps) {
  const [group, setGroup] = useState<EcosystemGroup>('web')
  const [clientId, setClientId] = useState<string>('chatgpt')
  const [copiedSnippet, setCopiedSnippet] = useState(false)

  const groupClients = CLIENTS.filter((c) => c.group === group)
  const selected = groupClients.find((c) => c.id === clientId) || groupClients[0]
  const tokenPlaceholder = token || 'mth_pat_paste_your_token_here'
  const snippet = selected.buildSnippet ? selected.buildSnippet(endpointUrl, tokenPlaceholder) : ''

  const handleGroupChange = (nextGroup: EcosystemGroup) => {
    setGroup(nextGroup)
    const first = CLIENTS.find((c) => c.group === nextGroup)
    if (first) setClientId(first.id)
    setCopiedSnippet(false)
  }

  const handleCopySnippet = async () => {
    if (!snippet) return
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(snippet)
      }
      setCopiedSnippet(true)
      setTimeout(() => setCopiedSnippet(false), 2000)
    } catch {
      /* ignore clipboard denial */
    }
  }

  return (
    <div className="space-y-3 border border-mathua-border bg-mathua-bg p-3.5 min-w-0">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
          Client setup instructions
        </span>
        <div className="flex flex-wrap gap-1" role="tablist" aria-label="External AI client ecosystems">
          {GROUPS.map((g) => {
            const active = g.id === group
            return (
              <button
                key={g.id}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => handleGroupChange(g.id)}
                className={`min-h-[30px] border px-2.5 font-mono text-[11px] transition-colors ${
                  active
                    ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                    : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue'
                }`}
              >
                {g.label}
              </button>
            )
          })}
        </div>
      </div>

      <div className="flex flex-wrap gap-1.5" aria-label="Choose AI client">
        {groupClients.map((c) => {
          const active = c.id === selected.id
          return (
            <button
              key={c.id}
              type="button"
              onClick={() => {
                setClientId(c.id)
                setCopiedSnippet(false)
              }}
              aria-pressed={active}
              className={`min-h-[32px] border px-2.5 font-mono text-[11px] transition-colors ${
                active
                  ? 'border-mathua-blue bg-mathua-surface text-mathua-primary'
                  : 'border-mathua-border bg-mathua-surface text-mathua-muted hover:text-mathua-primary'
              }`}
            >
              {c.name}
            </button>
          )
        })}
      </div>

      <div className="border border-mathua-border bg-mathua-surface p-3 space-y-2.5 min-w-0">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="font-mono text-xs text-mathua-primary">{selected.name}</p>
          <span className="border border-mathua-border bg-mathua-bg px-2 py-0.5 font-mono text-[10px] text-mathua-blue">
            {selected.authMode}
          </span>
        </div>

        <p className="text-[11px] text-mathua-muted leading-relaxed">{selected.tierNote}</p>

        <ol className="list-decimal pl-5 space-y-1 text-xs text-mathua-secondary leading-relaxed">
          {selected.steps.map((step) => (
            <li key={step}>{step}</li>
          ))}
        </ol>

        {snippet ? (
          <div className="pt-1 space-y-1.5 min-w-0">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono text-[10px] text-mathua-muted">
                {selected.configPath || 'Configuration'}
              </span>
              <button
                type="button"
                onClick={() => void handleCopySnippet()}
                className="min-h-[28px] border border-mathua-blue px-2.5 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint"
              >
                {copiedSnippet ? 'Copied snippet' : 'Copy snippet'}
              </button>
            </div>
            <pre className="overflow-x-auto border border-mathua-border bg-mathua-code p-2.5 font-mono text-[11px] text-mathua-primary">
              {snippet}
            </pre>
          </div>
        ) : null}
      </div>
    </div>
  )
}
