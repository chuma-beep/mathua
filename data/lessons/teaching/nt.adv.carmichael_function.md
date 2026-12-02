# The Carmichael Function

**Carmichael function:** $\lambda(n)$ is the exponent of the multiplicative group modulo $n$: the smallest positive $k$ such that $a^k \equiv 1 \pmod n$ for every $a$ coprime to $n$. It divides Euler's totient $\varphi(n)$ and can be strictly smaller.

## The exponent of the unit group

For a prime power $p^e$, $\lambda(p^e) = \varphi(p^e) = p^{e-1}(p-1)$, except for powers of 2 with $e \ge 3$, where $\lambda(2^e) = 2^{e-2}$. For a product of coprime prime powers, $\lambda$ is the least common multiple of the values on the factors.

## Worked: prime powers and products

1. $\lambda(8) = 2^{3-2} = 2$, while $\varphi(8) = 4$.
2. $\lambda(9) = \varphi(9) = 6$.
3. $\lambda(10) = \operatorname{lcm}(\lambda(2),\lambda(5)) = \operatorname{lcm}(1,4) = 4$.
4. $\lambda(15) = \operatorname{lcm}(2,4) = 4$.

## Carmichael versus Euler

Euler's theorem says $a^{\varphi(n)} \equiv 1$, but the exponent $\varphi(n)$ need not be minimal. The group modulo 8 has exponent 2 although $\varphi(8) = 4$: every odd square is 1 mod 8. The Carmichael function is the sharp exponent, and it is the right modulus for RSA when the key is constructed from $\lambda(n)$ rather than $\varphi(n)$.

## Theorem (the Carmichael function is the group exponent)

Define $\lambda(1)=1$, $\lambda(2)=1$, $\lambda(4)=2$, $\lambda(2^{k})=2^{k-2}$ for $k\ge 3$, and $\lambda(p^{k})=\varphi(p^{k})$ for odd primes; for general $n$ set $\lambda(n)=\operatorname{lcm}$ of the values on its prime powers. Then $a^{\lambda(n)}\equiv 1\pmod n$ for every $a$ coprime to $n$, and $\lambda(n)$ is the least positive exponent with this property.

## Proof

By the Chinese remainder theorem $(\mathbb Z/n)^\times\cong\prod(\mathbb Z/p_i^{e_i})^\times$, so an exponent kills every element iff it is a multiple of the exponent of each factor; the exponent of a finite abelian group is the least common multiple of the exponents of its factors, and for odd prime powers $(\mathbb Z/p^{k})^\times$ is cyclic of order $\varphi(p^{k})$, while for $2^{k}$, $k\ge 3$, it is $\mathbb Z/2\times\mathbb Z/2^{k-2}$. That gives the stated formula and the extremality.

## Worked example

Take $n=360=2^{3}\cdot 3^{2}\cdot 5$ and $a=7$.

**Step 1.** $\lambda(8)=2^{3-2}=2$; $\lambda(9)=\varphi(9)=6$; $\lambda(5)=4$.

**Step 2.** $\lambda(360)=\operatorname{lcm}(2,6,4)=12$, whereas $\varphi(360)=96$.

**Step 3.** Verify $7^{12}\equiv 1$: $7^{2}=49$, $7^{4}=49^{2}=2401\equiv 241\pmod{360}$ (since $6\cdot 360=2160$), $7^{8}\equiv 241^{2}=58081\equiv 121$ (since $161\cdot 360=57960$), so $7^{12}\equiv 121\cdot 241=29161\equiv 1$ (since $81\cdot 360=29160$).

**Answer.** $\lambda(360)=12$ and indeed $7^{12}\equiv 1\pmod{360}$.

**Check.** $7^{6}\equiv 241\cdot 49=11809\equiv 289\ne 1$, so the exponent $12$ is not smaller than needed for this $a$; $7^{4}\ne 1$ as well.

### Common mistake

Using Euler's $\varphi$ where $\lambda$ is required, which overstates the exponent by a factor of $8$ in this example; or forgetting that $\lambda(2^{k})=2^{k-2}$ only from $k=3$ onward.
