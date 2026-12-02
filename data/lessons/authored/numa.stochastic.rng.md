# Pseudorandom generators

A pseudorandom generator is a deterministic recurrence whose output passes statistical tests for randomness. Its period and correlation structure decide whether a simulation is trustworthy.

## Linear congruential

\(x_{n+1}=(ax_n+c)\bmod m\) has period at most m, and much less for poor multipliers. Its low-dimensional structure is visible in lattice tests.

## Modern generators

The Mersenne Twister has period \(2^{19937}-1\) and passes most tests, but it is not cryptographically secure. Counter-based generators are parallel-friendly and reproducible.

## Seeding

Independent streams need seeds that are provably separated. Reusing a seed across parallel workers correlates the results.

To check your understanding, apply the recurrence, state the Mersenne period and separate the streams.

A simulation inherits every defect of the stream that drives it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (linear congruential generators have a full period under the Hull-Dobell conditions)

The recurrence $x_{n+1}=(ax_n+c)\bmod m$ has period $m$ for every seed exactly when $\gcd(c,m)=1$, every prime dividing $m$ divides $a-1$, and $a-1$ is divisible by 4 when $m$ is divisible by 4.

## Proof

The map is affine on $\mathbb Z_m$, so its iterates are $x_n=a^nx_0+c(a^n-1)/(a-1)$. A full period requires the map to be a single cycle, which happens exactly when the conditions hold: $\gcd(c,m)=1$ makes the map surjective (hence a permutation), the prime condition guarantees the map is transitive on each prime power factor, and the divisibility by 4 handles the factor $2^k$. When the map is a single $m$-cycle every seed generates the whole period.

## Worked example

**Step 1.** $m=16$, $a=5$, $c=3$, $x_0=1$.
**Step 2.** The iterates are $8,11,10,5,12,15,14,9,0,3,2,13,4,7,6,1$.
**Step 3.** The period is 16, all residues, as the conditions predict: $\gcd(3,16)=1$, the only prime 2 divides $a-1=4$, and 4 divides 4.

**Answer.** full period 16.

**Check.** The sequence returns to 1 after exactly sixteen steps and visits every residue once, which is the definition of a full period.

### Common mistake

choosing $c=0$ (a multiplicative generator) and expecting a full period; a pure multiplier cannot reach zero and its period is at most $m-1$.
