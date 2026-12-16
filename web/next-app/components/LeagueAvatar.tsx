'use client'

import { useId } from 'react'
import Avatar from './Avatar'

// A league frame is a sculpted 3D border, never a skin. The avatar image keeps
// its exact size; every SVG element lives in the gutter around it, so nothing
// draws over the picture. A learner with no tier or no XP this week gets the
// plain avatar back unchanged rather than a default Bronze ring.

export const LEAGUE_TIER_ORDER = ['bronze', 'silver', 'gold', 'platinum', 'diamond'] as const
export type LeagueTier = (typeof LEAGUE_TIER_ORDER)[number]

const MIN_GEOMETRY_SIZE = 20

type TierPalette = {
  hi: string
  lit: string
  mid: string
  deep: string
  rim: string
}

const TIER_PALETTE: Record<LeagueTier, TierPalette> = {
  bronze: {
    hi: 'var(--league-bronze-hi)',
    lit: 'var(--league-bronze-lit)',
    mid: 'var(--league-bronze-mid)',
    deep: 'var(--league-bronze-deep)',
    rim: 'var(--league-bronze-rim)',
  },
  silver: {
    hi: 'var(--league-silver-hi)',
    lit: 'var(--league-silver-lit)',
    mid: 'var(--league-silver-mid)',
    deep: 'var(--league-silver-deep)',
    rim: 'var(--league-silver-rim)',
  },
  gold: {
    hi: 'var(--league-gold-hi)',
    lit: 'var(--league-gold-lit)',
    mid: 'var(--league-gold-mid)',
    deep: 'var(--league-gold-deep)',
    rim: 'var(--league-gold-rim)',
  },
  platinum: {
    hi: 'var(--league-platinum-hi)',
    lit: 'var(--league-platinum-lit)',
    mid: 'var(--league-platinum-mid)',
    deep: 'var(--league-platinum-deep)',
    rim: 'var(--league-platinum-rim)',
  },
  diamond: {
    hi: 'var(--league-diamond-hi)',
    lit: 'var(--league-diamond-lit)',
    mid: 'var(--league-diamond-mid)',
    deep: 'var(--league-diamond-deep)',
    rim: 'var(--league-diamond-rim)',
  },
}

const TIER_AURA_CLASS: Record<LeagueTier, string> = {
  bronze: 'mathua-league-shadow',
  silver: 'mathua-league-shadow',
  gold: 'mathua-league-aura-gold',
  platinum: 'mathua-league-aura-platinum',
  diamond: 'mathua-league-aura-diamond',
}

/** Normalises a payload tier. Anything outside the five tiers is no frame. */
export function normalizeLeagueTier(tier?: string | null): LeagueTier | null {
  const value = (tier ?? '').trim().toLowerCase()
  return (LEAGUE_TIER_ORDER as readonly string[]).includes(value) ? (value as LeagueTier) : null
}

export function leagueFrameGeometry(size: number) {
  const collapsed = size < MIN_GEOMETRY_SIZE
  const gutter = collapsed ? Math.max(2, Math.round(size * 0.08)) : Math.max(6, Math.round(size * 0.24))
  const outer = size + gutter * 2
  const padPercent = (gutter / outer) * 100
  const imageRadiusPercent = 50 - padPercent
  return {
    collapsed,
    gutter,
    outer,
    imageRadius: size / 2,
    // The closest any frame geometry comes to the image. Exported so the test
    // can assert the gutter is real rather than trusting the viewBox.
    frameInnerRadius: size / 2 + gutter * 0.2,
    padPercent,
    imageRadiusPercent,
  }
}

type Props = {
  tier?: string | null
  /** Earned XP. A learner with none keeps the plain avatar. */
  weeklyXp?: number | null
  seed: string
  name: string
  size?: number
  url?: string
  preset?: number | null
  className?: string
  avatarClassName?: string
}

function polar(radius: number, degrees: number): { x: number; y: number } {
  const radians = ((degrees - 90) * Math.PI) / 180
  return { x: 50 + radius * Math.cos(radians), y: 50 + radius * Math.sin(radians) }
}

function segment(radius: number, start: number, end: number): string {
  const a = polar(radius, start)
  const b = polar(radius, end)
  const large = Math.abs(end - start) > 180 ? 1 : 0
  return `M ${a.x.toFixed(2)} ${a.y.toFixed(2)} A ${radius.toFixed(2)} ${radius.toFixed(2)} 0 ${large} 1 ${b.x.toFixed(2)} ${b.y.toFixed(2)}`
}

