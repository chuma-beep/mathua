# Initial and final value theorems

The initial and final value theorems read limiting values of a time function from its Laplace transform.

## Read the initial value

The initial value is the limit of s times the transform as s tends to infinity. The limit must exist for the theorem to apply. A transform with a polynomial numerator of lower degree gives zero.

## Read the final value

The final value is the limit of s times the transform as s tends to zero. All poles of the transform must lie in the open left half-plane. A pole on the imaginary axis or in the right half-plane makes the final value theorem invalid.

## Check the limit conditions

Verify that the time function has a limit and that the poles satisfy the stability condition. The theorems give a quick check but not a substitute for the inverse transform. A failed hypothesis is the usual reason for a wrong answer.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (initial and final value theorems)

If $f$ and $f'$ have transforms and the limits exist, then
$$f(0^+)=\lim_{s\to\infty}sF(s),\qquad f(\infty)=\lim_{s\to0}sF(s),$$
the second provided every pole of $F$ lies in $\Re s<0$ (or at $s=0$ simply).

## Proof

From $\mathcal L\{f'\}=sF-f(0^+)$ let $s\to\infty$: the left side tends to $0$ because the integrand $e^{-st}f'$ is dominated by $|f'|e^{-\sigma t}$ and the tail estimate gives $|sF-f(0^+)|\le C/\sigma$, hence the first identity. Letting $s\to0$ instead gives $\int_0^\infty f'=f(\infty)-f(0^+)$, and $sF\to f(0^+)$ at $s=0$, so the two agree; the pole condition ensures $f(t)$ has a limit as $t\to\infty$ rather than oscillating.

## Worked example

For $F(s)=\frac{1}{s(s+2)}$ find $f(0^+)$ and $f(\infty)$.

**Step 1.** $\lim_{s\to\infty}\frac{s}{s(s+2)}=0=f(0^+)$.

**Step 2.** $\lim_{s\to0}\frac{s}{s(s+2)}=\frac12$; the only poles are $0$ and $-2$, so the final value applies.

**Step 3.** Indeed $\mathcal L^{-1}\{F\}=\frac12(1-e^{-2t})$, whose limit is $\frac12$.

**Answer.** $f(0^+)=0$, $f(\infty)=\frac12$.

**Check.** $\frac12(1-e^{-0})=0$ and $\frac12(1-0)=\frac12$.

### Common mistake

Applying the final value theorem when a pole lies on the imaginary axis. For $F=\frac{s}{s^2+1}$ the formula would give $0$, but $f=\cos t$ has no limit.
