# The Euler product

The Euler product factors a Dirichlet series over the primes. It is the bridge between additive questions about integers and multiplicative questions about prime factors.

## The identity

The zeta function equals the product over primes of one minus p^{-s} inverted. Expanding each geometric factor recovers unique factorisation into primes.

## Truncation

Cutting the product at a prime bound leaves only integers whose prime factors are all below the bound. The number of such exponents up to a cap is a product of binomial counts.

## The reciprocal

Inverting the product flips the sign of each local factor. The coefficients become the Möbius function, which records the parity of distinct prime factors.

To check your understanding, expand one prime factor, bound the primes and invert the local factor.

Every Euler product is a statement about unique factorisation, and truncating it restricts attention to smooth integers.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Euler product)

For $\Re s>1$, $\zeta(s)=\prod_{p}\left(1-p^{-s}\right)^{-1}$.

## Proof

Absolute convergence justifies expanding each geometric factor and multiplying finitely many of them:
$$\prod_{p\le x}\left(1-p^{-s}\right)^{-1}=\sum_{n\in S_x}n^{-s},$$
where $S_x$ is the set of integers all of whose prime factors are at most $x$. Every $n\le x$ lies in $S_x$, so
$$\left|\zeta(s)-\prod_{p\le x}\left(1-p^{-s}\right)^{-1}\right|\le\sum_{n>x}n^{-\sigma}\to0.$$
The product therefore converges to $\zeta(s)$, and no factor vanishes because $|p^{-s}|<1$.

### Common mistake

Assuming a finite product over small primes equals $\zeta(s)$: it omits every integer with a large prime factor, and the tail is exactly what makes the identity an infinite product.

## Worked example

**Step 1.** Take the primes $2,3,5,7,11,13$ and $s=2$, so each factor is $(1-p^{-2})^{-1}$.

**Step 2.** Evaluate: $4/3=1.3333$, $9/8=1.125$, $25/24=1.0417$, $49/48=1.0208$, $121/120=1.0083$, $169/168=1.0060$.

**Step 3.** Multiply: $1.3333\cdot1.125=1.5000$, then $\cdot1.0417=1.5625$, $\cdot1.0208=1.5952$, $\cdot1.0083=1.6084$, $\cdot1.0060=1.6180$.

**Answer.** The six-factor product is $1.6180$, below $\zeta(2)=1.6449$.

**Check.** The missing tail must supply the difference $0.0269$: the next prime $17$ contributes a factor $1.0035$, and the remaining primes $19,23,\dots$ contribute the rest, so the product increases toward $\zeta(2)$ as more primes are included.
