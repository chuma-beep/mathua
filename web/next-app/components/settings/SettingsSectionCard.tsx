import type { ReactNode } from 'react'

interface SettingsSectionCardProps {
  id: string
  title: string
  description: string
  danger?: boolean
  bare?: boolean
  children: ReactNode
}

export default function SettingsSectionCard({
  id,
  title,
  description,
  danger = false,
  bare = false,
  children,
}: SettingsSectionCardProps) {
  return (
    <section id={id} aria-labelledby={`${id}-heading`} className="scroll-mt-24 space-y-3 min-w-0">
      <div className="space-y-0.5">
        <h2
          id={`${id}-heading`}
          className={`font-mono text-xs uppercase tracking-[0.16em] ${
            danger ? 'text-mathua-red' : 'text-mathua-blue'
          }`}
        >
          {title}
        </h2>
        <p className="text-xs text-mathua-muted">{description}</p>
      </div>

      {bare ? (
        <div className="space-y-4 min-w-0">{children}</div>
      ) : (
        <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 space-y-6 w-full max-w-full min-w-0 overflow-hidden">
          {children}
        </div>
      )}
    </section>
  )
}
