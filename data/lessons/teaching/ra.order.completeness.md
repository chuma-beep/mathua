# The Completeness Axiom

**Completeness:** the axiom that every nonempty set of real numbers bounded above has a least upper bound in the reals; it is the property that separates the reals from the rationals.

## The axiom

An ordered field can satisfy the arithmetic and order axioms and still be full of gaps. The completeness axiom closes every gap at once: it asserts that any nonempty set bounded above has a supremum that is itself a real number. Together with the ordered-field axioms this pins the reals down uniquely. Completeness is not a theorem about arithmetic; it is the extra assumption that makes the real line a continuum rather than a dense collection of holes.

## Why the rationals fail

The rationals are an ordered field, but they are not complete. Consider the set of rationals whose square is less than two. It is nonempty and bounded above, because every element is less than two. If it had a rational supremum that supremum would have to square to two, and no rational number does. So the set is bounded above but has no least upper bound inside the rationals. The missing bound is the square root of two, and its absence is the gap that completeness fills.

## Equivalent formulations

Completeness can be stated in several equivalent ways. It is equivalent to the nested interval property, to the convergence of every bounded monotone sequence, to the Bolzano-Weierstrass theorem, and to the statement that every Cauchy sequence of reals converges. Each formulation is a different face of the same single assumption, and any one of them may be taken as the axiom and the rest proved. This is why a proof may cite the bounded monotone theorem when it really needs completeness.

## Theorem (Order completeness implies Cauchy completeness)

Let $(x_n)$ be a Cauchy sequence of real numbers. Then $(x_n)$ converges.

## Proof

A Cauchy sequence is bounded: take $N$ with $|x_n - x_N| < 1$ for $n \ge N$, then $|x_n| \le \max\{|x_1|,\ldots,|x_N|\} + 1$. For each $n$ let $s_n = \sup_{k \ge n} x_k$, which exists by order completeness and is finite because the sequence is bounded. The sets of tails shrink, so $(s_n)$ is nonincreasing and bounded below, hence converges to $L = \inf_n s_n$. Given $\varepsilon > 0$ choose $N$ with $|x_j - x_k| < \varepsilon/2$ for $j,k \ge N$. For $n \ge N$, $s_n$ is a supremum of terms all within $\varepsilon/2$ of $x_N$, so $|s_n - x_N| \le \varepsilon/2$. Then for $n \ge N$, $|x_n - L| \le |x_n - s_n| + |s_n - L| \le \varepsilon/2 + \varepsilon/2 = \varepsilon$.

## Worked example

Show $x_n = 1 + (-1)^n/n$ converges.

**Step 1.** For $m,n \ge N$, $|x_n - x_m| \le 1/n + 1/m \le 2/N$.

**Step 2.** Given $\varepsilon$ pick $N > 2/\varepsilon$; the sequence is Cauchy.

**Step 3.** The tail suprema are $s_n = 1 + 1/n$ for even $n$ and $1 + 1/(n+1)$ for odd $n$, both decreasing to $1$.

**Answer.** $x_n \to 1$.

**Check.** $|x_n - 1| = 1/n \to 0$, matching the limit produced by the tail suprema.

### Counterexample

Over $\mathbb{Q}$ the same argument stops at the first line: the tail suprema need not exist. The sequence of decimal truncations of $\sqrt{2}$, namely $1, 1.4, 1.41, 1.414, \ldots$, is Cauchy in $\mathbb{Q}$ with $|x_n - x_m| \le 10^{-\min(m,n)}$, yet it has no rational limit, because its limit would satisfy $x^2 = 2$ and no rational does.
