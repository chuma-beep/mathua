# Modular inverses

A modular inverse undoes multiplication modulo n. It exists exactly when the multiplier is coprime to the modulus, and the extended Euclidean algorithm finds it.

## The inverse congruence

The inverse of a modulo n is the least residue x with a x congruent to 1 modulo n. The extended Euclidean algorithm writes 1 as a combination of a and n, and the coefficient of a is the inverse. Reduce that coefficient into the range 0 to n minus 1.

## Solving a linear congruence

To solve a x congruent to b, multiply both sides by the inverse of a. The answer is the least nonnegative residue of the product. Coprimality of a and n is what makes the inverse exist and the solution unique modulo n.

## Why coprimality matters

If a and n share a factor greater than 1, no inverse exists. The congruence may still have solutions, but they are not unique modulo n. Checking the gcd before inverting prevents a false answer.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (when a modular inverse exists)

The congruence $ax\equiv 1\pmod m$ has a solution exactly when $\gcd(a,m)=1$, and then the solution is unique modulo $m$.

## Proof

If $ax\equiv 1$ then $ax-1=qm$, so any common divisor of $a$ and $m$ divides 1, hence $\gcd(a,m)=1$. Conversely, if $\gcd(a,m)=1$, Bezout gives $ax+my=1$, and reducing modulo $m$ yields $ax\equiv 1$. Uniqueness: if $ax\equiv ax'\equiv 1$ then $m\mid a(x-x')$, and coprimality lets us cancel $a$ to get $x\equiv x'$.

## Worked example

**Step 1.** Find $17^{-1}\bmod 43$ with the Euclidean algorithm: $43 = 2\cdot 17+9$, $17 = 1\cdot 9+8$, $9 = 1\cdot 8+1$.

**Step 2.** Back-substitute: $1 = 9-8 = 9-(17-9) = 2\cdot 9-17 = 2(43-2\cdot 17)-17 = 2\cdot 43-5\cdot 17$.

**Step 3.** So $-5\cdot 17\equiv 1$, i.e. $17^{-1}\equiv -5\equiv 38\pmod{43}$.

**Answer.** $17^{-1}\equiv 38\pmod{43}$.

**Check.** $17\cdot 38 = 646 = 15\cdot 43+1$.

### Common mistake

Inverting when the gcd is not 1. Modulo 8 the number 6 has no inverse because $\gcd(6,8)=2$, and $6x$ is always even.
