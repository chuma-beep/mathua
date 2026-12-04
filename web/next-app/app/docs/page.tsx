import type { Metadata } from 'next'
import Link from 'next/link'
import DocsPager from '../../components/docs/DocsPager'
import { DOCS_NAV_GROUPS, DOCS_RELATED_LINKS } from '../../lib/docsNav'

export const metadata: Metadata = {
  title: 'Documentation - Mathua',
  description:
    'Guides, connections, architecture, system design, administration, math input and the contributing guide for Mathua, the open-source adaptive math learning engine.',
}

export default function DocsIndexPage() {
  const cardGroups = DOCS_NAV_GROUPS.filter((group) => group.id !== 'overview')

  return (
    <div className="min-w-0 max-w-[820px]">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2 font-mono text-xs text-mathua-muted">
        <Link href="/" className="text-mathua-muted no-underline hover:text-mathua-primary">
          ← Mathua
        </Link>
        <span>Press Ctrl+K or / to search all docs</span>
      </div>

      <header className="border-b border-mathua-border pb-6 mb-8">
        <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-blue">
          Documentation
        </p>
        <h1 className="mt-1.5 text-2xl sm:text-3xl font-normal tracking-tight text-mathua-primary">
          Mathua Docs
        </h1>
        <p className="mt-2.5 max-w-2xl text-sm sm:text-base text-mathua-secondary leading-relaxed">
          Guides for typing mathematics and connecting external tools, alongside the engineering references generated directly from the repository Markdown.
        </p>
      </header>

      <div className="space-y-9">
        {cardGroups.map((group) => (
          <section key={group.id} aria-labelledby={`overview-${group.id}`} className="space-y-3">
            <h2
              id={`overview-${group.id}`}
              className="font-mono text-[11px] uppercase tracking-[0.18em] text-mathua-muted"
            >
              {group.label}
            </h2>
            <div className="grid gap-3 sm:grid-cols-2">
              {group.items.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  className="group flex flex-col justify-between border border-mathua-border bg-mathua-surface p-4 no-underline transition-colors hover:border-mathua-blue"
                >
                  <div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-base text-mathua-primary group-hover:text-mathua-blue">
                        {item.title}
                      </span>
                      <span className="font-mono text-xs text-mathua-muted group-hover:text-mathua-blue" aria-hidden="true">
                        →
                      </span>
                    </div>
                    <p className="mt-1.5 text-xs sm:text-sm text-mathua-muted leading-relaxed">
                      {item.description}
                    </p>
                  </div>
                </Link>
              ))}
            </div>
          </section>
        ))}

        <section aria-labelledby="overview-related" className="space-y-3">
          <h2
            id="overview-related"
            className="font-mono text-[11px] uppercase tracking-[0.18em] text-mathua-muted"
          >
            App guides and notices
          </h2>
          <div className="grid gap-3 sm:grid-cols-3">
            {DOCS_RELATED_LINKS.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className="group border border-mathua-border bg-mathua-bg p-3.5 no-underline transition-colors hover:border-mathua-blue"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-xs text-mathua-primary group-hover:text-mathua-blue">
                    {link.title}
                  </span>
                  <span className="font-mono text-[11px] text-mathua-muted group-hover:text-mathua-blue" aria-hidden="true">
                    →
                  </span>
                </div>
                <p className="mt-1 text-xs text-mathua-muted leading-relaxed">{link.description}</p>
              </Link>
            ))}
          </div>
        </section>

        <section aria-labelledby="overview-quickstart" className="border-t border-mathua-border pt-7 space-y-3">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h2 id="overview-quickstart" className="text-lg font-normal text-mathua-primary">
              Run Mathua locally
            </h2>
            <span className="font-mono text-[11px] text-mathua-muted">Requires Go 1.26+</span>
          </div>
          <pre className="overflow-x-auto border border-mathua-border bg-mathua-surface p-4 font-mono text-xs text-mathua-secondary leading-relaxed">
{`git clone https://github.com/chuma-beep/mathua.git
cd mathua
go build -o bin/mathua ./cmd/mathua

# Run the web server (SQLite by default)
./bin/mathua --serve --port 8080`}
          </pre>
        </section>
      </div>

      <DocsPager currentHref="/docs" />
    </div>
  )
}
