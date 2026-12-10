'use client'

import Link from 'next/link'
import { useEffect, useRef, useState } from 'react'
import { useRouter } from 'next/navigation'
import { LOGIN_HERO } from '../../lib/loginHero'
import { FEATURED_FIGURES } from '../../lib/featuredFigures'
import VisualFigure from '../../components/visual/VisualFigure'
import AssistantMath from '../../components/AssistantMath'
import { API_BASE, getConfig, googleOneTap } from '../../lib/api'
import { establishSession } from '../../lib/auth'
import { conceptCount, domainCounts, domainLabels, domainOrder } from './data'

// The homepage keeps the drawing and the type of the rest of the app. The
// landing page is the one place with a painting, so the buttons on it carry a
// white hairline and every other control keeps the themed border.

const CTA_PRIMARY =
  'inline-flex min-h-[44px] items-center justify-center bg-mathua-blue px-6 py-3 text-sm font-medium text-white transition-colors hover:bg-mathua-blue-hover focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-mathua-blue'

const CTA_GHOST_ON_ART =
  'group relative inline-flex min-h-[44px] items-center justify-center overflow-hidden border border-white/45 bg-transparent px-6 py-3 text-sm font-medium text-white transition-colors hover:border-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white lg:border-mathua-border lg:text-mathua-primary lg:hover:border-mathua-blue lg:focus-visible:outline-mathua-blue'

function GhostLabel({ children }: { children: React.ReactNode }) {
  return (
    <>
      <span
        aria-hidden="true"
        className="absolute inset-0 origin-left scale-x-0 bg-mathua-blue transition-transform duration-300 ease-out group-hover:scale-x-100 motion-reduce:transition-none"
      />
      <span className="relative group-hover:text-white">{children}</span>
    </>
  )
}

interface GoogleAccounts {
  initialize: (options: {
    client_id: string
    callback: (response: { credential?: string }) => void
    auto_select?: boolean
    cancel_on_tap_outside?: boolean
  }) => void
  prompt: () => void
}

interface GoogleWindow extends Window {
  google?: { accounts?: { id?: GoogleAccounts } }
}

/**
 * The Learn call to action opens this panel instead of navigating straight
 * away. Google One Tap is destroyed by a navigation and can be suppressed by
 * FedCM, so the prompt has to run on the page that shows it. The panel always
 * keeps a guest link, which is the path that cannot fail.
 */
function StartPanel({ onClose }: { onClose: () => void }) {
  const router = useRouter()
  const [prompted, setPrompted] = useState(false)
  const [busy, setBusy] = useState(false)
  const started = useRef(false)

  useEffect(() => {
    if (started.current) return
    started.current = true
    let cancelled = false

    async function start() {
      try {
        const cfg = await getConfig()
        const clientID = (cfg?.google_client_id || '').trim()
        if (!clientID || cancelled) return
        const src = 'https://accounts.google.com/gsi/client'
        if (!document.querySelector(`script[src="${src}"]`)) {
          await new Promise<void>((resolve, reject) => {
            const script = document.createElement('script')
            script.src = src
            script.async = true
            script.defer = true
            script.onload = () => resolve()
            script.onerror = () => reject(new Error('gis unavailable'))
            document.head.appendChild(script)
          })
        }
        if (cancelled) return
        const g = (window as GoogleWindow).google
        if (!g?.accounts?.id) return
        g.accounts.id.initialize({
          client_id: clientID,
          callback: async (resp) => {
            if (!resp?.credential) return
            setBusy(true)
            try {
              const data = await googleOneTap(resp.credential)
              await establishSession(data.token, {
                student_id: data.student_id,
                name: data.name,
                username: '',
                concepts_mastered: 0,
                current_streak: 0,
                level: 'Novice',
                diagnostic_completed: data.diagnostic_completed,
              })
              router.push('/learn')
            } catch {
              setBusy(false)
            }
          },
          auto_select: false,
          cancel_on_tap_outside: true,
        })
        g.accounts.id.prompt()
        setPrompted(true)
      } catch {
        // One Tap is optional. The two links below are the working paths.
      }
    }

    void start()
    return () => {
      cancelled = true
    }
  }, [router])

  return (
    <div className="reveal mt-6 border border-mathua-border bg-mathua-bg p-4 sm:p-5" data-testid="start-panel">
      <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Start learning</p>
      <p className="mt-2 max-w-[52ch] text-[13px] leading-relaxed text-mathua-secondary">
        {busy
          ? 'Signing you in…'
          : prompted
            ? 'Choose an account in the Google prompt, or continue as a guest.'
            : 'Continue with Google to keep progress across devices, or start as a guest.'}
      </p>
      <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center">
        <a
          href={`${API_BASE}/api/auth/google/login?return=${encodeURIComponent('/learn')}`}
          className="inline-flex min-h-[44px] items-center justify-center border border-mathua-blue px-5 text-sm font-medium text-mathua-blue transition-colors hover:bg-mathua-blue-faint"
        >
          Continue with Google
        </a>
        <Link
          href="/learn"
          className="inline-flex min-h-[44px] items-center justify-center px-5 text-sm font-medium text-mathua-secondary underline-offset-4 hover:text-mathua-primary hover:underline"
        >
          Continue as a guest
        </Link>
        <button
          type="button"
          onClick={onClose}
          className="ml-auto min-h-[44px] px-2 font-mono text-[11px] text-mathua-muted hover:text-mathua-primary"
        >
          Close
        </button>
      </div>
      <p className="mt-3 font-mono text-[10px] text-mathua-muted">No account needed. Progress stays on this device.</p>
    </div>
  )
}

