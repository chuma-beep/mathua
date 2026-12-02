# Random Graph Thresholds

**Random graph G(n,p):** The Erdős–Rényi model $G(n,p)$ has $n$ labelled vertices, and each of the $\binom{n}{2}$ possible edges is present independently with probability $p$.

## The model G(n,p)

In $G(n,p)$ the edge count is a binomial random variable with $\binom{n}{2}$ trials and success probability $p$, so on average there are $p \binom{n}{2}$ edges. The degree of a vertex is binomial with $n-1$ trials. A property is called monotone when adding edges cannot destroy it, and a threshold is a value of $p$ around which the probability of the property jumps from near zero to near one for large $n$.

## Worked: the giant component

At $p = c/n$ the behaviour depends on the constant $c$. When $c < 1$ every component has size $O(\log n)$, and when $c > 1$ a unique component of size linear in $n$ appears and coexists with small components. This phase transition at $c = 1$ is the Erdős–Rényi threshold for a giant component, and it is the sharpest early result about $G(n,p)$.

## Connectivity and isolated vertices

The threshold for $G(n,p)$ to be connected is $p = (\log n)/n$, later than the giant-component threshold. The reason is the last small obstruction: isolated vertices. Just below $(\log n)/n$ the expected number of isolated vertices is still large, so the graph is disconnected with high probability, and just above it the graph becomes connected. Many thresholds are explained by the disappearance of a specific small forbidden configuration.

## Theorem (the Erdos-Renyi threshold)

In $G(n,p)$ the property of containing a triangle has threshold $p=n^{-1}$: if $p\ll n^{-1}$ then asymptotically almost surely there is no triangle, and if $p\gg n^{-1}$ there is one. The general principle is that a fixed subgraph $H$ appears a.a.s. when $n^{1/m(H)}p\to\infty$, where $m(H)=\max_{H'\subseteq H}e(H')/v(H')$.

## Proof

Let $X$ be the number of triangles. Then $\mathbb E X=\binom n3p^3\sim n^3p^3/6$, which tends to 0 when $p\ll n^{-1}$, and then Markov gives $\Pr(X\ge1)\to0$. When $p\gg n^{-1}$ the expectation tends to infinity, and the second moment computation $\mathrm{Var}(X)=o((\mathbb E X)^2)$ holds in that range, so Chebyshev gives $\Pr(X>0)\to1$.

## Worked example

**Step 1.** $n=1000$, $p=10^{-4}$: $\mathbb E X\approx10^9\cdot10^{-12}/6=1.67\times10^{-4}$.
**Step 2.** $p=10^{-2}$: $\mathbb E X\approx1.67\times10^{2}=167$.
**Step 3.** The threshold $n^{-1}=10^{-3}$ separates the two regimes.

**Answer.** Triangles are essentially absent far below $10^{-3}$ and abundant far above.

**Check.** At $p=10^{-3}$ the expectation is $10^9\cdot10^{-9}/6=0.167$, the critical window where the count is of order one.

### Common mistake

applying the threshold to a graph whose extremal subgraph has a larger average degree; a $K_4$ has threshold $n^{-2/3}$, not $n^{-1}$.
