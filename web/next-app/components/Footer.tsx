'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { DICEBEAR_VERSION } from '../lib/dicebear'
import { CREATOR_LINKS, SUPPORT_URL } from '../lib/creatorLinks'
import { SITE_URL } from '../lib/site'
import { useAuthState } from '../hooks/useAuthState'
import { getEntitlements } from '../lib/api'

interface FooterProps {
  className?: string
}

// Footer backdrop uses the theme's own surface and accent tokens. The former
// unlicensed artwork pool was removed on 2026-11-28; see THIRD_PARTY_NOTICES.md.

const FOOTER_SHAPES = ['alpha', 'beta', 'gamma']
const shapeUrl = (seed: string) =>
  `https://api.dicebear.com/${DICEBEAR_VERSION}/shapes/svg?seed=${seed}&backgroundColor=1c3a5e`

// Full ink on the token-panel footer. Hover adds an underline instead of fading
// the text, so the resting state keeps the full contrast.
const linkClass = 'inline-block underline-offset-4 transition-colors hover:underline hover:decoration-1'
const headingClass = 'font-mono text-[10px] uppercase tracking-[0.2em] text-[var(--footer-ink-muted)]'

// The credits strip names each license the shipped content carries, not only the software.
// Lesson content is CC BY-NC 4.0 from Algebrica and CC BY-NC-SA 4.0 from OpenStax: both require
// attribution, and neither is MIT, so each gets its own line. The glossary draws on OpenStax,
// DLMF and others without reusing their text. A short line cannot carry title, author, source
// and license for every source, so the line names them and "Licenses" links to /licenses, which
// renders THIRD_PARTY_NOTICES.md in full.
const CREDITS = [
  'MIT License',
  'Avatars by DiceBear',
  'Lesson content: Algebrica (CC BY-NC 4.0)',
  'Lesson content: OpenStax (CC BY-NC-SA 4.0)',
  'Glossary: OpenStax, DLMF and others',
]