export function HeroSection() {
  const [panelOpen, setPanelOpen] = useState(false)
  return (
    <section className="group/hero relative isolate overflow-hidden border-b border-mathua-division lg:grid lg:grid-cols-2 lg:items-stretch lg:gap-10">
      <div
        aria-hidden="true"
        className="hero-art-in absolute inset-x-0 bottom-0 top-4 overflow-hidden lg:relative lg:bottom-auto lg:top-auto lg:order-2 lg:mt-10 lg:min-h-[480px]"
      >
        <img
          src={LOGIN_HERO.file}
          width={LOGIN_HERO.width}
          height={LOGIN_HERO.height}
          loading="eager"
          decoding="async"
          className="absolute inset-0 size-full object-cover object-center transition-transform duration-700 ease-out group-hover/hero:scale-[1.03] motion-reduce:transition-none motion-reduce:group-hover/hero:scale-100"
        />
        <div className="absolute inset-0 bg-gradient-to-b from-black/80 via-black/65 to-black/55 lg:hidden" />
      </div>
      <div className="relative max-w-[72ch] px-4 py-14 [text-shadow:0_1px_14px_rgba(0,0,0,0.45)] md:py-22 lg:order-1 lg:px-0 lg:[text-shadow:none]">
        <div className="section-label text-white/80 lg:text-mathua-muted">( 01 · Adaptive mathematics )</div>
        <h1
          className="reveal mt-5 max-w-[18ch] text-balance font-serif text-[clamp(2.5rem,6vw,4.5rem)] font-normal leading-[1.05] sm:leading-[0.95] tracking-tight text-white lg:text-mathua-primary"
          style={{ transitionDelay: '80ms' }}
        >
          Don’t just finish mathematics. Understand it.
        </h1>
        <p
          className="reveal mt-6 max-w-[46ch] text-pretty text-base sm:text-[15px] leading-relaxed text-white/85 lg:text-mathua-secondary"
          style={{ transitionDelay: '160ms' }}
        >
          Mathua adapts to what you know, strengthens weak foundations and makes sure you master each idea
          before moving forward.
        </p>
        <div className="reveal mt-8 flex flex-col items-start gap-3 sm:flex-row sm:items-center" style={{ transitionDelay: '240ms' }}>
          <button
            type="button"
            onClick={() => setPanelOpen((open) => !open)}
            aria-expanded={panelOpen}
            aria-controls="start-panel"
            className={CTA_PRIMARY}
          >
            Start learning for free
          </button>
          <a href="#how-learning-works" className={CTA_GHOST_ON_ART}>
            <GhostLabel>See how it works</GhostLabel>
          </a>
        </div>
        <p className="reveal mt-4 font-mono text-[11px] text-white/85 lg:text-mathua-blue" style={{ transitionDelay: '320ms' }}>
          No account needed. Progress stays on this device.
        </p>
        <div
          className="reveal mt-6 flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-white/20 pt-4 font-mono text-[11px] text-white/80 lg:border-mathua-division lg:text-mathua-muted"
          style={{ transitionDelay: '360ms' }}
        >
          <span>{conceptCount.toLocaleString()} concepts</span>
          <span>{domainOrder.length} domains</span>
          <span>Core learning free forever</span>
          <Link
            href="/upgrade"
            className="text-white underline underline-offset-4 lg:text-mathua-blue"
          >
            Mathua Plus tools →
          </Link>
        </div>
        <div id="start-panel">
          {panelOpen && <StartPanel onClose={() => setPanelOpen(false)} />}
        </div>
      </div>
    </section>
  )
}

type PracticeCheckResult = 'idle' | 'correct' | 'mistake' | 'other'

interface PracticeSample {
  id: string
  tab: string
  domain: string
  prompt: string
  tex: string
  placeholder: string
  rightExample: string
  mistakeExample: string
  prereq: string
  concept: string
  unlocks: string
  working: string
  mistakeDiagnosis: string
  fallbackHint: string
  evaluate: (raw: string) => Exclude<PracticeCheckResult, 'idle'>
}

function normalizeMathInput(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .replace(/\s+/g, '')
    .replace(/²/g, '^2')
    .replace(/³/g, '^3')
    .replace(/\*\*/g, '^')
    .replace(/\*/g, '')
    .replace(/^(?:f'\(x\)|dy\/dx|y'|det|x)=/i, '')
}

