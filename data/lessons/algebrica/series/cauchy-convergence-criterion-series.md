> Content sourced from [Algebrica](https://algebrica.org/cauchy-convergence-criterion-series/), CC BY-NC 4.0

# Cauchy's Convergence Criterion

## Introduction

**Cauchy’s criterion** is a useful tool for proving that a [series](<../series>) converges without needing to know its sum. Rather than computing the exact value of the series, the criterion checks whether the partial sums eventually become arbitrarily close to one another. If this condition holds, we can conclude that the series converges even if the actual [limit](<../limits>) remains unknown.

This criterion relies on the [Cauchy convergence criterion](<../cauchy-sequence/>) for [sequences](<../sequences>), which states that a sequence \( a_n \) is convergent if and only if:

\[\forall \, \varepsilon > 0 \ \exists \, \nu \in \mathbb{N} \, : \, |a_n - a_m| < \varepsilon \quad \forall\, n, m > \nu \]

##### A nice aspect of Cauchy’s approach is that it lets us understand a series by looking only at how its partial sums behave, without chasing the actual value they might approach. This perspective is especially helpful in proofs, where what matters is the structure of the argument rather than the final numerical outcome.

## Cauchy’s convergence criterion

Let \( \sum_{k=1}^{\infty} a_k \) be a series. According to Cauchy’s criterion, the series is convergent if and only if the following condition holds:

\[\forall \, \varepsilon > 0 \ \exists \, \nu \in \mathbb{N}\, : \ \left| \sum_{k=\nu+1}^{\nu+p} a_k \right| < \varepsilon \quad \forall \, p \in \mathbb{N} \]

In simple words, the sum of any tail of the series, starting from some sufficiently large index, must be arbitrarily small. This ensures that the partial sums become closer and closer, which implies convergence.


To prove this, we apply the Cauchy convergence criterion for sequences to the given series.

  * Recall that a series \( \sum a_k \) converges if and only if the sequence of its partial sums \( s_n = \sum_{k=1}^{n} a_k \) converges.
  * Therefore, the series converges if and only if the sequence \( (s_n) \) is a Cauchy sequence.


In the case of a series, the difference between two partial sums can be written as:

\[s_{n+p} - s_n = \sum_{k=n+1}^{n+p} a_k \]

Taking the absolute value, we get:

\[|s_{n+p} - s_n| = \left| \sum_{k=n+1}^{n+p} a_k \right| \]

In simpler terms, the Cauchy criterion for sequences requires that:

\[|s_{n+p} - s_n| < \varepsilon \]

for all \( p \in \mathbb{N} \), provided that \( n \) is large enough. In our case, the expression:

\[\left| \sum_{k=n+1}^{n+p} a_k \right| \]

represents a tail of the series. If this tail becomes small when \( n \) is large enough, then it behaves just like the \( \varepsilon \) in the Cauchy condition for sequences. In other words, the tail plays the role of the difference we want to make arbitrarily small. For this reason, the criterion is proven.

## Example 1

Let’s use Cauchy’s criterion to prove that the [geometric series](<../geometric-series/>):

\[\sum_{k=0}^{\infty} x^k \]

converges when \( |x| < 1 \). We consider the tail of the series starting from index \( n+1 \):

\[\left| \sum_{k=n+1}^{n+p} x^k \right| = \left| x^{n+1} + x^{n+2} + \dots + x^{n+p} \right| \]

This is a finite geometric sum, which we can compute explicitly:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| = \left| x^{n+1} \cdot \frac{1 - x^p}{1 - x} \right| = \frac{|x|^{n+1} \cdot |1 - x^p|}{|1 - x|} \]

Since \( |x| < 1 \), we have \( |x|^{n+1} \to 0 \) as \( n \to \infty \), and the other factors remain bounded. Therefore, for any \( \varepsilon > 0 \), we can find \( n \) large enough so that the entire expression is less than \( \varepsilon .\)

##### This works precisely because \( x^k \) is the general term of a [geometric sequence](<../geometric-sequence/>).

This shows that the tail becomes arbitrarily small, which satisfies Cauchy’s criterion.

## Example 2

Let’s now prove that the geometric series:

\[\sum_{k=0}^{\infty} x^k \]

