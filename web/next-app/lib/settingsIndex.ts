export type SettingsTabKey =
  | 'learning'
  | 'profile'
  | 'notifications'
  | 'privacy'
  | 'connections'
  | 'account'
  | 'billing'

export type SettingsGroupKey = 'study' | 'account' | 'connections'

export interface SettingsTabMeta {
  key: SettingsTabKey
  label: string
  group: SettingsGroupKey
  description: string
}

export interface SettingsGroupMeta {
  key: SettingsGroupKey
  label: string
}

export const SETTINGS_GROUPS: SettingsGroupMeta[] = [
  { key: 'study', label: 'Study' },
  { key: 'account', label: 'Account' },
  { key: 'connections', label: 'Connections & billing' },
]

export interface SettingsSearchItem {
  id: string
  tab: SettingsTabKey
  title: string
  description: string
  keywords: string[]
}

export const SETTINGS_TABS: SettingsTabMeta[] = [
  {
    key: 'learning',
    label: 'Learning',
    group: 'study',
    description: 'Answer timer, daily XP target, study plan and scheduled breaks.',
  },
  {
    key: 'notifications',
    label: 'Notifications',
    group: 'study',
    description: 'Channels, study schedules, email digests, quiet hours and push devices.',
  },
  {
    key: 'profile',
    label: 'Profile',
    group: 'account',
    description: 'Display name, recovery email and profile picture.',
  },
  {
    key: 'privacy',
    label: 'Privacy',
    group: 'account',
    description: 'Leaderboard privacy, friends visibility and read-only share links.',
  },
  {
    key: 'account',
    label: 'Account & security',
    group: 'account',
    description: 'Password, linked sign-in providers and irreversible account actions.',
  },
  {
    key: 'connections',
    label: 'Connections & AI',
    group: 'connections',
    description: 'School files, classes and connecting ChatGPT or Claude.',
  },
  {
    key: 'billing',
    label: 'Plan & billing',
    group: 'connections',
    description: 'Current plan, receipts, payment method and subscription status.',
  },
]

