# Limits by conjugates

A conjugate removes a square-root difference that would otherwise give zero over zero.

## Multiplying by the conjugate

For a difference \(\sqrt{A}-\sqrt{B}\), multiply numerator and denominator by \(\sqrt{A}+\sqrt{B}\). The product is \(A-B\), which often factors.

The conjugate is the same two terms with the sign between them changed. It rationalizes the numerator.

Multiplying by the conjugate is valid because the conjugate is nonzero near the limit point.

## Cancelling the zero factor

After rationalizing, the factor that caused the zero in the denominator usually cancels. The remaining expression can be evaluated by substitution.

The cancelled factor is not zero at the limit point in the simplified expression. The original function was undefined there.

The limit can exist even when the function value does not, which is the idea of a removable discontinuity.

## The one-sided form

With \(\sqrt{x}\), the domain is \(x\ge0\). At a boundary point only one side is available, so the limit is one-sided.

For \((x-a^2)/(\sqrt{x}-a)\), the conjugate gives a limit of \(2a\). The direction matters only if the domain is restricted.

Check the domain before deciding whether a two-sided limit is meaningful.

## Theorem (Limits with a square-root difference)

For nonnegative \(A\) and \(B\),
\[
(\sqrt{A} - \sqrt{B})(\sqrt{A} + \sqrt{B}) = A - B .
\]
If a quotient has the form \((\sqrt{A(x)} - \sqrt{B(x)})/C(x)\) with \(A(a) = B(a)\), multiplying numerator and denominator by \(\sqrt{A} + \sqrt{B}\) replaces the difference by \(A - B\), which often contains the factor \(x - a\) that also divides \(C\). The limit is then read from the reduced quotient.

## Proof

The identity is the difference of squares. Multiplying numerator and denominator by the same nonzero quantity preserves the quotient for \(x \neq a\). If \(A - B = (x-a)D(x)\) and \(C = (x-a)E(x)\), the quotient equals \(D(x)/(E(x)(\sqrt{A} + \sqrt{B}))\) off \(a\). The square root is continuous at every positive argument, so the reduced expression has the limit obtained by substitution whenever its denominator is nonzero there.

## Worked example

Evaluate
\[
\lim_{x \to 3} \frac{\sqrt{x+1} - 2}{x - 3}.
\]
Multiply by \((\sqrt{x+1} + 2)/(\sqrt{x+1} + 2)\). The numerator becomes \((x+1) - 4 = x - 3\), so
\[
\frac{\sqrt{x+1} - 2}{x-3} = \frac{x-3}{(x-3)(\sqrt{x+1}+2)} = \frac{1}{\sqrt{x+1}+2}
\]
for \(x \neq 3\). Substituting \(x = 3\) gives \(1/(2+2) = 1/4\).

**Answer.** \(1/4\).

**Check.** At \(x = 3.01\) the quotient is \((2.002498\ldots - 2)/0.01 = 0.2498\ldots\), and at \(x = 2.99\) it is \(0.2502\ldots\). Both sides approach \(0.25\).

### Common mistake

Multiplying only the numerator by the conjugate changes the expression. The conjugate must multiply both numerator and denominator, and the denominator factor \(\sqrt{x+1}+2\) must be kept, because it is what remains after the cancellation.
