# Sums of Two Squares

**Two-square theorem:** A positive integer $n$ is a sum of two squares exactly when every prime $q \equiv 3 \pmod 4$ occurs in its factorisation with an even exponent. The number of representations, counting signs and order, is $r_2(n) = 4(d_1(n) - d_3(n))$, where $d_1$ and $d_3$ count divisors congruent to 1 and 3 modulo 4.

## Which numbers are representable

The obstruction is the primes 3 mod 4. A single odd power of such a prime makes the number impossible; for example 3, 6 and 12 are not sums of two squares, while $9 = 0^2+3^2$ and $18 = 3^2+3^2$ are.

## Worked: counting representations of 25

1. Factor $25 = 5^2$; the only prime factor is 1 mod 4, so representations exist.
2. The representations are $0^2 + 5^2$ and $3^2 + 4^2$ up to signs and order.
3. Counting gives $(\pm5,0)$, $(0,\pm5)$, $(\pm3,\pm4)$ and $(\pm4,\pm3)$: twelve pairs.

## The r2 formula

The divisor formula gives $r_2(25) = 4(d_1(25)-d_3(25)) = 4(3-0) = 12$. It also explains the zeros: if a 3-mod-4 prime has odd exponent, the two divisor counts are equal and the difference vanishes. The formula counts all integer pairs, so it is larger than the number of essentially different representations.

## Theorem (Fermat's two-square criterion)

A positive integer $n$ is a sum of two integer squares if and only if every prime $q\equiv 3\pmod 4$ occurs in $n$ to an even exponent.

## Proof

If $n=a^{2}+b^{2}$ and a prime $q\equiv 3\pmod 4$ divides $n$, then $a^{2}\equiv -b^{2}\pmod q$. If $q\nmid b$ then $(ab^{-1})^{2}\equiv -1\pmod q$, contradicting that $-1$ is a non-residue for such $q$; hence $q\mid b$, then $q\mid a$, so $q^{2}\mid n$ and descent gives an even exponent. Conversely, $2=1^{2}+1^{2}$ and every $p\equiv 1\pmod 4$ splits: $-1$ is a square mod $p$, say $u^{2}\equiv -1$, and the Euclidean algorithm in $\mathbb Z[i]$ produces $p=r^{2}+s^{2}$. The identity
$$(a^{2}+b^{2})(c^{2}+d^{2})=(ac-bd)^{2}+(ad+bc)^{2}$$
multiplies representations, so the factorisation of $n$ into $2$, split primes and squares of inert primes yields a representation.

## Worked example

Represent $65$.

**Step 1.** $65=5\cdot 13$, and both primes are $1\bmod 4$, so a representation exists.

**Step 2.** $5=1^{2}+2^{2}$ and $13=2^{2}+3^{2}$.

**Step 3.** Apply the identity with $(a,b)=(1,2)$, $(c,d)=(2,3)$: $ac-bd=2-6=-4$ and $ad+bc=3+4=7$.

**Answer.** $65=4^{2}+7^{2}=16+49$.

**Check.** Using the swapped order $(a,b)=(2,1)$ with $(c,d)=(2,3)$ gives $ac-bd=4-3=1$ and $ad+bc=6+2=8$, so $65=1^{2}+8^{2}$ as well; both representations are genuine, since $65$ has two prime factors $1\bmod 4$ and therefore two essentially different splittings.

### Common mistake

Requiring an odd exponent to be forbidden for all primes. Parity is required only for primes $3\bmod 4$: $45=3^{2}\cdot 5=3^{2}+6^{2}$ is fine because the exponent of $3$ is even.
