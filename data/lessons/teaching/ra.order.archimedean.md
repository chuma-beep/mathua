# The Archimedean Property

**Archimedean property:** for every real number x there is a positive integer n with n greater than x, so the natural numbers are unbounded in the reals and there is no positive number smaller than every reciprocal.

## No infinitely small positives

The Archimedean property says the integers grow past every real. Equivalently, for every positive epsilon there is a positive integer N with one over N less than epsilon. The property rules out an infinitesimal, a positive number smaller than every reciprocal of an integer. It follows from completeness, and it is what lets a finite grid approximate any interval however finely, which is the engine behind the density of the rationals.

## Worked: finding N

Suppose epsilon is one hundredth. The inequality one over N less than one hundredth is the same as N greater than one hundred, so the smallest integer that works is one hundred and one. In general the condition one over N less than a positive epsilon is N greater than the reciprocal of epsilon, and the smallest integer satisfying it is the floor of that reciprocal plus one. Existence is all the definition of a limit needs; the exact value of N is only a convenience.

## Consequences

From the Archimedean property several familiar facts follow. The sequence one over n tends to zero, because for any epsilon the tail lies below it. The floor function is well defined, since the integers are unbounded below as well as above. And the rationals can approximate any real, because a sufficiently fine grid of step one over n has a point inside any interval. Each of these is a place where a proof would otherwise need to assume that the integers do not run out.

## Theorem (Archimedean property)

For every real $x$ there is a natural number $n$ with $x < n$. Equivalently, for every real $\varepsilon > 0$ some $n \in \mathbb{N}$ satisfies $1/n < \varepsilon$.

## Proof

Suppose some real $x$ exceeded every natural number. Then $S = \mathbb{N}$ is a nonempty subset of $\mathbb{R}$ bounded above by $x$, so by order completeness it has a least upper bound $s$. The number $s - 1$ is not an upper bound of $S$, so there is $n \in \mathbb{N}$ with $n > s - 1$. Then $n + 1 > s$ and $n + 1 \in S$, contradicting that $s$ bounds $S$. Hence no such $x$ exists. Applying this to $x = 1/\varepsilon$ gives $n > 1/\varepsilon$, that is $1/n < \varepsilon$.

## Worked example

Find a natural number $n$ with $1/n < 0.003$, and verify it.

**Step 1.** The inequality is equivalent to $n > 1/0.003$.

**Step 2.** Compute $1/0.003 = 1000/3 = 333.33\ldots$

**Step 3.** Take the next integer, $n = 334$.

**Answer.** $n = 334$ works.

**Check.** $1/334 = 0.002994\ldots < 0.003$, and $n = 333$ fails since $1/333 = 0.003003\ldots > 0.003$.

### Counterexample

The Archimedean property is not a consequence of the ordered-field axioms. Take the field $\mathbb{R}(t)$ of rational functions with real coefficients, ordered so that $t$ is larger than every real. It is an ordered field, but $t > n$ for every natural $n$, so no natural number exceeds $t$. Order completeness is exactly what rules this out.