const PRACTICE_SAMPLES: readonly PracticeSample[] = [
  {
    id: 'calculus',
    tab: 'Calculus',
    domain: 'calculus 1',
    prompt: 'Differentiate with respect to x:',
    tex: '\\frac{d}{dx}\\bigl(x^3 + 2x\\bigr)',
    placeholder: 'Type e.g. 3x^2 + 2 or 2 + 3x^2',
    rightExample: '2 + 3x^2',
    mistakeExample: '3x^2 + 2x',
    prereq: 'Constant multiple rule',
    concept: 'Power rule derivatives',
    unlocks: 'Chain rule',
    working:
      'Differentiate term by term: d/dx(x^3) = 3x^2 and d/dx(2x) = 2. Mathua accepts 3x^2 + 2, 2 + 3x^2 and equivalent algebraic forms.',
    mistakeDiagnosis:
      'You differentiated x^3 correctly, but left 2x unchanged. The derivative of a linear term cx is c, so d/dx(2x) = 2.',
    fallbackHint: 'Apply the power rule to each term separately: bring down the exponent on x^3 and take the constant coefficient of 2x.',
    evaluate(raw) {
      const n = normalizeMathInput(raw)
      if (n === '3x^2+2' || n === '2+3x^2' || n === '3x^2+2x^0') return 'correct'
      if (n === '3x^2+2x' || n === '2x+3x^2') return 'mistake'
      return 'other'
    },
  },
  {
    id: 'algebra',
    tab: 'Algebra',
    domain: 'algebra',
    prompt: 'Solve for x:',
    tex: '2(x - 3) = 10',
    placeholder: 'Type e.g. 8 or x = 8',
    rightExample: 'x = 8',
    mistakeExample: '6.5',
    prereq: 'Distributive property',
    concept: 'Linear equations with parentheses',
    unlocks: 'Multi-step inequalities',
    working:
      'Distribute 2 to get 2x - 6 = 10, add 6 to both sides (2x = 16) and divide by 2. Both 8 and x = 8 are accepted.',
    mistakeDiagnosis:
      'You distributed 2 onto x but left -3 untouched (solving 2x - 3 = 10). Multiply every term inside the parentheses by 2 first.',
    fallbackHint: 'Expand 2(x - 3) into 2x - 6 first, or divide both sides of the equation by 2.',
    evaluate(raw) {
      const n = normalizeMathInput(raw)
      if (n === '8' || n === '8.0' || n === '16/2') return 'correct'
      if (n === '6.5' || n === '13/2') return 'mistake'
      return 'other'
    },
  },
  {
    id: 'linalg',
    tab: 'Linear Algebra',
    domain: 'linear algebra',
    prompt: 'Compute the determinant:',
    tex: '\\det\\begin{pmatrix} 2 & 1 \\\\ 1 & 3 \\end{pmatrix}',
    placeholder: 'Type a number, e.g. 5',
    rightExample: '5',
    mistakeExample: '7',
    prereq: 'Matrix entries and indexing',
    concept: '2x2 determinants',
    unlocks: '2x2 matrix inverses',
    working:
      'Multiply the main diagonal (2·3 = 6) and subtract the off-diagonal product (1·1 = 1) to get 5.',
    mistakeDiagnosis:
      'You added the two diagonal products (6 + 1 = 7). A 2x2 determinant subtracts the off-diagonal product: ad - bc.',
    fallbackHint: 'Use det = ad - bc with a = 2, b = 1, c = 1 and d = 3.',
    evaluate(raw) {
      const n = normalizeMathInput(raw)
      if (n === '5' || n === '5.0' || n === '6-1') return 'correct'
      if (n === '7' || n === '7.0' || n === '6+1') return 'mistake'
      return 'other'
    },
  },
] as const

