# Subsequences

**Subsequence:** a sequence obtained by keeping infinitely many terms of a given sequence in their original order, so the indices increase strictly.

## Definition and inheritance

A subsequence picks terms from a sequence at strictly increasing positions. Because the positions increase, a subsequence keeps the order of the original and simply discards terms. If the original sequence converges to L, every subsequence converges to L as well: the threshold that worked for the original also works for the subsequence, since its positions are all at least as large. Dropping terms cannot change where the remaining terms settle, only how quickly they arrive.

## Convergence through subsequences

A sequence converges to L exactly when every subsequence converges to L. One direction is inheritance. For the other, suppose every subsequence converged to L but the original did not; then some epsilon would leave infinitely many terms outside the epsilon neighbourhood of L, and those terms form a subsequence staying away from L, a contradiction. This equivalence is useful because a convenient subsequence can prove convergence, while two subsequences with different limits prove divergence.

## Limits and cluster points

The limits of convergent subsequences of a sequence are its limit points, also called cluster points. A convergent sequence has exactly one limit point, its limit. A bounded sequence that is not convergent has at least two, which is how the alternating sequence of minus one and one has both as limit points. The set of limit points measures how much a bounded sequence wanders, and the largest and smallest of them are the limit superior and limit inferior.

## Theorem (Subsequences inherit the limit)

If $x_n \to L$ then every subsequence $(x_{n_k})$ converges to $L$.

## Proof

Let $\varepsilon > 0$ and choose $N$ with $|x_n - L| < \varepsilon$ for $n \ge N$. Since $n_1 < n_2 < \cdots$ is strictly increasing, induction gives $n_k \ge k$. For $k \ge N$ we have $n_k \ge k \ge N$, hence $|x_{n_k} - L| < \varepsilon$. So the subsequence converges to $L$.

## Worked example

Take $x_n = 1/n$ and the subsequence of squares $x_{k^2}$.

**Step 1.** $x_n \to 0$ since $1/n < \varepsilon$ for $n > 1/\varepsilon$.

**Step 2.** The index map $k \mapsto k^2$ is strictly increasing, so this is a genuine subsequence.

**Step 3.** $x_{k^2} = 1/k^2$, and $1/k^2 \le 1/k \to 0$.

**Answer.** The subsequence converges to $0$.

**Check.** At $k = 100$ the term is $10^{-4}$, while the original sequence needs $n = 10^4$ to reach the same value, consistent with the subsequence being sparser but sharing the limit.

### Counterexample

Two convergent subsequences with different limits prove divergence. For $x_n = (-1)^n(1 + 1/n)$ the even subsequence is $1 + 1/(2k) \to 1$ and the odd one is $-(1 + 1/(2k+1)) \to -1$. Both are subsequences of one sequence, and a limit would have to be shared by all subsequences, so $x_n$ diverges, even though both subsequential limits are finite.
