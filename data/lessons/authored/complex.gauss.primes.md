# Gaussian primes

A Gaussian prime has no factor except a unit or an associate. An ordinary prime p stays prime when p is 3 mod 4, splits when p is 1 mod 4, and ramifies when p is 2.

## The three cases

If \(p\equiv3\pmod4\) then \(p\) is a Gaussian prime. If \(p\equiv1\pmod4\) then \(p=(a+bi)(a-bi)\) with \(a^{2}+b^{2}=p\). The prime 2 factors as \((1+i)(1-i)\) up to a unit.

## Counting primes

Counting ordinary primes in a residue class is the first step in counting Gaussian primes by norm.

## Norms of factors

A Gaussian prime over \(p\equiv1\pmod4\) has norm \(p\), while the two factors of 2 both have norm 2.

To check your understanding, name the split case, count a residue class and read a factor norm.

The residue of an ordinary prime modulo four decides how it factors in the Gaussian integers.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Factor $13$ and $7$ in $\mathbb{Z}[i]$ and classify each rational prime.

**Step 1.** $13 \equiv 1 \pmod 4$, and $13 = 3^2 + 2^2$, so $13 = (3 + 2i)(3 - 2i)$.

**Step 2.** $N(3 \pm 2i) = 13$, so both factors are Gaussian primes: a factor of norm $13$ cannot split further without a factor of norm $< 13$ dividing $13$.

**Step 3.** $7 \equiv 3 \pmod 4$ and $7$ has no representation as a sum of two squares, so it remains prime in $\mathbb{Z}[i]$.

**Answer.** $13$ splits as $(3+2i)(3-2i)$; $7$ is inert.

**Check.** $N(7) = 49$, a rational prime square, which is consistent with $7$ being a Gaussian prime whose norm is $p^2$ rather than $p$.

## Theorem (Splitting law for rational primes)

A rational prime $p$ factors in $\mathbb{Z}[i]$ as follows: $p = 2$ ramifies, $2 = -i(1+i)^2$; if $p \equiv 1 \pmod 4$ then $p = \pi\bar\pi$ for a Gaussian prime $\pi$; if $p \equiv 3 \pmod 4$ then $p$ is prime in $\mathbb{Z}[i]$.

## Derivation

If $p = \pi\gamma$ nontrivially then $N(\pi) = p$, so $p = a^2 + b^2$. A sum of two squares is never $3 \bmod 4$ because squares are $0$ or $1 \bmod 4$, so $p \equiv 3 \pmod 4$ cannot split. For $p \equiv 1 \pmod 4$, Wilson's theorem or the existence of a square root of $-1$ modulo $p$ gives $m^2 \equiv -1$, hence $p \mid (m + i)(m - i)$ while $p$ divides neither factor, so $p$ is not prime in $\mathbb{Z}[i]$ and must split. The case $p = 2$ is the single ramified prime because $2 = (1+i)(1-i)$ and $1 - i = -i(1+i)$, so the two factors are associates.
