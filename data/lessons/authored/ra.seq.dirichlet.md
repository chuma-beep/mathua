# Dirichlet's test

Dirichlet's test proves convergence of a series whose factors play different roles. One factor has bounded partial sums and the other decreases to zero.

## Partial summation

Summation by parts rewrites \(\sum_{n=1}^N a_n b_n\) as \(A_N b_N + \sum_{n=1}^{N-1} A_n (b_n - b_{n+1})\), where \(A_n\) is the \(n\)-th partial sum of the \(a_n\). The identity is the discrete analogue of integration by parts. It moves the variation from the \(a_n\) onto the \(b_n\).

## Bounded partial sums

Suppose \(|A_n| \le M\) for every \(n\), and \(b_n\) decreases to zero. Then \(\left|\sum a_n b_n\right| \le 2M b_1\). The series converges, though not necessarily absolutely. The factor of two comes from the total drop of the decreasing sequence.

## Conditional examples

Take \(a_n = \sin(nx)\) with \(x\) not a multiple of \(2\pi\). The partial sums are bounded by \(1/|\sin(x/2)|\), because they telescope through the product-to-sum identity. With \(b_n = 1/n\) the series \(\sum \sin(nx)/n\) converges. At \(x = \pi/2\) the sum is the Leibniz series \(1 - 1/3 + 1/5 - \dots\), whose value is \(\pi/4\). Absolute convergence fails at every such \(x\).

Dirichlet's test separates oscillation from decay, and a bounded oscillation multiplied by a decay to zero is still summable.

## Theorem (Dirichlet's test)

Let $(a_n)$ be nonincreasing with $a_n \to 0$, and suppose the partial sums of $(b_n)$ are bounded, $\left|\sum_{k=1}^{n} b_k\right| \le M$ for all $n$. Then $\sum a_n b_n$ converges.

## Proof

Write $B_n = \sum_{k\le n} b_k$ and $B_0 = 0$. Summation by parts gives $\sum_{k=m+1}^{n} a_k b_k = a_n B_n - a_{m+1}B_m + \sum_{k=m+1}^{n-1}(a_k - a_{k+1})B_k$. Bounding each $|B_k|$ by $M$ and using $a_k - a_{k+1} \ge 0$, the absolute value is at most $M\left(a_n + a_{m+1} + \sum_{k=m+1}^{n-1}(a_k - a_{k+1})\right) = 2M a_{m+1}$. Since $a_{m+1} \to 0$, the tail is small and the partial sums are Cauchy.

## Worked example

Show $\sum_{n=1}^{\infty} \frac{\sin n}{n}$ converges.

**Step 1.** The partial sums of $\sin n$ are bounded: $2\sin(1/2)\sum_{k=1}^{n}\sin k = \cos(1/2) - \cos(n + 1/2)$, so the sum is at most $1/\sin(1/2) \approx 2.086$.

**Step 2.** $a_n = 1/n$ is nonincreasing with limit $0$.

**Step 3.** Dirichlet applies, with the tail bound $2M/(m+1) \approx 4.17/m$.

**Answer.** The series converges.

**Check.** The partial sum at $n = 20$ is $0.841 + 0.909/2 + \cdots \approx 1.06$, and the tail after $20$ is bounded by $4.17/20 = 0.21$, so the limit lies in $(0.85, 1.27)$.

### Counterexample

Bounded partial sums of $b_n$ alone are not enough; the decay of $a_n$ matters. With $a_n = 1$ and $b_n = \sin n$ the partial sums stay bounded yet the terms do not tend to zero, so $\sum \sin n$ diverges. Dirichlet's test is exactly the statement that bounded oscillation times decay is summable.
