'use client'

// The only file in Mathua that imports `mathlive`. Everything else goes through
// MathInput.tsx, so the dependency has exactly one edge to reason about.
//
// Why this module is separate from MathInput.tsx: MathLive is a custom element
// that needs a DOM and real text measurement (importing it registers
// `<math-field>` as a side effect). That makes it unsafe to evaluate during
// server rendering, so it must sit behind its own module boundary and be pulled
// in lazily. This is that boundary.
//
// Everything here is public MathLive API: own the element, choose the keyboard
// layout on focus, report the value upward, drive Enter to submit. Nothing here
// decides anything about grading or holds answer state.

import { useCallback, useEffect, useLayoutEffect, useRef, type MutableRefObject } from 'react'

const useIsomorphicLayoutEffect = typeof window !== 'undefined' ? useLayoutEffect : useEffect
// Side-effect import: this is what registers the <math-field> custom element.
import 'mathlive'
// Type-only: the runtime class comes from the custom element registry below.
// MathLive's SSR build does not export the class, so a value import breaks the
// server render of this client component.
import type { MathfieldElement } from 'mathlive'
import { layoutsForMode } from './layouts'
import type { MathKeyboardMode } from './keyboards'
import { toPlainAnswer } from './plainAnswer'
import type { MathInputValue } from './types'

// The <math-field> intrinsic is declared in types/math-field.d.ts. React 19
// moved JSX.IntrinsicElements into the react module's JSX namespace, so a
// global JSX declaration no longer augments it.

export interface MathLiveFieldHandle {
  focus: () => void
}

interface Props {
  value: string
  mode: MathKeyboardMode
  disabled: boolean
  placeholder?: string
  /**
   * The server verdict, so the field's own border can carry it.
   *
   * Not a class name. `app/globals.css` styles the host with
   * `math-field.mathua-math-field`, which is more specific than any Tailwind utility, so
   * a `border-mathua-green` passed in here loses to the `border-color` declared there.
   * The attribute is read by that stylesheet instead, and is the same trick
   * `PlainAnswerInput` uses with `data-mathua-loading`.
   */
  status?: import('./types').MathInputStatus
  /** Accessible name. MathLive gives the field `role="group"`, so this is what a screen reader announces. */
  ariaLabel: string
  onChange: (value: MathInputValue) => void
  /** Called with the LaTeX as typed, for optional decoration. Never for grading. */
  onLatex?: (latex: string) => void
  onSubmit: () => void
  /**
   * Typing shortcuts to keep, as MathLive's `{ [typed]: replacement }` map.
   *
   * Defaults to **none**, and that default is the fix for "typing a point has it completing
   * math symbols". MathLive's `inlineShortcuts` default map rewrites bare words as you type:
   * `pi` becomes π, `theta` becomes θ, `alpha` becomes α, `sqrt` becomes √, `+-` becomes ±.
   * On a maths keypad that is helpful; on a physical keyboard it means a learner who types
   * the word "pi" gets a symbol they did not type, in a field whose whole job is to record
   * what they typed. The answer then grades against a different string than the one entered.
   *
   * The allowlist is a prop rather than a global so a host that genuinely wants `sqrt` to
   * expand can ask for it, and so nothing re-enables it for every field at once.
   */
  inlineShortcuts?: Record<string, string>
  handleRef?: MutableRefObject<MathLiveFieldHandle | null>
  /**
   * Incremented by the wrapper each time focus is requested. A counter rather than
   * a boolean because the host asks for focus when a question is revealed, which on
   * the first question is *before* this chunk has resolved, a boolean that was
   * already true would not re-run the effect once the element finally exists.
   */
  focusRequest?: number
  /**
   * Take focus on mount. Set when the plain input shown while this chunk loaded had
   * focus, because that input is removed in the same commit that mounts this field.
   */
  autoFocus?: boolean
}

