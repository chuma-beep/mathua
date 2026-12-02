# Discrete Logarithms

**Discrete logarithm:** In the multiplicative group modulo a prime $p$, fix a primitive root $g$. Every nonzero residue $h$ is $g^x$ for a unique $x$ in $1,\dots,p-1$, and that exponent is the discrete logarithm $\log_g h$.

## The inverse of exponentiation

Exponentiation is easy: repeated squaring computes $g^x \bmod p$ in time polynomial in $\log x$. The inverse problem, recovering $x$ from $g$ and $h$, is believed to be hard in general, and that asymmetry is the basis of Diffie-Hellman key exchange and the security of discrete-log cryptosystems.

## Worked: a logarithm modulo 11

1. Take $p = 11$ and the primitive root $g = 2$.
2. The powers are 2, 4, 8, 5, 10, 9, 7, 3, 6, 1 for exponents 1 through 10.
3. Since $2^6 = 9$, the discrete logarithm of 9 base 2 is 6.

## Hardness and cryptography

The naive attack lists all $p-1$ powers, which is exponential in the number of digits. Faster algorithms such as baby-step giant-step and index calculus improve the bound but remain impractical for large primes. Choosing a prime with a large prime factor in $p-1$ blocks the Pohlig-Hellman reduction to small subgroups.

## Theorem (discrete logarithms are well defined)

Let $g$ be a primitive root modulo the prime $p$. Then every unit $a$ has a unique exponent $x\in\{0,1,\dots,p-2\}$ with $g^{x}\equiv a\pmod p$; this $x$ is the discrete logarithm $\log_{g}a$, and $\log_{g}(ab)\equiv \log_{g}a+\log_{g}b\pmod{p-1}$.

## Proof

A primitive root has order $p-1$, so the map $x\mapsto g^{x}$ from $\mathbb Z/(p-1)$ to $(\mathbb Z/p)^\times$ is a homomorphism from a cyclic group of order $p-1$ onto a group of order $p-1$; a surjective map between finite sets of equal size is a bijection, giving existence and uniqueness. Multiplicativity of the logarithm is immediate from $g^{x}g^{y}=g^{x+y}$ and uniqueness of the exponent modulo $p-1$.

## Worked example

Take $p=13$, $g=2$, and solve $2^{x}\equiv 3\pmod{13}$.

**Step 1.** Confirm $2$ is primitive by listing powers: $2,4,8,3,6,12,11,9,5,10,7,1$ — $12$ distinct values before returning to $1$.

**Step 2.** Locate $3$ in that list: it is the fourth power, at index $x=4$.

**Step 3.** Verify: $2^{4}=16\equiv 3\pmod{13}$.

**Answer.** $x\equiv 4\pmod{12}$, so the solutions are $x=4,16,28,\dots$

**Check.** $2^{16}=(2^{4})^{4}\equiv 3^{4}=81\equiv 3\pmod{13}$, confirming the period $12$.

### Common mistake

Reporting a single value of $x$ as if it were unique over the integers. The logarithm is determined only modulo $p-1$, so $x=4$ and $x=16$ are the same solution class.
