# Riemann surfaces

A Riemann surface is a surface on which a multivalued function becomes single-valued. Its sheets are glued along branch cuts.

## Identify the sheets

The function z to the 1 over n has n sheets. Each sheet carries one branch of the root. The sheets are permuted when the argument winds around the origin.

## Locate a branch point

A branch point is where the sheets meet. For z to the 1 over n the branch point is the origin. A loop around it permutes the sheets cyclically.

## Compute the local model

Near a branch point the surface looks like a power map. The local exponent is the reciprocal of the sheet count. The model explains why the function is single-valued on the surface but not on the plane.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Riemann surface of a multivalued function)

Let $F(z,w)$ be analytic in both variables and irreducible. Then the set
$$S = \{(z,w) : F(z,w) = 0\}$$
is a connected one-dimensional complex manifold after removing the singular points, and the projection $\pi(z,w) = w$ (or $z$) makes the multivalued relation $F = 0$ into a single-valued analytic function on $S$.

## Proof

At a point $(z_0,w_0)$ with $F(z_0,w_0) = 0$ and $\partial F/\partial z \ne 0$, the implicit function theorem gives a neighbourhood where $z$ is an analytic function of $w$. The transition maps between such neighbourhoods are analytic, so the nonsingular points form a complex manifold.

Connectedness follows from irreducibility of $F$ over the analytic functions: a factorisation of the surface would give a factorisation of $F$. The projection is analytic by construction, and each point of the surface is a single value pair, so the relation is single-valued on $S$.

## Worked example

**Step 1.** Take $F(z,w) = w^2 - z$, the relation behind $\sqrt z$. The surface is
$$S = \{(z,w) \in \mathbb{C}^2 : z = w^2\}.$$

**Step 2.** The projection $\pi(z,w) = w$ is the map $S \to \mathbb{C}$, which is a bijection: given $w$ there is exactly one $z$, namely $w^2$, so $S$ is a copy of $\mathbb{C}$.

**Step 3.** Describe two sheets over $z \ne 0$: the preimages of $z$ are $w = \pm\sqrt z$. Follow the loop $z(\theta) = e^{i\theta}$ from $\theta=0$ to $2\pi$, starting on the sheet $w=1$ at $\theta = 0$.

**Step 4.** Continuity forces $w(\theta) = e^{i\theta/2}$. At $\theta = 2\pi$ this gives $w = e^{i\pi} = -1$, the other sheet, and a second turn returns to $w=1$. So $z=0$ is a branch point of order $2$.

**Answer.** $\sqrt z$ becomes the single-valued map $w \mapsto (w^2, w)$ on the surface $S \cong \mathbb{C}$; the two branches are the two halves of the parameter $w$, joined at $w = 0$.

**Check.** The monodromy around the branch point is multiplication by $-1$, of order $2$, matching a two-sheeted cover and the fact that two turns are needed to return.

### Common mistake

Treating the surface as two disconnected copies of the cut plane. The point of the construction is the gluing along the cut: the two sheets are joined at the branch point, which is what makes the cover connected.
