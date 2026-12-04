'use client'

import Header from '../../components/Header'
import Footer from '../../components/Footer'
import BottomTabs from '../../components/BottomTabs'
import DocsShell from '../../components/docs/DocsShell'

export default function DocsLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <Header
        links={[
          { label: 'Domains', href: '/domains' },
          { label: 'Docs', href: '/docs' },
          { label: 'Note', href: '/note' },
        ]}
      />
      <main>
        <DocsShell>{children}</DocsShell>
      </main>
      <Footer />
      <BottomTabs />
    </>
  )
}
