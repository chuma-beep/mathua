# The root test

The root test decides convergence of a series by the size of the \(n\)-th root of its terms. It is the sharpest of the elementary tests when the terms carry an \(n\)-th power.

## Roots of the terms

For the series \(\sum n/2^n\), the \(n\)-th root of the term is \(n^{1/n}/2\). Since \(n^{1/n}\) tends to 1, the roots tend to \(1/2\). Each term therefore behaves like \((1/2)^n\) in the long run.

## The limiting root

Let \(L = \limsup |a_n|^{1/n}\). If \(L < 1\) the series converges absolutely. If \(L > 1\) the terms do not tend to zero, so the series diverges. At \(L = 1\) the test says nothing. The harmonic series has roots \(n^{-1/n}\) tending to 1, and it diverges. The series \(\sum 1/n^2\) also has limiting root 1, and it converges.

## Choosing a test

Roots suit terms raised to the \(n\)-th power, such as \(\sum (n/(2n+1))^n\), whose root is \(1/(2 + 1/n)\) and tends to \(1/2\). Ratios suit factorials, because \(n!\) cancels cleanly in \(a_{n+1}/a_n\). When a root is exactly 1, compare with a \(p\)-series instead.

The root test reads the geometric decay hidden in a term, and the limiting root is the number that decay produces.

## Theorem (Root test)

Let $a_n \ge 0$ and $\rho = \limsup_{n\to\infty} a_n^{1/n}$. If $\rho < 1$ then $\sum a_n$ converges; if $\rho > 1$ it diverges.

## Proof

If $\rho < 1$ pick $r$ with $\rho < r < 1$. Then for all large $n$, $a_n^{1/n} \le r$, so $a_n \le r^n$ and comparison with the geometric series gives convergence. If $\rho > 1$ then $a_n^{1/n} > 1$ along a subsequence, so $a_n > 1$ infinitely often and the terms do not tend to zero, forcing divergence.

## Worked example

Decide $\sum_{n=1}^{\infty} n/2^n$.

**Step 1.** $a_n^{1/n} = n^{1/n}/2$.

**Step 2.** $n^{1/n} \to 1$, so $\rho = 1/2 < 1$.

**Step 3.** The root test gives convergence, with $a_n \le r^n$ for any $r \in (1/2, 1)$ and large $n$.

**Answer.** The series converges, with sum $2$.

**Check.** The partial sum at $n = 10$ is $1/2 + 2/4 + \cdots + 10/1024 = 1.988$, approaching $2$ as $\sum n x^n = x/(1-x)^2$ at $x = 1/2$ predicts.

### Counterexample

The boundary case $\rho = 1$ is undecided by the test. For $\sum 1/n$ the root is $n^{-1/n} \to 1$ and the series diverges; for $\sum 1/n^2$ the root is $n^{-2/n} \to 1$ and it converges. Both have $\rho = 1$, so the root test cannot separate them, which is why the refined tests exist.
