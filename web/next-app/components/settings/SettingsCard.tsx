import type { ReactNode } from 'react'

interface SettingsCardProps {
  id: string
  title?: string
  description?: string
  highlighted?: boolean
  danger?: boolean
  bare?: boolean
  children: ReactNode
}

export default function SettingsCard({
  id,
  title,
  description,
  highlighted = false,
  danger = false,
  bare = false,
  children,
}: SettingsCardProps) {
  const borderClass = highlighted
    ? 'border-mathua-blue'
    : danger
      ? 'border-mathua-red'
      : 'border-mathua-border'

  if (bare) {
    return (
      <div id={id} className="scroll-mt-24 space-y-4 min-w-0">
        {title ? (
          <div className="space-y-0.5">
            <h2
              className={`font-mono text-xs uppercase tracking-[0.16em] ${
                danger ? 'text-mathua-red' : 'text-mathua-blue'
              }`}
            >
              {title}
            </h2>
            {description ? <p className="text-xs text-mathua-muted">{description}</p> : null}
          </div>
        ) : null}
        <div className={highlighted ? 'border border-mathua-blue p-1 transition-colors space-y-4' : 'space-y-4'}>
          {children}
        </div>
      </div>
    )
  }

  return (
    <div
      id={id}
      className={`scroll-mt-24 bg-mathua-surface border ${borderClass} rounded-none p-5 sm:p-6 min-w-0 transition-colors`}
    >
      {title ? (
        <div className="mb-4">
          <h2
            className={`font-mono text-sm ${
              danger ? 'text-mathua-red' : 'text-mathua-primary'
            }`}
          >
            {title}
          </h2>
          {description ? <p className="text-mathua-muted text-xs mt-1">{description}</p> : null}
        </div>
      ) : null}
      {children}
    </div>
  )
}
