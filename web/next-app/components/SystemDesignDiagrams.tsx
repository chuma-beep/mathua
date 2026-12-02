'use client'

import { Tabs, TabsContent, TabsList, TabsTrigger } from './ui/tabs'
import ArchitectureFlow from './ArchitectureFlow'
import SM2MasteryFlow from './SM2MasteryFlow'
import RequestFlow from './SystemDesignFlow/RequestFlow'
import DataModelFlow from './SystemDesignFlow/DataModelFlow'

// The interactive versions of the static figures embedded in the Markdown.
// Tabs are the shadcn/Radix primitive: keyboard arrow navigation, roving focus
// and the aria-selected/tabpanel wiring come from Radix rather than a local
// button strip.
const DIAGRAMS = [
  { value: 'architecture', label: 'Architecture', render: () => <ArchitectureFlow /> },
  { value: 'request', label: 'Request flow', render: () => <RequestFlow /> },
  { value: 'data', label: 'Data model', render: () => <DataModelFlow /> },
  { value: 'mastery', label: 'FSRS-6 and mastery', render: () => <SM2MasteryFlow /> },
]

export default function SystemDesignDiagrams() {
  return (
    <section aria-labelledby="interactive-system-design" className="mt-10 border-t border-mathua-border pt-8">
      <h2
        id="interactive-system-design"
        className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted"
      >
        Interactive diagrams
      </h2>
      <p className="mt-2 max-w-2xl text-sm leading-6 text-mathua-secondary">
        The figures below are the same system, rendered with React Flow. The static figures in the
        article remain the printable and no-JavaScript version.
      </p>
      <Tabs defaultValue="architecture" className="mt-4">
        <TabsList className="h-auto w-full flex-wrap justify-start gap-1 bg-transparent p-0">
          {DIAGRAMS.map((diagram) => (
            <TabsTrigger
              key={diagram.value}
              value={diagram.value}
              className="min-h-[44px] border border-mathua-border bg-mathua-surface px-3 font-mono text-[11px] text-mathua-secondary data-[state=active]:border-mathua-blue data-[state=active]:text-mathua-blue data-[state=active]:shadow-none"
            >
              {diagram.label}
            </TabsTrigger>
          ))}
        </TabsList>
        {DIAGRAMS.map((diagram) => (
          <TabsContent key={diagram.value} value={diagram.value} className="mt-4">
            {diagram.render()}
          </TabsContent>
        ))}
      </Tabs>
    </section>
  )
}