converges for a specific value, for example \( x = 0.5 \). Since \( |x| < 1 \), we expect the series to converge. To apply Cauchy’s convergence criterion, we examine the size of the tail:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| \]


We can evaluate the sum using the formula:

\[\sum_{k=n+1}^{n+p} x^k = x^{n+1} \cdot \frac{1 - x^p}{1 - x} \]

Taking the absolute value gives:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| = \frac{(0.5)^{n+1} \cdot |1 - (0.5)^p|}{|1 - 0.5|} = 2 \cdot (0.5)^{n+1} \cdot |1 - (0.5)^p| \]


Now note:

  * \( (0.5)^{n+1} \to 0 \) as \( n \to \infty \)
  * \( |1 - (0.5)^p| \leq 1 \) for all \( p \in \mathbb{N} \)


Therefore:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| \leq 2 \cdot (0.5)^{n+1} \]


Since the right-hand side tends to zero as \( n \to \infty \), for any \( \varepsilon > 0 \), we can find \( n \) large enough so that:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| < \varepsilon \quad \text{for all } p \in \mathbb{N} \]


This behavior is illustrated in the following plot, which shows how the partial sums \( s_n \) rapidly approach the exact value of the series, which is 2 when \( x = 0.5 \).

![](/diagrams/algebrica/series-cauchy-1.png)

This satisfies Cauchy’s convergence criterion. So the series converges for \( x = 0.5 \).

## Glossary

  * Cauchy’s criterion: a mathematical test used to determine the convergence of sequences and series without necessarily finding the limit or sum.

  * Convergent Series: A series whose sequence of partial sums approaches a finite limit.

  * Partial sums \( s_n \): the sum of the first \( n \) terms of a series, \( s_n = \sum_{k=1}^{n} a_k \).

  * Cauchy sequence: a sequence in which the terms become arbitrarily close to each other as the sequence progresses.

  * Epsilon \( \varepsilon \): a small positive number, typically used in definitions of limits and continuity to represent an arbitrarily small distance.

  * Nu \( \nu \): an index (usually an [integer](<../integers/>)) that is sufficiently large to satisfy a given condition in a convergence definition.

  * Tail of a series: the sum of the terms of a series starting from a specific index, often represented as \( \sum_{k=\nu+1}^{\infty} a_k \) or, in the context of the criterion, a finite portion of the tail \( \sum_{k=\nu+1}^{\nu+p} a_k \).

## Theorem (Cauchy criterion for series)

Let $(a_n)$ be a sequence of real numbers and $S_n = a_1 + \cdots + a_n$. The series $\sum a_n$ converges if and only if for every $\varepsilon > 0$ there is $N$ with $\left|\sum_{k=m+1}^{n} a_k\right| < \varepsilon$ whenever $n > m \ge N$.

## Proof

The series converges exactly when the sequence $(S_n)$ converges, and a sequence of reals converges exactly when it is Cauchy. The Cauchy condition for $(S_n)$ is: for every $\varepsilon > 0$ there is $N$ with $|S_n - S_m| < \varepsilon$ for $n > m \ge N$. Since $S_n - S_m = \sum_{k=m+1}^{n} a_k$, this is precisely the stated condition on the blocks of terms.

## Worked example

Use the criterion to show $\sum_{n \ge 1} 2^{-n}$ converges without summing it.

**Step 1.** For $n > m$, the block satisfies $\sum_{k=m+1}^{n} 2^{-k} \le 2^{-m}$.

**Step 2.** Given $\varepsilon > 0$ choose $N > \log_2(1/\varepsilon)$; then the block has size below $\varepsilon$ for $m \ge N$.

**Step 3.** The partial sums form a Cauchy sequence, hence converge by completeness.

**Answer.** The series converges, and the limit is $1$.

**Check.** The block bound at $m = 10$ is $2^{-10} \approx 0.00098$, matching the largest possible gain from all later terms.

### Counterexample

The criterion cannot be weakened to "the terms tend to zero". For the harmonic series $a_n = 1/n$ the blocks satisfy $\sum_{k=n+1}^{2n} 1/k \ge n \cdot \frac{1}{2n} = \frac12$, so with $\varepsilon = 1/2$ no $N$ works however large. The terms do tend to zero, which is why the individual-term test is necessary but not sufficient; the Cauchy criterion is what detects the divergence, and it does so by measuring a block rather than a single term.
