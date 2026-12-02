# Topological Manifolds

**Topological manifold:** A Hausdorff, second-countable space that is locally Euclidean: every point has a neighbourhood homeomorphic to $\mathbb{R}^n$. The dimension $n$ is a topological invariant.

## Worked: the circle as a 1-manifold

Cover $S^1$ by Euclidean neighbourhoods:

1. Remove the point 1: the remaining arc maps homeomorphically to $\mathbb{R}$ by stereographic projection.
2. Rotate: removing any other point gives a second chart covering the missing point 1.
3. Every point lies in some chart, so $S^1$ is locally Euclidean of dimension 1.

So the circle is a compact 1-manifold: locally an interval, globally a loop.

## Worked: the sphere as a 2-manifold

Chart $S^2$ the same way:

1. Remove the north pole: stereographic projection gives a homeomorphism with the plane $\mathbb{R}^2$.
2. Remove the south pole for a second chart covering the north pole.
3. Both charts are Euclidean patches, so $S^2$ is locally $\mathbb{R}^2$.

So the sphere is a compact 2-manifold, and the torus $T^2=S^1\times S^1$ is another: products of manifolds are manifolds.

## When local Euclideanness fails

Test the cross (two lines meeting at the origin) in the plane:

1. Delete the crossing point: the remainder has four components.
2. Deleting any point of $\mathbb{R}$ leaves at most two components.
3. No neighbourhood of the crossing is homeomorphic to $\mathbb{R}$, so the cross is not a 1-manifold.

So branch points obstruct manifolds: locally Euclidean means no junctions allowed.

## Theorem

**Theorem (invariance of dimension).** If a nonempty open set $U \subseteq \mathbb{R}^m$ is homeomorphic to an open set $V \subseteq \mathbb{R}^n$, then $m = n$.

## Proof

For a point $p$ in an $m$-manifold, choose a coordinate ball $W$ with $p \in W$ and $\overline{W}$ inside the chart. Then
\[
H_k(W, W \setminus \{p\}) \cong \tilde{H}_{k-1}(S^{m-1}) \cong \begin{cases} \mathbb{Z}, & k = m,\\ 0, & k \neq m.\end{cases}
\]
The pair $(W, W \setminus \{p\})$ is cut out by the homeomorphism, so a homeomorphism $U \to V$ transports these relative homology groups isomorphically. Hence the single degree in which the group is nonzero must agree on both sides, giving $m = n$. The input that the group is nonzero in degree $m$ is exactly the statement that the boundary sphere of a ball does not retract onto the ball, which is Brouwer's fixed point theorem.

## Worked example

Cover $S^2$ by the two stereographic charts. From the north pole $N = (0,0,1)$,
\[
\sigma_N(x,y,z) = \left( \frac{x}{1-z}, \frac{y}{1-z} \right),
\qquad
\sigma_N^{-1}(u,v) = \left( \frac{2u}{u^2+v^2+1}, \frac{2v}{u^2+v^2+1}, \frac{u^2+v^2-1}{u^2+v^2+1} \right).
\]

**Step 1.** $\sigma_N$ is defined and continuous on $S^2 \setminus \{N\}$.

**Step 2.** Check the inverse: with $r^2 = u^2+v^2$ and denominator $D = r^2+1$, the point $\sigma_N^{-1}(u,v)$ has squared norm $(4r^2 + (r^2-1)^2)/D^2 = (r^2+1)^2/D^2 = 1$, so it lies on $S^2$.

**Step 3.** The transition map on the overlap is $\sigma_S \circ \sigma_N^{-1}(u,v) = (u,v)/(u^2+v^2)$, which is smooth wherever $(u,v) \neq (0,0)$.

**Answer.** Two charts with smooth transitions exhibit $S^2$ as a 2-manifold, consistent with the theorem since both charts land in $\mathbb{R}^2$.

**Check.** The transition is its own inverse composed with inversion, and inversion is smooth away from the origin, so the atlas is $C^\infty$-compatible.

### Counterexample

The line with two origins is locally homeomorphic to $\mathbb{R}$ at every point, but the two origins have no disjoint neighbourhoods, so it is not Hausdorff and therefore not a manifold. The figure-eight curve fails differently: a small punctured neighbourhood of the crossing point has four components, while a punctured disc has one, so no neighbourhood there is homeomorphic to $\mathbb{R}$.