function polygonPath(sides: number, radius: number, rotation = 0): string {
  return (
    Array.from({ length: sides }, (_, i) => {
      const p = polar(radius, rotation + (i * 360) / sides)
      return `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(2)} ${p.y.toFixed(2)}`
    }).join(' ') + ' Z'
  )
}

function starPath(cx: number, cy: number, s: number): string {
  const k = s * 0.24
  return `M ${cx} ${(cy - s).toFixed(2)} L ${(cx + k).toFixed(2)} ${(cy - k).toFixed(2)} L ${(cx + s).toFixed(2)} ${cy} L ${(cx + k).toFixed(2)} ${(cy + k).toFixed(2)} L ${cx} ${(cy + s).toFixed(2)} L ${(cx - k).toFixed(2)} ${(cy + k).toFixed(2)} L ${(cx - s).toFixed(2)} ${cy} L ${(cx - k).toFixed(2)} ${(cy - k).toFixed(2)} Z`
}

function MetallicDefs({ idPrefix, palette }: { idPrefix: string; palette: TierPalette }) {
  return (
    <defs>
      <linearGradient id={`${idPrefix}-ring`} x1="12%" y1="8%" x2="88%" y2="92%">
        <stop offset="0%" stopColor={palette.hi} />
        <stop offset="28%" stopColor={palette.lit} />
        <stop offset="62%" stopColor={palette.deep} />
        <stop offset="100%" stopColor={palette.lit} />
      </linearGradient>
      <linearGradient id={`${idPrefix}-rev`} x1="88%" y1="92%" x2="12%" y2="8%">
        <stop offset="0%" stopColor={palette.hi} />
        <stop offset="45%" stopColor={palette.mid} />
        <stop offset="100%" stopColor={palette.deep} />
      </linearGradient>
      <radialGradient id={`${idPrefix}-orb`} cx="32%" cy="28%" r="68%">
        <stop offset="0%" stopColor="#ffffff" />
        <stop offset="42%" stopColor={palette.lit} />
        <stop offset="100%" stopColor={palette.deep} />
      </radialGradient>
    </defs>
  )
}

function ArmillaryBack({ tier, size }: { tier: LeagueTier; size: number }) {
  const { collapsed, padPercent, imageRadiusPercent } = leagueFrameGeometry(size)
  if (collapsed || (tier !== 'silver' && tier !== 'gold')) return null
  const palette = TIER_PALETTE[tier]
  const rx = imageRadiusPercent + padPercent * 0.88
  const ry = imageRadiusPercent + padPercent * 0.16

  if (tier === 'silver') {
    return (
      <g transform="rotate(-28 50 50)">
        <ellipse
          cx="50"
          cy="50"
          rx={rx}
          ry={ry}
          fill="none"
          stroke={palette.deep}
          strokeWidth={padPercent * 0.14}
          opacity="0.72"
        />
      </g>
    )
  }

  return (
    <>
      <g transform="rotate(26 50 50)">
        <ellipse
          cx="50"
          cy="50"
          rx={rx + padPercent * 0.04}
          ry={ry + padPercent * 0.02}
          fill="none"
          stroke={palette.deep}
          strokeWidth={padPercent * 0.15}
          opacity="0.75"
        />
      </g>
      <g transform="rotate(-26 50 50)">
        <ellipse
          cx="50"
          cy="50"
          rx={rx + padPercent * 0.04}
          ry={ry + padPercent * 0.02}
          fill="none"
          stroke={palette.deep}
          strokeWidth={padPercent * 0.15}
          opacity="0.75"
        />
      </g>
    </>
  )
}

