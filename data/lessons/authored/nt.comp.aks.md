# The AKS primality test

The AKS test decides primality in deterministic polynomial time. It replaces random bases with an identity between polynomials.

## The identity

A number n is prime exactly when the polynomial X plus a raised to n is congruent to X to the n plus a modulo n for every a in a bounded range.

## The modulus

The test works modulo X to the r minus one for a carefully chosen r. The choice of r keeps the polynomial degree small and the number of checks bounded.

## The cost

The original analysis gave a sixth power of the logarithm. Later work reduced the exponent, but the test remains slower than probabilistic methods in practice.

To check your understanding, raise the polynomial, choose r and state the exponent.

AKS is a proof that primality is in deterministic polynomial time, and its polynomial identity is the certificate that randomness is unnecessary.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (AKS decides primality in polynomial time)

An integer $n>1$ is prime if and only if there is an $r$ with $\operatorname{ord}_r(n)>\log^2 n$ such that $(x+a)^n\equiv x^n+a\pmod{n,\,x^r-1}$ for every $a\le\lfloor\sqrt{\varphi(r)}\log n\rfloor$. The test runs in time polynomial in $\log n$.

## Proof

For prime $n$ every binomial coefficient $\binom nk$ with $0<k<n$ is divisible by $n$, so $(x+a)^n\equiv x^n+a$ in $\mathbb F_n[x]$, which gives the forward direction for any $r$. For composite $n$ the argument uses the order of $n$ modulo $r$ and a counting argument on the residues $x+a$: too many distinct values would have to satisfy the congruence, contradicting the size of the multiplicative group they generate, so no suitable $r$ passes.

**Worked example.** Test $n=7$ and $n=4$.

**Step 1.** For $n=7$, $(x+1)^7=x^7+7x^6+21x^5+35x^4+35x^3+21x^2+7x+1$, and every middle coefficient is divisible by $7$, so the polynomial is $x^7+1$ in $\mathbb F_7[x]$.

**Step 2.** For $n=4$, $(x+1)^4=x^4+4x^3+6x^2+4x+1\equiv x^4+2x^2+1\pmod 4$, which is not $x^4+1$.

**Answer.** The test certifies $7$ prime and rejects $4$ composite.

**Check.** $2x^2$ has coefficient $6\equiv 2\pmod 4$, and $2\ne 0$ is exactly what a composite $n$ produces.

### Common mistake

Reading AKS as a practical algorithm. Its importance is the polynomial bound; for real inputs Miller-Rabin and ECPP are far faster.
