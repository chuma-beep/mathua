# Continued fraction factorisation

The continued fraction of the square root of n produces convergents whose squares are small modulo n. Smooth convergents combine into a factor.

## The expansion

The continued fraction of the square root of n is periodic. Its convergents give rational approximations whose error is small.

## The congruence

Each convergent p over q satisfies p squared minus n q squared equals a small integer. That integer is a candidate smooth value.

## Combining relations

Smooth values are collected until their exponent vectors have a dependency modulo two. The dependency yields a congruence of squares and a factor.

To check your understanding, expand the root, square the numerator and collect smooth values.

Continued fraction factorisation is the quadratic sieve's ancestor, and the periodicity of the expansion supplies the relations.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a square difference among convergents factors $n$)

Let $p_k/q_k$ be the convergents of $\sqrt n$. If $p_k^2-nq_k^2=b^2$ for an integer $b$, then $p_k^2\equiv b^2\pmod n$ and $\gcd(p_k-b,n)$ is a proper factor whenever $p_k\not\equiv\pm b\pmod n$.

## Proof

Expanding $\sqrt n$ in a continued fraction makes each convergent satisfy $|p_k^2-nq_k^2|<2\sqrt n$, so the quantity $p_k^2-nq_k^2$ is a small integer that is frequently a perfect square. The congruence-of-squares step is the same as in the quadratic sieve: a non-trivial square root of $b^2$ splits $n$ across the two gcds.

## Worked example

Factor $n=1271$.

**Step 1.** $\sqrt{1271}\approx 35.65$, so $a_0=35$ and $p_0/q_0=35/1$ with $35^2-1271=-46$.

**Step 2.** The next partial quotient is $a_1=1$, giving $p_1/q_1=36/1$ and $36^2-1271=25=5^2$.

**Step 3.** $\gcd(36-5,1271)=\gcd(31,1271)=31$, and $1271/31=41$.

**Answer.** $1271=31\cdot 41$.

**Check.** $31\cdot 41=1271$ and both are prime.

### Common mistake

Stopping at the first convergent whose difference is small but not square. The condition is a perfect square, not merely a small value.
