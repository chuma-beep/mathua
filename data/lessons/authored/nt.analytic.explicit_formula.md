# The explicit formula

The explicit formula writes the Chebyshev function as a main term minus a sum over the zeros. It is the exact bridge between primes and the zeta function.

## The main term

The dominant contribution to the Chebyshev function is the argument itself. Every other term is a correction controlled by a zero.

## The zero sum

Each nontrivial zero contributes a power of the argument divided by the zero. Conjugate zeros pair up, so the sum is real.

## The constant term

The constant correction involves the logarithm of two pi. It is small compared with the main term but essential for exactness.

To check your understanding, identify the identity term, pair conjugate zeros and name the constant.

The explicit formula is an equality, not an approximation: primes on one side, zeros on the other, with the main term doing most of the work.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (von Mangoldt's explicit formula)

With $\psi(x)=\sum_{p^k\le x}\log p$,
$$\psi(x)=x-\sum_{\rho}\frac{x^{\rho}}{\rho}-\log(2\pi)-\frac12\log\!\left(1-x^{-2}\right),$$
the sum running over the nontrivial zeros of $\zeta$ in conjugate pairs.

## Proof

Apply the argument principle to $-\zeta'/\zeta$ on a rectangle cut off at height $T$ and shift the contour to $\Re s=-\infty$, collecting residues: the pole at $s=1$ contributes $x$, each zero $\rho$ contributes $-x^{\rho}/\rho$, the trivial zeros and the pole of $\Gamma$ at $0$ contribute the two logarithmic terms, and the horizontal edges vanish as $T\to\infty$. Each conjugate pair $\rho,\bar\rho$ contributes the real oscillation $-2\,\mathrm{Re}\left(x^{\rho}/\rho\right)$, which is why the primes oscillate around $x$.

### Common mistake

Replacing $\psi(x)$ by $x$ and ignoring the zero sum: the zeros are small individually but their sum accounts for the entire oscillation of the prime count.

## Worked example

**Step 1.** The prime powers at most $10$ are $2,4,8$, then $3,9$, then $5$ and $7$, so
$$\psi(10)=3\log 2+2\log 3+\log 5+\log 7.$$

**Step 2.** Numerically that is $2.0794+2.1972+1.6094+1.9459=7.8319$.

**Step 3.** The main terms of the formula are $10-\log(2\pi)-\tfrac12\log(1-10^{-2})=10-1.8379+0.0050=8.1671$.

**Answer.** $\psi(10)=7.8319$, and the main terms overshoot it by $8.1671-7.8319=0.3352$, which the zero sum subtracts.

**Check.** $\psi(10)-\psi(5)=\log 2+\log 3+\log 7=\log 42=3.7377$, and the direct sums give $7.8319-4.0943=3.7376$, so the two computations agree to four decimals.
