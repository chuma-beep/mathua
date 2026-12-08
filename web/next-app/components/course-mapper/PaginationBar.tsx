'use client'

interface PaginationBarProps {
  page: number
  pageSize: number
  total: number
  onPageChange: (next: number) => void
  compact?: boolean
  pageSizes?: number[]
  onPageSizeChange?: (next: number) => void
  itemLabel?: string
}

export default function PaginationBar({
  page,
  pageSize,
  total,
  onPageChange,
  compact = false,
  pageSizes,
  onPageSizeChange,
  itemLabel = 'items',
}: PaginationBarProps) {
  const effectiveSize = pageSize > 0 ? pageSize : Math.max(1, total)
  const totalPages = Math.max(1, Math.ceil(total / effectiveSize))
  const safePage = Math.min(Math.max(1, page), totalPages)
  const start = total === 0 ? 0 : (safePage - 1) * effectiveSize + 1
  const end = Math.min(total, safePage * effectiveSize)

  if (total === 0 || (totalPages <= 1 && !pageSizes)) return null

  const pageNumbers: number[] = []
  const maxVisible = compact ? 3 : 5
  let first = Math.max(1, safePage - Math.floor(maxVisible / 2))
  const last = Math.min(totalPages, first + maxVisible - 1)
  first = Math.max(1, last - maxVisible + 1)
  for (let n = first; n <= last; n++) {
    pageNumbers.push(n)
  }

  return (
    <nav
      aria-label={`Pagination for ${itemLabel}`}
      className={`flex flex-wrap items-center justify-between gap-2 ${compact ? 'pt-2' : 'mt-4 border-t border-mathua-border pt-3'}`}
    >
      <div className="flex flex-wrap items-center gap-3">
        <p className="font-mono text-[10px] text-mathua-muted">
          {compact ? `${start}-${end} of ${total}` : `Showing ${start} to ${end} of ${total} ${itemLabel}`}
        </p>
        {pageSizes && onPageSizeChange ? (
          <label className="inline-flex items-center gap-1.5 font-mono text-[10px] text-mathua-muted">
            <span>Per page</span>
            <select
              value={pageSize}
              onChange={(event) => onPageSizeChange(Number(event.target.value))}
              className="min-h-[44px] sm:min-h-[30px] border border-mathua-border bg-mathua-bg px-2 font-mono text-xs sm:text-[10px] text-mathua-primary"
            >
              {pageSizes.map((size) => (
                <option key={size} value={size}>
                  {size === 0 ? 'All' : size}
                </option>
              ))}
            </select>
          </label>
        ) : null}
      </div>

      {totalPages > 1 ? (
        <div className="flex flex-wrap items-center gap-1">
          <button
            type="button"
            disabled={safePage <= 1}
            onClick={() => onPageChange(safePage - 1)}
            className={`${compact ? 'min-h-[32px] px-2' : 'min-h-[36px] px-2.5'} border border-mathua-border font-mono text-[10px] text-mathua-primary hover:border-mathua-blue disabled:opacity-40`}
          >
            {compact ? 'Prev' : 'Previous'}
          </button>
          {!compact && first > 1 ? (
            <>
              <button
                type="button"
                onClick={() => onPageChange(1)}
                className="min-h-[36px] min-w-[32px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-muted hover:border-mathua-blue"
              >
                1
              </button>
              {first > 2 ? <span className="px-1 font-mono text-[10px] text-mathua-muted">...</span> : null}
            </>
          ) : null}
          {pageNumbers.map((num) => (
            <button
              key={num}
              type="button"
              aria-current={num === safePage ? 'page' : undefined}
              onClick={() => onPageChange(num)}
              className={`${compact ? 'min-h-[32px] min-w-[28px] px-1.5' : 'min-h-[36px] min-w-[32px] px-2'} border font-mono text-[10px] ${
                num === safePage
                  ? 'border-mathua-blue text-mathua-blue'
                  : 'border-mathua-border text-mathua-muted hover:border-mathua-blue'
              }`}
            >
              {num}
            </button>
          ))}
          {!compact && last < totalPages ? (
            <>
              {last < totalPages - 1 ? <span className="px-1 font-mono text-[10px] text-mathua-muted">...</span> : null}
              <button
                type="button"
                onClick={() => onPageChange(totalPages)}
                className="min-h-[36px] min-w-[32px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-muted hover:border-mathua-blue"
              >
                {totalPages}
              </button>
            </>
          ) : null}
          <button
            type="button"
            disabled={safePage >= totalPages}
            onClick={() => onPageChange(safePage + 1)}
            className={`${compact ? 'min-h-[32px] px-2' : 'min-h-[36px] px-2.5'} border border-mathua-border font-mono text-[10px] text-mathua-primary hover:border-mathua-blue disabled:opacity-40`}
          >
            Next
          </button>
        </div>
      ) : null}
    </nav>
  )
}
