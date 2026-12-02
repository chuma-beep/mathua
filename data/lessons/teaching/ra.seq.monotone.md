# Monotone Convergence

**Monotone convergence theorem:** an increasing sequence that is bounded above converges to its supremum, and a decreasing sequence bounded below converges to its infimum.

## Bounded monotone sequences converge

Let a sequence increase and stay below some upper bound. The set of its terms is nonempty and bounded above, so by completeness it has a least upper bound. Given a positive epsilon, some term is above the supremum minus epsilon, because otherwise the supremum minus epsilon would be a smaller upper bound. Monotonicity then keeps every later term between that one and the supremum, so the tail is within epsilon of the limit. The same argument runs downward for a decreasing sequence.

## Worked: a square-root recurrence

Take the sequence starting at zero with each term the square root of a plus the previous term, where a is positive. The terms increase because the square root of a plus x exceeds x whenever x is below the positive root of the equation L squared equals a plus L. They are bounded above by that root, since the square root stays below it. So the sequence converges, and passing to the limit in the recurrence gives L squared equals a plus L, whose positive solution is one plus the square root of one plus four a, all over two.

## Why it is useful

Monotone convergence gives existence without an explicit formula for the limit. It is the standard way to define constants such as e as the limit of increasing bounded sums, and to define the sum of a series of nonnegative terms as the supremum of its partial sums. It also underlies the comparison and integral tests for series, where boundedness and monotonicity of the partial sums are exactly what is checked. Existence first, value afterwards, is the pattern.

## Theorem (Monotone convergence)

Every nondecreasing sequence of real numbers that is bounded above converges, and its limit is the supremum of its terms. Every nonincreasing sequence bounded below converges to the infimum of its terms.

## Proof

Let $(x_n)$ be nondecreasing and bounded above, and put $L = \sup_n x_n$, which exists by order completeness. Given $\varepsilon > 0$, $L - \varepsilon$ is not an upper bound, so some $x_N > L - \varepsilon$. For $n \ge N$, monotonicity gives $x_N \le x_n \le L$, hence $|x_n - L| < \varepsilon$. The nonincreasing case follows by applying the result to $(-x_n)$.

## Worked example

Show $x_n = \sum_{k=0}^{n} 2^{-k}$ converges and find the limit.

**Step 1.** $x_{n+1} - x_n = 2^{-(n+1)} > 0$, so the sequence is increasing.

**Step 2.** The identity $x_n = 2 - 2^{-n}$ shows $x_n < 2$ for every $n$, so $2$ is an upper bound.

**Step 3.** The sequence is increasing and bounded above, so it converges to $\sup_n x_n$; since $2^{-n} \to 0$ by the Archimedean property, the supremum is $2$.

**Answer.** $\sum_{k=0}^{\infty} 2^{-k} = 2$.

**Check.** $x_{20} = 2 - 2^{-20} = 1.999999046\ldots$, within $10^{-6}$ of $2$.

### Counterexample

Monotonicity is essential and cannot be replaced by boundedness. The sequence $x_n = (-1)^n$ is bounded but neither nondecreasing nor nonincreasing, and it does not converge: its even terms are $1$ and its odd terms are $-1$. Bounded oscillation is the standard obstruction, and the monotone convergence theorem works precisely because monotonicity removes the oscillation.
