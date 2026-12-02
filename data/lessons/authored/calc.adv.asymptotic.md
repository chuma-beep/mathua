# Asymptotic expansions

An asymptotic expansion approximates a function by a series that need not converge, judged by its remainder.

## The meaning of an asymptotic series

A series is asymptotic to a function when the remainder after finitely many terms is smaller than the last term kept.

The approximation improves for a while as terms are added, then worsens, so the best truncation is near the smallest term. The series may diverge for every value of the argument.

At \(x=10\) the first two terms of the exponential integral expansion are 4.54e-6 and 4.09e-6.

## Integrating by parts repeatedly

Repeated integration by parts produces the series, each step lowering the power of the denominator and putting a factorial in the numerator.

For the exponential integral the series is \(e^{-x}/x\) times the alternating sum of \(n!/x^{n}\). The factorials grow faster than the powers.

At \(x=10\) the tenth term is 0.000363 of the prefactor and the eleventh is 0.000399, so the terms stop shrinking.

## A worked expansion

At \(x=10\) the prefactor is about \(4.54\times 10^{-6}\). Keeping one, two and three corrections gives 4.086e-6, 4.177e-6 and 4.150e-6.

The true value is 4.157e-6, so the error falls below 1 percent before the factorials take over.

An expansion is a tool for a fixed large argument, not a convergent representation. The error is controlled by the first omitted term.

## Theorem (asymptotic notation and its algebra)

Let $f,g,h$ be positive functions for large $x$. If $f/g\to1$ then $f$ and $g$
are each $O$ of the other, and $f\sim g$ is preserved by multiplication. If
$f=O(g)$ and $h=O(g)$ then $f+h=O(g)$. Subtraction does not preserve
asymptotic equivalence: $f\sim g$ does not imply $f-g=o(g)$.

## Proof

$f\sim g$ means $f/g\to1$, so $f/g$ is bounded, giving $f=O(g)$, and
$g/f\to1$, giving $g=O(f)$. For products,
$(f_1f_2)/(g_1g_2)=(f_1/g_1)(f_2/g_2)\to1$.

For sums, $|f+h|\le C_1g+C_2g=(C_1+C_2)g$ eventually.

For subtraction, take $f=1+1/x$ and $g=1+0/x$. Then $f/g\to1$ but
$f-g=1/x$, which is not $o(1)$; the difference is of the same size as the
gain claimed by the equivalence.

## Worked example

Estimate the tail of the harmonic series $R_n=\sum_{k>n}k^{-2}$.

**Step 1.** For decreasing $x\mapsto x^{-2}$,
$$ \sum_{k>n}\frac1{k^2}\le\int_n^\infty x^{-2}dx=\frac1n . $$

**Step 2.** Evaluate the bound at $n=10$: $R_{10}\le0.1$.

**Step 3.** Compare with the true tail: $R_{10}=\pi^2/6-H_{10}^{(2)}$.
Using $\sum_{k\le10}k^{-2}\approx1.549768$, $R_{10}\approx0.095166$.

**Answer.** $R_{10}\approx0.095166$, bounded by $0.1$; the error of the
bound is about $0.0048$.

**Check.** The bound is the integral test's error term, so it is automatic
that the estimate is slightly larger; the true tail is smaller than $1/n$
because $x^{-2}$ decreases.

### Common mistake

Treating $f\sim g$ as an equality and subtracting. Since $e^x$ and
$e^x+x$ are asymptotic, their difference $x$ is *not* small compared with
$e^x$ only if one forgets the ratio; more importantly, writing
$e^x-(e^x+x)=0$ loses the term $x$, which is the whole content of the
asymptotic comparison. Always subtract ratios, or keep the next term.