function Frame({ tier, size, idPrefix }: { tier: LeagueTier; size: number; idPrefix: string }) {
  const { collapsed, padPercent, imageRadiusPercent } = leagueFrameGeometry(size)
  const palette = TIER_PALETTE[tier]
  const pad = padPercent
  const inner = imageRadiusPercent
  const detailed = size >= 40

  if (collapsed) {
    return (
      <>
        <MetallicDefs idPrefix={idPrefix} palette={palette} />
        <circle
          cx="50"
          cy="50"
          r={inner + pad * 0.5}
          fill="none"
          stroke={`url(#${idPrefix}-ring)`}
          strokeWidth={pad * 0.58}
        />
      </>
    )
  }

  const r1 = inner + pad * 0.2
  const r2 = inner + pad * 0.48
  const rx = inner + pad * 0.88
  const ry = inner + pad * 0.16

  if (tier === 'bronze') {
    const pointerTip = 50 - r2 - pad * 0.28
    const pointerBase = 50 - r2 - pad * 0.04
    return (
      <>
        <MetallicDefs idPrefix={idPrefix} palette={palette} />
        <circle cx="50" cy="50" r={r2} fill="none" stroke={palette.rim} strokeWidth={pad * 0.34} />
        <circle cx="50" cy="50" r={r2} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.26} />
        <circle cx="50" cy="50" r={r1} fill="none" stroke={`url(#${idPrefix}-rev)`} strokeWidth={pad * 0.1} />
        {detailed
          ? Array.from({ length: 36 }, (_, i) => {
              const angle = i * 10
              const major = i % 3 === 0
              const p1 = polar(r2 - pad * (major ? 0.16 : 0.09), angle)
              const p2 = polar(r2 + pad * (major ? 0.14 : 0.08), angle)
              return (
                <line
                  key={angle}
                  x1={p1.x}
                  y1={p1.y}
                  x2={p2.x}
                  y2={p2.y}
                  stroke={major ? palette.hi : palette.lit}
                  strokeWidth={major ? 0.85 : 0.45}
                  opacity={major ? 0.9 : 0.5}
                />
              )
            })
          : null}
        <g className="mathua-league-orbit-bronze">
          <path
            d={`M 50 ${pointerTip.toFixed(2)} L ${(50 - pad * 0.16).toFixed(2)} ${pointerBase.toFixed(2)} L ${(50 + pad * 0.16).toFixed(2)} ${pointerBase.toFixed(2)} Z`}
            fill={`url(#${idPrefix}-ring)`}
            stroke={palette.rim}
            strokeWidth="0.5"
            strokeLinejoin="round"
          />
          <circle
            cx="50"
            cy={50 + r2 + pad * 0.14}
            r={pad * 0.13}
            fill={`url(#${idPrefix}-orb)`}
            stroke={palette.rim}
            strokeWidth="0.45"
          />
        </g>
      </>
    )
  }

  if (tier === 'silver') {
    const frontArc = `M ${(50 - rx).toFixed(2)} 50 A ${rx.toFixed(2)} ${ry.toFixed(2)} 0 0 0 ${(50 + rx).toFixed(2)} 50`
    return (
      <>
        <MetallicDefs idPrefix={idPrefix} palette={palette} />
        <circle cx="50" cy="50" r={r2} fill="none" stroke={palette.rim} strokeWidth={pad * 0.28} />
        <circle cx="50" cy="50" r={r2} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.22} />
        <circle cx="50" cy="50" r={r1} fill="none" stroke={`url(#${idPrefix}-rev)`} strokeWidth={pad * 0.09} />
        <g className="mathua-league-orbit-silver">
          <path
            d={segment(r2, -35, 25)}
            fill="none"
            stroke="#ffffff"
            strokeWidth={pad * 0.09}
            strokeLinecap="round"
            opacity="0.9"
          />
          <circle cx="50" cy={50 - r2} r={pad * 0.14} fill={`url(#${idPrefix}-orb)`} stroke={palette.rim} strokeWidth="0.45" />
          {detailed ? (
            <circle cx="50" cy={50 + r2} r={pad * 0.11} fill={`url(#${idPrefix}-orb)`} stroke={palette.rim} strokeWidth="0.4" />
          ) : null}
        </g>
        <g transform="rotate(-28 50 50)">
          <path d={frontArc} fill="none" stroke={palette.rim} strokeWidth={pad * 0.21} />
          <path d={frontArc} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.13} />
        </g>
      </>
    )
  }

  if (tier === 'gold') {
    const rOuter = r2 + pad * 0.14
    const rCore = r2 - pad * 0.08
    const gx = rx + pad * 0.04
    const gy = ry + pad * 0.02
    const gimbalArc = `M ${(50 - gx).toFixed(2)} 50 A ${gx.toFixed(2)} ${gy.toFixed(2)} 0 0 0 ${(50 + gx).toFixed(2)} 50`
    const moonA = polar(rOuter, 35)
    const moonB = polar(rOuter, 215)
    return (
      <>
        <MetallicDefs idPrefix={idPrefix} palette={palette} />
        <circle cx="50" cy="50" r={rOuter} fill="none" stroke={palette.rim} strokeWidth={pad * 0.14} />
        <circle cx="50" cy="50" r={rOuter} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.09} />
        <circle cx="50" cy="50" r={rCore} fill="none" stroke={palette.rim} strokeWidth={pad * 0.27} />
        <circle cx="50" cy="50" r={rCore} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.21} />
        {detailed ? (
          <g className="mathua-league-orbit-gold-slow">
            {Array.from({ length: 12 }, (_, i) => {
              const p = polar(rCore, i * 30)
              return (
                <circle
                  key={i}
                  cx={p.x}
                  cy={p.y}
                  r={pad * 0.07}
                  fill={`url(#${idPrefix}-orb)`}
                  stroke={palette.rim}
                  strokeWidth="0.3"
                />
              )
            })}
          </g>
        ) : null}
        <g className="mathua-league-orbit-gold-fast">
          <path
            d={segment(rOuter, -30, 35)}
            fill="none"
            stroke={palette.hi}
            strokeWidth={pad * 0.12}
            strokeLinecap="round"
          />
          <circle cx={moonA.x} cy={moonA.y} r={pad * 0.16} fill={`url(#${idPrefix}-orb)`} stroke={palette.rim} strokeWidth="0.48" />
          {detailed ? (
            <circle cx={moonB.x} cy={moonB.y} r={pad * 0.13} fill={`url(#${idPrefix}-orb)`} stroke={palette.rim} strokeWidth="0.42" />
          ) : null}
        </g>
        <g transform="rotate(26 50 50)">
          <path d={gimbalArc} fill="none" stroke={palette.rim} strokeWidth={pad * 0.21} />
          <path d={gimbalArc} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.13} />
        </g>
        <g transform="rotate(-26 50 50)">
          <path d={gimbalArc} fill="none" stroke={palette.rim} strokeWidth={pad * 0.21} />
          <path d={gimbalArc} fill="none" stroke={`url(#${idPrefix}-rev)`} strokeWidth={pad * 0.13} />
        </g>
      </>
    )
  }

  if (tier === 'platinum') {
    const rCore = inner + pad * 0.28
    const rPoly = inner + pad * 0.72
    const hexA = polygonPath(6, rPoly, 0)
    const hexB = polygonPath(6, rPoly, 30)
    return (
      <>
        <MetallicDefs idPrefix={idPrefix} palette={palette} />
        <circle cx="50" cy="50" r={rCore} fill="none" stroke={palette.rim} strokeWidth={pad * 0.24} />
        <circle cx="50" cy="50" r={rCore} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.17} />
        <g className="mathua-league-orbit-plat-cw">
          <path d={hexA} fill="none" stroke={palette.rim} strokeWidth={pad * 0.22} strokeLinejoin="round" />
          <path d={hexA} fill="none" stroke={`url(#${idPrefix}-ring)`} strokeWidth={pad * 0.15} strokeLinejoin="round" />
          {detailed
            ? Array.from({ length: 6 }, (_, i) => {
                const p = polar(rPoly, i * 60)
                return (
                  <circle
                    key={i}
                    cx={p.x}
                    cy={p.y}
                    r={pad * 0.12}
                    fill={`url(#${idPrefix}-orb)`}
                    stroke={palette.rim}
                    strokeWidth="0.45"
                  />
                )
              })
            : null}
        </g>
        <g className="mathua-league-orbit-plat-ccw">
          <path d={hexB} fill="none" stroke={palette.rim} strokeWidth={pad * 0.19} strokeLinejoin="round" />
          <path d={hexB} fill="none" stroke={`url(#${idPrefix}-rev)`} strokeWidth={pad * 0.12} strokeLinejoin="round" />
          <path
            pathLength={100}
            d={hexB}
            fill="none"
            stroke="var(--league-platinum-cyan)"
            strokeWidth={pad * 0.08}
            strokeLinecap="round"
            className="mathua-league-flow-plat"
          />
        </g>
      </>
    )
  }

  // Diamond: 4D Polytope Crystal Gyroscope
  const rCore = inner + pad * 0.28
  const rPoly = inner + pad * 0.78
  const octA = polygonPath(8, rPoly, 0)
  const octB = polygonPath(8, rPoly, 22.5)
  const gemHalf = pad * 0.15
  return (
    <>
      <defs>
        <linearGradient id={`${idPrefix}-prism`} x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor={palette.hi} />
          <stop offset="35%" stopColor={palette.lit} />
          <stop offset="68%" stopColor="var(--league-diamond-violet)" />
          <stop offset="100%" stopColor={palette.mid} />
        </linearGradient>
        <linearGradient id={`${idPrefix}-prism-rev`} x1="100%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stopColor="var(--league-diamond-violet-hi)" />
          <stop offset="50%" stopColor={palette.mid} />
          <stop offset="100%" stopColor={palette.hi} />
        </linearGradient>
      </defs>
      <circle cx="50" cy="50" r={rCore} fill="none" stroke={palette.rim} strokeWidth={pad * 0.27} />
      <circle cx="50" cy="50" r={rCore} fill="none" stroke={`url(#${idPrefix}-prism)`} strokeWidth={pad * 0.2} />
      <g className="mathua-league-orbit-diam-cw">
        <path d={octA} fill="none" stroke={palette.rim} strokeWidth={pad * 0.22} strokeLinejoin="round" />
        <path d={octA} fill="none" stroke={`url(#${idPrefix}-prism)`} strokeWidth={pad * 0.15} strokeLinejoin="round" />
        {detailed
          ? Array.from({ length: 8 }, (_, i) => {
              const p = polar(rPoly, i * 45)
              return (
                <polygon
                  key={i}
                  points={`${p.x.toFixed(2)},${(p.y - gemHalf * 1.15).toFixed(2)} ${(p.x + gemHalf).toFixed(2)},${p.y.toFixed(2)} ${p.x.toFixed(2)},${(p.y + gemHalf * 1.15).toFixed(2)} ${(p.x - gemHalf).toFixed(2)},${p.y.toFixed(2)}`}
                  fill={i % 2 === 0 ? palette.hi : 'var(--league-diamond-violet-hi)'}
                  stroke={palette.rim}
                  strokeWidth="0.45"
                />
              )
            })
          : null}
      </g>
      <g className="mathua-league-orbit-diam-ccw">
        <path d={octB} fill="none" stroke={palette.rim} strokeWidth={pad * 0.19} strokeLinejoin="round" />
        <path d={octB} fill="none" stroke={`url(#${idPrefix}-prism-rev)`} strokeWidth={pad * 0.12} strokeLinejoin="round" />
        <path
          pathLength={100}
          d={octB}
          fill="none"
          stroke={palette.hi}
          strokeWidth={pad * 0.09}
          strokeLinecap="round"
          className="mathua-league-flow-diam"
        />
      </g>
      {detailed ? (
        <>
          <path d={starPath(20, 20, pad * 0.23)} fill={palette.hi} className="mathua-league-star-a" />
          <path d={starPath(80, 80, pad * 0.19)} fill={palette.hi} className="mathua-league-star-b" />
        </>
      ) : null}
    </>
  )
}