export const SETTINGS_ITEMS: SettingsSearchItem[] = [
  {
    id: 'setting-answer-timer',
    tab: 'learning',
    title: 'Show answer timer',
    description: 'Display elapsed time while answering questions.',
    keywords: ['timer', 'clock', 'elapsed', 'time', 'stopwatch'],
  },
  {
    id: 'setting-daily-goal',
    tab: 'learning',
    title: 'Daily XP target',
    description: 'Set how much XP you aim to earn each day.',
    keywords: ['daily goal', 'xp', 'target', 'goal', 'pace'],
  },
  {
    id: 'setting-learning-plan',
    tab: 'learning',
    title: 'Learning plan',
    description: 'Choose destination, weekly pace and rest days.',
    keywords: ['study plan', 'plan', 'destination', 'rest days', 'schedule'],
  },
  {
    id: 'setting-pause-learning',
    tab: 'learning',
    title: 'Pause learning',
    description: 'Freeze your streak and pause reminders for a break.',
    keywords: ['pause', 'break', 'vacation', 'freeze', 'streak'],
  },
  {
    id: 'setting-display-name',
    tab: 'profile',
    title: 'Display name and recovery email',
    description: 'Update your display name, recovery email and email verification.',
    keywords: ['name', 'display name', 'username', 'email', 'recovery email', 'verify', 'verification'],
  },
  {
    id: 'setting-avatar',
    tab: 'profile',
    title: 'Profile picture and avatar',
    description: 'Pick a DiceBear character or upload a custom photo.',
    keywords: ['avatar', 'picture', 'photo', 'upload', 'remove photo', 'dicebear', 'character', 'surprise'],
  },
  {
    id: 'setting-notification-channels',
    tab: 'notifications',
    title: 'Notification channels',
    description: 'Turn in-app, email and browser push notifications on or off.',
    keywords: ['notifications', 'in-app', 'email', 'push', 'browser push', 'channels', 'alerts', 'unsubscribe'],
  },
  {
    id: 'setting-notification-schedule',
    tab: 'notifications',
    title: 'Reminders, study schedule and digests',
    description: 'Configure due reviews, milestones, study days, digest cadence and timezone.',
    keywords: ['reminders', 'review reminder', 'study days', 'digest', 'weekly digest', 'timezone', 'milestones'],
  },
  {
    id: 'setting-quiet-hours',
    tab: 'notifications',
    title: 'Quiet hours and push devices',
    description: 'Mute notifications overnight and manage registered push devices.',
    keywords: ['quiet hours', 'do not disturb', 'mute', 'devices', 'revoke device', 'push devices'],
  },
  {
    id: 'setting-leaderboard-privacy',
    tab: 'privacy',
    title: 'Leaderboard privacy',
    description: 'Show your name, go anonymous or turn leaderboards off.',
    keywords: ['leaderboard', 'anonymous', 'hidden', 'public', 'ranking'],
  },
  {
    id: 'setting-friends-visibility',
    tab: 'privacy',
    title: 'Friends visibility',
    description: 'Control whether friends can see your progress or disable friends.',
    keywords: ['friends', 'social', 'visibility', 'turn off friends'],
  },
  {
    id: 'setting-account-badges',
    tab: 'privacy',
    title: 'Account badge',
    description: 'Show or hide your Contributor or Plus mark on your profile and leaderboards.',
    keywords: ['badge', 'badges', 'contributor', 'plus', 'symbol', 'hide badge', 'show badge'],
  },
  {
    id: 'setting-share-link',
    tab: 'privacy',
    title: 'Share with parent or teacher',
    description: 'Generate or revoke a read-only progress report link.',
    keywords: ['share', 'parent', 'teacher', 'progress link', 'read-only', 'report'],
  },
  {
    id: 'setting-connected-apps',
    tab: 'connections',
    title: 'School files and classes',
    description: 'Connect Google Drive, OneDrive, Google Classroom or Canvas LMS.',
    keywords: ['integrations', 'connected apps', 'google drive', 'onedrive', 'google classroom', 'canvas', 'lms', 'files', 'courses'],
  },
  {
    id: 'setting-ai-connectors',
    tab: 'connections',
    title: 'Connect external AI assistants (MCP)',
    description: 'Connect ChatGPT, Claude, Mistral Le Chat, Gemini CLI, Qwen Code, Kimi Code CLI, Trae, Cursor, VS Code Copilot or OpenCode via read-only MCP.',
    keywords: [
      'chatgpt',
      'claude',
      'mistral',
      'le chat',
      'gemini',
      'qwen',
      'kimi',
      'deepseek',
      'trae',
      'manus',
      'cursor',
      'copilot',
      'opencode',
      'cline',
      'windsurf',
      'mcp',
      'ai',
      'connector',
      'oauth',
      'assistant',
      'sync',
    ],
  },
  {
    id: 'setting-byok-keys',
    tab: 'connections',
    title: 'AI models and providers (BYOK)',
    description: 'Connect OpenRouter, direct AI providers, international inference platforms or local runtimes like Ollama and LM Studio.',
    keywords: [
      'byok',
      'api key',
      'ai key',
      'ai model',
      'provider',
      'gemini',
      'google gemini',
      'openai',
      'anthropic',
      'openrouter',
      'deepseek',
      'groq',
      'mistral',
      'xai',
      'grok',
      'together',
      'fireworks',
      'qwen',
      'zai',
      'glm',
      'minimax',
      'moonshot',
      'kimi',
      'cohere',
      'cerebras',
      'deepinfra',
      'huggingface',
      'nvidia',
      'replicate',
      'litellm',
      'ollama',
      'lm studio',
      'vllm',
      'sglang',
    ],
  },
  {
    id: 'setting-mcp-tokens',
    tab: 'connections',
    title: 'Desktop, IDE and CLI tokens (MCP)',
    description: 'Create read-only personal access tokens for Gemini CLI, VS Code, Cursor or Claude Desktop.',
    keywords: ['mcp', 'token', 'personal access token', 'cursor', 'copilot', 'windsurf', 'gemini cli', 'claude desktop', 'developer'],
  },
  {
    id: 'setting-change-password',
    tab: 'account',
    title: 'Change password',
    description: 'Update your Mathua sign-in password.',
    keywords: ['password', 'security', 'reset password'],
  },
  {
    id: 'setting-connected-accounts',
    tab: 'account',
    title: 'Connected sign-in accounts',
    description: 'Link or disconnect Google, GitHub, Discord, Microsoft or Facebook sign-in.',
    keywords: ['oauth', 'login', 'sign in', 'connected accounts', 'google', 'github', 'discord', 'microsoft', 'facebook', 'merge'],
  },
  {
    id: 'setting-danger-zone',
    tab: 'account',
    title: 'Danger zone: reset progress or delete account',
    description: 'Irreversibly wipe learning progress or permanently delete your account.',
    keywords: ['danger', 'danger zone', 'reset', 'reset progress', 'wipe', 'delete', 'delete account', 'erase', 'remove account'],
  },
  {
    id: 'setting-plan-billing',
    tab: 'billing',
    title: 'Plan, receipts and subscription',
    description: 'Inspect your plan, open the billing portal, update cards or cancel Plus.',
    keywords: ['plan', 'billing', 'subscription', 'plus', 'mathua plus', 'free', 'upgrade', 'cancel', 'cancellation', 'receipts', 'invoices', 'payment', 'card', 'paddle', 'portal'],
  },
]

