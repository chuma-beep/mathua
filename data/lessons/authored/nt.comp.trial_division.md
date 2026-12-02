# Trial division

Trial division tests divisibility by every prime up to the square root. It is the baseline against which every faster factorisation method is measured.

## The bound

A composite number has a factor at most its square root. Testing beyond that bound cannot find a new factor, so the search stops there.

## The count

The number of trial divisions is the number of primes up to the bound, not the bound itself. Sieving the primes first is what makes the count small.

## When it wins

Trial division is fast for numbers with a small factor and hopeless for semiprimes with two large factors. That split is why hybrid algorithms start with it.

To check your understanding, take the square root, sieve the primes and test a small factor.

Trial division is complete but slow, and its square-root bound is the first fact every other factorisation method improves on.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the smallest prime factor is at most the square root)

If $n>1$ is composite then $n$ has a prime factor $p\le\sqrt n$. Consequently trial division by every integer up to $\lfloor\sqrt n\rfloor$ decides primality, and it finds a factor as soon as it meets one.

## Proof

Write $n=ab$ with $1<a\le b<n$. Then $a^2\le ab=n$, so $a\le\sqrt n$. Let $p$ be the smallest prime factor of $a$; then $p\le a\le\sqrt n$ and $p\mid n$. If no such $p$ exists the only divisors are $1$ and $n$, so $n$ is prime.

## Worked example

Decide $n=91$.

**Step 1.** $\lfloor\sqrt{91}\rfloor=9$, so only $2,3,5,7$ need testing.

**Step 2.** $91$ is odd, so $2$ fails. Digit sum $10$ is not a multiple of $3$, so $3$ fails. The last digit is not $0$ or $5$, so $5$ fails.

**Step 3.** $91=7\cdot 13$.

**Answer.** $91=7\cdot 13$, found after four trial divisions instead of ninety.

**Check.** $7\cdot 13=91$ and both factors are prime.

### Common mistake

Testing only primes below $n/2$ and calling the search expensive. The square-root bound is what makes trial division usable at all, and stopping early at the first factor is the point.
