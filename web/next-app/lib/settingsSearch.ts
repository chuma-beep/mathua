export interface SettingsSectionMeta {
  id: string
  label: string
  description: string
  danger?: boolean
  keywords: string[]
}

export const SETTINGS_SECTIONS: SettingsSectionMeta[] = [
  {
    id: 'learning',
    label: 'Learning',
    description: 'Timer, daily XP target, study plan and scheduled breaks.',
    keywords: [
      'timer',
      'answer timer',
      'elapsed time',
      'daily goal',
      'daily xp',
      'xp target',
      'learning plan',
      'study plan',
      'goal',
      'pause',
      'pause learning',
      'break',
      'vacation',
      'freeze',
      'streak',
    ],
  },
  {
    id: 'profile',
    label: 'Profile',
    description: 'Your display name, recovery email and profile picture. Username stays the same.',
    keywords: [
      'display name',
      'name',
      'username',
      'recovery email',
      'email',
      'verify email',
      'verification',
      'avatar',
      'profile picture',
      'photo',
      'upload photo',
      'remove photo',
      'dicebear',
      'character',
      'surprise me',
    ],
  },
  {
    id: 'notifications',
    label: 'Notifications',
    description: 'Review reminders, study schedules, email digests, quiet hours and browser push.',
    keywords: [
      'in-app',
      'email',
      'digest',
      'weekly digest',
      'reminders',
      'review reminder',
      'due reviews',
      'study schedule',
      'quiet hours',
      'timezone',
      'push',
      'browser push',
      'devices',
      'unsubscribe',
      'alerts',
    ],
  },
  {
    id: 'privacy',
    label: 'Privacy and sharing',
    description: 'Control public leaderboard visibility, friends and read-only progress links.',
    keywords: [
      'leaderboard',
      'anonymous',
      'hidden',
      'public',
      'friends',
      'visibility',
      'share',
      'parent',
      'teacher',
      'progress link',
      'read-only',
      'report',
    ],
  },
  {
    id: 'connections',
    label: 'Connections and AI',
    description: 'Cloud drives, classes, encrypted BYOK AI keys and MCP access tokens.',
    keywords: [
      'integrations',
      'connected apps',
      'google drive',
      'onedrive',
      'google classroom',
      'canvas',
      'lms',
      'byok',
      'api key',
      'ai key',
      'gemini',
      'google gemini',
      'openai',
      'anthropic',
      'claude',
      'chatgpt',
      'openrouter',
      'deepseek',
      'groq',
      'mistral',
      'xai',
      'grok',
      'mcp',
      'token',
      'personal access token',
      'oauth',
      'cursor',
      'copilot',
      'windsurf',
    ],
  },
  {
    id: 'account',
    label: 'Account and security',
    description: 'Password and linked sign-in providers.',
    keywords: [
      'password',
      'change password',
      'security',
      'login',
      'sign in',
      'connected accounts',
      'oauth',
      'google',
      'github',
      'discord',
      'microsoft',
      'facebook',
      'disconnect',
      'merge',
    ],
  },
  {
    id: 'subscription',
    label: 'Plan and billing',
    description: 'Current plan, receipts, payment method and subscription status.',
    keywords: [
      'plan',
      'billing',
      'subscription',
      'plus',
      'mathua plus',
      'free',
      'upgrade',
      'cancel',
      'cancellation',
      'receipts',
      'invoices',
      'payment method',
      'card',
      'paddle',
      'portal',
    ],
  },
  {
    id: 'danger',
    label: 'Danger zone',
    description: 'Irreversible actions on your learning record and account.',
    danger: true,
    keywords: [
      'reset',
      'reset progress',
      'wipe',
      'clear progress',
      'delete',
      'delete account',
      'remove account',
      'erase',
    ],
  },
]

export function filterSettingsSections(query: string): SettingsSectionMeta[] {
  const tokens = query
    .trim()
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean)
  if (tokens.length === 0) return SETTINGS_SECTIONS

  return SETTINGS_SECTIONS.filter((section) => {
    const haystack = `${section.label} ${section.description} ${section.keywords.join(' ')}`.toLowerCase()
    return tokens.every((token) => haystack.includes(token))
  })
}