export default function Footer({ className = '' }: FooterProps) {
  const { loggedIn, user } = useAuthState()
  const [entitledPlus, setEntitledPlus] = useState(false)
  const [shareStatus, setShareStatus] = useState<'idle' | 'copied' | 'error'>('idle')

  useEffect(() => {
    if (!loggedIn) {
      setEntitledPlus(false)
      return
    }
    if (user?.role === 'owner' || user?.role === 'admin') {
      setEntitledPlus(true)
      return
    }
    let cancelled = false
    getEntitlements()
      .then((ent) => {
        if (!cancelled) setEntitledPlus(Boolean(ent?.premium))
      })
      .catch(() => {
        if (!cancelled) setEntitledPlus(false)
      })
    return () => {
      cancelled = true
    }
  }, [loggedIn, user?.role])

  const hasPlus = loggedIn && (user?.role === 'owner' || user?.role === 'admin' || entitledPlus)

  useEffect(() => {
    if (shareStatus === 'idle') return
    const timer = window.setTimeout(() => setShareStatus('idle'), 2200)
    return () => window.clearTimeout(timer)
  }, [shareStatus])

  async function shareMathua() {
    if (typeof navigator !== 'undefined' && typeof navigator.share === 'function') {
      try {
        await navigator.share({
          title: 'Mathua',
          text: 'Learn math with Mathua.',
          url: SITE_URL,
        })
        return
      } catch (error) {
        if (error instanceof DOMException && error.name === 'AbortError') return
      }
    }

    try {
      await navigator.clipboard.writeText(SITE_URL)
      setShareStatus('copied')
    } catch {
      setShareStatus('error')
    }
  }

  return (
    <footer
      // The footer is a separate region, not the last row of the page. 10px
      // read as a collapsed border, so the gap is now a real margin that holds
      // on every page. The shell grows the content above rather than making
      // this margin auto, so a short page still pins the footer to the bottom.
      className={`footer footer-art-owned relative mt-12 border-t border-mathua-border sm:mt-16 ${className}`}
    >

      <div className="footer-content">
        <div className="footer-content-row">
          <div className="md:max-w-[34ch]">
            <div>
              <div className="font-sans text-lg">λ Mathua</div>
              <div className="mt-2 flex gap-2 md:mt-3">
                {FOOTER_SHAPES.map(seed => (
                  <img
                    key={seed}
                    src={shapeUrl(seed)}
                    alt=""
                    width={24}
                    height={24}
                    className="size-6 ring-1 ring-white/10 md:size-8"
                    loading="lazy"
                    referrerPolicy="no-referrer"
                  />
                ))}
              </div>
            </div>
            <p className="mt-3 text-sm leading-relaxed text-[var(--footer-ink-muted)]">
              Open-source adaptive math learning engine.
            </p>
            <div className="mt-4 flex flex-wrap items-center gap-2">
              {!hasPlus && (
                <Link
                  href="/upgrade"
                  className="inline-flex min-h-[32px] items-center justify-center bg-mathua-blue px-2.5 py-1 font-mono text-[11px] uppercase tracking-[0.12em] text-white transition-colors hover:bg-mathua-blue-hover"
                >
                  Explore Mathua Plus
                </Link>
              )}
              <a
                href={SUPPORT_URL}
                target="_blank"
                rel="noreferrer"
                className="inline-flex min-h-[32px] items-center justify-center border border-current px-2.5 py-1 font-mono text-[11px] uppercase tracking-[0.12em] transition-colors hover:bg-white/10"
              >
                Support Mathua
              </a>
            </div>
            <a
              href="https://github.com/chuma-beep/mathua"
              target="_blank"
              rel="noreferrer"
              className="mt-2 block font-mono text-[11px] uppercase tracking-[0.12em] underline underline-offset-4 transition-colors hover:no-underline"
            >
              Star Mathua on GitHub
            </a>
            <div className="mt-4 max-w-[250px]">
              <p className="text-sm leading-relaxed text-[var(--footer-ink-muted)]">
                Know someone who wants to learn? Share Mathua with them.
              </p>
              <button
                type="button"
                onClick={shareMathua}
                className="mt-2 inline-flex min-h-[32px] items-center justify-center bg-mathua-blue px-2.5 py-1 font-mono text-[11px] uppercase tracking-[0.12em] text-white transition-colors hover:bg-mathua-blue-hover"
              >
                {shareStatus === 'copied'
                  ? 'Link copied'
                  : shareStatus === 'error'
                    ? 'Copy failed'
                    : 'Share Mathua'}
              </button>
              <span className="sr-only" aria-live="polite">
                {shareStatus === 'copied'
                  ? 'Link copied'
                  : shareStatus === 'error'
                    ? 'Copy failed'
                    : ''}
              </span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-x-8 gap-y-8 sm:grid-cols-4 sm:gap-x-10">
            <nav aria-labelledby="footer-learn">
              <h2 id="footer-learn" className={headingClass}>Learn</h2>
              <ul className="mt-3 space-y-2 font-mono text-xs">
                <li><Link href="/learn" className={linkClass}>Start learning</Link></li>
                <li><Link href="/domains" className={linkClass}>Domains</Link></li>
                <li><Link href="/leaderboard" className={linkClass}>Leaderboard</Link></li>
                <li><Link href="/graph" className={linkClass}>Concept graph</Link></li>
              </ul>
            </nav>

            <nav aria-labelledby="footer-plus">
              <h2 id="footer-plus" className={headingClass}>Mathua Plus</h2>
              <ul className="mt-3 space-y-2 font-mono text-xs">
                <li><Link href="/upgrade" className={linkClass}>Plans &amp; pricing</Link></li>
                <li><Link href="/course-mapper" className={linkClass}>Course Mapper</Link></li>
                <li><Link href="/reasoning" className={linkClass}>Reasoning Lab</Link></li>
                <li><Link href="/agent" className={linkClass}>Ask docs</Link></li>
                <li><Link href="/refund-policy" className={linkClass}>Refund policy</Link></li>
              </ul>
            </nav>

            <nav aria-labelledby="footer-resources">
              <h2 id="footer-resources" className={headingClass}>Resources</h2>
              <ul className="mt-3 space-y-2 font-mono text-xs">
                <li><Link href="/how-it-works" className={linkClass}>How it works</Link></li>
                <li><Link href="/docs" className={linkClass}>Docs</Link></li>
                <li><Link href="/docs/contributing" className={linkClass}>Contributing</Link></li>
                <li><Link href="/note" className={linkClass}>Creator&apos;s Note</Link></li>
                <li><Link href="/contact" className={linkClass}>Contact admins</Link></li>
                <li>
                  <a
                    href="https://discord.gg/hY3n36S3X"
                    target="_blank"
                    rel="noreferrer"
                    className={linkClass}
                  >
                    Discord
                  </a>
                </li>
                <li>
                  <a
                    href="https://github.com/chuma-beep/mathua"
                    target="_blank"
                    rel="noreferrer"
                    className={linkClass}
                  >
                    GitHub
                  </a>
                </li>
                <li>
                  <a
                    href="https://x.com/mathua__"
                    target="_blank"
                    rel="noreferrer"
                    className={linkClass}
                  >
                    Mathua on X
                  </a>
                </li>
              </ul>
            </nav>

            <nav aria-labelledby="footer-elsewhere">
              <h2 id="footer-elsewhere" className={headingClass}>Elsewhere</h2>
              <ul className="mt-3 space-y-2 font-mono text-xs">
                {CREATOR_LINKS.map(link => (
                  <li key={link.href}>
                    <a
                      href={link.href}
                      target="_blank"
                      rel="noreferrer"
                      className={linkClass}
                    >
                      {link.label}
                    </a>
                  </li>
                ))}
              </ul>
            </nav>
          </div>
        </div>

        <div className="footer-credits border-t pt-5 font-mono text-[10px] opacity-80">
          {CREDITS.map(credit => (
            <span key={credit} className="after:ml-3 after:content-['·']">
              {credit}
            </span>
          ))}
          <Link href="/licenses" className="underline hover:no-underline">
            Licenses
          </Link>
          {' · '}
          <Link href="/privacy" className="underline hover:no-underline">
            Privacy
          </Link>
          {' · '}
          <Link href="/terms" className="underline hover:no-underline">
            Terms
          </Link>
          {' · '}
          <Link href="/refund-policy" className="underline hover:no-underline">
            Refunds
          </Link>
        </div>
      </div>
        <p className="mt-4 font-mono text-[10px] leading-4 text-mathua-muted">
          Original source material, products with readable and accessible math content and other
          information are freely available at{' '}
          <a href="https://pcc.edu/orcca" className="text-mathua-blue hover:underline">
            pcc.edu/orcca
          </a>
          .
        </p>
    </footer>
  )
}
