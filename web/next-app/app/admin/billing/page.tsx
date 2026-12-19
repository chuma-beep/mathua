'use client'

import AdminShell from '@/components/admin/AdminShell'
import SectionHeader from '@/components/SectionHeader'
import AdminBillingRevenue from '@/components/admin/billing-revenue'

export default function AdminBillingPage() {
  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Finance" title="Billing & revenue" />
        <p className="mb-6 max-w-3xl font-mono text-xs text-mathua-secondary">
          User payments to Mathua from verified provider events or operator imports. MRR is an estimate from the
          configured plan prices, not collected cash.
        </p>
        <AdminBillingRevenue />
      </main>
    </AdminShell>
  )
}
