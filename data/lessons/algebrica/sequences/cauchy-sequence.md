# Cauchy sequences

> Adapted from [Algebrica](https://algebrica.org/cauchy-sequence/), CC BY-NC 4.0. The completeness hypothesis and the rational counterexample are added here, because the original page presents "Cauchy if and only if convergent" as a definition.

A convergent sequence is one whose terms approach a named limit. The Cauchy condition asks for less and for something different: it asks that the terms eventually cluster together, without naming any point they cluster around. In the real line the two ideas agree, but that agreement is a theorem about the line, not a definition, and it fails in other spaces.

## What is a Cauchy sequence

Let \((x_n)\) be a sequence in a metric space \((X,d)\). It is **Cauchy** when

\[
\forall \varepsilon>0\ \exists N\ \forall m,n\ge N:\quad d(x_m,x_n)<\varepsilon .
\]

Equivalently, the diameter of every tail \(\{x_n : n\ge N\}\) tends to zero. No limit appears in the definition, and no point outside the sequence is mentioned, so the condition can be tested from the terms alone.

::: example
For \(x_n = 1/n\) in \(\mathbb{R}\), take \(N > 2/\varepsilon\). If \(m,n\ge N\), then

\[
\left|\frac{1}{m}-\frac{1}{n}\right| \le \frac{1}{m}+\frac{1}{n} \le \frac{2}{N} < \varepsilon,
\]

so \((1/n)\) is Cauchy. The same computation shows that any sequence with \(d(x_m,x_n)\le C/N\) for \(m,n\ge N\) is Cauchy.
:::

::: example
The sequence \(x_n=(-1)^n\) is not Cauchy. Consecutive terms differ by \(2\), so with \(\varepsilon = 1\) no tail has diameter below \(1\): for every \(N\), the pair \(m=N\), \(n=N+1\) violates the condition.
:::

Boundedness is necessary, as the next section shows, but it is not sufficient: \((-1)^n\) is bounded and not Cauchy. Nor is it enough for the terms to get closer to each other in a loose sense. The harmonic partial sums

\[
H_n = 1+\frac12+\cdots+\frac1n
\]

satisfy \(H_{2N}-H_N \ge \frac12\) for every \(N\), so they are not Cauchy, and the divergence of the harmonic series is exactly the failure of this condition.

## Convergent implies Cauchy

::: proposition
If \((x_n)\) converges to \(L\) in a metric space \((X,d)\), then \((x_n)\) is Cauchy.
:::

::: proof
Let \(\varepsilon>0\). Convergence gives \(N\) with \(d(x_n,L)<\varepsilon/2\) for all \(n\ge N\). For \(m,n\ge N\), the triangle inequality gives

\[
d(x_m,x_n)\le d(x_m,L)+d(L,x_n) < \frac{\varepsilon}{2}+\frac{\varepsilon}{2}=\varepsilon .
\]

So \((x_n)\) is Cauchy.
:::

The converse is not true in an arbitrary metric space. In \(X=(0,1)\) with the usual distance, the sequence \(x_n=1/n\) is Cauchy by the first example, but it has no limit in \(X\), because its only limit in \(\mathbb{R}\) is \(0\), which is not a point of \(X\). The sequence does not fail to converge because it misbehaves; the space is missing the point it approaches.

## Completeness and the converse

A metric space \((X,d)\) is **complete** when every Cauchy sequence in \(X\) converges to a point of \(X\). Completeness is a property of the space, not of any one sequence.

::: lemma
Every Cauchy sequence in a metric space is bounded.
:::

::: proof
Take \(\varepsilon=1\) and let \(N\) be the corresponding index. For \(n\ge N\),

\[
d(x_n,x_N)<1,
\]

so the tail lies in the ball \(B(x_N,1)\). The finite set \(\{x_1,\dots,x_{N-1}\}\) has a largest distance \(M\) from \(x_N\), so every term lies in \(B(x_N,\max(1,M))\).
:::

::: theorem
\(\mathbb{R}\) with the usual distance is complete.
:::

::: proof
Let \((x_n)\) be Cauchy in \(\mathbb{R}\). By the lemma it is bounded, so the Bolzano-Weierstrass theorem gives a convergent subsequence \(x_{n_k}\to L\).

Let \(\varepsilon>0\). Choose \(K\) with \(d(x_{n_k},L)<\varepsilon/2\) for \(k\ge K\), and choose \(N\) with \(d(x_m,x_n)<\varepsilon/2\) for \(m,n\ge N\). Pick \(k\ge K\) such that \(n_k\ge N\). Then for every \(n\ge N\),

\[
d(x_n,L)\le d(x_n,x_{n_k})+d(x_{n_k},L)<\frac{\varepsilon}{2}+\frac{\varepsilon}{2}=\varepsilon .
\]

So \(x_n\to L\).
:::

::: example
The rationals are not complete. Let \(x_n\) be the truncation of \(\sqrt2\) to \(n\) decimal places, so \(x_1=1.4\), \(x_2=1.41\), \(x_3=1.414\), and so on. The differences satisfy \(|x_m-x_n|\le 10^{-\min(m,n)}\), so \((x_n)\) is Cauchy in \(\mathbb{Q}\). If it converged to \(q\in\mathbb{Q}\), then \(q^2=2\), which is impossible, so the sequence has no limit in \(\mathbb{Q}\). In \(\mathbb{R}\) the same sequence converges to \(\sqrt2\).
:::

::: remark
A closed subset of a complete space is complete, and an open subset usually is not: \((0,1)\) is not complete while \([0,1]\) is. This is one reason closed sets appear whenever existence of limits is claimed.
:::

The Cauchy condition is valuable because it can be checked without knowing the limit in advance. Completeness is what turns that check into an existence statement, and it is the hypothesis behind the contraction mapping theorem, the convergence of absolutely convergent series and most of analysis.