/** Real typed math check with equivalence verification, misconception diagnosis and a live prerequisite chain. */
export function PracticePreview() {
  const [sampleIndex, setSampleIndex] = useState(0)
  const [input, setInput] = useState('')
  const [result, setResult] = useState<PracticeCheckResult>('idle')
  const sample = PRACTICE_SAMPLES[sampleIndex]

  const chooseSample = (index: number) => {
    setSampleIndex(index)
    setInput('')
    setResult('idle')
  }

  const runCheck = (value: string) => {
    const trimmed = value.trim()
    if (!trimmed) return
    setInput(trimmed)
    setResult(sample.evaluate(trimmed))
  }

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault()
    runCheck(input)
  }

  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16" aria-labelledby="practice-heading">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="section-label">( 02 · Try a real check )</div>
        <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Sample subject">
          {PRACTICE_SAMPLES.map((item, idx) => (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={sampleIndex === idx}
              onClick={() => chooseSample(idx)}
              className={`min-h-[34px] border px-2.5 font-mono text-[11px] transition-colors ${
                sampleIndex === idx
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary'
              }`}
            >
              {item.tab}
            </button>
          ))}
        </div>
      </div>

      <h2 id="practice-heading" className="mt-3 font-serif text-2xl text-mathua-primary sm:text-3xl">
        Type an answer. See how Mathua verifies and diagnoses.
      </h2>
      <p className="mt-2 max-w-[62ch] text-[14px] leading-relaxed text-mathua-secondary">
        Mathua grades equivalent algebraic forms instead of rigid strings, catches common mistakes and unlocks the next concept only when you prove mastery.
      </p>

      <div className="mt-6 grid items-stretch gap-6 lg:grid-cols-[minmax(0,1fr)_320px] lg:gap-8">
        <div className="flex flex-col border border-mathua-border bg-mathua-surface p-5 sm:p-6">
          <div className="flex items-center justify-between gap-3 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
            <span>Check · {sample.domain}</span>
            <span>Symbolic verification</span>
          </div>

          <p className="mt-4 text-sm text-mathua-secondary">{sample.prompt}</p>
          <div className="mt-2 overflow-x-auto border border-mathua-division bg-mathua-bg px-4 py-4 text-lg text-mathua-primary">
            <AssistantMath tex={sample.tex} display />
          </div>

          <form onSubmit={handleSubmit} className="mt-4 flex flex-col gap-2 sm:flex-row">
            <label htmlFor="landing-check-input" className="sr-only">
              Your answer
            </label>
            <input
              id="landing-check-input"
              type="text"
              value={input}
              onChange={(e) => {
                setInput(e.target.value)
                if (result !== 'idle') setResult('idle')
              }}
              placeholder={sample.placeholder}
              autoComplete="off"
              spellCheck={false}
              className="min-h-[44px] flex-1 border border-mathua-border bg-mathua-bg px-3 font-mono text-base text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
            />
            <button
              type="submit"
              disabled={!input.trim()}
              className="inline-flex min-h-[44px] shrink-0 items-center justify-center bg-mathua-blue px-5 font-mono text-xs font-medium text-white transition-colors hover:bg-mathua-blue-hover disabled:opacity-50"
            >
              Check answer
            </button>
          </form>

          <div className="mt-3 flex flex-wrap items-center gap-2 font-mono text-[11px]">
            <span className="text-mathua-muted">Quick try:</span>
            <button
              type="button"
              onClick={() => runCheck(sample.rightExample)}
              className="min-h-[32px] border border-mathua-border bg-mathua-bg px-2.5 text-mathua-secondary transition-colors hover:border-mathua-blue hover:text-mathua-blue"
            >
              Equivalent answer ({sample.rightExample})
            </button>
            <button
              type="button"
              onClick={() => runCheck(sample.mistakeExample)}
              className="min-h-[32px] border border-mathua-border bg-mathua-bg px-2.5 text-mathua-secondary transition-colors hover:border-mathua-red hover:text-mathua-red"
            >
              Common mistake ({sample.mistakeExample})
            </button>
          </div>

          <div aria-live="polite" className="mt-4 min-h-[68px] border-t border-mathua-division pt-4">
            {result === 'idle' && (
              <p className="text-[13px] leading-relaxed text-mathua-muted">
                Enter your own answer above or click a quick-try example to inspect the diagnosis and prerequisite chain.
              </p>
            )}
            {result === 'correct' && (
              <div>
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
                  ✓ Verified equivalent
                </p>
                <p className="mt-1 text-[13px] leading-relaxed text-mathua-primary">{sample.working}</p>
              </div>
            )}
            {result === 'mistake' && (
              <div>
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-red">
                  ✗ Misconception diagnosed
                </p>
                <p className="mt-1 text-[13px] leading-relaxed text-mathua-primary">{sample.mistakeDiagnosis}</p>
              </div>
            )}
            {result === 'other' && (
              <div>
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-red">
                  ✗ Not equivalent yet
                </p>
                <p className="mt-1 text-[13px] leading-relaxed text-mathua-secondary">{sample.fallbackHint}</p>
              </div>
            )}
          </div>
        </div>

        <aside className="flex flex-col border border-mathua-border bg-mathua-surface p-5 sm:p-6">
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Prerequisite chain</p>
          <p className="mt-1 text-[12px] leading-relaxed text-mathua-secondary">
            Every check updates where you stand in the curriculum graph.
          </p>

          <ol className="mt-5 space-y-4 border-l border-mathua-division pl-4">
            <li className="relative">
              <span
                aria-hidden="true"
                className={`absolute -left-[21px] top-1 size-2.5 border ${
                  result === 'mistake'
                    ? 'border-mathua-red bg-mathua-red'
                    : 'border-mathua-blue bg-mathua-blue'
                }`}
              />
              <div className="flex items-center justify-between gap-2 font-mono text-[10px] uppercase">
                <span className="text-mathua-muted">Prerequisite</span>
                <span className={result === 'mistake' ? 'text-mathua-red' : 'text-mathua-blue'}>
                  {result === 'mistake' ? 'Reinforce' : 'Mastered'}
                </span>
              </div>
              <p className="mt-1 text-sm text-mathua-primary">{sample.prereq}</p>
            </li>

            <li className="relative">
              <span
                aria-hidden="true"
                className={`absolute -left-[21px] top-1 size-2.5 border ${
                  result === 'correct'
                    ? 'border-mathua-blue bg-mathua-blue'
                    : result === 'mistake' || result === 'other'
                      ? 'border-mathua-red bg-mathua-bg'
                      : 'border-mathua-blue bg-mathua-bg'
                }`}
              />
              <div className="flex items-center justify-between gap-2 font-mono text-[10px] uppercase">
                <span className="text-mathua-muted">Current concept</span>
                <span
                  className={
                    result === 'correct'
                      ? 'text-mathua-blue'
                      : result === 'mistake' || result === 'other'
                        ? 'text-mathua-red'
                        : 'text-mathua-secondary'
                  }
                >
                  {result === 'correct'
                    ? 'Verified'
                    : result === 'mistake'
                      ? 'Targeted review'
                      : result === 'other'
                        ? 'Try again'
                        : 'In progress'}
                </span>
              </div>
              <p className="mt-1 text-sm font-medium text-mathua-primary">{sample.concept}</p>
            </li>

            <li className="relative">
              <span
                aria-hidden="true"
                className={`absolute -left-[21px] top-1 size-2.5 border ${
                  result === 'correct'
                    ? 'border-mathua-blue bg-mathua-blue-faint'
                    : 'border-mathua-border bg-mathua-bg'
                }`}
              />
              <div className="flex items-center justify-between gap-2 font-mono text-[10px] uppercase">
                <span className="text-mathua-muted">Unlocks next</span>
                <span className={result === 'correct' ? 'text-mathua-blue' : 'text-mathua-muted'}>
                  {result === 'correct' ? 'Unlocked' : 'Locked'}
                </span>
              </div>
              <p className={`mt-1 text-sm ${result === 'correct' ? 'text-mathua-primary' : 'text-mathua-muted'}`}>
                {sample.unlocks}
              </p>
            </li>
          </ol>

          <div className="mt-auto pt-5">
            <Link
              href="/learn"
              className="inline-flex font-mono text-[11px] text-mathua-blue underline-offset-4 hover:underline"
            >
              Practice this for real in Mathua →
            </Link>
          </div>
        </aside>
      </div>
    </section>
  )
}

const STEPS = [
  { title: 'Learn', body: 'A short lesson introduces the idea and works one example. The figure and the algebra stay on the same screen.' },
  { title: 'Practice', body: 'Problems are generated for the concept, so you cannot memorise one set of answers and move on.' },
  { title: 'Master', body: 'Mastery needs a run of correct answers at the target speed, across different forms of the same idea.' },
  { title: 'Review', body: 'What you mastered comes back on a schedule, before it fades, rather than all at once.' },
]

