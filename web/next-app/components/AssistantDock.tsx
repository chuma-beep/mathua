'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import Link from 'next/link'
import dynamic from 'next/dynamic'
import { askAssistant, getConfig, type AIConnectionView, type AssistantPart, type AssistantTurn } from '../lib/api'
import { splitMath } from '../lib/assistantMath'
import { ArrowUp, Bell, Close, Copy, CopyCheck, Expand, MessagesSquare, RotateCcw, Shrink } from './icons'
import { useAnnouncementsFeed } from './announcements/useAnnouncementsFeed'
import AIModelButton from './ai/AIModelButton'

// KaTeX is a large dependency and the dock is mounted in the root layout, so it
// would otherwise be pulled into every route's bundle. Loading it through a
// dynamic import means a reply with no mathematics, an orientation answer, which
// is most of them, never downloads it.
const AssistantMath = dynamic(() => import('./AssistantMath'), { ssr: false })

// AssistantText renders one prose segment of a reply. Mathematics inside it is
// split out and rendered; everything else is the characters the model wrote,
// including any Markdown it used despite being asked not to.
function AssistantText({ text }: { text: string }) {
	const parts = splitMath(text)
	if (parts.length === 1 && parts[0].kind === 'text') return <>{text}</>
	return (
		<>
			{parts.map((p, i) =>
				p.kind === 'math' ? (
					<AssistantMath key={i} tex={p.tex} display={p.display} />
				) : (
					<span key={i}>{p.text}</span>
				),
			)}
		</>
	)
}

// The product assistant, as a dock in the corner.
//
// It is mounted once in the root layout rather than per page, so the conversation
// survives navigation within the app: a visitor who asks "where do I start" and
// then follows a link can come back to the answer.
//
// Three constraints are deliberate.
//
// **It always renders, and the server decides what it can do.** `ai_enabled` is
// the one fact `/api/config` exposes (ADR-055). Hiding the button when AI is off
// made a switched-off feature indistinguishable from a missing one: the same
// page looked identical whether the assistant was unimplemented, unconfigured or
// broken. With a provider the panel answers; without one it says so once and
// offers the same destinations as links, which is what a visitor wanted anyway.
// It never pretends to answer, and it never leaves an empty box behind.
//
// **Replies are text, never HTML.** The server returns plain prose and a list of
// links whose hrefs it chose itself, so there is no markup to sanitise and no URL
// the model could have written. The links are rendered as Next `Link`s from that
// list, never parsed out of the reply.
//
// **A failed request is not an empty conversation.** A spent quota and an outage
// produce different copy, because "try again later" is wrong advice for a limit
// that resets tomorrow.

type Bubble = AssistantTurn & { parts?: AssistantPart[]; providerLabel?: string }

const SUGGESTIONS = ['What is Mathua?', 'Where should I start?']
const BYOK_SUGGESTIONS = ['Explain derivatives intuitively', 'Walk through integration by parts', 'Where should I start?']

// AREAS is what the panel offers when the assistant cannot answer. These are
// routes the app owns regardless of AI, so the dock is useful in a deployment
// with no provider, which is every fresh checkout until a key is set.
const AREAS = [
	{ label: 'Start learning', href: '/learn' },
	{ label: 'Socratic reasoning', href: '/reasoning' },
	{ label: 'Take the diagnostic', href: '/diagnose' },
	{ label: 'Plan a goal', href: '/plan' },
	{ label: 'Concept graph', href: '/graph' },
	{ label: 'Glossary', href: '/glossary' },
]

type Status = 'loading' | 'on' | 'off'

// Consent before the first message.
//
// The dock is the one surface where a visitor's own words leave the server, so it is the one
// place that has to say so before they type. The gate is deliberately small: a notice, one
// checkbox and a Start button, inside the panel they have already opened. Nothing is sent
// until it is accepted, and an unaccepted panel has no input at all rather than a dead one.
//
// It is an attestation, not a check. No account is required, because registration is the
// easiest thing for a minor to complete and would have made signing up the loophole. Email
// ownership shows that someone can receive mail, not how old they are.
//
// The key is versioned: if what leaves the server ever changes, bump the version and every
// visitor is asked again, instead of being covered by an acceptance of the old wording.
export const ASSISTANT_CONSENT_KEY = 'mathua.assistant-consent'
export const ASSISTANT_CONSENT_VERSION = 'v1'
export const ASSISTANT_EXPANDED_KEY = 'mathua.assistant-expanded'

