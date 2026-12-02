# Tangent bundles

The tangent bundle collects every tangent space into one smooth manifold. Its dimension is twice the dimension of the base, and its rank is the dimension of the base.

## Dimension

If \(M\) has dimension \(n\), the tangent bundle \(TM\) has dimension \(2n\). The fibre over each point is an \(n\)-dimensional vector space.

## Rank

The tangent bundle is a vector bundle of rank \(n\) over an \(n\)-manifold. The rank counts the fibre dimension rather than the total dimension.

## The unit tangent bundle

Restricting to unit vectors leaves a sphere of dimension \(n - 1\) in each fibre. The unit tangent bundle therefore has dimension \(2n - 1\).

To check your understanding, double the base dimension, read the fibre dimension and subtract one from twice the dimension.

The tangent bundle doubles the dimension and keeps the rank.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For a smooth $n$-manifold $M$ the tangent bundle $\pi \colon TM \to M$ is a smooth rank-$n$ vector bundle. Over a chart $(U, \varphi)$ with coordinates $x^1, \dots, x^n$, the trivialisation sends $\sum_i a^i \partial_i|_p$ to $(p, a^1, \dots, a^n)$, and on overlaps $U \cap V$ the transition map is the Jacobian cocycle $J(\varphi \circ \psi^{-1})$.

## Proof

Each chart trivialisation is a bijection $\pi^{-1}(U) \to U \times \mathbb{R}^n$ and is linear on fibres because a tangent vector is determined by its action on coordinate functions. On an overlap, a derivation written in $x$-coordinates expands by the chain rule, so the two coordinate vectors are related by the Jacobian matrix $(\partial x^i / \partial y^j)$ evaluated at the point. The chain rule also gives the cocycle identity $J_{xz} = J_{xy} J_{yz}$, so the local data glue into a bundle.

## Worked example

Take $M = S^1$ with the angular coordinate $\theta \in (0, 2\pi)$ on $S^1 \setminus \{(0,1)\}$.

**Step 1.** In that chart the tangent bundle is $S^1 \setminus \{(0,1)\} \times \mathbb{R}$, spanned by $\partial_\theta$.

**Step 2.** The field $\partial_\theta$ extends across the deleted point, since $\theta \mapsto (\cos\theta, \sin\theta)$ has nonvanishing derivative there.

**Answer.** $TS^1 \cong S^1 \times \mathbb{R}$ and the field $\partial_\theta$ never vanishes.

**Check.** $\chi(S^1) = 0$, and a closed manifold with a nowhere-zero vector field must have vanishing Euler characteristic.

### Counterexample

Suppose $TS^2$ were trivial, so $S^2 \times \mathbb{R}^2 \to S^2$ had a nowhere-zero section. That section would be a continuous nonvanishing tangent vector field on $S^2$. The hairy ball theorem forbids it: the sum of the indices of the zeros of any tangent field equals $\chi(S^2) = 2$, so at least one zero is unavoidable. Hence $TS^2$ is a nontrivial bundle, although every manifold has a tangent bundle.
