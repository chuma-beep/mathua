# Pollard rho

Pollard's rho finds a factor by iterating a polynomial modulo n and looking for a cycle. A gcd exposes the factor when the cycle closes modulo one prime but not the other.

## The iteration

The sequence starts at a small value and maps x to x squared plus c modulo n. The constant c is chosen to avoid degenerate behaviour.

## The gcd step

At each step the algorithm takes the difference of two sequence values and a gcd with n. A nontrivial gcd is a factor.

## The expected cost

A cycle modulo a prime factor p appears after about the square root of p steps. The cost therefore depends on the smallest factor, not on n.

To check your understanding, square and add, take a difference and take a square root.

Pollard rho converts a factorisation problem into a collision problem, and collisions arrive after a square-root number of steps.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a repeated value produces a factor)

Run $x_{k+1}=f(x_k)\bmod n$ from $x_0$ and compare $x_k$ with $x_{2k}$. If $\gcd(|x_k-x_{2k}|,n)$ lies strictly between $1$ and $n$, it is a proper factor. The walk collides after about $\sqrt{\pi n/2}$ steps by the birthday paradox, so the expected discovery time is $O(n^{1/4})$ when $f(x)=x^2+c$ behaves randomly mod each prime factor.

## Proof

The sequence is eventually periodic mod every prime factor of $n$. If two indices satisfy $x_i\equiv x_j\pmod p$ then $p\mid x_i-x_j$, so the gcd reveals $p$ provided the same congruence does not hold mod all of $n$ at that step. Floyd's pairing $x_k$ with $x_{2k}$ detects the period without storing the walk, and the birthday bound gives the $\sqrt p\le n^{1/4}$ scale.

## Worked example

Factor $n=91$ with $f(x)=x^2+1$ and $x_0=2$.

**Step 1.** $x_1=5$, $x_2=26$, $x_3=26^2+1=677\equiv 40$, $x_4=40^2+1=1601\equiv 54$, $x_5=54^2+1=2917\equiv 5$.

**Step 2.** Compare tortoise $x_1=5$ with hare $x_2=26$: $\gcd(21,91)=7$.

**Answer.** $91=7\cdot 13$.

**Check.** $26-5=21=3\cdot 7$ and $7\mid 91$, while $21\nmid 91$, so the gcd is proper.

### Common mistake

Taking $\gcd(x_k-x_{2k},n)$ when it equals $n$ and declaring failure. That only means every prime factor collided at once; restart with a different $c$ or seed.