// 'unknown' is the first client render, before storage has been read. It is not 'needed',
// because that would flash the notice at every visitor who had already accepted it, and it
// is not 'given', because that would render an input nobody has agreed to yet.
type Consent = 'unknown' | 'given' | 'needed'

function failureCopy(e: unknown, isConnected: boolean): string {
	const message = e instanceof Error ? e.message : ''
	if (message.includes('429')) {
		return 'That is today\u2019s limit for the assistant. The rest of Mathua works as usual.'
	}
	if (isConnected && message && !message.startsWith('Assistant unavailable:')) {
		return message
	}
	return 'The assistant is unavailable right now. Everything else still works.'
}

export default function AssistantDock() {
	const [status, setStatus] = useState<Status>('loading')
	const [open, setOpen] = useState(false)
	const [expanded, setExpanded] = useState(false)
	const [consent, setConsent] = useState<Consent>('unknown')
	const [consentChecked, setConsentChecked] = useState(false)
	const [turns, setTurns] = useState<Bubble[]>([])
	const [draft, setDraft] = useState('')
	const [busy, setBusy] = useState(false)
	const [error, setError] = useState('')
	const [copiedIndex, setCopiedIndex] = useState<number | null>(null)
	const [activeModel, setActiveModel] = useState<{ label: string; model: string } | null>(null)
	const inputRef = useRef<HTMLTextAreaElement>(null)
	const listRef = useRef<HTMLDivElement>(null)

	const handleModelChanged = useCallback(
		(state: { connection: AIConnectionView | null; model: string }) => {
			if (state.connection) {
				setActiveModel({
					label: state.connection.label,
					model: state.model || state.connection.default_model,
				})
			} else {
				setActiveModel(null)
			}
		},
		[],
	)

	useEffect(() => {
		let alive = true
		const loadConfig = () => {
			getConfig()
				.then(c => {
					if (alive) setStatus(c?.ai_enabled ? 'on' : 'off')
				})
				.catch(() => {
					// A config read that fails is not a reason to show an assistant that
					// cannot answer, but it is also not a reason to hide a control the
					// page now always offers; the panel says it is unavailable instead.
					if (alive) setStatus('off')
				})
		}
		loadConfig()
		window.addEventListener('mathua:ai-connections-changed', loadConfig)
		return () => {
			alive = false
			window.removeEventListener('mathua:ai-connections-changed', loadConfig)
		}
	}, [])

	// Read the acceptance once, on mount. Storage can be unavailable, a private window,
	// blocked cookies and the safe failure is to show the notice again, not to assume it
	// was given.
	useEffect(() => {
		let stored = ''
		let storedExpanded = ''
		try {
			stored = window.localStorage.getItem(ASSISTANT_CONSENT_KEY) ?? ''
			storedExpanded = window.localStorage.getItem(ASSISTANT_EXPANDED_KEY) ?? ''
		} catch {
			stored = ''
			storedExpanded = ''
		}
		setConsent(stored === ASSISTANT_CONSENT_VERSION ? 'given' : 'needed')
		setExpanded(storedExpanded === '1')
	}, [])

	const toggleExpanded = useCallback(() => {
		setExpanded(prev => {
			const next = !prev
			try {
				window.localStorage.setItem(ASSISTANT_EXPANDED_KEY, next ? '1' : '0')
			} catch {
				// Ignore storage failures in private browsing.
			}
			return next
		})
	}, [])

	const clearConversation = useCallback(() => {
		setTurns([])
		setError('')
		setCopiedIndex(null)
		inputRef.current?.focus()
	}, [])

	const copyReply = useCallback(async (index: number, text: string) => {
		try {
			await navigator.clipboard?.writeText(text)
			setCopiedIndex(index)
			window.setTimeout(() => {
				setCopiedIndex(curr => (curr === index ? null : curr))
			}, 1500)
		} catch {
			// Ignore clipboard permission denials.
		}
	}, [])

	useEffect(() => {
		const el = inputRef.current
		if (!el) return
		el.style.height = 'auto'
		el.style.height = `${Math.min(el.scrollHeight, expanded ? 160 : 120)}px`
	}, [draft, expanded, open])

	const acceptConsent = useCallback(() => {
		try {
			window.localStorage.setItem(ASSISTANT_CONSENT_KEY, ASSISTANT_CONSENT_VERSION)
		} catch {
			// Not persisting only means this visitor is asked again next time. The answer
			// they just gave is still the answer, so the panel opens either way.
		}
		setConsent('given')
	}, [])

	useEffect(() => {
		if (open) inputRef.current?.focus()
	}, [open])

	useEffect(() => {
		const list = listRef.current
		if (list) list.scrollTop = list.scrollHeight
	}, [turns, busy, error])

	useEffect(() => {
		if (!open) return
		const onKey = (e: KeyboardEvent) => {
			if (e.key === 'Escape') setOpen(false)
		}
		window.addEventListener('keydown', onKey)
		return () => window.removeEventListener('keydown', onKey)
	}, [open])

	const send = useCallback(
		async (text: string) => {
			const message = text.trim()
			if (!message || busy || status !== 'on' || consent !== 'given') return
			setError('')
			setDraft('')
			// Replay what both sides said, so a clarifying question can be answered.
			// The server keeps only these two roles and bounds the count.
			const history: AssistantTurn[] = turns.map(t => ({ role: t.role, content: t.content }))
			setTurns(t => [...t, { role: 'user', content: message }])
			setBusy(true)
			try {
				const res = await askAssistant({ message, history })
				const providerLabel = res.using_user_model
					? [res.provider_name || res.provider_id, res.model_id].filter(Boolean).join(' · ')
					: undefined
				setTurns(t => [...t, { role: 'assistant', content: res.reply, parts: res.segments, providerLabel }])
			} catch (e) {
				setError(failureCopy(e, activeModel !== null))
			} finally {
				setBusy(false)
			}
		},
		[busy, status, turns, consent, activeModel],
	)

	const announcements = useAnnouncementsFeed()
	const unreadAnnouncement = announcements.newestUnread

	const statusDotClass = activeModel
		? 'bg-mathua-green'
		: status === 'on'
			? 'bg-mathua-blue'
			: 'bg-mathua-muted'

	const panelSizeClass = expanded
		? 'fixed inset-3 z-50 sm:inset-4 md:inset-y-5 md:right-5 md:left-auto md:w-[min(44rem,calc(100vw-2.5rem))] lg:inset-y-4 lg:right-4 lg:w-[min(48rem,54vw)] xl:w-[min(54rem,50vw)]'
		: activeModel
			? 'h-[min(36rem,78dvh)] w-[min(27rem,calc(100vw-2rem))]'
			: 'h-[min(30rem,72dvh)] w-[min(24rem,calc(100vw-2rem))]'

	return (
		// The mobile offset carries the safe-area inset for the same reason the tab
		// bar does: on a phone with a home indicator, a plain 5rem lands the trigger
		// on top of the tabs. On desktop the tab bar is gone, so the inset is too.
		<div className="fixed right-4 bottom-[calc(80px+env(safe-area-inset-bottom))] z-40 flex flex-col items-end gap-2 print:hidden lg:bottom-6">
			{open && expanded && (
				<div
					aria-hidden="true"
					onClick={() => setOpen(false)}
					className="fixed inset-0 z-40 bg-black/25 backdrop-blur-[1px] lg:hidden"
				/>
			)}
			{open && (
				<section
					role="dialog"
					aria-label="Mathua assistant"
					data-expanded={expanded ? 'true' : 'false'}
					className={[
						'flex flex-col overflow-hidden rounded-none border border-mathua-border bg-mathua-bg shadow-2xl transition-[width,height] duration-150',
						panelSizeClass,
					].join(' ')}
				>
					<header className="shrink-0 flex items-center justify-between gap-2 border-b border-mathua-border bg-mathua-surface/80 px-3.5 py-2.5">
						<div className="flex min-w-0 items-center gap-2">
							<span className={`h-2 w-2 shrink-0 rounded-full ${statusDotClass}`} aria-hidden="true" />
							<p className="shrink-0 font-mono text-[11px] font-medium tracking-wider text-mathua-primary uppercase">
								Assistant
							</p>
							{expanded && turns.length > 0 && (
								<span className="hidden font-mono text-[10px] text-mathua-muted sm:inline">
									{Math.ceil(turns.length / 2)} {Math.ceil(turns.length / 2) === 1 ? 'turn' : 'turns'}
								</span>
							)}
						</div>
						<div className="flex min-w-0 items-center gap-1">
							<AIModelButton
								taskKey="assistant"
								taskLabel="Assistant"
								compact
								className={expanded ? 'max-w-[260px]' : 'max-w-[170px]'}
								onChanged={handleModelChanged}
							/>
							{turns.length > 0 && (
								<button
									type="button"
									onClick={clearConversation}
									title="New conversation"
									aria-label="New conversation"
									className="shrink-0 rounded-none p-1.5 text-mathua-muted hover:bg-mathua-surface-elevated hover:text-mathua-primary"
								>
									<RotateCcw size={14} />
								</button>
							)}
							<button
								type="button"
								onClick={toggleExpanded}
								title={expanded ? 'Collapse panel' : 'Expand panel'}
								aria-label={expanded ? 'Collapse assistant' : 'Expand assistant'}
								aria-pressed={expanded}
								className="hidden shrink-0 rounded-none p-1.5 text-mathua-muted hover:bg-mathua-surface-elevated hover:text-mathua-primary sm:inline-flex"
							>
								{expanded ? <Shrink size={14} /> : <Expand size={14} />}
							</button>
							<button
								type="button"
								onClick={() => setOpen(false)}
								title="Close assistant"
								aria-label="Close assistant"
								className="shrink-0 rounded-none p-1.5 text-mathua-muted hover:bg-mathua-surface-elevated hover:text-mathua-primary"
							>
								<Close size={14} />
							</button>
						</div>
					</header>

					{status !== 'on' && (
						<div className="min-h-0 flex-1 space-y-3 overflow-y-auto px-4 py-4">
							<div className={expanded ? 'mx-auto w-full max-w-2xl space-y-3' : 'space-y-3'}>
								<p className="text-[13px] leading-relaxed text-mathua-muted">
									{status === 'loading'
										? 'Connecting to the assistant…'
										: 'The assistant is unavailable right now. These go to the same places:'}
								</p>
								{status === 'off' && (
									<div className="flex flex-wrap gap-2">
										{AREAS.map(a => (
											<Link
												key={a.href}
												href={a.href}
												onClick={() => setOpen(false)}
												className="rounded-none border border-mathua-border px-2.5 py-1.5 font-mono text-[11px] text-mathua-blue hover:border-mathua-blue hover:bg-mathua-surface-elevated"
											>
												{a.label}
											</Link>
										))}
									</div>
								)}
							</div>
						</div>
					)}

					{status === 'on' && consent === 'needed' && (
						<div className="min-h-0 flex-1 overflow-y-auto px-4 py-4">
							<div className={expanded ? 'mx-auto w-full max-w-xl space-y-3.5 py-4' : 'space-y-3'}>
								<p className="font-mono text-[11px] tracking-wider text-mathua-muted uppercase">
									Before you send a message
								</p>
								<p className="text-[13px] leading-relaxed text-mathua-primary">
									Your text goes to an AI provider so it can answer. Do not type names, email
									addresses, school details or anything about another person.
								</p>
								<p className="text-[12px] leading-relaxed text-mathua-muted">
									Your answers, progress and account details are not sent. The message is not
									stored after it is answered. Replies can be wrong.
								</p>
								<label className="flex cursor-pointer items-start gap-2 text-[12px] leading-relaxed text-mathua-primary">
									<input
										type="checkbox"
										checked={consentChecked}
										onChange={e => setConsentChecked(e.target.checked)}
										className="mt-0.5 accent-mathua-blue"
									/>
									<span>I am 13 or older, and I understand this.</span>
								</label>
								<div className="flex items-center gap-3 pt-1">
									<button
										type="button"
										onClick={acceptConsent}
										disabled={!consentChecked}
										className="rounded-none border border-mathua-blue bg-mathua-blue-faint px-3.5 py-1.5 font-mono text-[11px] text-mathua-blue disabled:border-mathua-border disabled:bg-transparent disabled:text-mathua-muted"
									>
										Start
									</button>
									<Link
										href="/privacy"
										onClick={() => setOpen(false)}
										className="font-mono text-[11px] text-mathua-muted underline decoration-mathua-border underline-offset-2 hover:text-mathua-blue"
									>
										Privacy notice
									</Link>
								</div>
							</div>
						</div>
					)}

					{status === 'on' && consent === 'given' && (
						<>
							<div
								ref={listRef}
								aria-live="polite"
								className={[
									'min-h-0 flex-1 overflow-y-auto',
									expanded ? 'px-5 py-5' : 'px-3.5 py-3.5',
								].join(' ')}
							>
								<div className={expanded ? 'mx-auto w-full max-w-3xl space-y-4' : 'space-y-3'}>
									{turns.length === 0 && (
										<div className={expanded ? 'space-y-4 border border-mathua-border bg-mathua-surface p-5' : 'space-y-3'}>
											<p className={expanded ? 'text-sm leading-relaxed text-mathua-secondary' : 'text-[13px] leading-relaxed text-mathua-muted'}>
												{activeModel
													? `Connected to ${activeModel.label}${activeModel.model ? ` · ${activeModel.model}` : ''}. Ask any math question, request step-by-step explanations or ask where to go in Mathua.`
													: 'Ask what Mathua is or where to begin. Answers are short, and you can follow the links.'}
											</p>
											<div className="flex flex-wrap gap-2">
												{(activeModel ? BYOK_SUGGESTIONS : SUGGESTIONS).map(s => (
													<button
														key={s}
														type="button"
														onClick={() => void send(s)}
														className="rounded-none border border-mathua-border bg-mathua-bg px-2.5 py-1.5 text-left font-mono text-[11px] text-mathua-blue hover:border-mathua-blue hover:bg-mathua-surface-elevated"
													>
														{s}
													</button>
												))}
											</div>
										</div>
									)}

									{turns.map((t, i) => (
										<div key={i} className={t.role === 'user' ? 'flex justify-end' : 'flex justify-start'}>
											<div
												className={[
													'min-w-0 rounded-none whitespace-pre-wrap break-words',
													expanded ? 'px-4 py-3 text-[14px] leading-[1.65]' : 'px-3 py-2 text-[13px] leading-relaxed',
													t.role === 'user'
														? expanded
															? 'max-w-[78%] border border-mathua-border bg-mathua-surface-elevated text-mathua-primary'
															: 'max-w-[85%] bg-mathua-surface-elevated text-mathua-primary'
														: expanded
															? 'w-full overflow-x-auto border border-mathua-border bg-mathua-surface text-mathua-primary'
															: 'max-w-[94%] overflow-x-auto border border-mathua-border bg-mathua-surface text-mathua-primary',
												].join(' ')}
											>
												{t.parts && t.parts.length > 0
													? t.parts.map((p, j) =>
															p.link ? (
																<Link
																	key={j}
																	href={p.link.href}
																	onClick={() => setOpen(false)}
																	className="text-mathua-blue underline decoration-mathua-border underline-offset-2 hover:decoration-mathua-blue"
																>
																	{p.link.label}
																</Link>
															) : (
																<AssistantText key={j} text={p.text ?? ''} />
															),
														)
													: t.content}
												{t.role === 'assistant' && (
													<div className="mt-2 flex items-center justify-between gap-2 border-t border-mathua-border/70 pt-1.5 font-mono text-[10px] text-mathua-muted">
														<span className="truncate">{t.providerLabel ?? ''}</span>
														<button
															type="button"
															onClick={() => void copyReply(i, t.content)}
															aria-label={copiedIndex === i ? 'Copied reply' : 'Copy reply'}
															className="inline-flex shrink-0 items-center gap-1 text-mathua-muted hover:text-mathua-primary"
														>
															{copiedIndex === i ? <CopyCheck size={12} /> : <Copy size={12} />}
															<span>{copiedIndex === i ? 'Copied' : 'Copy'}</span>
														</button>
													</div>
												)}
											</div>
										</div>
									))}

									{busy && (
										<div className="flex items-center gap-2 font-mono text-[11px] text-mathua-muted">
											<span className="h-1.5 w-1.5 animate-pulse rounded-full bg-mathua-blue" aria-hidden="true" />
											<span>{activeModel ? `Thinking with ${activeModel.label}…` : 'Thinking…'}</span>
										</div>
									)}
									{error && (
										<p className="border border-mathua-red/40 bg-mathua-surface px-3 py-2 text-[12px] text-mathua-red">
											{error}
										</p>
									)}
								</div>
							</div>

							<form
								onSubmit={e => {
									e.preventDefault()
									void send(draft)
								}}
								className={[
									'shrink-0 border-t border-mathua-border bg-mathua-surface/60',
									expanded ? 'px-5 py-3' : 'px-2.5 py-2',
								].join(' ')}
							>
								<div className={expanded ? 'mx-auto w-full max-w-3xl space-y-1.5' : ''}>
									<div className="flex items-end gap-2 border border-mathua-border bg-mathua-bg px-2.5 py-1.5 focus-within:border-mathua-blue">
										<textarea
											ref={inputRef}
											rows={1}
											value={draft}
											onChange={e => setDraft(e.target.value)}
											onKeyDown={e => {
												if (e.key === 'Enter' && !e.shiftKey) {
													e.preventDefault()
													void send(draft)
												}
											}}
											maxLength={2000}
											placeholder={activeModel ? 'Ask your AI assistant anything about math' : 'Ask about Mathua'}
											aria-label="Your question"
											className="max-h-40 min-h-[34px] min-w-0 flex-1 resize-none bg-transparent py-1.5 text-sm sm:text-[13px] leading-snug text-mathua-primary outline-none placeholder:text-mathua-muted"
										/>
										<button
											type="submit"
											disabled={busy || !draft.trim()}
											aria-label="Send"
											className="mb-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-none border border-mathua-blue bg-mathua-blue-faint text-mathua-blue hover:bg-mathua-blue hover:text-white disabled:border-mathua-border disabled:bg-transparent disabled:text-mathua-muted"
										>
											<ArrowUp size={15} />
										</button>
									</div>
									{expanded && (
										<p className="hidden font-mono text-[10px] text-mathua-muted sm:block">
											Enter to send · Shift+Enter for new line · Esc to close
										</p>
									)}
								</div>
							</form>
						</>
					)}
				</section>
			)}

			{!(open && expanded) && (
				<button
					type="button"
					onClick={() => setOpen(v => !v)}
					aria-expanded={open}
					aria-label={open ? 'Close assistant' : 'Open assistant'}
					className="flex h-11 w-11 items-center justify-center rounded-none border border-mathua-border bg-mathua-bg/95 text-mathua-primary shadow-lg backdrop-blur-sm hover:border-mathua-blue hover:text-mathua-blue"
				>
					{open ? <Close size={18} /> : <MessagesSquare size={18} />}
				</button>
			)}

			{unreadAnnouncement && !(open && expanded) ? (
				<Link
					href="/announcements"
					onClick={() => void announcements.markRead(unreadAnnouncement.id)}
					aria-label={`Unread announcement: ${unreadAnnouncement.title}`}
					title={unreadAnnouncement.title}
					className="relative flex h-11 w-11 items-center justify-center rounded-none border border-mathua-border bg-mathua-bg/95 text-mathua-muted shadow-lg backdrop-blur-sm hover:border-mathua-blue hover:text-mathua-blue"
				>
					<Bell size={18} />
					<span className="absolute right-2 top-2 h-2 w-2 rounded-full bg-mathua-red" aria-hidden="true" />
				</Link>
			) : null}
		</div>
	)
}
