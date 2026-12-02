# Roots of unity

The nth roots of unity are the complex solutions of z to the n equals 1. They divide the unit circle into n equal arcs.

## List the roots

The roots are e to the 2 pi i k over n for k from 0 to n minus 1. They are equally spaced around the unit circle. The first root is 1 and the last approaches 1 from below.

## Sum the roots

The sum of all nth roots of unity is zero for n greater than 1. The roots are the roots of z to the n minus 1, whose coefficient of z to the n minus 1 is zero. For n equal to 1 the only root is 1.

## Identify primitive roots

A primitive root generates all the others by its powers. It corresponds to an exponent k coprime to n. The number of primitive roots is the totient of n.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Roots of unity sum to zero)

Let $\zeta_n=e^{2\pi i/n}$. The powers $1,\zeta_n,\dots,\zeta_n^{n-1}$ are the $n$ distinct solutions of $z^n=1$, they satisfy
$$\sum_{k=0}^{n-1}\zeta_n^{k}=0\quad(n\ge2),$$
and the cyclotomic polynomial $\Phi_n(z)=\prod_{\gcd(k,n)=1}(z-\zeta_n^k)$ has integer coefficients.

## Proof

Each $\zeta_n^k$ satisfies $(\zeta_n^k)^n=e^{2\pi i k}=1$, and the $n$ powers are distinct because $\zeta_n^j=\zeta_n^k$ forces $n\mid j-k$. The sum is a finite geometric series with ratio $\zeta_n\neq1$ for $n\ge2$:
$$\sum_{k=0}^{n-1}\zeta_n^k=\frac{\zeta_n^n-1}{\zeta_n-1}=0.$$
For integrality, group the primitive roots by the Möbius relation $z^n-1=\prod_{d\mid n}\Phi_d(z)$ and induct on $n$: $\Phi_n(z)=(z^n-1)\big/\prod_{d\mid n,\,d<n}\Phi_d(z)$, a quotient of monic polynomials with integer coefficients, and the division is exact in $\mathbb{Z}[z]$ because the product is monic.

## Worked example

Compute $\zeta_5+\zeta_5^4$ and deduce $\cos 72^\circ$.

**Step 1.** Pair the terms of the zero sum: $1+(\zeta+\zeta^4)+(\zeta^2+\zeta^3)=0$.

**Step 2.** Use $\zeta^4=\bar\zeta$ and $\zeta^3=\bar\zeta^2$, so the two brackets are $2\cos72^\circ$ and $2\cos144^\circ$.

**Step 3.** Use $\cos144^\circ=2\cos^272^\circ-1$ and set $c=\cos72^\circ$:
$$1+2c+2(2c^2-1)=0\;\Longrightarrow\;4c^2+2c-1=0.$$

**Step 4.** Solve: $c=\dfrac{-2+\sqrt{4+16}}{8}=\dfrac{\sqrt5-1}{4}\approx0.309$.

**Answer.** $\zeta_5+\zeta_5^4=2\cos72^\circ=\dfrac{\sqrt5-1}{2}\approx0.618$, the reciprocal of the golden ratio.

**Check.** $0.309^2=0.0955$, so $4(0.0955)+2(0.309)-1=0.382+0.618-1=0$, and the positive root is the one in $(0,1)$, as $\cos72^\circ$ must be.

### Common mistake

Concluding that the roots are real whenever $n$ is even. Only $n=2$ gives real roots $\pm1$; for $n=4$ the roots are $\pm1,\pm i$, and the zero-sum identity holds over $\mathbb{C}$ regardless of whether individual terms are real.
