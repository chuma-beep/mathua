'use client'

import Link from 'next/link'
import DailyGoalControl from '../DailyGoalControl'
import PlanEditor from '../PlanEditor'
import { Switch } from '../ui/switch'
import SettingsCard from './SettingsCard'
import type { UserSettings } from '../../lib/api'

interface LearningSettingsProps {
  settings: UserSettings
  dailyGoal: number
  onDailyGoalSaved: (goal: number) => void
  onToggleTimer: (checked: boolean) => void
  onPause: (days: number | null) => void
  highlightedId: string
}

export default function LearningSettings({
  settings,
  dailyGoal,
  onDailyGoalSaved,
  onToggleTimer,
  onPause,
  highlightedId,
}: LearningSettingsProps) {
  const paused = !!settings.pause_until
  const pausedLabel = (() => {
    if (!settings.pause_until) return ''
    const d = new Date(settings.pause_until + 'T00:00:00Z')
    return isNaN(d.getTime())
      ? settings.pause_until
      : d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
  })()

  return (
    <div className="grid gap-5 lg:grid-cols-2 items-start">
      <SettingsCard id="setting-answer-timer" highlighted={highlightedId === 'setting-answer-timer'}>
        <div className="flex items-center justify-between gap-4 min-w-0">
          <div className="min-w-0 flex-1">
            <h2 className="font-mono text-sm text-mathua-primary">Show answer timer</h2>
            <p className="text-mathua-muted text-xs mt-1">
              Display elapsed time while answering questions.
            </p>
          </div>
          <Switch
            checked={!!settings.show_timer}
            onCheckedChange={onToggleTimer}
            aria-label="Toggle answer timer"
          />
        </div>
      </SettingsCard>

      <SettingsCard
        id="setting-pause-learning"
        title="Pause learning"
        description={
          paused
            ? `Paused until ${pausedLabel}. Your streak will not break while paused.`
            : 'Take a break without losing your streak. Resuming early is one tap.'
        }
        highlighted={highlightedId === 'setting-pause-learning'}
      >
        <div className="flex flex-wrap gap-2">
          {([7, 14, 30] as const).map((days) => (
            <button
              key={days}
              type="button"
              onClick={() => onPause(days)}
              className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono transition-colors"
            >
              {days} days
            </button>
          ))}
          {paused && (
            <button
              type="button"
              onClick={() => onPause(null)}
              className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono transition-colors"
            >
              Resume now
            </button>
          )}
        </div>
      </SettingsCard>

      <SettingsCard
        id="setting-daily-goal"
        title="Daily XP target"
        highlighted={highlightedId === 'setting-daily-goal'}
      >
        <p className="text-mathua-muted text-xs -mt-3 mb-3">
          How much you aim to earn each day. See finish-date estimates in{' '}
          <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">
            Plan
          </Link>
          .
        </p>
        <DailyGoalControl current={dailyGoal} onSaved={onDailyGoalSaved} bare />
      </SettingsCard>

      <SettingsCard
        id="setting-learning-plan"
        title="Learning plan"
        highlighted={highlightedId === 'setting-learning-plan'}
      >
        <p className="text-mathua-muted text-xs -mt-3 mb-2">
          Destination, pace and rest days. Full workload estimates live in{' '}
          <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">
            Plan
          </Link>
          .
        </p>
        <PlanEditor compact />
      </SettingsCard>
    </div>
  )
}