const TAB_ALIASES: Record<string, SettingsTabKey> = {
  learning: 'learning',
  profile: 'profile',
  notifications: 'notifications',
  privacy: 'privacy',
  connections: 'connections',
  integrations: 'connections',
  byok: 'connections',
  mcp: 'connections',
  account: 'account',
  security: 'account',
  danger: 'account',
  billing: 'billing',
  subscription: 'billing',
}

export function getTabLabel(key: SettingsTabKey): string {
  return SETTINGS_TABS.find((t) => t.key === key)?.label ?? key
}

export function resolveInitialTab(search: string, hash: string): {
  tab: SettingsTabKey
  targetId?: string
} {
  const params = new URLSearchParams(search)
  const rawTab = params.get('tab')?.trim().toLowerCase()
  const rawHash = hash.replace(/^#/, '').trim().toLowerCase()

  if (rawHash) {
    const matchedItem = SETTINGS_ITEMS.find((item) => item.id === rawHash)
    if (matchedItem) return { tab: matchedItem.tab, targetId: matchedItem.id }
    const hashTab = TAB_ALIASES[rawHash]
    if (hashTab) {
      const targetId = rawHash === 'danger' ? 'setting-danger-zone' : undefined
      return { tab: hashTab, targetId }
    }
  }

  if (rawTab && TAB_ALIASES[rawTab]) {
    return { tab: TAB_ALIASES[rawTab] }
  }

  return { tab: 'learning' }
}

export function searchSettingsItems(query: string): SettingsSearchItem[] {
  const normalized = query.trim().toLowerCase()
  if (!normalized) return []
  const tokens = normalized.split(/\s+/).filter(Boolean)

  const scored: { item: SettingsSearchItem; score: number }[] = []

  for (const item of SETTINGS_ITEMS) {
    const title = item.title.toLowerCase()
    const desc = item.description.toLowerCase()
    const tabLabel = getTabLabel(item.tab).toLowerCase()
    const kwText = item.keywords.join(' ').toLowerCase()
    const haystack = `${title} ${desc} ${tabLabel} ${kwText}`

    if (!tokens.every((token) => haystack.includes(token))) continue

    let score = 0
    if (title === normalized) score += 100
    else if (title.startsWith(normalized)) score += 70
    else if (title.includes(normalized)) score += 50
    if (item.keywords.some((kw) => kw.toLowerCase() === normalized)) score += 60
    else if (item.keywords.some((kw) => kw.toLowerCase().includes(normalized))) score += 35
    if (tabLabel.includes(normalized)) score += 20
    if (desc.includes(normalized)) score += 10

    for (const token of tokens) {
      if (title.includes(token)) score += 12
      if (kwText.includes(token)) score += 8
    }

    scored.push({ item, score })
  }

  scored.sort((a, b) => b.score - a.score)
  return scored.map((entry) => entry.item)
}
