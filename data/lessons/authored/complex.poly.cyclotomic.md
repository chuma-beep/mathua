# Polynomials for primitive roots

The n-th cyclotomic polynomial has degree φ(n) and its roots are the primitive n-th roots of unity.

## Definition

\(\Phi_{n}(z)=\prod_{\gcd(k,n)=1}(z-\zeta^{k})\), so its roots are exactly the primitive roots.

## Degree

The degree is Euler's totient \(\varphi(n)\), the count of residues coprime to \(n\).

## Prime case

For a prime \(p\), \(\Phi_{p}(z)=1+z+\cdots+z^{p-1}\) and the degree is \(p-1\).

To check your understanding, list the primitive roots, compute the totient and write the prime polynomial.

Cyclotomic polynomials isolate the primitive roots of each order.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (cyclotomic factorisation)

For $n \ge 1$ define $\Phi_n(z) = \prod_{\gcd(k,n)=1}(z - \zeta^k)$ over the primitive $n$-th roots of unity. Then
$$z^n - 1 = \prod_{d \mid n}\Phi_d(z),$$
and each $\Phi_n$ has integer coefficients.

## Proof

Every $n$-th root of unity has a well-defined order $d \mid n$ (the least $d$ with $\zeta^d = 1$), and the roots of order exactly $d$ are the primitive $d$-th roots. Grouping the linear factors of $z^n-1$ by order gives the product formula. For integrality, induct on $n$: the product $\prod_{d\mid n, d<n}\Phi_d$ is monic with integer coefficients by hypothesis, and dividing $z^n-1$ by it by polynomial long division keeps coefficients in $\mathbb{Z}$ because the divisor is monic.

## Worked example

Compute $\Phi_{12}(z)$.

**Step 1.** The divisors of $12$ are $1,2,3,4,6,12$, so $\Phi_{12} = (z^{12}-1)/(\Phi_1\Phi_2\Phi_3\Phi_4\Phi_6)$.

**Step 2.** Known factors: $\Phi_1 = z-1$, $\Phi_2 = z+1$, $\Phi_3 = z^2+z+1$, $\Phi_4 = z^2+1$, $\Phi_6 = z^2-z+1$.

**Step 3.** $\Phi_1\Phi_2 = z^2-1$, times $\Phi_3\Phi_6 = (z^2+1)^2 - z^2 = z^4+z^2+1$, times $\Phi_4 = z^2+1$ gives $(z^2-1)(z^4+z^2+1)(z^2+1) = (z^6-1)(z^2+1) = z^8 + z^6 - z^2 - 1$.

**Step 4.** Divide: $\Phi_{12}(z) = z^4 - z^2 + 1$.

**Answer.** $\Phi_{12}(z) = z^4 - z^2 + 1$.

**Check.** Evaluate at $z = 3$: $81 - 9 + 1 = 73$, and indeed $3^{12}-1 = 531440 = 7280 \cdot 73$.

### Common mistake

Writing $\Phi_n(z) = (z^n-1)/(z-1)$ for composite $n$. That quotient is $\Phi_p$ only when $n = p$ is prime; for $n = 4$ it equals $z^3+z^2+z+1$, whose roots include $-1$ and $\pm i$, only two of which are primitive.
