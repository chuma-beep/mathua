# The quadratic sieve

The quadratic sieve collects smooth values of a quadratic polynomial and combines them into a congruence of squares. It is the classical subexponential factorisation method.

## The factor base

The algorithm chooses a smoothness bound and keeps primes for which n is a quadratic residue. Those primes form the factor base.

## Relations

Values of the polynomial near the square root of n are tested for smoothness over the factor base. Each smooth value gives a relation among the exponents.

## Linear algebra

The exponent vectors are reduced modulo two. A dependency produces a product of relations whose exponents are all even, hence a square.

To check your understanding, choose a bound, evaluate the polynomial and reduce modulo two.

The quadratic sieve is a pipeline from smooth values to a linear dependency, and every stage is cheaper than trial division on large inputs.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a square congruence factors $n$)

If $a^2\equiv b^2\pmod n$ and $a\not\equiv\pm b\pmod n$, then $\gcd(a-b,n)$ and $\gcd(a+b,n)$ are proper factors. The quadratic sieve manufactures such a congruence by collecting smooth values $Q(x)=x^2-n$ over a factor base and combining relations whose exponent vectors have even sum.

## Proof

$a^2-b^2=(a-b)(a+b)\equiv 0\pmod n$, so $n\mid(a-b)(a+b)$. If $n$ divided neither factor, then $n$ would have to split across them, and each gcd captures a non-trivial part. Smoothness gives a linear system over $\mathbb F_2$; enough relations make it dependent, and the dependency yields a square on both sides.

## Worked example

Factor $n=91$ with the factor base $\{2,3,5,7,13\}$.

**Step 1.** $x=10$ gives $Q=100-91=9=3^2$, already a square.

**Step 2.** So $10^2\equiv 3^2\pmod{91}$ with $a=10$, $b=3$.

**Step 3.** $\gcd(10-3,91)=\gcd(7,91)=7$ and $\gcd(10+3,91)=\gcd(13,91)=13$.

**Answer.** $91=7\cdot 13$.

**Check.** $10\not\equiv\pm 3\pmod{91}$, which is exactly the hypothesis that makes the congruence useful.

### Common mistake

Combining relations without tracking exponent parity, so the product is not a square and the gcd returns $n$ or $1$. Each column is reduced mod $2$ before the linear algebra.
