'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import {
	Area,
	AreaChart,
	Bar,
	CartesianGrid,
	ComposedChart,
	Line,
	XAxis,
	YAxis,
} from 'recharts'
import {
	AdminInfrastructure,
	AdminRevenue,
	adminInfrastructure,
	adminRevenue,
	getErrorMessage,
} from '../../lib/api'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../ui/card'
import {
	ChartContainer,
	ChartLegend,
	ChartLegendContent,
	ChartTooltip,
	ChartTooltipContent,
	type ChartConfig,
} from '../ui/chart'
import { Skeleton } from '../ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../ui/table'
import { Tabs, TabsList, TabsTrigger } from '../ui/tabs'

function money(minor: number, currency: string): string {
	try {
		return new Intl.NumberFormat('en-US', { style: 'currency', currency }).format(minor / 100)
	} catch {
		return `${(minor / 100).toFixed(2)} ${currency}`
	}
}

function usd(amount: number): string {
	return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(amount)
}

function number(value: number): string {
	return value.toLocaleString()
}

function compact(value: number): string {
	return new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 }).format(value)
}

function percentChange(current: number, previous: number): { text: string; tone: string } {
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

const REVENUE_CONFIG = {
	gross: { label: 'Gross payments', color: 'var(--chart-1)' },
	refunds: { label: 'Refunds and chargebacks', color: 'var(--chart-4)' },
	net: { label: 'Net revenue', color: 'var(--chart-2)' },
} satisfies ChartConfig

const CUMULATIVE_CONFIG = {
	cumulative: { label: 'Cumulative net', color: 'var(--chart-2)' },
} satisfies ChartConfig

const ACTIVE_CONFIG = {
	registered: { label: 'Registered learners', color: 'var(--chart-1)' },
	anonymous: { label: 'Anonymous guests', color: 'var(--chart-3)' },
} satisfies ChartConfig

const AI_CONFIG = {
	ai_requests: { label: 'AI requests', color: 'var(--chart-1)' },
	ai_tokens: { label: 'AI tokens', color: 'var(--chart-2)' },
} satisfies ChartConfig

const TRAFFIC_CONFIG = {
	api_requests: { label: 'API requests', color: 'var(--chart-1)' },
	quota_denials: { label: 'Quota denials', color: 'var(--chart-4)' },
} satisfies ChartConfig

const COST_LABELS: Record<string, string> = {
	fly_web: 'Fly web machines',
	fly_worker: 'Fly worker',
	fly_sympy: 'SymPy grading',
	neon_compute: 'Neon Postgres compute',
	storage: 'Storage',
	ai_input: 'AI input tokens',
	ai_output: 'AI output tokens',
}

function EmptyState({ children }: { children: string }) {
	return (
		<div className="flex min-h-[220px] items-center justify-center border border-dashed border-mathua-border p-6">
			<p className="max-w-md text-center font-mono text-[11px] leading-5 text-mathua-muted">{children}</p>
		</div>
	)
}

function Kpi({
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
		<Card>
			<CardContent className="p-4">
				<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
				<p className="mt-1 font-mono text-xl text-mathua-primary tabular-nums">{value}</p>
				{change && <p className={`mt-1 font-mono text-[10px] ${change.tone}`}>{change.text}</p>}
				{hint && <p className="mt-1 font-mono text-[10px] leading-4 text-mathua-muted">{hint}</p>}
			</CardContent>
		</Card>
	)
}

function recordValue(row: unknown, keys: string[]): unknown {
	if (!row || typeof row !== 'object') return undefined
	const record = row as Record<string, unknown>
	for (const key of keys) {
		if (key in record) return record[key]
	}
	return undefined
}

function textValue(row: unknown, keys: string[]): string {
	const v = recordValue(row, keys)
	return typeof v === 'string' ? v : ''
}

function numberValue(row: unknown, keys: string[]): number {
	const v = recordValue(row, keys)
	return typeof v === 'number' ? v : Number(v) || 0
}

type UsagePoint = AdminInfrastructure['usage']['daily'][number]

function usageMetric(point: UsagePoint): { day: string; metric: string; value: number } {
	return {
		day: point.day ?? point.Day ?? '',
		metric: point.metric ?? point.Metric ?? '',
		value: point.value ?? point.Value ?? 0,
	}
}

export default function AdminBillingDashboard() {
	const [days, setDays] = useState(30)
	const [refreshKey, setRefreshKey] = useState(0)
	const [revenue, setRevenue] = useState<AdminRevenue | null>(null)
	const [infra, setInfra] = useState<AdminInfrastructure | null>(null)
	const [error, setError] = useState('')
	const [loading, setLoading] = useState(true)
	const [currency, setCurrency] = useState('')
	const [kindFilter, setKindFilter] = useState('all')

	const load = useCallback((windowDays: number) => {
		let cancelled = false
		setLoading(true)
		setError('')
		Promise.all([adminRevenue(windowDays), adminInfrastructure(windowDays)])
			.then(([r, i]) => {
				if (cancelled) return
				setRevenue(r)
				setInfra(i)
			})
			.catch((e) => {
				if (!cancelled) setError(getErrorMessage(e))
			})
			.finally(() => {
				if (!cancelled) setLoading(false)
			})
		return () => { cancelled = true }
	}, [])

	useEffect(() => load(days), [days, refreshKey, load])

	const totals = revenue?.totals ?? []
	const activeCurrency = currency && totals.some((t) => t.currency === currency)
		? currency
		: totals[0]?.currency ?? currency ?? 'USD'
	const current = totals.find((t) => t.currency === activeCurrency)
	const previous = revenue?.previous_totals.find((t) => t.currency === activeCurrency)

	const dailyRows = useMemo(() => {
		let cumulative = 0
		return (revenue?.daily ?? [])
			.filter((row) => row.currency === activeCurrency)
			.map((row) => {
				const gross = row.gross_minor / 100
				const refunds = (row.refund_minor + row.chargeback_minor) / 100
				const net = row.net_minor / 100
				cumulative += net
				return {
					day: row.day.slice(5),
					fullDay: row.day,
					gross,
					refunds,
					net,
					cumulative,
				}
			})
	}, [revenue, activeCurrency])

	const hasDailyActivity = dailyRows.some((row) => row.gross !== 0 || row.refunds !== 0 || row.net !== 0)

	const usageSeries = useMemo(() => {
		if (!infra) return []
		const byDay = new Map<string, Record<string, number>>()
		for (const raw of infra.usage.daily) {
			const point = usageMetric(raw)
			if (!point.day || !point.metric) continue
			const row = byDay.get(point.day) ?? {}
			row[point.metric] = (row[point.metric] ?? 0) + point.value
			byDay.set(point.day, row)
		}
		return infra.usage.active_daily.map((active) => {
			const metrics = byDay.get(active.day) ?? {}
			return {
				day: active.day.slice(5),
				registered: active.registered,
				anonymous: active.anonymous,
				api_requests: metrics.api_requests ?? 0,
				ai_requests: metrics.ai_requests ?? 0,
				ai_tokens: metrics.ai_tokens ?? 0,
				quota_denials: metrics.quota_denials ?? 0,
				db_queries: metrics.db_queries ?? 0,
			}
		})
	}, [infra])

	const usageHasActivity = usageSeries.some((row) => row.api_requests > 0 || row.ai_requests > 0 || row.registered > 0 || row.anonymous > 0)

	const recent = useMemo(() => {
		const rows = revenue?.recent ?? []
		return kindFilter === 'all' ? rows : rows.filter((tx) => tx.kind === kindFilter)
	}, [revenue, kindFilter])

	const costRows = useMemo(() => {
		const breakdown = infra?.cost.estimated_monthly.breakdown ?? {}
		return Object.entries(breakdown)
			.map(([key, value]) => ({ key, label: COST_LABELS[key] ?? key.replace(/_/g, ' '), value }))
			.sort((a, b) => b.value - a.value)
	}, [infra])

	const maxCost = Math.max(0, ...costRows.map((row) => row.value))
	const billRecords = infra?.cost.actual_provider_reported.records ?? []
	const generatedAt = revenue?.generated_at ?? infra?.generated_at
	const updatedLabel = generatedAt ? new Date(generatedAt).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' }) : ''

	return (
		<div className="space-y-8">
			<div className="flex flex-wrap items-end justify-between gap-3 border-b border-mathua-border pb-4">
				<div>
					<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Administration dashboard</p>
					<p className="mt-1 font-mono text-[11px] text-mathua-secondary">
						{revenue ? `${revenue.range.from.slice(0, 10)} to ${revenue.range.to.slice(0, 10)} UTC` : 'Loading reporting window'}
						{updatedLabel ? ` · Updated ${updatedLabel}` : ''}
					</p>
				</div>
				<div className="flex flex-wrap items-center gap-2">
					{[7, 30, 90].map((d) => (
						<button
							key={d}
							type="button"
							onClick={() => setDays(d)}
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
						onClick={() => setRefreshKey((k) => k + 1)}
						disabled={loading}
						className="border border-mathua-border bg-mathua-surface px-3 py-1.5 font-mono text-[11px] text-mathua-secondary transition-colors hover:border-mathua-border-strong hover:text-mathua-primary disabled:opacity-50"
					>
						{loading ? 'Refreshing...' : 'Refresh'}
					</button>
				</div>
			</div>

			{error && (
				<p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
					{error}
				</p>
			)}

			{loading && !revenue && !infra && (
				<div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
					{[0, 1, 2, 3].map((i) => <Skeleton key={i} className="h-28 w-full" />)}
				</div>
			)}

			{revenue && infra && (
				<>
					<Card>
						<CardContent className="flex flex-wrap items-center gap-3 p-3">
							<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Reporting notes</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{revenue.labels.actual_provider_reported}</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-muted">{infra.labels.estimated}</p>
						</CardContent>
					</Card>

					<section aria-labelledby="revenue-heading" className="space-y-4">
						<div className="flex flex-wrap items-end justify-between gap-3">
							<div>
								<h2 id="revenue-heading" className="font-serif text-2xl text-mathua-primary">Payments and revenue</h2>
								<p className="mt-1 font-mono text-[11px] text-mathua-secondary">User payments to Mathua, recorded from provider events or operator imports.</p>
							</div>
							{totals.length > 1 && (
								<Tabs value={activeCurrency} onValueChange={setCurrency}>
									<TabsList>
										{totals.map((t) => <TabsTrigger key={t.currency} value={t.currency}>{t.currency}</TabsTrigger>)}
									</TabsList>
								</Tabs>
							)}
						</div>

						<div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
							<Kpi
								label={`Gross payments (${activeCurrency})`}
								value={money(current?.gross_minor ?? 0, activeCurrency)}
								change={percentChange(current?.gross_minor ?? 0, previous?.gross_minor ?? 0)}
								hint={`${number(current?.payments ?? 0)} payment${current?.payments === 1 ? '' : 's'} in this window`}
							/>
							<Kpi
								label={`Net revenue (${activeCurrency})`}
								value={money(current?.net_minor ?? 0, activeCurrency)}
								change={percentChange(current?.net_minor ?? 0, previous?.net_minor ?? 0)}
								hint={`Refunds ${money(current?.refund_minor ?? 0, activeCurrency)}, chargebacks ${money(current?.chargeback_minor ?? 0, activeCurrency)}`}
							/>
							<Kpi
								label="Estimated MRR"
								value={money(revenue.mrr_estimate.estimated_monthly_minor, revenue.mrr_estimate.currency)}
								hint={`${number(revenue.mrr_estimate.active_subscriptions)} active or trialing subscriptions${revenue.mrr_estimate.prices_configured ? '' : ' (price IDs not configured)'}`}
							/>
							<Kpi
								label="Subscription mix"
								value={number(revenue.subscriptions.reduce((sum, sub) => sum + sub.count, 0))}
								hint={revenue.subscriptions.length === 0 ? 'No subscription records yet' : `${revenue.subscriptions.length} plan and status bucket${revenue.subscriptions.length === 1 ? '' : 's'}`}
							/>
						</div>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Daily cash flow</CardTitle>
									<CardDescription>{revenue.labels.daily_series}</CardDescription>
								</CardHeader>
								<CardContent>
									{hasDailyActivity ? (
										<ChartContainer config={REVENUE_CONFIG} className="h-[260px] w-full">
											<ComposedChart data={dailyRows} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis tickLine={false} axisLine={false} width={56} tickFormatter={(v: number) => usd(v)} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Bar dataKey="gross" fill="var(--color-gross)" radius={[2, 2, 0, 0]} />
												<Bar dataKey="refunds" fill="var(--color-refunds)" radius={[2, 2, 0, 0]} />
												<Line type="monotone" dataKey="net" stroke="var(--color-net)" strokeWidth={2} dot={false} />
											</ComposedChart>
										</ChartContainer>
									) : (
										<EmptyState>No recorded payments in this window. Imported provider payments and webhook-recorded transactions will appear here by UTC day.</EmptyState>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>Cumulative net revenue</CardTitle>
									<CardDescription>Running net total for the selected window in {activeCurrency}.</CardDescription>
								</CardHeader>
								<CardContent>
									{hasDailyActivity ? (
										<ChartContainer config={CUMULATIVE_CONFIG} className="h-[260px] w-full">
											<AreaChart data={dailyRows} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<defs>
													<linearGradient id="billingCumulativeNet" x1="0" y1="0" x2="0" y2="1">
														<stop offset="5%" stopColor="var(--color-cumulative)" stopOpacity={0.32} />
														<stop offset="95%" stopColor="var(--color-cumulative)" stopOpacity={0.02} />
													</linearGradient>
												</defs>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis tickLine={false} axisLine={false} width={56} tickFormatter={(v: number) => usd(v)} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Area type="monotone" dataKey="cumulative" stroke="var(--color-cumulative)" strokeWidth={2} fill="url(#billingCumulativeNet)" />
											</AreaChart>
										</ChartContainer>
									) : (
										<EmptyState>No cumulative revenue to plot until a provider payment or imported transaction is recorded.</EmptyState>
									)}
								</CardContent>
							</Card>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Recent payments and adjustments</CardTitle>
								<CardDescription>{revenue.labels.actual_provider_reported}</CardDescription>
							</CardHeader>
							<CardContent>
								<div className="mb-3 flex flex-wrap items-center justify-between gap-2">
									<Tabs value={kindFilter} onValueChange={setKindFilter}>
										<TabsList>
											<TabsTrigger value="all">All</TabsTrigger>
											<TabsTrigger value="payment">Payments</TabsTrigger>
											<TabsTrigger value="refund">Refunds</TabsTrigger>
											<TabsTrigger value="chargeback">Chargebacks</TabsTrigger>
										</TabsList>
									</Tabs>
									<p className="font-mono text-[10px] text-mathua-muted">{number(recent.length)} shown</p>
								</div>
								{recent.length === 0 ? (
									<EmptyState>{kindFilter === 'all' ? 'No payment records in this window.' : `No ${kindFilter} records in this window.`}</EmptyState>
								) : (
									<Table>
										<TableHeader>
											<TableRow>
												<TableHead>When</TableHead>
												<TableHead>Learner</TableHead>
												<TableHead>Kind</TableHead>
												<TableHead>Status</TableHead>
												<TableHead className="text-right">Gross</TableHead>
												<TableHead className="text-right">Fees</TableHead>
												<TableHead className="text-right">Net</TableHead>
											</TableRow>
										</TableHeader>
										<TableBody>
											{recent.map((tx) => (
												<TableRow key={tx.id}>
													<TableCell className="whitespace-nowrap text-mathua-secondary">{tx.occurred_at.slice(0, 10)}</TableCell>
													<TableCell className="text-mathua-primary">
														{tx.student_username ? `@${tx.student_username}` : tx.student_name || tx.student_id || 'Unlinked'}
													</TableCell>
													<TableCell className="capitalize text-mathua-secondary">{tx.kind.replace(/_/g, ' ')}</TableCell>
													<TableCell className="text-mathua-secondary">{tx.status || '-'}</TableCell>
													<TableCell className="text-right tabular-nums">{money(tx.gross_minor, tx.currency)}</TableCell>
													<TableCell className="text-right tabular-nums">{money(tx.fee_minor, tx.currency)}</TableCell>
													<TableCell className={`text-right tabular-nums ${tx.net_minor < 0 ? 'text-mathua-red' : 'text-mathua-primary'}`}>{money(tx.net_minor, tx.currency)}</TableCell>
												</TableRow>
											))}
										</TableBody>
									</Table>
								)}
							</CardContent>
						</Card>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Subscription mix</CardTitle>
									<CardDescription>{revenue.mrr_estimate.note}</CardDescription>
								</CardHeader>
								<CardContent>
									{revenue.subscriptions.length === 0 ? (
										<EmptyState>No subscription records are available yet.</EmptyState>
									) : (
										<div className="space-y-2">
											{revenue.subscriptions.map((sub) => (
												<div key={`${sub.price_id}-${sub.status}`} className="flex items-center justify-between gap-3 border-b border-mathua-border pb-2 last:border-0 last:pb-0">
													<div>
														<p className="font-mono text-[11px] text-mathua-primary">{sub.price_id || 'Unmapped price'}</p>
														<p className="font-mono text-[10px] text-mathua-muted">{sub.status || 'unknown status'}</p>
													</div>
													<p className="font-mono text-sm text-mathua-primary tabular-nums">{number(sub.count)}</p>
												</div>
											))}
										</div>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>Period comparison</CardTitle>
									<CardDescription>{revenue.labels.previous_period}</CardDescription>
								</CardHeader>
								<CardContent>
									<div className="grid gap-4 sm:grid-cols-3">
										<div>
											<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Previous gross</p>
											<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{money(previous?.gross_minor ?? 0, activeCurrency)}</p>
										</div>
										<div>
											<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Previous net</p>
											<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{money(previous?.net_minor ?? 0, activeCurrency)}</p>
										</div>
										<div>
											<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Previous payments</p>
											<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{number(previous?.payments ?? 0)}</p>
										</div>
									</div>
								</CardContent>
							</Card>
						</div>
					</section>

					<section aria-labelledby="infra-heading" className="space-y-4">
						<div>
							<h2 id="infra-heading" className="font-serif text-2xl text-mathua-primary">Infrastructure costs</h2>
							<p className="mt-1 font-mono text-[11px] text-mathua-secondary">What Mathua pays providers, shown separately from learner payments.</p>
						</div>

						<div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
							<Kpi
								label="Estimated monthly cost"
								value={usd(infra.cost.estimated_monthly.total_usd)}
								hint={`Fixed ${usd(infra.cost.estimated_monthly.fixed_usd)} · Variable ${usd(infra.cost.estimated_monthly.variable_usd)}`}
							/>
							<Kpi
								label="Actual provider bills"
								value={money(infra.cost.actual_provider_reported.amount_minor, infra.cost.currency)}
								hint={`${number(billRecords.length)} imported record${billRecords.length === 1 ? '' : 's'}`}
							/>
							<Kpi
								label="Cost per active user"
								value={usd(infra.cost.allocated_per_user.cost_per_active_user_usd)}
								hint="Estimated allocation, not a provider charge"
							/>
							<Kpi
								label="Cost per paying user"
								value={usd(infra.cost.allocated_per_user.cost_per_paying_user_usd)}
								hint="Estimated allocation, not a provider charge"
							/>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Monthly budget</CardTitle>
								<CardDescription>{infra.labels.estimated}</CardDescription>
							</CardHeader>
							<CardContent>
								{infra.cost.monthly_budget_usd > 0 ? (
									<>
										<div className="flex flex-wrap items-baseline justify-between gap-2">
											<p className="font-mono text-sm text-mathua-primary tabular-nums">
												{usd(infra.cost.estimated_monthly.total_usd)} <span className="text-mathua-muted">of {usd(infra.cost.monthly_budget_usd)}</span>
											</p>
											<p className={`font-mono text-[11px] ${infra.cost.budget_exceeded ? 'text-mathua-red' : 'text-mathua-secondary'}`}>
												{((infra.cost.estimated_monthly.total_usd / infra.cost.monthly_budget_usd) * 100).toFixed(1)}% used
											</p>
										</div>
										<div className="mt-3 h-2 w-full overflow-hidden bg-mathua-surface-elevated">
											<div
												className={`h-full ${infra.cost.budget_exceeded ? 'bg-mathua-red' : 'bg-mathua-blue'}`}
												style={{ width: `${Math.min(100, (infra.cost.estimated_monthly.total_usd / infra.cost.monthly_budget_usd) * 100)}%` }}
											/>
										</div>
										<p className={`mt-3 font-mono text-[11px] ${infra.cost.budget_exceeded ? 'text-mathua-red' : 'text-mathua-secondary'}`}>
											{infra.cost.budget_exceeded ? 'Estimate exceeds the configured budget.' : 'Estimate is within the configured budget.'}
										</p>
									</>
								) : (
									<div className="border border-dashed border-mathua-border p-4 font-mono text-[11px] text-mathua-muted">
										No monthly budget configured. Set MATHUA_MONTHLY_BUDGET_USD to track budget usage here.
									</div>
								)}
							</CardContent>
						</Card>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Estimated cost breakdown</CardTitle>
									<CardDescription>Configured rate card multiplied by measured or configured usage. Not a provider invoice.</CardDescription>
								</CardHeader>
								<CardContent>
									{costRows.length === 0 ? (
										<EmptyState>No cost components are available.</EmptyState>
									) : (
										<div className="space-y-3">
											{costRows.map((row) => (
												<div key={row.key}>
													<div className="flex items-center justify-between gap-3 font-mono text-[11px]">
														<span className="text-mathua-secondary">{row.label}</span>
														<span className="text-mathua-primary tabular-nums">{usd(row.value)}</span>
													</div>
													<div className="mt-1 h-1.5 w-full overflow-hidden bg-mathua-surface-elevated">
														<div
															className="h-full bg-mathua-blue"
															style={{ width: `${maxCost > 0 ? Math.max(1, (row.value / maxCost) * 100) : 0}%` }}
														/>
													</div>
												</div>
											))}
										</div>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>Active account mix</CardTitle>
									<CardDescription>Distinct subjects with API activity in the selected window.</CardDescription>
								</CardHeader>
								<CardContent>
									{(() => {
										const free = infra.usage.active_users.free_registered
										const plus = infra.usage.active_users.plus_registered
										const anon = infra.usage.active_users.anonymous
										const total = free + plus + anon
										const segments = [
											{ label: 'Free registered', value: free, color: 'bg-mathua-blue' },
											{ label: 'Plus registered', value: plus, color: 'bg-mathua-primary' },
											{ label: 'Anonymous', value: anon, color: 'bg-mathua-muted' },
										]
										return (
											<>
												<div className="flex h-3 w-full overflow-hidden bg-mathua-surface-elevated">
													{total > 0 && segments.map((segment) => (
														<div
															key={segment.label}
															className={segment.color}
															style={{ width: `${(segment.value / total) * 100}%` }}
															title={`${segment.label}: ${number(segment.value)}`}
														/>
													))}
												</div>
												<div className="mt-4 grid gap-2 sm:grid-cols-3">
													{segments.map((segment) => (
														<div key={segment.label}>
															<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{segment.label}</p>
															<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{number(segment.value)}</p>
														</div>
													))}
												</div>
											</>
										)
									})()}
									<div className="mt-5 grid grid-cols-2 gap-3 border-t border-mathua-border pt-4 font-mono text-[11px] sm:grid-cols-4">
										<div>
											<p className="text-mathua-muted">API requests</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{compact(infra.usage.summary.api_requests ?? 0)}</p>
										</div>
										<div>
											<p className="text-mathua-muted">AI requests</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{compact(infra.usage.summary.ai_requests ?? 0)}</p>
										</div>
										<div>
											<p className="text-mathua-muted">AI tokens</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{compact(infra.usage.summary.ai_tokens ?? 0)}</p>
										</div>
										<div>
											<p className="text-mathua-muted">Quota denials</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{number(infra.usage.summary.quota_denials ?? 0)}</p>
										</div>
									</div>
								</CardContent>
							</Card>
						</div>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Active learners</CardTitle>
									<CardDescription>Distinct registered and anonymous subjects with recorded API activity per UTC day.</CardDescription>
								</CardHeader>
								<CardContent>
									{usageHasActivity ? (
										<ChartContainer config={ACTIVE_CONFIG} className="h-[250px] w-full">
											<AreaChart data={usageSeries} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis allowDecimals={false} tickLine={false} axisLine={false} width={40} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Area type="monotone" dataKey="registered" stackId="a" stroke="var(--color-registered)" fill="var(--color-registered)" fillOpacity={0.22} />
												<Area type="monotone" dataKey="anonymous" stackId="a" stroke="var(--color-anonymous)" fill="var(--color-anonymous)" fillOpacity={0.22} />
											</AreaChart>
										</ChartContainer>
									) : (
										<EmptyState>No active learner activity has been recorded for this window.</EmptyState>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>AI activity</CardTitle>
									<CardDescription>AI requests and total tokens per UTC day.</CardDescription>
								</CardHeader>
								<CardContent>
									{usageHasActivity ? (
										<ChartContainer config={AI_CONFIG} className="h-[250px] w-full">
											<ComposedChart data={usageSeries} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis yAxisId="left" allowDecimals={false} tickLine={false} axisLine={false} width={40} />
												<YAxis yAxisId="right" orientation="right" tickLine={false} axisLine={false} width={48} tickFormatter={(v: number) => compact(v)} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Bar yAxisId="left" dataKey="ai_requests" fill="var(--color-ai_requests)" radius={[2, 2, 0, 0]} />
												<Line yAxisId="right" type="monotone" dataKey="ai_tokens" stroke="var(--color-ai_tokens)" strokeWidth={2} dot={false} />
											</ComposedChart>
										</ChartContainer>
									) : (
										<EmptyState>No AI usage has been recorded for this window.</EmptyState>
									)}
								</CardContent>
							</Card>

							<Card className="lg:col-span-2">
								<CardHeader>
									<CardTitle>Traffic and quota denials</CardTitle>
									<CardDescription>API request volume and quota enforcement per UTC day.</CardDescription>
								</CardHeader>
								<CardContent>
									{usageHasActivity ? (
										<ChartContainer config={TRAFFIC_CONFIG} className="h-[240px] w-full">
											<ComposedChart data={usageSeries} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis yAxisId="left" allowDecimals={false} tickLine={false} axisLine={false} width={48} tickFormatter={(v: number) => compact(v)} />
												<YAxis yAxisId="right" orientation="right" allowDecimals={false} tickLine={false} axisLine={false} width={40} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Area yAxisId="left" type="monotone" dataKey="api_requests" stroke="var(--color-api_requests)" fill="var(--color-api_requests)" fillOpacity={0.2} />
												<Bar yAxisId="right" dataKey="quota_denials" fill="var(--color-quota_denials)" radius={[2, 2, 0, 0]} />
											</ComposedChart>
										</ChartContainer>
									) : (
										<EmptyState>No API traffic has been recorded for this window.</EmptyState>
									)}
								</CardContent>
							</Card>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Imported provider bills</CardTitle>
								<CardDescription>Provider billing records stay separate from estimates and per-user allocations.</CardDescription>
							</CardHeader>
							<CardContent>
								{billRecords.length === 0 ? (
									<EmptyState>No provider billing records were imported for this window. Actual billed cost remains empty until an operator imports a provider invoice or billing record.</EmptyState>
								) : (
									<Table>
										<TableHeader>
											<TableRow>
												<TableHead>Provider</TableHead>
												<TableHead>Period</TableHead>
												<TableHead>Category</TableHead>
												<TableHead>Source</TableHead>
												<TableHead className="text-right">Amount</TableHead>
											</TableRow>
										</TableHeader>
										<TableBody>
											{billRecords.map((record, index) => (
												<TableRow key={`${textValue(record, ['ID', 'id']) || index}`}>
													<TableCell className="capitalize text-mathua-primary">{textValue(record, ['Provider', 'provider']) || '-'}</TableCell>
													<TableCell className="whitespace-nowrap text-mathua-secondary">
														{textValue(record, ['PeriodStart', 'period_start'])} to {textValue(record, ['PeriodEnd', 'period_end'])}
													</TableCell>
													<TableCell className="text-mathua-secondary">{textValue(record, ['Category', 'category']) || '-'}</TableCell>
													<TableCell className="text-mathua-secondary">{textValue(record, ['Source', 'source']) || '-'}</TableCell>
													<TableCell className="text-right tabular-nums">
														{money(numberValue(record, ['AmountMinor', 'amount_minor']), textValue(record, ['Currency', 'currency']) || infra.cost.currency)}
													</TableCell>
												</TableRow>
											))}
										</TableBody>
									</Table>
								)}
							</CardContent>
						</Card>
					</section>
				</>
			)}
		</div>
	)
}
