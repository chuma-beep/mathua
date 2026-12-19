'use client'

import { Skeleton } from '../ui/skeleton'

export function money(minor: number, currency: string): string {
	try {
		return new Intl.NumberFormat('en-US', { style: 'currency', currency }).format(minor / 100)
	} catch {
		return `${(minor / 100).toFixed(2)} ${currency}`
	}
}

export function usd(amount: number): string {
	return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(amount)
}

export function number(value: number): string {
	return value.toLocaleString()
}

export function compact(value: number): string {
	return new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 }).format(value)
}

export function percentChange(current: number, previous: number): { text: string; tone: string } {
	if (previous === 0) {
		return current > 0 ? { text: 'New in this period', tone: 'text-mathua-blue' } : { text: 'No prior activity', tone: 'text-mathua-muted' }
	}
	const pct = ((current - previous) / Math.abs(previous)) * 100
	const sign = pct > 0 ? '+' : ''
	return {
		text: `${sign}${pct.toFixed(1)}% vs previous period`,
		tone: pct > 0 ? 'text-mathua-blue' : pct < 0 ? 'text-mathua-red' : 'text-mathua-muted',
	}
}

export function EmptyState({ children }: { children: string }) {
	return (
		<div className="flex min-h-[220px] items-center justify-center border border-dashed border-mathua-border p-6">
			<p className="max-w-md text-center font-mono text-[11px] leading-5 text-mathua-muted">{children}</p>
		</div>
	)
}

export function Kpi({
	label,
	value,
	hint,
	change,
}: {
	label: string
	value: string
	hint?: string
	change?: { text: string; tone: string }
}) {
	return (
		<div className="rounded-none border border-mathua-border bg-mathua-surface p-4 text-mathua-primary">
			<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
			<p className="mt-1 font-mono text-xl text-mathua-primary tabular-nums">{value}</p>
			{change && <p className={`mt-1 font-mono text-[10px] ${change.tone}`}>{change.text}</p>}
			{hint && <p className="mt-1 font-mono text-[10px] leading-4 text-mathua-muted">{hint}</p>}
		</div>
	)
}

export function BillingHeader({
	rangeLabel,
	generatedAt,
	days,
	onDays,
	loading,
	onRefresh,
}: {
	rangeLabel: string
	generatedAt?: string
	days: number
	onDays: (days: number) => void
	loading: boolean
	onRefresh: () => void
}) {
	const updatedLabel = generatedAt
		? new Date(generatedAt).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })
		: ''
	return (
		<div className="flex flex-wrap items-end justify-between gap-3 border-b border-mathua-border pb-4">
			<div>
				<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Finance reporting</p>
				<p className="mt-1 font-mono text-[11px] text-mathua-secondary">
					{rangeLabel}
					{updatedLabel ? ` · Updated ${updatedLabel}` : ''}
				</p>
			</div>
			<div className="flex flex-wrap items-center gap-2">
				{[7, 30, 90].map((d) => (
					<button
						key={d}
						type="button"
						onClick={() => onDays(d)}
						aria-pressed={days === d}
						className={`border px-3 py-1.5 font-mono text-[11px] transition-colors ${
							days === d
								? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
								: 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-border-strong hover:text-mathua-primary'
						}`}
					>
						{d}d
					</button>
				))}
				<button
					type="button"
					onClick={onRefresh}
					disabled={loading}
					className="border border-mathua-border bg-mathua-surface px-3 py-1.5 font-mono text-[11px] text-mathua-secondary transition-colors hover:border-mathua-border-strong hover:text-mathua-primary disabled:opacity-50"
				>
					{loading ? 'Refreshing...' : 'Refresh'}
				</button>
			</div>
		</div>
	)
}

export function LoadingKpis() {
	return (
		<div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
			{[0, 1, 2, 3].map((i) => <Skeleton key={i} className="h-28 w-full" />)}
		</div>
	)
}
