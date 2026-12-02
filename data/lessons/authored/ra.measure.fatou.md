# Fatou's lemma

Fatou's lemma gives a lower bound for the limit inferior of integrals. It does not require monotonicity, only nonnegativity.

## The lower bound

The limit inferior of the integrals is at least the integral of the pointwise limit inferior. The inequality can be strict. It is the first convergence theorem that does not assume monotonicity.

## A strict example

Tall narrow rectangles can have constant integral while the pointwise limit is zero. The integral of the limit is zero, but the limit of the integrals is positive. This shows why the inequality is not equality.

## Nonnegative sequences

Fatou's lemma applies to nonnegative functions. A constant nonnegative function has integral equal to its value times the measure of the domain. The lower bound is exact in that case.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Fatou's lemma)

Let $f_n \ge 0$ be measurable. Then $\int \liminf_n f_n \le \liminf_n \int f_n$.

## Proof

Let $g_n = \inf_{k \ge n} f_k$, so $g_n$ increases to $g = \liminf f_n$. Each $g_n \le f_k$ for $k \ge n$, hence $\int g_n \le \inf_{k \ge n}\int f_k$, and taking the limit over $n$ gives $\int g \le \liminf \int f_n$ by monotone convergence. Since $\int g = \int \liminf f_n$, the claim follows.

## Worked example

Apply Fatou to $f_n = \mathbf{1}_{[n, n+1]}$ on $\mathbb{R}$.

**Step 1.** For every $x$ the value $f_n(x)$ is $0$ for all large $n$, so $\liminf f_n = 0$.

**Step 2.** Each integral is $1$.

**Step 3.** The inequality reads $0 \le 1$, strict.

**Answer.** Fatou holds with a strict inequality, and no equality can be asserted.

**Check.** The mass escapes to infinity, so the pointwise limit loses it; Fatou only guarantees the left side is no larger.

### Counterexample

The inequality cannot be reversed. For the same sequence, $\limsup \int f_n = 1$ while $\int \limsup f_n = 0$, so no bound of the form $\int \limsup f_n \ge \limsup \int f_n$ holds. Fatou is a one-sided statement, and its strictness is exactly mass escaping through the domain or through oscillation.
