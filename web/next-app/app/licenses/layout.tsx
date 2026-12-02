'use client'

import Header from '../../components/Header'
import Footer from '../../components/Footer'
import BottomTabs from '../../components/BottomTabs'

export default function LicensesLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <Header links={[
        { label: 'Domains', href: '/domains' },
        { label: 'Docs', href: '/docs' },
        { label: 'Note', href: '/note' },
      ]} />
      <main>{children}</main>
      <Footer />
      <BottomTabs />
    </>
  )
}
