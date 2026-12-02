# Symmetry and definite integrals

This lesson develops symmetry and definite integrals through three connected ideas. Work through the sections in order and check each example before moving on.

## Even functions

An even function is symmetric about the vertical axis. The area on the left of the axis equals the area on the right, so the integral over a symmetric interval is twice the integral over half of it.

The rule requires the interval to be symmetric about zero. If the interval is shifted, translate it first or use a substitution.

An even integrand can still have a large value. Symmetry halves the work, not the answer.

## Odd functions

An odd function has half-turn symmetry about the origin. The area above the axis on one side cancels the signed area below the axis on the other side.

The integral of an odd function over a symmetric interval is therefore zero, provided the integral exists. This is a cancellation of signed areas, not a claim that the function is zero.

Improper integrals need extra care. The symmetric limit may exist even when the two one-sided improper integrals diverge separately.

## Combining even and odd parts

Any function can be split into an even part and an odd part. On a symmetric interval the odd part integrates to zero and only the even part contributes.

This decomposition explains why many Fourier coefficients vanish. It also gives a quick check on a complicated integral before any antiderivative is attempted.

Test the integrand for symmetry first, then compute only the surviving part. State the symmetry you used in the explanation.

## Theorem (Integrals over symmetric intervals)

If \(f\) is even, \(f(-x)=f(x)\), then \(\int_{-a}^{a} f=2\int_0^a f\). If \(f\) is odd, \(f(-x)=-f(x)\), then \(\int_{-a}^{a} f=0\).

## Proof

Split \(\int_{-a}^{a} f=\int_{-a}^0 f+\int_0^a f\) and substitute \(u=-x\) in the first piece, so \(dx=-du\) and
\[
\int_{-a}^{0} f(x)\,dx=\int_0^a f(-u)\,du.
\]
For even \(f\) this equals \(\int_0^a f\), doubling it; for odd \(f\) it equals \(-\int_0^a f\), cancelling it.

## Worked example

Compute \(\int_{-2}^{2}(x^3+x^2)\,dx\). The interval is symmetric. The term \(x^3\) is odd, so its integral is zero. The term \(x^2\) is even, so
\[
\int_{-2}^{2} x^2\,dx = 2\int_0^2 x^2\,dx = 2\cdot\frac83 = \frac{16}{3}.
\]
The total is \(16/3\).

**Answer.** \(16/3\).

**Check.** An antiderivative is \(x^4/4+x^3/3\); at \(2\) it is \(4+8/3\), at \(-2\) it is \(4-8/3\), and the difference is \(16/3\).

### Common mistake

Symmetry applies only to a symmetric interval. Also, an even integrand doubles rather than vanishes: \(\int_{-1}^{1}|x|\,dx=1\), not \(0\). A function need not be even or odd, in which case neither shortcut applies.
