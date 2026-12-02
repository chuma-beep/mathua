# The limit of a rational sequence

## Only the highest powers matter

For a ratio of polynomials as the index grows, the highest power in each dominates everything else. Dividing numerator and denominator by that power leaves the other terms tending to zero and the limit as the ratio of the two leading coefficients.

So the limit is read off the leading terms in one step, and the lower ones never enter.

## Comparing the degrees

The method depends on the two degrees. Equal degrees give the ratio of the leading coefficients, a numerator of higher degree gives divergence to infinity, and a denominator of higher degree gives zero.

Those three cases cover every rational sequence, and separating them is the whole of the reasoning.

## When the degrees differ

A numerator of higher degree grows faster than the denominator, so the ratio increases without bound. A denominator of higher degree shrinks the ratio toward zero. Only the equal case produces a finite non-zero limit.

Recognising the case before computing is what keeps the arithmetic to one division rather than a long comparison.

## Theorem (limits of sequences)

A sequence $(a_n)$ converges to $L$ if for every $\varepsilon > 0$ there is $N$ with $|a_n - L| < \varepsilon$ for all $n > N$. Limits are unique, respect arithmetic, and if $a_n \to L$ and $f$ is continuous at $L$ then $f(a_n) \to f(L)$.

## Proof

Uniqueness: if $a_n \to L$ and $a_n \to M$ with $L \neq M$, take $\varepsilon = |L - M|/2$; beyond the larger of the two thresholds both $|a_n - L| < \varepsilon$ and $|a_n - M| < \varepsilon$ hold, and the triangle inequality gives $|L - M| \le |L - a_n| + |a_n - M| < |L - M|$, a contradiction. Arithmetic and the continuity statement follow by applying the corresponding epsilon-delta arguments to the difference, sum and composition, using that a convergent sequence is bounded.

## Worked example

Find $\lim_{n \to \infty} \dfrac{3n^2 + n}{n^2 + 1}$.

**Step 1.** Divide numerator and denominator by $n^2$: $\dfrac{3 + 1/n}{1 + 1/n^2}$.

**Step 2.** $1/n \to 0$ and $1/n^2 \to 0$.

**Step 3.** By the quotient rule for limits (the denominator tends to $1 \neq 0$), the limit is $3/1 = 3$.

**Answer.** The limit is $3$.

**Check.** For $n = 100$ the ratio is $(30000 + 100)/(10000 + 1) = 30100/10001 \approx 3.0097$, within $0.01$ of $3$; for $n = 1000$ it is $3.000999$, so the error is of order $1/n$, consistent with the expansion $\frac{3 + 1/n}{1 + 1/n^2} = 3 - \frac{3}{n} + O(n^{-2})$.

### Common mistake

Cancelling $n^2$ term by term and announcing $\infty/\infty = 1$, or dividing only the leading terms and losing the $+n$. Dividing every term by the highest power present is the reliable move.
