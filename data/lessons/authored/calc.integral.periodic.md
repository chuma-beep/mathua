# Integrals of periodic functions

Every period of a periodic function contributes the same integral. That fact turns an integral over many periods into one period multiplied by the count.

## Many periods

If the integral over one period is \(I\), the integral over \(k\) periods is \(kI\). The period count multiplies and never changes the shape.

## Splitting a period

If the first half of a period contributes \(J\) and the whole period contributes \(I\), the second half contributes \(I-J\). The two halves add to the whole.

## The average

The average value over one period is the integral divided by the period. For a period \(T\) and integral \(I\), the average is \(I/T\).

To check your understanding, integrate one period, subtract the first half and divide by the period.

Periodicity turns a long integral into a multiplication.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Integrals of periodic functions)

If \(f\) has period \(T\), so that \(f(x+T)=f(x)\) for all \(x\), then for every real \(a\),
\[
\int_a^{a+T} f(x)\,dx = \int_0^T f(x)\,dx.
\]
The integral over any interval of length \(T\) is the same.

## Proof

Split \(\int_a^{a+T}\) at the multiples of \(T\) that lie inside it and shift each whole period back to \([0,T]\) by the substitution \(u=x-kT\). The shifted pieces cover \([0,T]\) exactly once, so they sum to \(\int_0^T f\). Alternatively, let \(G(a)=\int_a^{a+T}f\); then \(G'(a)=f(a+T)-f(a)=0\), so \(G\) is constant.

## Worked example

Compute \(\int_{\pi}^{2\pi}\sin^2 x\,dx\). Since \(\sin^2\) has period \(\pi\), this equals \(\int_0^{\pi}\sin^2 x\,dx\). Using \(\sin^2 x=(1-\cos 2x)/2\),
\[
\int_0^{\pi}\frac{1-\cos 2x}{2}\,dx = \frac{\pi}{2} - \frac{1}{4}\left[\sin 2x\right]_0^{\pi} = \frac{\pi}{2}.
\]
The integral is positive, not zero.

**Answer.** \(\pi/2\).

**Check.** The graph of \(\sin^2\) over \([\pi,2\pi]\) is a copy of the arch over \([0,\pi]\), whose area is \(\pi/2\).

### Common mistake

A common error is to assume that the integral over one period is zero. That holds for \(\sin\) and \(\cos\) over a signed period, but not for a nonnegative periodic function such as \(\sin^2\). Periodicity fixes the value over every period; it does not make the value zero.