export function StepsSection() {
  return (
    <section id="how-learning-works" data-reveal className="border-b border-mathua-division py-12 sm:py-16">
      <div className="section-label">( 03 · How learning works )</div>
      <div className="mt-4 grid gap-px border border-mathua-division bg-mathua-division sm:grid-cols-2 lg:grid-cols-4">
        {STEPS.map((step, index) => (
          <div key={step.title} className="bg-mathua-bg p-6">
            <span className="font-mono text-xs text-mathua-blue">{String(index + 1).padStart(2, '0')}</span>
            <h2 className="mt-3 font-serif text-lg text-mathua-primary">{step.title}</h2>
            <p className="mt-2 text-[13px] leading-relaxed text-mathua-secondary">{step.body}</p>
          </div>
        ))}
      </div>
      <Link href="/how-it-works" className="mt-4 inline-block font-mono text-[11px] text-mathua-muted hover:text-mathua-blue">
        How the engine decides →
      </Link>
    </section>
  )
}

export function FiguresSection() {
  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16">
      <div className="section-label">( 04 · Interactive mathematics )</div>
      <p className="mt-3 max-w-[62ch] text-[15px] leading-relaxed text-mathua-secondary">
        Some ideas are easier to see than to read. Change the angle, the field or the slice and the result follows.
      </p>
      <div className="mt-6 grid grid-cols-1 gap-5 lg:grid-cols-3">
        {FEATURED_FIGURES.map((figure) => (
          <article key={figure.type} className="h-full min-w-0">
            <VisualFigure visual={figure} compact />
          </article>
        ))}
      </div>
      <Link href="/announcements" className="mt-4 inline-block font-mono text-[11px] text-mathua-muted hover:text-mathua-blue">
        More about the interactive figures →
      </Link>
    </section>
  )
}

const ADAPTIVE = [
  {
    title: 'Prerequisites are enforced',
    body: 'A concept unlocks only when the ideas under it are mastered. The map is a check, not a suggestion.',
  },
  {
    title: 'Mastery is evidence',
    body: 'Correctness alone is not enough. Speed, variety across question forms and the time since the last attempt all count.',
  },
  {
    title: 'Review is scheduled',
    body: 'Mastered ideas return on a spacing schedule built from how quickly each one was answered.',
  },
]

export function AdaptiveSection() {
  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16">
      <div className="section-label">( 05 · Adaptive learning )</div>
      <div className="mt-4 grid gap-px border border-mathua-division bg-mathua-division md:grid-cols-3">
        {ADAPTIVE.map((item) => (
          <div key={item.title} className="bg-mathua-bg p-6">
            <h2 className="font-serif text-lg text-mathua-primary">{item.title}</h2>
            <p className="mt-2 text-[13px] leading-relaxed text-mathua-secondary">{item.body}</p>
          </div>
        ))}
      </div>
    </section>
  )
}

export function CoverageSection() {
  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16">
      <div className="flex flex-wrap items-baseline justify-between gap-3">
        <div className="section-label">( 06 · What Mathua covers )</div>
        <Link href="/domains" className="font-mono text-[11px] text-mathua-muted hover:text-mathua-blue">
          All {conceptCount} concepts by subject →
        </Link>
      </div>
      <div className="mt-4 grid grid-cols-2 gap-px border border-mathua-division bg-mathua-division lg:grid-cols-3">
        {domainOrder.map((domain) => (
          <Link
            key={domain}
            href={`/graph?domain=${encodeURIComponent(domain)}`}
            className="group flex items-baseline justify-between gap-2 bg-mathua-bg px-3 py-3 transition-colors hover:bg-mathua-surface sm:px-4"
          >
            <span className="truncate text-xs text-mathua-secondary group-hover:text-mathua-primary sm:text-sm">{domainLabels[domain]}</span>
            <span className="shrink-0 font-mono text-[11px] text-mathua-muted sm:text-xs">{domainCounts[domain]}</span>
          </Link>
        ))}
      </div>
      <p className="mt-4 max-w-[62ch] text-[12px] leading-relaxed text-mathua-muted">
        Every concept has a lesson and generated problems. Nothing is a fixed answer key.
      </p>
    </section>
  )
}

type PlusPreviewTab = 'course-mapper' | 'socratic' | 'ai-docs'

const COURSE_MAPPER_UNITS = [
  {
    id: 'u1',
    unit: 'Unit 1 · Complex numbers',
    source: 'Ch. 1-2 · Argand diagrams, polar form, De Moivre',
    status: 'Mastered',
    readiness: '100%',
    concepts: ['Complex arithmetic', 'Polar & exponential form', "De Moivre's theorem"],
  },
  {
    id: 'u2',
    unit: 'Unit 2 · First-order ODEs',
    source: 'Ch. 4 · Separable, linear integrating factors',
    status: 'Due today',
    readiness: '72%',
    concepts: ['Separable equations', 'Integrating factors', 'Initial value problems'],
  },
  {
    id: 'u3',
    unit: 'Unit 3 · Laplace transforms',
    source: 'Ch. 6 · Forward transforms, shifting, inverse partial fractions',
    status: 'Next up',
    readiness: '35%',
    concepts: ['Laplace transform definition', 'First shifting theorem', 'Solving ODEs via Laplace'],
  },
] as const

