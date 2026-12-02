# Repeating decimal periods

The repeating part of a rational decimal is governed by the order of 10 modulo the denominator after the factors 2 and 5 are removed.

## The period as an order

For a denominator n coprime to 10, the decimal of 1 over n repeats with the smallest k such that 10 to the k is congruent to 1 modulo n. That k is the multiplicative order of 10 modulo n. The repetend then has exactly k digits.

## Reducing the fraction

A numerator that shares a factor with the denominator changes the digits but not the period. Reduce first and then compute the order of 10 modulo the reduced denominator. The numerator does not enter the period calculation.

## Removing terminating factors

Factors of 2 and 5 produce a terminating prefix and do not affect the repeating tail. Remove them, compute the order modulo the remaining core and attach the prefix afterward. If the core is 1, the decimal terminates and the period is zero.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the period of a decimal expansion)

Let $q\ge2$ with $\gcd(10,q)=1$. The decimal expansion of $1/q$ is purely periodic, and its period is the multiplicative order of $10$ modulo $q$; in particular the period divides $\varphi(q)$.

## Proof

Long division keeps a remainder $r_k$ with $10^k=aq+r_k$, so $r_k\equiv10^k\pmod q$. The expansion repeats exactly when $10^{k+t}\equiv10^{k}\pmod q$ with the same remainder, which for $\gcd(10,q)=1$ means $10^{t}\equiv1\pmod q$. The least such $t$ is the order, and Lagrange's theorem in $(\mathbb Z/q)^\times$ makes it divide $\varphi(q)$.

## Worked example

**Step 1.** $q=7$, so compute powers of 10 mod 7: $10\equiv3$, $10^2\equiv2$, $10^3\equiv6$, $10^4\equiv4$, $10^5\equiv5$, $10^6\equiv1$.

**Step 2.** The first return to 1 is at $t=6$, and no smaller $t$ works.

**Step 3.** Long division confirms the digit block: $1/7=0.\overline{142857}$.

**Answer.** The period is 6.

**Check.** $142857\cdot7=999999$, so $0.\overline{142857}=999999/999999\cdot\frac17=1/7$.

### Common mistake

Claiming the period always equals $\varphi(q)$. For $q=13$, $\varphi(13)=12$ but $10^6\equiv1\pmod{13}$, so the period of $1/13$ is 6.
