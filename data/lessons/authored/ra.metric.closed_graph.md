# The closed graph theorem

The closed graph theorem gives continuity from a closedness condition on the graph. It applies to operators between Banach spaces.

## Closed graphs

The graph of \(T\) is the set of pairs \((x, Tx)\). It is closed when \(x_n \to x\) and \(T x_n \to y\) together force \(y = Tx\). For a bounded operator the graph is closed, since continuity gives \(T x_n \to Tx\).

## Continuity from closedness

If \(X\) and \(Y\) are Banach and the graph of a linear \(T\) is closed, then \(T\) is bounded. The graph is a Banach space under the norm \(\|x\| + \|Tx\|\), and the projection onto \(X\) is a bounded bijection. The open mapping theorem then bounds the other projection.

## Applications

Differentiation on \(C^1[0,1]\) with the supremum norm has a closed graph and is unbounded, since \(\|D f_n\|/\|f_n\| = n\) for \(f_n(t) = \sin(nt)/n\). The space \(C^1\) with the supremum norm is not complete, so the theorem does not apply. That failure is exactly the point of the example.

Closedness is cheap to check and continuity is expensive, and completeness is what makes the exchange legal.

## Theorem (Closed graph theorem)

Let $T : X \to Y$ be linear between Banach spaces. If the graph $\{(x, Tx)\}$ is closed in $X \times Y$, then $T$ is bounded.

## Proof

The graph $G$ is a closed subspace of the Banach space $X \times Y$, hence complete. The projections $\pi_X : G \to X$ and $\pi_Y : G \to Y$ are bounded, and $\pi_X$ is a continuous bijection. By the open mapping theorem $\pi_X^{-1}$ is bounded, so $T = \pi_Y \circ \pi_X^{-1}$ is bounded, being a composition of bounded maps.

## Worked example

Show that a linear $T : \mathbb{R}^2 \to \mathbb{R}^2$ with closed graph is bounded, by identifying the constant.

**Step 1.** Write $T$ as a matrix $\begin{pmatrix} a & b \\ c & d \end{pmatrix}$.

**Step 2.** The graph is a plane in $\mathbb{R}^4$, hence closed.

**Step 3.** Boundedness gives $\|T\| \le \sqrt{a^2+b^2+c^2+d^2}$.

**Answer.** Every such $T$ is bounded with the Frobenius bound, consistent with the theorem.

**Check.** For $T = \mathrm{id}$ the bound is $\sqrt2$, while the true norm is $1$, so the bound holds with room to spare.

### Counterexample

Completeness of the domain cannot be dropped. Take $X = C^1[0,1]$ with the supremum norm, which is incomplete, and $T = d/dt$. Its graph is closed: if $f_n \to f$ uniformly and $f_n' \to g$ uniformly, then $f$ is differentiable with $f' = g$. Yet $T$ is unbounded, since $\|t^n\|_\infty = 1$ while $\|(t^n)'\|_\infty = n$. Closed graph does not imply continuity without completeness.
