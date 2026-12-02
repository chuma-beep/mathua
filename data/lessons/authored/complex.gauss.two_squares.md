# The two-squares theorem

An integer is a sum of two squares exactly when every prime congruent to 3 mod 4 appears to an even power. The count of representations is four times the excess of divisors congruent to 1 mod 4 over those congruent to 3.

## The criterion

Factor \(n\). If some \(p\equiv3\pmod4\) has an odd exponent, \(n\) is not a sum of two squares.

## Counting representations

If \(d_{1}(n)\) counts divisors congruent to 1 and \(d_{3}(n)\) counts divisors congruent to 3, then \(r_{2}(n)=4(d_{1}(n)-d_{3}(n))\) counts signed representations in order.

## Small examples

\(25=5^{2}+0^{2}=3^{2}+4^{2}\) has twelve signed representations, while 3 has none because its exponent of 3 is odd.

To check your understanding, factor the integer, count divisors in each class and count the representations of a square.

The Gaussian norm turns the sum-of-two-squares question into a question about divisors.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Decide whether $90$ and $45$ are sums of two squares, and exhibit a representation.

**Step 1.** $90 = 2 \cdot 3^2 \cdot 5$. The prime $3 \equiv 3 \pmod 4$ appears to exponent $2$, which is even; $2$ and $5$ cause no obstruction.

**Step 2.** Build it from Gaussian factors: $90 = (1+i)(1-i)\cdot 3^2 \cdot (2+i)(2-i)$.

**Step 3.** Combine into one Gaussian integer: $(1+i)(2+i) \cdot 3 = (1 + 3i)\cdot 3 = 3 + 9i$, so $90 = 3^2 + 9^2$.

**Step 4.** $45 = 3^2 \cdot 5$ also has even exponent on $3$, so it should be representable: $45 = 3(2+i)(2-i)$ giving $(3+6i)$? Check $3^2 + 6^2 = 45$.

**Answer.** $90 = 3^2 + 9^2$ and $45 = 3^2 + 6^2$; both are sums of two squares.

**Check.** $9 + 81 = 90$ and $9 + 36 = 45$, both verified directly.

## Theorem (Two-squares criterion)

A positive integer $n$ is a sum of two squares if and only if every prime $q \equiv 3 \pmod 4$ divides $n$ to an even power.

## Derivation

If $n = a^2 + b^2$ then $n = N(a + bi)$, and factoring $a + bi$ in $\mathbb{Z}[i]$ shows each inert prime $q \equiv 3 \pmod 4$ appears in $N(a+bi)$ with even total exponent, because inert primes occur only in conjugate-equal pairs inside a single factor. Conversely, given the parity condition, write $n = 2^e \prod p_i^{a_i} \prod q_j^{2b_j}$ with $p_i \equiv 1 \pmod 4$; split each $p_i = \pi_i \bar\pi_i$, use $2 = -i(1+i)^2$, and take $a + bi = (1+i)^e \prod \pi_i^{a_i} \prod q_j^{b_j}$, whose norm is $n$. The representation is not unique when $n$ has several split primes, because different distributions of the $\pi_i$ and $\bar\pi_i$ give different points of the same norm.
