# Orientability of Manifolds

**Orientable manifold:** A manifold with a consistent choice of local orientation, equivalently an atlas whose transition maps all have positive Jacobian. $S^2$, $T^2$, and $\mathbb{R}^n$ are orientable; the Mobius band and Klein bottle are not.

## Worked: the sphere is orientable

Orient $S^2$ by its outward normal field:

1. At each point $p$ take the outward unit normal $n(p)$, varying continuously with $p$.
2. The normal picks one of the two local sides consistently across overlapping charts.
3. All transition maps preserve this choice, so the atlas is oriented.

So $S^2$ is orientable: a global continuous normal field is a global orientation.

## Worked: the Mobius band is not

Track orientation around the central circle of the Mobius band:

1. Start with a small oriented frame at one point of the central circle.
2. Slide the frame once around the circle; the half-twist mirrors it.
3. The frame returns flipped, so no consistent global choice exists.

So the Mobius band is non-orientable: one trip around reverses orientation, and its double cover is the orientable cylinder.

## Worked: the orientability test

Decide orientability of a surface in practice:

1. Look for an embedded Mobius band: finding one proves non-orientability.
2. Equivalently compute the first Stiefel-Whitney class $w_1$; it vanishes exactly for orientable bundles.
3. The torus contains no Mobius band and has $w_1=0$, so $T^2$ is orientable.

So orientability is detected by loops: orientation-reversing loops are the obstruction.

## Theorem

**Theorem.** A closed connected $n$-manifold $M$ is orientable if and only if $H_n(M;\mathbb{Z}) \cong \mathbb{Z}$. When $M$ is nonorientable, $H_n(M;\mathbb{Z}) = 0$ and $H_{n-1}(M;\mathbb{Z})$ contains a subgroup of order two.

## Proof

Let $\widehat{M} = \{(x, o) : x \in M,\ o \text{ an orientation of } T_xM\}$ with the topology that makes $p(x,o) = x$ a two-sheeted covering. Local triviality holds because a chart carries a chosen orientation to every nearby point. A global orientation is precisely a continuous section of $p$, and a two-sheeted covering has a section exactly when it is trivial, that is, when $\widehat{M} \cong M \times \{\pm 1\}$ is disconnected. So $M$ is orientable if and only if $\widehat{M}$ has two components.

For homology: cup product with the orientation class pairs $H^k$ and $H^{n-k}$ nondegenerately when $M$ is orientable, which forces $H_n \cong \mathbb{Z}$. When $M$ is nonorientable, the transfer argument on the double cover shows $H_n(M;\mathbb{Q}) = 0$ and the integral class dies as well, while the connecting map of the pair $(M, M \setminus \text{point})$ exhibits the twofold ambiguity as a $\mathbb{Z}/2$ summand in $H_{n-1}$.

## Worked example

Take $M = \mathbb{RP}^2$ with homogeneous coordinates and charts $x_0 \neq 0$ and $x_1 \neq 0$.

**Step 1.** On $x_0 \neq 0$, use $(x_1/x_0, x_2/x_0)$. On $x_1 \neq 0$, use $(x_0/x_1, x_2/x_1)$.

**Step 2.** On the overlap, the transition sends $(a,b) = (x_1/x_0, x_2/x_0)$ to $(1/a, b/a)$.

**Step 3.** Its Jacobian determinant is $\partial(1/a, b/a)/\partial(a,b) = -1/a^2$, which is negative everywhere.

**Answer.** Every transition reverses orientation, so no consistent atlas exists and $\mathbb{RP}^2$ is nonorientable, with $H_2 = 0$ and $H_1 = \mathbb{Z}/2$.

**Check.** The Euler characteristic $1 - 1 + 1 = 1$ equals $2 - k$ with crosscap number $k = 1$, and $H_1 = \mathbb{Z}/2$ matches the abelianisation of $\pi_1 = \mathbb{Z}/2$.

### Counterexample

The open Möbius band is the total space of a nontrivial interval bundle over $S^1$; its orientation double cover is the annulus $S^1 \times (-1,1)$, which is connected, confirming nonorientability. Its boundary circle, by contrast, is an orientable 1-manifold, which shows that orientability is not inherited by subspaces in either direction.
