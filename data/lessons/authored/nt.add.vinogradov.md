# Vinogradov's theorem

Vinogradov proved that every sufficiently large odd integer is a sum of three primes. It is the odd case of Goldbach's conjecture, settled asymptotically.

## The statement

There is a bound beyond which every odd integer is a sum of three primes. The bound is effective but enormous in the original proof.

## The method

The proof uses the circle method. Major arcs give the main term, and minor arcs are bounded by exponential sum estimates.

## Small cases

The theorem says nothing below its bound. Small odd integers are checked directly, and seven is the first odd integer above five.

To check your understanding, state the parity, split major and minor arcs and find the first odd case.

Vinogradov's theorem is Goldbach for odd numbers in the large, and the circle method is the engine that proves it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Vinogradov's three-primes theorem)

Every sufficiently large odd integer is a sum of three primes. Helfgott's work makes the statement unconditional for all odd $n\ge7$ (the weak Goldbach conjecture).

## Proof sketch

For odd $n$, consider $R(n)=\sum_{p_1+p_2+p_3=n}\log p_1\log p_2\log p_3$, expressed as a ternary exponential sum. Vinogradov's estimate for sums over primes on minor arcs — $\sup_{\alpha\in\mathfrak m}\left|\sum_{p\le n}e^{2\pi ip\alpha}\right|\ll n(\log n)^{-A}$ — makes the minor arcs negligible, while the major arcs give
$$R(n)=\tfrac12\mathfrak S(n)n^2+O\!\left(\frac{n^2}{\log^A n}\right)$$
with the singular series bounded below by a positive constant. Hence $R(n)>0$ for large odd $n$.

## Worked example

Express $77$ as a sum of three primes.

**Step 1.** Pick the largest prime below $77$ that leaves an even remainder: $71$ leaves $6=3+3$.

**Step 2.** So $77=71+3+3$.

**Step 3.** Find a second expression to see the count is not one: $77=67+5+5$ and $77=59+7+11$.

**Answer.** $77=71+3+3$ (also $67+5+5$, $59+7+11$).

**Check.** $71+3+3=77$ and all three summands are prime; $3$ is allowed to repeat, which is why even remainders are easy.

### Common mistake

Expecting three *distinct* primes or requiring all summands odd. Three odd primes sum to an odd number only if... three odds sum to an odd, so that part is fine, but repetitions are permitted and usually necessary.
