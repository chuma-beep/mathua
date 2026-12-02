# Monotonicity of sequences

A monotone sequence always moves in one direction. A bounded monotone sequence converges, which is the main reason monotonicity matters.

## Increasing and decreasing

Compare consecutive terms. If every term is at least the one before, the sequence is increasing; if at most, it is decreasing.

## Boundedness

A sequence is bounded above when some number is at least every term and bounded below when some number is at most every term.

## Convergence

A sequence that is increasing and bounded above converges to its least upper bound. The decreasing case is the mirror statement.

To check your understanding, compare consecutive terms, find an upper bound and use monotonicity.

Monotonicity plus boundedness is enough for convergence, even without a formula for the limit.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a bounded monotone sequence converges)

If $(a_n)$ is increasing and bounded above, then $(a_n)$ converges to its least upper bound. One practical criterion is the difference test: if $a_{n+1} - a_n > 0$ for every $n$, the sequence is strictly increasing.

## Proof

Let $L$ be the least upper bound of the set $\{a_n\}$, which exists by completeness of the reals whenever the set is non-empty and bounded above. Given $\varepsilon > 0$, the number $L - \varepsilon$ is not an upper bound, so some term satisfies $a_N > L - \varepsilon$. Because the sequence is increasing, every $n \ge N$ has $a_n \ge a_N > L - \varepsilon$, while $a_n \le L$ always. Hence $|a_n - L| < \varepsilon$ for all $n \ge N$, which is convergence to $L$. The decreasing case is the same argument applied to $-a_n$.

## Worked example

**Step 1.** Consider $a_n = \dfrac{n}{n+1} = 1 - \dfrac{1}{n+1}$.

**Step 2.** Compute the difference:

$$a_{n+1} - a_n = \frac{1}{n+1} - \frac{1}{n+2} = \frac{1}{(n+1)(n+2)} > 0,$$

so the sequence is strictly increasing.

**Step 3.** Bound it: $0 < a_n < 1$ for every $n$, and $a_n \to 1$ because $\frac{1}{n+1} \to 0$.

**Answer.** $(a_n)$ increases and converges to $1$.

**Check.** $a_1 = 0.5$, $a_2 \approx 0.667$, $a_{10} \approx 0.909$, $a_{100} \approx 0.990$, climbing towards $1$ without exceeding it.

### Common mistake

Declaring convergence from the first few terms. The sequence $a_n = \sin(n)$ sampled at $n = 1, 2, 3$ looks orderly yet does not converge; and $a_n = n$ has $a_{n+1} > a_n$ but no upper bound, so monotonicity alone proves nothing. Both hypotheses, monotone and bounded, are needed.
