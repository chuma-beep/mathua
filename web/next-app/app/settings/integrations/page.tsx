'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import ConnectedAppsPanel from '../../../components/settings/ConnectedAppsPanel'
import { isLoggedIn } from '../../../lib/auth'

export default function IntegrationsPage() {
  const [restricted, setRestricted] = useState(false)
  const [checked, setChecked] = useState(false)

  useEffect(() => {
    setRestricted(!isLoggedIn())
    setChecked(true)
  }, [])

  if (!checked) {
    return <div className="min-h-screen bg-mathua-bg text-mathua-primary" />
  }

  if (restricted) {
    return (
      <div className="min-h-screen bg-mathua-bg text-mathua-primary flex flex-col items-center justify-center px-4 text-center">
        <p className="font-mono text-xs text-mathua-secondary mb-4">
          Connected apps need an account: access is stored per learner.
        </p>
        <div className="flex items-center gap-3">
          <Link
            href="/login"
            className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center"
          >
            Sign in
          </Link>
          <Link href="/" className="font-mono text-xs text-mathua-muted hover:text-mathua-primary">
            ← Back to Mathua
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-mathua-bg text-mathua-primary">
      <header className="sticky top-0 z-20 border-b border-mathua-border bg-mathua-surface">
        <div className="mx-auto flex h-14 max-w-5xl items-center justify-between px-4 sm:px-8">
          <Link
            href="/settings?tab=connections"
            className="font-mono text-xs text-mathua-secondary hover:text-mathua-blue no-underline"
          >
            ← Back to Settings
          </Link>
          <Link href="/docs/connections" className="font-mono text-xs text-mathua-blue hover:underline">
            Connection guide
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-4 py-8 sm:px-8">
        <div className="mb-6">
          <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-blue">Connected apps</p>
          <h1 className="mt-1 text-2xl font-normal tracking-tight text-mathua-primary">
            Files, courses and AI keys
          </h1>
          <p className="mt-1 text-sm text-mathua-muted">
            Connect an account so Mathua can read only the files you choose. Connecting never starts an import by
            itself.
          </p>
        </div>

        <ConnectedAppsPanel returnTo="/settings/integrations" renderByok />
      </main>
    </div>
  )
}
