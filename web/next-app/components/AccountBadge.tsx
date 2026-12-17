'use client'

import { useId } from 'react'
import type { AccountBadgeKind, Entitlement } from '../lib/api'

const BADGE_META: Record<AccountBadgeKind, { label: string; title: string }> = {
  contributor: {
    label: 'Contributor · Plus',
    title: 'Mathua Contributor',
  },
  plus: {
    label: 'Plus',
    title: 'Mathua Plus',
  },
}

export function resolveAccountBadge(entitlement?: Entitlement | null): AccountBadgeKind | null {
  if (!entitlement) return null
  if (
    entitlement.status === 'owner' ||
    entitlement.access_source === 'owner' ||
    entitlement.status === 'admin' ||
    entitlement.access_source === 'admin'
  ) {
    return null
  }
  if (
    entitlement.contributor ||
    entitlement.status === 'contributor' ||
    entitlement.access_source === 'contributor'
  ) {
    return 'contributor'
  }
  if (entitlement.premium) {
    return 'plus'
  }
  return null
}

// The admin list and account detail carry the resolved Plus summary rather than the
// entitlement payload. This applies the same precedence as resolveAccountBadge so the
// emblem staff see matches the one the learner sees.
export function resolveAdminAccountBadge(
  role?: string | null,
  plus?: { active?: boolean; access_source?: string } | null,
): AccountBadgeKind | null {
  if (role === 'owner' || role === 'admin') return null
  if (!plus?.active) return null
  if (plus.access_source === 'owner' || plus.access_source === 'admin') return null
  if (plus.access_source === 'contributor') return 'contributor'
  return 'plus'
}

function ContributorCubeSvg({ idPrefix }: { idPrefix: string }) {
  const topId = `${idPrefix}-ct`
  const leftId = `${idPrefix}-cl`
  const rightId = `${idPrefix}-cr`
  return (
    <svg
      viewBox="0 0 32 32"
      aria-hidden="true"
      className="mathua-badge-cube block h-full w-full overflow-visible"
    >
      <defs>
        <linearGradient id={topId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#a7f3d0" />
          <stop offset="100%" stopColor="#34d399" />
        </linearGradient>
        <linearGradient id={leftId} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#10b981" />
          <stop offset="100%" stopColor="#047857" />
        </linearGradient>
        <linearGradient id={rightId} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#065f46" />
          <stop offset="100%" stopColor="#022c22" />
        </linearGradient>
      </defs>
      <polygon
        points="16,2.5 28.5,9.5 16,16.5 3.5,9.5"
        fill={`url(#${topId})`}
        stroke="#d1fae5"
        strokeWidth="0.7"
      />
      <polygon
        points="3.5,9.5 16,16.5 16,30 3.5,23"
        fill={`url(#${leftId})`}
        stroke="#34d399"
        strokeWidth="0.6"
      />
      <polygon
        points="28.5,9.5 16,16.5 16,30 28.5,23"
        fill={`url(#${rightId})`}
        stroke="#10b981"
        strokeWidth="0.6"
      />
      <path
        d="M12.2 10 L14.8 10 L20.4 22.5 L18 22.5 L15.5 16.8 L12.6 22.5 L10.3 22.5 L14.4 14.8 L13.1 11.8 L12.2 11.8 Z"
        fill="#ffffff"
      />
    </svg>
  )
}

function PlusInfinitySvg({ idPrefix }: { idPrefix: string }) {
  const gradId = `${idPrefix}-pg`
  const loop =
    'M9.5,22 C5.2,22 3,19.3 3,16 C3,12.7 5.2,10 9.5,10 C13.5,10 15.2,14.2 16,16 C16.8,17.8 18.5,22 22.5,22 C26.8,22 29,19.3 29,16 C29,12.7 26.8,10 22.5,10 C18.5,10 16.8,14.2 16,16 C15.2,17.8 13.5,22 9.5,22 Z'
  return (
    <svg
      viewBox="0 0 32 32"
      aria-hidden="true"
      className="mathua-badge-infinity block h-full w-full overflow-visible"
    >
      <defs>
        <linearGradient id={gradId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#38bdf8" />
          <stop offset="50%" stopColor="#2563eb" />
          <stop offset="100%" stopColor="#6366f1" />
        </linearGradient>
      </defs>
      <path
        d={loop}
        fill="none"
        stroke={`url(#${gradId})`}
        strokeWidth="3.6"
        strokeLinecap="round"
      />
      <path
        pathLength={100}
        d={loop}
        fill="none"
        stroke="#e0f2fe"
        strokeWidth="1.8"
        strokeLinecap="round"
        className="mathua-badge-comet"
      />
    </svg>
  )
}

export default function AccountBadge({
  kind,
  compact = false,
  showLabel = false,
}: {
  kind?: AccountBadgeKind | null
  compact?: boolean
  showLabel?: boolean
}) {
  const idPrefix = useId().replace(/:/g, '')
  if (!kind) return null
  const meta = BADGE_META[kind]
  const sizeClass = compact ? 'h-5 w-5' : 'h-[22px] w-[22px]'
  const emblem = (emblemKind: AccountBadgeKind, label: string) => (
    <span
      role="img"
      aria-label={label}
      title={label}
      className={`inline-flex shrink-0 items-center justify-center select-none ${sizeClass}`}
    >
      {emblemKind === 'contributor' ? (
        <ContributorCubeSvg idPrefix={idPrefix} />
      ) : (
        <PlusInfinitySvg idPrefix={idPrefix} />
      )}
    </span>
  )
  // A contributor grant includes every Plus capability, so contributors carry the
  // contributor cube and the Plus loop together. The cube leads as the rarer status.
  const marks = (
    <span className="inline-flex shrink-0 items-center gap-0.5">
      {kind === 'contributor' ? (
        <>
          {emblem('contributor', 'Mathua Contributor')}
          {emblem('plus', 'Mathua Plus')}
        </>
      ) : (
        emblem('plus', 'Mathua Plus')
      )}
    </span>
  )
  if (!showLabel) return marks
  return (
    <span className="inline-flex items-center gap-1.5 font-mono text-[11px] text-mathua-secondary">
      {marks}
      <span>{meta.label}</span>
    </span>
  )
}
