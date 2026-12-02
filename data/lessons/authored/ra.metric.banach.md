# Banach spaces

A Banach space is a complete normed vector space. Completeness means every Cauchy sequence converges inside the space.

## Completeness test

Euclidean space is complete. Every Cauchy sequence of vectors converges to a vector in the same space. Finite dimension makes the test automatic.

## Cauchy sequences

A sequence is Cauchy when its terms eventually become close to one another. The sequence L plus one over n converges to L. The limit is the candidate for completeness.

## Finite-dimensional example

Every finite-dimensional normed space is complete. Its dimension is finite and all norms are equivalent. This supplies a large class of Banach spaces.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Banach fixed point theorem)

Let $(X,d)$ be complete and $f : X \to X$ satisfy $d(f(x), f(y)) \le q\,d(x,y)$ with $0 \le q < 1$. Then $f$ has exactly one fixed point $x^*$, and for any $x_0$ the iterates satisfy $d(x_n, x^*) \le \frac{q^n}{1-q}d(x_0, f(x_0))$.

## Proof

Let $x_{n+1} = f(x_n)$ and $c = d(x_0, x_1)$. Then $d(x_n, x_{n+1}) \le q^n c$, and for $m > n$ the triangle inequality and the geometric sum give $d(x_n, x_m) \le c(q^n + \cdots + q^{m-1}) \le \frac{q^n}{1-q}c$. So $(x_n)$ is Cauchy and converges to some $x^*$ by completeness. Continuity of $f$ (it is Lipschitz) gives $f(x^*) = \lim f(x_n) = \lim x_{n+1} = x^*$. Uniqueness is the previous theorem, and the error bound is the $m \to \infty$ limit of the Cauchy estimate.

## Worked example

Solve $x = \cos x$ by iteration and bound the error.

**Step 1.** $\cos$ maps $[0,1]$ into $[0,1]$ and $|\cos x - \cos y| \le \sin(1)|x - y|$ with $\sin 1 \approx 0.8415$.

**Step 2.** The constant is below $1$, so there is a unique solution, and from $x_0 = 0.7$ the sequence is $0.7648, 0.7215, 0.7504, 0.7314, \ldots$

**Step 3.** After eight steps $d(x_8, x_0) \approx 0.031$, so the error is at most $\frac{0.8415^8}{1 - 0.8415}\cdot 0.031 \approx 0.0098$.

**Answer.** The fixed point is $x^* \approx 0.739085$, and eight iterations give about two correct decimals.

**Check.** $\cos(0.739085) = 0.739085$ to six places, and the bound $0.0098$ covers the observed error of about $0.0001$.

### Counterexample

Completeness of the space is essential, not decorative. On $X = \mathbb{Q}$ the map $f(x) = (x + 2/x)/2$ is a contraction near $\sqrt2$ with constant about $1/4$ on a suitable interval, yet it has no fixed point in $\mathbb{Q}$, because the equation $x^2 = 2$ has no rational solution. The iterates form a Cauchy sequence with nowhere to land.