export default function MathLiveField({
  value,
  mode,
  disabled,
  placeholder,
  status,
  ariaLabel,
  onChange,
  onLatex,
  onSubmit,
  inlineShortcuts,
  handleRef,
  focusRequest = 0,
  autoFocus = false,
}: Props) {
  // Per-keystroke feedback Mathua does not want, configured off once per document.
  //
  // Verified against 0.111.0 rather than assumed: `MathfieldElement._soundsDirectory`
  // defaults to `'./sounds'` and `keypressSound` to `keypress-standard.wav` and friends,
  // loaded with `fetch(`${dir}/${file}`)` on every key. Mathua copies MathLive's
  // *fonts* into `public/fonts` but never shipped `public/sounds`, so every keystroke
  // was issuing a request for a file that does not exist. Setting the static to `null`
  // is the documented way to prevent any sound from being loaded, and `keypressVibration`
  // is the same idea for the vibration API.
  useEffect(() => {
    const ctor = customElements.get('math-field') as typeof MathfieldElement | undefined
    if (!ctor) return
    ctor.soundsDirectory = null
    ctor.keypressVibration = false
  }, [])

  const ref = useRef<MathfieldElement | null>(null)
  // MathLive owns the element's value, so a value arriving from outside has to
  // be pushed in. Tracking what we last sent keeps us from resetting the
  // learner's cursor on every keystroke.
  const lastPushed = useRef<string>('')
  // The virtual keyboard is a page-wide singleton and the Learn feed can hold
  // several fields at once. Remember which layout we installed so a re-focus
  // doesn't stomp on one a sibling field just set.
  const installedMode = useRef<MathKeyboardMode | null>(null)
  // So the listeners, registered once, always call the current handler.
  const onSubmitRef = useRef(onSubmit)
  onSubmitRef.current = onSubmit
  // installKeyboard is declared below; the pointerdown listener needs it now.
  const installKeyboardRef = useRef<(show: boolean) => void>(() => {})

  // Stable on purpose: hosts pass a fresh arrow to `onChange` on every render, and an
  // `emit` that changed identity re-ran the sync effect below, which then wrote the
  // host's (stale) value back over what the learner had just typed.
  const onChangeRef = useRef(onChange)
  onChangeRef.current = onChange
  const onLatexRef = useRef(onLatex)
  onLatexRef.current = onLatex
  // The value the host owns, read synchronously by `emit` so a rejected keystroke
  // can be put back without waiting for a render.
  const valueRef = useRef(value)
  valueRef.current = value
  const disabledRef = useRef(disabled)
  disabledRef.current = disabled
  const emit = useCallback(() => {
    const el = ref.current
    if (!el) return
    if (disabledRef.current) {
      // A disabled field still receives keystrokes from MathLive's own keypad:
      // the keypad inserts through the editor API, which does not consult
      // `readOnly`. The result was an answer that appeared in the box while
      // Check Answer stayed disabled, which reads as a freeze. Put the held
      // value back and report nothing.
      const held = valueRef.current ?? ''
      if (el.value !== held) el.value = held
      lastPushed.current = held
      return
    }
    const latex = el.value ?? ''
    lastPushed.current = latex
    onChangeRef.current({ latex, plainAnswer: toPlainAnswer(el.getValue('plain-text') ?? '') })
    onLatexRef.current?.(latex)
  }, [])

  // Push an externally-owned value in, ChoiceOptions filling the field, or a
  // reused card. Runs in layout effect so the custom element carries any value
  // typed into the loading input before the first paint or DOM query sees it.
  useIsomorphicLayoutEffect(() => {
    const el = ref.current
    if (!el || value === lastPushed.current) return
    lastPushed.current = value
    if (el.value !== value) {
      el.value = value
      emit()
    }
    // `value` only. See the note on `emit`.
  }, [value, emit])

  useEffect(() => {
    if (focusRequest <= 0) return
    // A queued request can land after the learner has moved to another control
    // in the card. Do not pull the caret back from Report or Check.
    const el = ref.current
    const active = document.activeElement as HTMLElement | null
    if (active && active !== document.body && active !== el && !active.closest('.mathua-math-input')) return
    handleRef?.current?.focus()
  }, [focusRequest, handleRef])

  // The learner was typing into the loading input when this chunk arrived. That input
  // is gone, and without this the caret went with it: focus fell to <body>, the next
  // keystrokes reached nothing and Enter submitted nothing. The text they typed has
  // already been pushed in by the value effect above, so the caret lands after it.
  // Mount only, from the render-time value: the input's blur arrives after the swap.
  const autoFocusOnMount = useRef(autoFocus)
  useEffect(() => {
    const el = ref.current
    if (!el || !autoFocusOnMount.current) return
    // The chunk can resolve after the learner has already reached another
    // control, such as Report. Move the caret only when focus is still in the
    // answer area (or nowhere); React 19 can run this mount effect late.
    const active = document.activeElement as HTMLElement | null
    if (active && active !== document.body && active !== el && !active.closest('.mathua-math-input')) return
    el.focus()
    el.executeCommand('moveToMathfieldEnd')
  }, [])

  // `disabled` is a property on the element, not a reflected attribute we can
  // rely on across React versions.
  useEffect(() => {
    const el = ref.current
    if (!el) return
    el.readOnly = disabled
    // MathLive 0.111 reflects `readOnly: true` as a `read-only` attribute but only
    // removes an option's attribute when it differs from the default, and `false` is
    // the default. So the attribute set while the first answer was being checked
    // stayed on the element for the rest of the session, and anything keyed on it --
    // the disabled style in app/globals.css -- saw every later question as read-only.
    if (!disabled) el.removeAttribute('read-only')
    // A checked answer leaves the field read-only with focus still in it, and on a
    // touch screen the keypad stays up. It covers the feedback and the Next button
    // underneath, so the learner sees a greyed-out Check button on a page that no
    // longer responds to anything they can reach. MathLive's own hide-on-read-only
    // path only fires from `setOptions` while the panel is already visible and the
    // field reports focus, which a tap on Check has already taken away. Measured on a
    // Pixel 7 profile: Next was under `.MLK__row` on every question.
    //
    // The keypad is a page-wide singleton, so it is left alone when another field (a
    // sibling card in the Learn feed) is the one the learner is typing into.
    if (disabled) {
      const active = document.activeElement
      if (active === el) el.blur()
      const ctor = customElements.get('math-field') as typeof MathfieldElement | undefined
      if (active === el || !ctor || !(active instanceof ctor)) window.mathVirtualKeyboard?.hide()
    }
  }, [disabled])

  // Take the typed word, not the symbol it abbreviates. `{}` is the documented way to
  // disable the whole map; an omitted prop and an empty object are the same intent here, so
  // both resolve to "nothing is rewritten".
  //
  // Set on the instance rather than on `MathfieldElement.inlineShortcuts` because the
  // static default would apply to every field in the document, including any future host
  // that wants a shortcut, and because MathLive merges the per-instance value over the
  // static one, an empty instance map is a replacement, not an addition.
  // Through a ref keyed on the shortcut *names*, not the object: a host passing an inline
  // `{ sqrt: '\\sqrt' }` literal would otherwise hand us a new identity every render and
  // re-run this effect every render. Two hosts passing equal maps must not thrash.
  const shortcutsRef = useRef<Record<string, string>>(inlineShortcuts ?? {})
  shortcutsRef.current = inlineShortcuts ?? {}
  const shortcutKey = Object.keys(shortcutsRef.current).sort().join(',')
  useEffect(() => {
    const el = ref.current
    if (el) el.inlineShortcuts = shortcutsRef.current
  }, [shortcutKey])

  // What a spacebar press inserts. `mathModeSpace` defaults to `""`, and with it empty
  // the `[Space]` keystroke handler only calls `moveAfterParent()` -- the caret moves
  // and nothing is inserted. That is why the spacebar looked dead: MathLive's own
  // `alphabetic` layout ships `{ label: " ", width: 1.5 }`, which declares no command,
  // no insert and no latex, so `executeKeycapCommand` falls through to
  // `typedText(" ")` and lands on that empty branch. It is an upstream defect, not a
  // Mathua regression.
  //
  // `\,` and not a literal space: TeX discards literal spaces in math mode, so a spacebar
  // inserting `" "` would render and serialise as nothing. `\,` is the payload proven to
  // survive the round trip -- the recorded corpus holds `expression 5 R 3 <- 5\ R\ 3`,
  // which comes back as the plain text `5 R 3` and grades. Three generator answer formats
  // need it: `Q R`, `a sqrt(b)` and `P=[[...]] D=[[...]]`.
  //
  // Set as a property, not as the documented `math-mode-space` attribute. Measured on
  // 0.111.0 with React 18: the attribute is present in the DOM and `placeholder` and
  // `class` are both honoured from it, but `mathModeSpace` stays `""` and the spacebar
  // stays inert. The property and `setOptions({ mathModeSpace })` both work. An attribute
  // that is silently ignored is worse than none -- it reads as configuration and is not.
  useEffect(() => {
    const el = ref.current
    if (el) el.mathModeSpace = '\\,'
  }, [])

  const installKeyboard = useCallback((show: boolean) => {
    const kb = typeof window === 'undefined' ? undefined : window.mathVirtualKeyboard
    if (!kb) return
    // The layout is a page-wide singleton, so every field installs its own on focus
    // or they overwrite each other in the Learn feed.
    if (installedMode.current !== mode) {
      // One MathLive *layout* per Mathua page, plus MathLive's own `alphabetic`, which
      // gives every letter
      // without a 26-key grid Mathua would have to design for a 320px screen and fail
      // the 44px touch-target floor on. With more than one entry in `kb.layouts`,
      // MathLive renders its own layout switcher in the keypad toolbar -- verified, not
      // assumed: the toolbar read "Arithmeticabc" before this was wired up, because a
      // probe set `layouts` by hand and MathLive offered the switcher unprompted.
      //
      // This is what makes a yes/no question typeable. Multiple choice still renders
      // `ChoiceOptions` above the field, so `yes` is a tap; the alphabet is there for the
      // learner who would rather type, and `addition`, `odd` and `Z` have no other route
      // in.
      kb.layouts = [...layoutsForMode(mode), 'alphabetic']
      installedMode.current = mode
    }
    // Show it only where there is no physical keyboard to type on. Opening a
    // 4-row keypad over the answer on every focus of a desktop browser is the
    // "giant calculator" the design is supposed to avoid; on desktop the toggle
    // stays available for the symbolic keys.
    //
    // Only on a tap, never on focus. Every show or hide makes MathLive dispatch
    // `virtual-keyboard-toggle`, and the focused field answers it by blurring and
    // refocusing its keyboard sink. Showing from the focus handler therefore re-entered
    // itself through that refocus, and each blur armed MathLive's 300ms hide timer, so
    // once a field had been focused before it was tapped -- every question after the
    // first, where the host autofocuses it -- the keypad hid and reappeared about every
    // 300ms for as long as the learner typed. Measured on a Pixel 7 profile. Focus
    // still raises the keypad on a touch device: MathLive's own `focusin` listener
    // does that, once.
    if (show && window.matchMedia?.('(pointer: coarse)').matches) kb.show()
  }, [mode])

  installKeyboardRef.current = installKeyboard

  // Enter is bound with a native listener rather than a React onKeyDown prop.
  // Keystrokes originate in the contenteditable sink inside MathLive's shadow root;
  // they are composed and do reach the host, but React's delegated root listener does
  // not reliably see them, and this one must not be flaky.
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Enter') return
      // A read-only field is one whose answer is being checked or has been. The
      // submit button is disabled for the same state, but this listener bypasses
      // it, so a second Enter while the first request was in flight sent the same
      // answer twice and the host staged whichever next question came back last.
      if (el.readOnly) return
      // Deliberately no preventDefault(). MathLive's own Enter handling commits the
      // expression; suppressing it makes the next keystroke replay the field's
      // contents, so "2+2" + Enter produced "2+22+2". Recorded, not assumed.
      onSubmitRef.current?.()
    }
    el.addEventListener('keydown', onKeyDown)
    return () => el.removeEventListener('keydown', onKeyDown)
  }, [])

  // Keep a run of digits in the exponent it was typed into.
  //
  // MathLive's `smartSuperscript` (on by default) moves the caret out of an empty
  // exponent after its first digit. That is what makes `x^2+1` typeable without an
  // arrow key, and `e2e/math-input.spec.ts` relies on it. But it also splits every
  // multi-digit exponent: typing `2^10` produced `2^1` followed by `0`, which reached
  // the grader as the plain text `2^1 0`, and `99^99` arrived as `99^9 9`. A correct
  // answer was marked wrong, and the self-check hint said `2^10` "simplifies to 0".
  //
  // A digit typed straight after a digit that leapt out of an exponent belongs to that
  // exponent: no one writes `2^1` followed by a juxtaposed `0`. So that digit is put
  // back inside, and the caret stays there for the rest of the digit run. The first
  // non-digit leaves the exponent, which is the same thing `smartSuperscript` does for
  // a single digit, so `2^10+1` reads as `2^{10}+1` and `2^10x` as `2^{10}x`.
  //
  // Capture phase on the host, so this runs before MathLive's handler on its keyboard
  // sink inside the shadow root. Only typed keys take part: navigation, deletion, a
  // modifier chord or the virtual keypad resets the run and is left to MathLive.
  useEffect(() => {
    const el = ref.current
    if (!el) return
    let prevDigit = false
    let inExponentRun = false
    const onKeyDown = (e: KeyboardEvent) => {
      const typed = e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey
      if (!typed || el.readOnly) {
        prevDigit = false
        inExponentRun = false
        return
      }
      const digit = e.key >= '0' && e.key <= '9'
      if (digit && prevDigit && !inExponentRun && el.selectionIsCollapsed) {
        const before = el.getValue(0, el.position, 'latex')
        if (/\^[0-9]$/.test(before)) {
          e.preventDefault()
          e.stopImmediatePropagation()
          el.executeCommand('moveToPreviousChar')
          el.insert(e.key)
          inExponentRun = true
          // `insert` from script raises no input event, so report the value here.
          emit()
          return
        }
      }
      if (!digit && inExponentRun) el.executeCommand('moveAfterParent')
      if (!digit) inExponentRun = false
      prevDigit = digit
    }
    el.addEventListener('keydown', onKeyDown, true)
    return () => el.removeEventListener('keydown', onKeyDown, true)
  }, [emit])

  // Raise the keypad when the field is touched.
  //
  // Bound natively on the element rather than through React's `onFocus`: MathLive
  // focuses a contenteditable sink inside its own shadow root, and a tap on a touch
  // profile does not reliably surface as a focus event on the host. `pointerdown`
  // always does.
  //
  // This is also the recovery path. MathLive raises the keyboard from exactly one
  // place, a document `focusin` listener, so if anything hides the panel while the
  // field still holds focus, tapping the field again is the only thing that can bring
  // it back, and that is this handler. MathLive's own `focusout` handler hides the
  // panel when focus genuinely leaves, which is the behaviour we want; nothing else
  // needs to.
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const onPointerDown = () => installKeyboardRef.current(true)
    el.addEventListener('pointerdown', onPointerDown)
    return () => el.removeEventListener('pointerdown', onPointerDown)
  }, [])

  // Publish the keypad's height so page layout can keep clear of it.
  //
  // MathLive positions its own panel relative to the field, so it does not cover the
  // editor -- that part is its job. What it cannot do is shrink the *page*: a sticky
  // header, or a submit button anchored to the bottom of the viewport, still sits
  // underneath a panel whose height Mathua has no idea about. `geometrychange` carries
  // the new bounding rectangle, and this turns it into one CSS custom property so
  // stylesheets can adapt without a hardcoded pixel value that is wrong on every
  // device.
  useEffect(() => {
    if (typeof window === 'undefined') return
    const kb = window.mathVirtualKeyboard
    if (!kb) return
    // The rect is read from `kb.boundingRect`, *not* from the event.
    //
    // 0.111.0's own type documentation says `evt.detail.boundingRect`, and that is
    // wrong: the library dispatches `new Event('geometrychange')`, a plain Event with
    // no `detail` at all, from a ResizeObserver and from `stateChanged()`. A handler
    // written to the documented shape reads `undefined`, computes a height of zero, and
    // reports the keypad as closed forever, which is precisely the failure this exists to
    // prevent. The measured symptom of getting it wrong is in git history.
    const publish = () => {
      const height = Math.round(kb.boundingRect?.height ?? 0)
      document.documentElement.style.setProperty('--mathua-keyboard-height', `${height}px`)
      document.documentElement.dataset.mathuaKeyboard = height > 0 ? 'open' : 'closed'
    }
    const onGeometryChange = () => publish()
    kb.addEventListener('geometrychange', onGeometryChange)
    // The panel can already be up when this mounts (a later card in the Learn feed),
    // so publish the current geometry rather than waiting for the first change.
    publish()
    return () => {
      kb.removeEventListener('geometrychange', onGeometryChange)
      document.documentElement.style.removeProperty('--mathua-keyboard-height')
      delete document.documentElement.dataset.mathuaKeyboard
    }
  }, [])

  // A Learn card can unmount while focused (a 3-miss halt, a concept swap).
  // Leaving the singleton keyboard up would cover the next exercise.
  //
  // This is the only place Mathua hides the keypad. There used to be a
  // capture-phase `pointerdown` listener on `document` that hid it on any tap
  // outside the field, and it had to go: hiding without requiring focus to leave
  // left the field focused with no keyboard and no way back, because MathLive only
  // shows on a *focus transition*. Tapping a non-focusable area, the question
  // text, the page background, did exactly that, and the learner had to tap the
  // field several times before it came back. MathLive's own `focusout` handler
  // covers the case that should actually dismiss.
  useEffect(() => {
    const el = ref.current
    return () => {
      if (typeof window === 'undefined') return
      if (document.activeElement === el) window.mathVirtualKeyboard?.hide()
    }
  }, [])

  if (handleRef) {
    handleRef.current = { focus: () => ref.current?.focus() }
  }

  // MathLive reads its placeholder as mathematics, so a literal space in
  // "Your answer" is discarded and the field reads "Youranswer". Wrap authored
  // placeholder text in \text{} so the space survives. A placeholder that is
  // already LaTeX is left alone.
  const fieldPlaceholder =
    placeholder && !placeholder.startsWith('\\') ? `\\text{${placeholder}}` : placeholder

  return (
    <math-field
      ref={ref}
      class="mathua-math-field clear-of-tabs"
      data-status={status === 'correct' || status === 'incorrect' ? status : undefined}
      placeholder={fieldPlaceholder}
      aria-label={ariaLabel}
      onInput={emit}
      onFocus={() => installKeyboard(false)}
    />
  )
}