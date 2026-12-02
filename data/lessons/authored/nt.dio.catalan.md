# Catalan's conjecture

Catalan's conjecture says that eight and nine are the only consecutive perfect powers. Mihailescu proved it, so the equation has exactly one solution above one.

## The statement

The only solution of a to the m minus b to the n equals one, with all bases and exponents greater than one, is three squared minus two cubed.

## The small case

The solution is eight and nine. The difference is one, and both numbers are perfect powers with exponents two and three.

## Why it is hard

The equation mixes two different exponent structures. Deep methods from algebraic number theory are needed even though the solution is tiny.

To check your understanding, name the equation, compute two cubed and compare exponent structures.

Catalan's conjecture is a statement about an exceptional coincidence, and the proof shows the coincidence cannot repeat.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Mihailescu's theorem)

The only solution in integers $a,b>1$, $m,n>1$ of $a^m-b^n=1$ is $3^2-2^3=1$.

## Proof

The proof is deep (2002, using cyclotomic fields and a theorem of Tijdeman on linear forms in logarithms), so we record the structure rather than reproduce it: assume a solution with $m,n$ prime, reduce to a question about the class group of $\mathbb Q(\zeta_m)$, and use that the two consecutive integers $b^n$ and $a^m$ force a very tight approximation to a root of unity. What is elementary is the necessary condition below.

If $a^m-b^n=1$ then $a^m$ and $b^n$ are consecutive, so one of them is even. Writing $a^m-1=(a-1)(a^{m-1}+\cdots+1)$ shows the second factor is coprime to $a-1$ except for a factor dividing $m$; this is what forces the exponent pair $(2,3)$.

## Worked example

$3^2-2^3=9-8=1$ is the unique solution. Search a little to see how rare it is: $2^2-1^3=3$, $2^3-1^2=7$, $5^2-2^3=17$, $2^7-5^3=128-125=3$, $13^2-3^5=169-243<0$. Only the first displayed pair is exact.

**Check.** $9-8=1$ and both bases exceed 1, both exponents exceed 1; the theorem says no other pair can do this.

### Common mistake

Confusing Catalan with the statement that consecutive perfect powers are rare. Catalan asserts the exact count is one; the stronger modern results (Pillai's conjecture) only assert that gaps between perfect powers tend to infinity, which is a different and still open statement.
