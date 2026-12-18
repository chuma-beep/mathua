'use client'

import AdminShell from '@/components/admin/AdminShell'
import SectionHeader from '../../../components/SectionHeader'
import AdminBillingDashboard from '../../../components/admin/billing'

export default function AdminBillingPage() {
  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Administration" title="Billing & costs" />
        <p className="mb-6 max-w-3xl font-mono text-xs text-mathua-secondary">
          User payments to Mathua and Mathua&apos;s infrastructure bills are separate reports. Actual provider-reported
          amounts, estimates and per-user allocations are labelled independently.
        </p>
        <AdminBillingDashboard />
      </main>
    </AdminShell>
  )
}