export default function LeagueAvatar({
  tier,
  weeklyXp,
  seed,
  name,
  size = 64,
  url,
  preset,
  className,
  avatarClassName,
}: Props) {
  const idPrefix = useId().replace(/:/g, '')
  const league = normalizeLeagueTier(tier)
  const earned = typeof weeklyXp === 'number' && Number.isFinite(weeklyXp) && weeklyXp > 0

  if (!league || !earned) {
    return (
      <Avatar
        seed={seed}
        name={name}
        size={size}
        url={url}
        preset={preset}
        className={`${avatarClassName ?? ''} ${className ?? ''}`.trim()}
      />
    )
  }

  const { outer, imageRadius, frameInnerRadius, collapsed } = leagueFrameGeometry(size)
  const auraClass = collapsed ? '' : TIER_AURA_CLASS[league]
  const hasBackRing = !collapsed && (league === 'silver' || league === 'gold')

  return (
    <span
      className={`relative inline-flex shrink-0 items-center justify-center ${className ?? ''}`}
      style={{ width: outer, height: outer }}
      data-league-frame={league}
      data-collapsed={collapsed ? 'true' : 'false'}
      data-image-radius={imageRadius}
      data-frame-inner-radius={frameInnerRadius}
    >
      {hasBackRing ? (
        <svg
          aria-hidden="true"
          className={`pointer-events-none absolute inset-0 z-0 h-full w-full overflow-visible motion-reduce:transition-none ${auraClass}`}
          viewBox="0 0 100 100"
          width={outer}
          height={outer}
        >
          <ArmillaryBack tier={league} size={size} />
        </svg>
      ) : null}
      <Avatar
        seed={seed}
        name={name}
        size={size}
        url={url}
        preset={preset}
        className={`relative z-10 ${avatarClassName ?? ''}`.trim()}
      />
      <svg
        aria-hidden="true"
        className={`pointer-events-none absolute inset-0 z-20 h-full w-full overflow-visible motion-reduce:transition-none ${auraClass}`}
        viewBox="0 0 100 100"
        width={outer}
        height={outer}
      >
        <Frame tier={league} size={size} idPrefix={idPrefix} />
      </svg>
      <span className="sr-only">{league.charAt(0).toUpperCase() + league.slice(1)} league</span>
    </span>
  )
}
