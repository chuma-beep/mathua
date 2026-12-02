# Convergence in Metric Spaces

**Convergence:** A sequence $x_n$ converges to $x$ when for every $\varepsilon > 0$ there is an $N$ such that $d(x_n, x) < \varepsilon$ for all $n > N$. Equivalently, every ball around $x$ contains all but finitely many terms.

## Eventually inside every ball

The definition is a promise about the tail: the first finitely many terms do not matter, and no matter how small the tolerance, the sequence eventually stays within it. In $\mathbb{R}$ this is the familiar epsilon-N definition, and in any metric space it uses the metric in the same way.

## Worked: three limits

1. $x_n = 1/n$: given $\varepsilon$, choose $N > 1/\varepsilon$; then $1/n < \varepsilon$ for all $n > N$, so the limit is 0.
2. $x_n = 3 + 1/n$: the tail is 3 plus a vanishing correction, so the limit is 3.
3. $x_n = (7n)/(2n+1)$: divide by $n$ to get $7/(2 + 1/n)$, which tends to $7/2 = 3.5$.

## Limits are unique

If $x_n$ converges to $x$ and to $y$ with $x$ different from $y$, let $r = d(x, y)/2$. The tails eventually lie in both balls of radius $r$, which are disjoint, a contradiction. So a metric-space limit is unique, and the notation $\lim x_n = x$ is unambiguous.

## Theorem

**Theorem.** In a metric space $(X,d)$, a sequence $(x_n)$ converges to $x$ if and only if for every $\varepsilon>0$ there is $N$ with $d(x_n,x)<\varepsilon$ for all $n \ge N$. Limits are unique.

## Proof

The first statement is the definition of convergence rewritten with balls: $x_n \to x$ means every neighbourhood of $x$ contains a tail, and the balls $B(x,\varepsilon)$ form a neighbourhood base.

For uniqueness suppose $x_n \to x$ and $x_n \to y$ with $x \ne y$. Let $\varepsilon = d(x,y)/2 > 0$. Choose $N_1$ with $d(x_n,x)<\varepsilon$ for $n \ge N_1$ and $N_2$ with $d(x_n,y)<\varepsilon$ for $n \ge N_2$. For $n \ge \max(N_1,N_2)$,
$$ d(x,y) \le d(x,x_n) + d(x_n,y) < 2\varepsilon = d(x,y), $$
a contradiction. Hence $x=y$. $\square$

## Worked example

Show that $x_n = (1/n,\ 1-1/n)$ converges in $\mathbb{R}^2$ with the Euclidean metric and find the limit.

**Step 1.** Guess the limit coordinatewise: $1/n \to 0$ and $1-1/n \to 1$, so the candidate is $(0,1)$.

**Step 2.** Compute the distance:
$$ d(x_n,(0,1)) = \sqrt{(1/n)^2 + (1/n)^2} = \frac{\sqrt{2}}{n}. $$

**Step 3.** Given $\varepsilon>0$, choose $N > \sqrt{2}/\varepsilon$. Then for $n \ge N$, $d(x_n,(0,1)) = \sqrt{2}/n \le \sqrt{2}/N < \varepsilon$.

**Answer.** $x_n \to (0,1)$.

**Check.** The whole sequence stays on the line $x+y=1$ and approaches the point $(0,1)$, which lies on that line, as it must since the line is closed.

### Counterexample

With the discrete metric $d(x,y)=1$ for $x \ne y$, a sequence converges only if it is eventually constant. The sequence $1/n$ is Cauchy-looking but does not converge: for $\varepsilon = 1/2$ every tail contains two distinct points at distance $1$. Convergence is a statement about the topology, so changing the metric without changing the underlying set can destroy it.
