'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import AppShell from '../../../components/app-shell'
import SectionHeader from '../../../components/SectionHeader'
import Footer from '../../../components/Footer'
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
    return (
      <AppShell>
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-20" />
        <Footer />
      </AppShell>
    )
  }

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-clip min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">
            Connected apps need an account: access is stored per learner.
          </p>
          <Link
            href="/login"
            className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center"
          >
            Sign in
          </Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-3xl mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-16 overflow-x-clip min-w-0">
        <section className="pt-8 min-w-0">
          <div className="flex justify-between items-center mb-4">
            <Link href="/settings?tab=connections" className="text-mathua-secondary text-sm hover:text-mathua-primary">
              ← Settings
            </Link>
            <Link href="/docs/connections" className="font-mono text-xs text-mathua-blue hover:underline">
              Connection guide
            </Link>
          </div>

          <div className="mt-6 min-w-0">
            <SectionHeader label="Connected apps" title="Files, courses and AI keys" />
            <p className="text-mathua-secondary text-sm text-center mt-2 mb-8">
              Connect an account so Mathua can read only the files you choose. Connecting never starts an import by
              itself.
            </p>
            <ConnectedAppsPanel returnTo="/settings/integrations" renderByok />
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
