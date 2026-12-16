'use client'

import { ChevronDown, ChevronUp } from './icons'
import { useChrome } from '../hooks/useChrome'

// The chrome's tap control. It has to outlive the bars it controls: when they
// are off screen there is nothing left to tap, so both of these stay put and one
// of them is always the way back in.
//
// Deliberately not rendered inside Header. The header's backdrop-blur creates a
// containing block that would trap this position:fixed child, and the header
// goes inert while hidden, which would disable the control exactly when it is
// needed. The root layout mounts it instead.

// The tab bar sits at this offset from the bottom; the chevron goes just above
// it so it is never under the bar's links.
const BAR_OFFSET = 'max(12px, env(safe-area-inset-bottom))'
const BAR_HEIGHT = 56

export default function ChromeToggle() {
  const { visible, toggle, hasChrome, hasTabs } = useChrome()

  // Nothing to hide on a page without chrome (mobile /profile has neither a
  // header nor a tab bar), so a control here would do nothing.
  if (!hasChrome) return null

  // Tucked right on the upper rim of the tab bar when visible (compact handle
  // inside a full 44px touch target so it does not float up over card text).
  const chevronBottom = hasTabs && visible
    ? `calc(${BAR_OFFSET} + ${BAR_HEIGHT - 12}px)`
    : 'max(4px, env(safe-area-inset-bottom))'

  return (
    <>
      {/* Full-width bottom strip: the "tap the screen to bring it back" target.
          Live only while the bars are hidden. When they are showing this would
          sit under the tab bar and in front of whatever content is at the bottom
          of the page, so it is inert then and the chevron does the hiding. */}
      <div
        aria-hidden="true"
        data-testid="chrome-tap-strip"
        onClick={visible ? undefined : toggle}
        className={`lg:hidden fixed inset-x-0 z-30 ${visible ? 'pointer-events-none' : 'pointer-events-auto'}`}
        style={{ bottom: 0, height: 'calc(28px + env(safe-area-inset-bottom))' }}
      />

      <button
        type="button"
        onClick={toggle}
        aria-expanded={visible}
        aria-label={visible ? 'Hide navigation' : 'Show navigation'}
        data-testid="chrome-toggle"
        className="lg:hidden fixed left-1/2 z-40 flex h-11 w-12 -translate-x-1/2 items-end justify-center bg-transparent text-mathua-muted transition-[bottom] duration-300 ease-out active:text-mathua-blue motion-reduce:transition-none"
        style={{ bottom: chevronBottom }}
      >
        <span className="flex h-6 w-11 items-center justify-center rounded-full border border-mathua-border bg-mathua-surface shadow-sm">
          {visible ? (
            <ChevronDown size={15} />
          ) : (
            <ChevronUp size={15} />
          )}
        </span>
      </button>
    </>
  )
}
