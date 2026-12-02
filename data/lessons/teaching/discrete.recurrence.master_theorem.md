# The Master Theorem

## The Divide-and-Conquer Recurrence

A divide-and-conquer algorithm splits an input of size n into a smaller subproblems, each of size n/b, and spends f(n) work outside the recursive calls. Its running time obeys a recurrence of the form T(n) = a T(n/b) + f(n).

The master theorem compares the growth of the recursive part with the growth of the extra work. The key quantity is log base b of a, the rate at which the number of subproblems outgrows the shrinking input size.

Write the recurrence in this standard shape before applying any case. Constants outside the recursion belong in f(n), and the base case is handled separately.

## Which Case Applies

When f(n) grows more slowly than n raised to log base b of a, the recursion dominates and the solution has that same exponent. When the two grow at the same rate, the solution gains an extra logarithmic factor.

When f(n) grows faster and satisfies a regularity condition, the extra work dominates and the solution follows f(n). Comparing exponents is enough for the polynomial examples in this course.

A quick check on a small input confirms that the exponent is plausible, but the theorem itself supplies the asymptotic conclusion.

## Reading the Exponent

The exponent of n in the solution is the larger of log base b of a and the polynomial exponent of f(n), with a logarithmic tie-breaker. Many exam questions ask only for that exponent.

For example, two halves with linear extra work gives an exponent of one and an extra log factor, while two halves with quadratic extra work gives an exponent of two. The arithmetic is in the exponents, not the constants.

Practice with several triples of a, b and f until the comparison is automatic.

## Theorem (the master theorem)

Let $T(n) = aT(n/b) + f(n)$ with $a \ge 1$, $b > 1$, and let $n = b^k$. Compare $f(n)$ with $n^{\log_ba}$. If $f(n) = O(n^{\log_ba - \varepsilon})$ then $T(n) = \Theta(n^{\log_ba})$. If $f(n) = \Theta(n^{\log_ba}\log^kn)$ then $T(n) = \Theta(n^{\log_ba}\log^{k+1}n)$. If $f(n) = \Omega(n^{\log_ba + \varepsilon})$ and the regularity condition $af(n/b) \le cf(n)$ holds for some $c < 1$, then $T(n) = \Theta(f(n))$.

## Proof

Unroll the recursion tree. At depth $i$ there are $a^i$ nodes, each with cost $f(n/b^i)$, so the total is $\sum_{i=0}^{k} a^if(n/b^i)$ with $k = \log_bn$. Writing $f(n) = n^p$ makes the depth-$i$ contribution $a^i(n/b^i)^p = n^p(a/b^p)^i$. The three cases correspond to the ratio $a/b^p = a/b^{\log_ba} = 1$ when $p = \log_ba$: below it the sum is dominated by its last term, above it by its first, and at equality every term is comparable and the $k+1$ levels contribute the extra logarithmic factor.

## Worked example

Solve $T(n) = 2T(n/2) + n$ with $T(1) = 1$.

**Step 1.** Here $a = 2$, $b = 2$, so $\log_ba = 1$ and $n^{\log_ba} = n$.

**Step 2.** The forcing term is $f(n) = n = \Theta(n^1\log^0n)$, which is the second case with $k = 0$.

**Step 3.** Apply it: $T(n) = \Theta(n\log n)$.

**Answer.** $T(n) = \Theta(n\log n)$.

**Check.** Unrolling gives $n + n + \cdots + n$ over $\log_2n$ levels, that is $n\log_2n$; at $n = 8$ the count is $8\cdot3 = 24$, matching $T(8) = 2T(4) + 8 = 2(8) + 8 = 24$ after $T(4) = 8$.

### Common mistake

Applying the first case when $f$ matches $n^{\log_ba}$ exactly. At equality the answer carries the extra $\log$ factor; using case one would report $\Theta(n)$, which the unrolling contradicts.
