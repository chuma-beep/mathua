# The Bolzano-Weierstrass Theorem

**Bolzano-Weierstrass theorem:** every bounded sequence of real numbers has a convergent subsequence.

## Statement and sharpness

Every bounded real sequence has a convergent subsequence. The conclusion is a subsequential limit, not a limit of the whole sequence, so the theorem applies to wildly oscillating bounded sequences as well. Boundedness is essential: an unbounded sequence can escape every bounded region, and no subsequence of such an escape need converge. The theorem is one of the equivalent faces of completeness and is often taken as the bridge between the order picture and the topological picture of the real line.

## Proof by bisection

If some value occurs infinitely often, the constant subsequence at that value converges and there is nothing to prove. Otherwise bisect a bounded interval that contains infinitely many terms and keep a half that still contains infinitely many. Repeating gives nested closed bounded intervals whose lengths halve each time. By the nested interval property they have a common point, and choosing one term from each interval produces a subsequence converging to it. The proof is the bisection method of the nested interval lesson in action.

## The metric form

In a metric space the analogue is that every sequence in a compact space has a convergent subsequence, and a space with that property is called sequentially compact. For subsets of the real line the compact sets are exactly the closed bounded ones, so Bolzano-Weierstrass is the statement that a closed bounded set is sequentially compact. Recognising the theorem this way lets it be used in any metric space, not only on the line, and it is the form used to prove compactness criteria later in the subject.

## Theorem (Bolzano–Weierstrass)

Every bounded sequence of real numbers has a convergent subsequence.

## Proof

Let $|x_n| \le M$ and set $I_0 = [-M, M]$. Bisect $I_0$ into two closed halves; one half contains $x_n$ for infinitely many $n$, call it $I_1$, and choose $n_1$ with $x_{n_1} \in I_1$. Having built $I_k$ containing infinitely many terms, bisect it and let $I_{k+1}$ be a half containing infinitely many terms, choosing $n_{k+1} > n_k$ with $x_{n_{k+1}} \in I_{k+1}$. The intervals are nested and closed with lengths $2M/2^k \to 0$, so their intersection is a single point $L$; since $x_{n_k} \in I_k$, $|x_{n_k} - L| \le 2M/2^k \to 0$.

## Worked example

Extract a convergent subsequence from $x_n = (-1)^n + 1/n$.

**Step 1.** The terms lie in $[-2, 2]$, so the sequence is bounded.

**Step 2.** The even terms are $1 + 1/(2k) \to 1$; this is a subsequence since $n_k = 2k$ is strictly increasing.

**Step 3.** The odd terms converge to $-1$, giving a second convergent subsequence.

**Answer.** $x_{2k} \to 1$ is a convergent subsequence, and so is $x_{2k+1} \to -1$.

**Check.** $|x_{2k} - 1| = 1/(2k) \to 0$, confirming the extraction rather than merely asserting boundedness.

### Counterexample

Boundedness cannot be dropped: $x_n = n$ has every subsequence tending to $+\infty$, so none converges. The theorem is also specific to the real line: in $\mathbb{Q}$ the sequence of decimal truncations of $\sqrt{2}$ is bounded and has no convergent subsequence, because any convergent subsequence would converge to $\sqrt{2}$, which is not in the space.
