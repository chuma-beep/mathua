# Dirichlet L-functions

A Dirichlet L-function twists the zeta series by a character modulo q. The twist isolates primes in a chosen residue class.

## Characters

A Dirichlet character modulo q is a completely multiplicative function that is periodic and vanishes on non-units. The number of characters equals the totient of q.

## The principal character

The principal character is one on units, so its L-function differs from the zeta function only at primes dividing q. The number of such primes is the number of distinct prime factors of q.

## Nonvanishing at one

Dirichlet proved that no nonprincipal L-function vanishes at one. That nonvanishing is exactly what makes arithmetic progressions contain infinitely many primes.

To check your understanding, count the characters, compare with zeta and state the theorem.

An L-function is the zeta function seen through a character, and the character decides which residue classes survive.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Dirichlet $L$-series at $s=1$)

For a character $\chi$ modulo $q$, $L(s,\chi)=\sum\chi(n)n^{-s}=\prod_p\left(1-\chi(p)p^{-s}\right)^{-1}$ for $\Re s>1$. For the nontrivial character $\chi_4$ modulo $4$, $L(1,\chi_4)=\dfrac{\pi}{4}\neq0$.

## Proof

The Euler product is the same sieving argument as for $\zeta$, with $|\chi(n)|\le1$. For $\chi_4$ the series at $s=1$ is Leibniz's alternating series
$$L(1,\chi_4)=1-\frac13+\frac15-\frac17+\cdots,$$
which converges by the alternating-series test to $\arctan 1=\pi/4$. Its non-vanishing at $s=1$ is the fact that makes Dirichlet's theorem work.

### Common mistake

Believing $L(1,\chi)$ could vanish for a real character: that vanishing is exactly what Dirichlet had to rule out, and it fails only for the principal character.

## Worked example

**Step 1.** Write Leibniz's series for $\chi_4$: $L(1,\chi_4)=1-\tfrac13+\tfrac15-\tfrac17+\tfrac19-\cdots$

**Step 2.** Partial sums: $1$, $0.6667$, $0.8667$, $0.7238$, $0.8349$.

**Step 3.** The true value $0.7854$ lies between each consecutive pair, so the error after five terms is at most $|0.8349-0.7238|=0.1111$.

**Answer.** $L(1,\chi_4)=0.7854=\pi/4$, and the partial sums bracket it.

**Check.** Averaging the last pair gives $0.7794$, within $0.006$ of $\pi/4$; the bracket narrows by roughly a factor of the next odd denominator each step.