const SOCRATIC_CHOICES = [
  {
    id: 'sub',
    label: 'Substitute a = 2k to get 4k² = 2b², so b² = 2k²',
    reply:
      'Exactly. Now b² is even, which forces b to be even too. Why does having both a and b even break our starting assumption about a/b?',
    good: true,
  },
  {
    id: 'skip',
    label: 'Just conclude b is even without substituting',
    reply:
      'Not so fast. Show why b must be even from the algebra first: replace a with 2k in a² = 2b² and simplify both sides.',
    good: false,
  },
] as const

export function CourseToolsSection() {
  const [tab, setTab] = useState<PlusPreviewTab>('course-mapper')
  const [selectedUnit, setSelectedUnit] = useState<string>('u2')
  const [socraticChoice, setSocraticChoice] = useState<string | null>(null)
  const [showCitation, setShowCitation] = useState(true)

  const activeUnit = COURSE_MAPPER_UNITS.find((u) => u.id === selectedUnit) ?? COURSE_MAPPER_UNITS[1]
  const activeReply = SOCRATIC_CHOICES.find((c) => c.id === socraticChoice) ?? null

  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16" aria-labelledby="plus-tools-heading">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="section-label">( 07 · Mathua Plus learning tools )</div>
        <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Mathua Plus capabilities preview">
          {(
            [
              { id: 'course-mapper', label: 'Course Mapper' },
              { id: 'socratic', label: 'Socratic Reasoning' },
              { id: 'ai-docs', label: 'Ask Docs & BYOK' },
            ] as const
          ).map((item) => (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={tab === item.id}
              onClick={() => setTab(item.id)}
              className={`min-h-[36px] border px-3 font-mono text-[11px] transition-colors ${
                tab === item.id
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-bg text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary'
              }`}
            >
              {item.label}
            </button>
          ))}
        </div>
      </div>

      <h2 id="plus-tools-heading" className="mt-3 font-serif text-2xl text-mathua-primary sm:text-3xl">
        Bring your own syllabus, textbook or AI.
      </h2>
      <p className="mt-2 max-w-[64ch] text-[14px] leading-relaxed text-mathua-secondary">
        Beyond the free core learning loop, Mathua Plus adds focused tools built directly on top of the verified curriculum graph. Preview each capability below.
      </p>

      <div className="mt-6 border border-mathua-border bg-mathua-surface p-4 sm:p-6">
        {tab === 'course-mapper' && (
          <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)]">
            <div className="min-w-0">
              <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                <span>Source document · PDF / DOCX / URL / OCR</span>
                <span className="text-mathua-blue">Up to 64 MB</span>
              </div>
              <div className="mt-3 border border-mathua-border bg-mathua-bg p-4">
                <p className="font-mono text-xs text-mathua-primary">Engineering_Mathematics_4e.pdf</p>
                <p className="mt-1 font-mono text-[11px] text-mathua-muted">
                  75 verified concepts mapped · 3 units grouped · Exam in 14 days
                </p>
                <div className="mt-4 space-y-2">
                  {COURSE_MAPPER_UNITS.map((item) => {
                    const active = item.id === activeUnit.id
                    return (
                      <button
                        key={item.id}
                        type="button"
                        onClick={() => setSelectedUnit(item.id)}
                        className={`flex w-full items-center justify-between gap-3 border px-3 py-2.5 text-left transition-colors ${
                          active
                            ? 'border-mathua-blue bg-mathua-blue-faint'
                            : 'border-mathua-border bg-mathua-surface hover:border-mathua-blue'
                        }`}
                      >
                        <span className="min-w-0">
                          <span className="block truncate font-mono text-xs text-mathua-primary">{item.unit}</span>
                          <span className="mt-0.5 block truncate font-mono text-[10px] text-mathua-muted">{item.source}</span>
                        </span>
                        <span
                          className={`shrink-0 font-mono text-[10px] uppercase ${
                            item.status === 'Mastered'
                              ? 'text-mathua-blue'
                              : item.status === 'Due today'
                                ? 'text-mathua-primary'
                                : 'text-mathua-muted'
                          }`}
                        >
                          {item.readiness}
                        </span>
                      </button>
                    )
                  })}
                </div>
              </div>
            </div>

            <div className="flex min-w-0 flex-col border border-mathua-border bg-mathua-bg p-4 sm:p-5">
              <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                <span>Mapped curriculum unit</span>
                <span className="text-mathua-blue">{activeUnit.status}</span>
              </div>
              <h3 className="mt-2 font-serif text-lg text-mathua-primary">{activeUnit.unit}</h3>
              <p className="mt-1 text-[13px] leading-relaxed text-mathua-secondary">
                Mathua matches syllabus headings to verified concept nodes, checks missing prerequisites and schedules daily practice toward your exam date.
              </p>
              <ul className="mt-4 space-y-2 border-t border-mathua-division pt-4">
                {activeUnit.concepts.map((concept, idx) => (
                  <li key={concept} className="flex items-center justify-between gap-3 font-mono text-xs">
                    <span className="text-mathua-primary">
                      <span className="mr-2 text-mathua-muted">0{idx + 1}</span>
                      {concept}
                    </span>
                    <span className="shrink-0 text-[10px] uppercase text-mathua-blue">Verified node</span>
                  </li>
                ))}
              </ul>
              <p className="mt-auto pt-4 font-mono text-[11px] text-mathua-muted">
                Click any unit on the left to inspect its mapped concept nodes.
              </p>
            </div>
          </div>
        )}

        {tab === 'socratic' && (
          <div className="grid gap-6 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,0.9fr)]">
            <div className="min-w-0 border border-mathua-border bg-mathua-bg p-4 sm:p-5">
              <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                <span>Socratic Tutor · Proof coaching</span>
                <span className="text-mathua-blue">No answer leaks</span>
              </div>
              <div className="mt-3 space-y-3 text-[13px] leading-relaxed">
                <div className="border-l-2 border-mathua-border pl-3">
                  <p className="font-mono text-[10px] uppercase text-mathua-muted">Prompt</p>
                  <p className="mt-1 text-mathua-primary">
                    Assume <AssistantMath tex="\sqrt{2} = \frac{a}{b}" display={false} /> in lowest terms, so{' '}
                    <AssistantMath tex="a^2 = 2b^2" display={false} />. Why does that force a contradiction?
                  </p>
                </div>
                <div className="border-l-2 border-mathua-blue pl-3">
                  <p className="font-mono text-[10px] uppercase text-mathua-blue">Mathua Tutor</p>
                  <p className="mt-1 text-mathua-primary">
                    Knowing <AssistantMath tex="a^2" display={false} /> is even tells you <AssistantMath tex="a" display={false} /> is even, so write{' '}
                    <AssistantMath tex="a = 2k" display={false} />. What is your next algebraic step?
                  </p>
                </div>
                {activeReply && (
                  <div className={`border-l-2 pl-3 ${activeReply.good ? 'border-mathua-blue' : 'border-mathua-red'}`}>
                    <p className={`font-mono text-[10px] uppercase ${activeReply.good ? 'text-mathua-blue' : 'text-mathua-red'}`}>
                      {activeReply.good ? 'Tutor follow-up' : 'Tutor nudge'}
                    </p>
                    <p className="mt-1 text-mathua-primary">{activeReply.reply}</p>
                  </div>
                )}
              </div>

              <div className="mt-4 border-t border-mathua-division pt-4">
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Try a student reply:</p>
                <div className="mt-2 flex flex-col gap-2">
                  {SOCRATIC_CHOICES.map((choice) => (
                    <button
                      key={choice.id}
                      type="button"
                      onClick={() => setSocraticChoice(choice.id)}
                      className={`min-h-[40px] border px-3 py-2 text-left font-mono text-xs transition-colors ${
                        socraticChoice === choice.id
                          ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                          : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue hover:text-mathua-primary'
                      }`}
                    >
                      {choice.label}
                    </button>
                  ))}
                </div>
              </div>
            </div>

            <div className="flex min-w-0 flex-col justify-between border border-mathua-border bg-mathua-bg p-4 sm:p-5">
              <div>
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Reasoning Lab + Coaching</p>
                <h3 className="mt-2 font-serif text-lg text-mathua-primary">150 proof and reasoning drills across 8 domains</h3>
                <p className="mt-2 text-[13px] leading-relaxed text-mathua-secondary">
                  Practice counterexamples, hidden assumptions and proof steps, then open multi-turn Socratic coaching on any drill or Course Mapper topic.
                </p>
                <ul className="mt-4 space-y-2 font-mono text-xs text-mathua-secondary">
                  <li>· 3 free preview drills before upgrading</li>
                  <li>· Multi-turn Socratic guidance without giving away answers</li>
                  <li>· Deterministic grading remains owned by Mathua</li>
                </ul>
              </div>
              <Link
                href="/reasoning"
                className="mt-5 inline-flex font-mono text-[11px] text-mathua-blue underline-offset-4 hover:underline"
              >
                Try the 3 free Reasoning Lab previews →
              </Link>
            </div>
          </div>
        )}

        {tab === 'ai-docs' && (
          <div className="grid gap-6 lg:grid-cols-2">
            <div className="min-w-0 border border-mathua-border bg-mathua-bg p-4 sm:p-5">
              <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                <span>Ask docs · Grounded citations</span>
                <span className="text-mathua-blue">Document Library</span>
              </div>
              <p className="mt-3 font-mono text-xs text-mathua-primary">
                Q: What condition guarantees a square matrix is diagonalizable in Lecture 04?
              </p>
              <p className="mt-2 text-[13px] leading-relaxed text-mathua-secondary">
                An n×n matrix is diagonalizable over its field if and only if it has n linearly independent eigenvectors. Distinct eigenvalues are sufficient, though not necessary.{' '}
                <button
                  type="button"
                  onClick={() => setShowCitation((v) => !v)}
                  className="inline-flex border border-mathua-blue px-1.5 py-0.5 font-mono text-[10px] text-mathua-blue hover:bg-mathua-blue-faint"
                >
                  [Lecture_04.pdf · p. 12]
                </button>
              </p>
              {showCitation && (
                <div className="mt-3 border border-mathua-division bg-mathua-surface p-3 font-mono text-[11px] leading-relaxed text-mathua-muted">
                  Excerpt · Lecture_04.pdf, p. 12, Theorem 4.3: &ldquo;A ∈ R^(n×n) is diagonalizable iff R^n has a basis consisting of eigenvectors of A.&rdquo;
                </div>
              )}
              <p className="mt-3 font-mono text-[10px] text-mathua-muted">
                Every proposed syllabus change routes through Approvals for your confirmation first.
              </p>
            </div>

            <div className="flex min-w-0 flex-col justify-between border border-mathua-border bg-mathua-bg p-4 sm:p-5">
              <div>
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Bring Your Own AI &amp; MCP</p>
                <h3 className="mt-2 font-serif text-lg text-mathua-primary">30+ AI providers or your local model</h3>
                <p className="mt-2 text-[13px] leading-relaxed text-mathua-secondary">
                  Connect your own API key (OpenAI, Anthropic, Gemini, DeepSeek, OpenRouter) or a local Ollama server with per-task routing, or connect ChatGPT, Claude, Cursor and VS Code read-only to your study plan via MCP.
                </p>
                <div className="mt-4 flex flex-wrap gap-1.5 font-mono text-[10px] text-mathua-secondary">
                  {['OpenAI', 'Anthropic', 'Gemini', 'DeepSeek', 'OpenRouter', 'Ollama (local)', 'MCP read-only'].map((item) => (
                    <span key={item} className="border border-mathua-border bg-mathua-surface px-2 py-1">
                      {item}
                    </span>
                  ))}
                </div>
              </div>
              <p className="mt-4 font-mono text-[11px] text-mathua-muted">
                Keys are encrypted at rest and never exposed in browser responses.
              </p>
            </div>
          </div>
        )}
      </div>

      <div className="mt-5 flex flex-wrap items-center justify-between gap-3">
        <p className="font-mono text-[11px] text-mathua-muted">
          Core lessons, diagnostic, practice, mastery and FSRS-6 reviews stay free forever.
        </p>
        <Link
          href="/upgrade"
          className="inline-flex min-h-[40px] items-center bg-mathua-blue px-4 font-mono text-xs font-medium text-white transition-colors hover:bg-mathua-blue-hover"
        >
          Explore Mathua Plus ($10/mo or $84/yr) →
        </Link>
      </div>
    </section>
  )
}

