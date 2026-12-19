'use client'

import AdminShell from '@/components/admin/AdminShell'
import SectionHeader from '@/components/SectionHeader'
import AdminBillingInfrastructure from '@/components/admin/billing-infrastructure'

export default function AdminBillingCostsPage() {
  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Finance" title="Infrastructure costs" />
        <p className="mb-6 max-w-3xl font-mono text-xs text-mathua-secondary">
          Estimated provider costs, actual imported provider bills and measured resource use. Estimates and per-user
          allocations are labelled separately from provider invoices.
        </p>
        <AdminBillingInfrastructure />
      </main>
    </AdminShell>
  )
}