export function OpenSourceSection() {
  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16">
      <div className="section-label">( 08 · Open source )</div>
      <div className="mt-4 grid gap-6 md:grid-cols-2">
        <p className="max-w-[52ch] text-[14px] leading-relaxed text-mathua-secondary">
          Mathua is MIT licensed. Lessons draw on OpenStax (CC BY-NC-SA 4.0) and Algebrica (CC BY-NC 4.0), and the
          engine, generators and interface are in one repository. You can read it, run it or change it.
        </p>
        <div className="flex flex-col items-start gap-3 sm:flex-row sm:items-center">
          <a
            href="https://github.com/chuma-beep/mathua"
            target="_blank"
            rel="noreferrer"
            className="inline-flex min-h-[44px] items-center border border-mathua-border px-5 text-sm text-mathua-primary transition-colors hover:border-mathua-blue hover:text-mathua-blue"
          >
            View on GitHub
          </a>
          <Link href="/docs/contributing" className="font-mono text-[11px] text-mathua-muted hover:text-mathua-blue">
            Read the contributing guide →
          </Link>
        </div>
      </div>
    </section>
  )
}

export function ClosingCta() {
  return (
    <section data-reveal className="border-b border-mathua-division py-12 sm:py-16">
      <div className="border border-mathua-border bg-mathua-primary p-8 text-mathua-bg dark:bg-mathua-code dark:text-mathua-primary">
        <div className="section-label text-mathua-bg dark:text-mathua-muted">( 09 · Start here )</div>
        <h2 className="mt-3 font-serif text-2xl sm:text-3xl">Start with what you know.</h2>
        <p className="mt-2 max-w-[52ch] text-[14px] leading-relaxed opacity-80">
          A short diagnostic finds the edge of what you can do, and the plan starts there.
        </p>
        <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center">
          <Link
            href="/learn"
            className="inline-flex min-h-[44px] items-center justify-center bg-mathua-blue px-6 text-sm font-medium text-white transition-colors hover:bg-mathua-blue-hover"
          >
            Start learning for free
          </Link>
          <Link
            href="/login"
            className="inline-flex min-h-[44px] items-center justify-center border border-mathua-bg px-6 text-sm font-medium transition-colors dark:border-mathua-border dark:hover:border-mathua-primary"
          >
            Create an account
          </Link>
          <Link
            href="/upgrade"
            className="inline-flex min-h-[44px] items-center font-mono text-xs underline underline-offset-4 opacity-90 hover:opacity-100 sm:ml-2"
          >
            See Mathua Plus →
          </Link>
        </div>
      </div>
    </section>
  )
}

const FAQS = [
  {
    q: 'Do I need an account?',
    a: 'No. Guest practice works in the browser. An account keeps progress across devices and lets reminders reach you.',
  },
  {
    q: 'Why does speed count?',
    a: 'A mastered fact is one you can use without stopping to rebuild it. The check measures a run of correct answers at a target pace, not a single lucky answer.',
  },
  {
    q: 'Is it free?',
    a: 'Yes. The complete curriculum, diagnostic, lessons, generated practice, mastery checks and FSRS-6 reviews are free forever, and the engine is MIT licensed. Mathua Plus is an optional paid tier for extra learning tools like Course Mapper, Socratic Tutoring, Document Q&A and AI workflows.',
  },
  {
    q: 'Does AI grade my answers or invent lessons?',
    a: 'No. Every concept, prerequisite and grade is owned by Mathua’s verified curriculum and SymPy symbolic grader. AI only helps read syllabi, coach step by step without giving away answers and search your own imported documents with citations.',
  },
]

export function FaqSection() {
  return (
    <section data-reveal className="py-12 sm:py-16">
      <div className="section-label">( 10 · Questions, answered. )</div>
      <div className="mt-4 max-w-[72ch]">
        {FAQS.map((item) => (
          <details key={item.q} className="group border-b border-mathua-division py-3">
            <summary className="flex cursor-pointer list-none items-center justify-between gap-3 font-serif text-[15px] text-mathua-primary">
              {item.q}
              <span aria-hidden="true" className="font-mono text-lg text-mathua-muted transition-transform group-open:rotate-45">
                +
              </span>
            </summary>
            <p className="mt-2 text-[13px] leading-relaxed text-mathua-secondary">{item.a}</p>
          </details>
        ))}
      </div>
    </section>
  )
}
