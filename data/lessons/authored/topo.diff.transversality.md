# Transversality

Two submanifolds are transverse when their tangent spaces span the ambient tangent space at every intersection point. The intersection is then a submanifold of predictable dimension.

## Dimension of the intersection

For transverse submanifolds \(A\) and \(B\) of an \(n\)-manifold, \(\dim(A \cap B) = \dim A + \dim B - n\). Two curves in a surface meet in points when the sum equals the surface dimension.

## Codimension adds

The codimension of a transverse intersection is the sum of the codimensions. A codimension-one hypersurface meeting a curve transversely gives isolated points.

## Generic position

A small perturbation makes any pair of submanifolds transverse. When the expected dimension is negative, the generic intersection is empty.

To check your understanding, add the dimensions, add the codimensions and perturb into transverse position.

Transversality is the dimension count that makes intersections predictable.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Let $F \colon M \to N$ be smooth and let $Z \subset N$ be a submanifold. If $F$ is transverse to $Z$ at every point of $F^{-1}(Z)$, then $F^{-1}(Z)$ is a submanifold of $M$ with $\operatorname{codim} F^{-1}(Z) = \operatorname{codim} Z$. If $F$ is transverse to $Z$, the map $F$ is transversal to $Z$; if $F$ is not transverse anywhere on $F^{-1}(Z)$, no such conclusion holds.

## Proof

Transversality says that for each $p \in F^{-1}(Z)$ the sum $dF_p(T_pM) + T_{F(p)}Z$ equals $T_{F(p)}N$. Choose a local defining map $g \colon V \to \mathbb{R}^s$ for $Z$ near $F(p)$, with $s = \operatorname{codim} Z$ and $0$ a regular value. The composite $g \circ F$ has derivative $dg \circ dF_p$ of rank $s$ precisely because the image of $dF_p$ together with $\ker dg$ spans, and $\ker dg = TZ$. The preimage theorem then makes $(g \circ F)^{-1}(0) = F^{-1}(Z)$ a submanifold of codimension $s$.

## Worked example

Let $F \colon \mathbb{R} \to \mathbb{R}^2$, $F(t) = (t, t^2)$ and $Z = \{(x,y) : y = 1\}$.

**Step 1.** $dF_t(1) = (1, 2t)$, never horizontal, and $TZ$ is horizontal, so the two span $\mathbb{R}^2$ at every point.

**Step 2.** $F^{-1}(Z) = \{t : t^2 = 1\} = \{-1, 1\}$, a zero-dimensional submanifold.

**Answer.** The preimage has codimension $1 = \operatorname{codim} Z$, as predicted.

**Check.** $F$ meets the line $y = 1$ at two points and crosses it; there is no tangency, matching the transversality computed from the derivative.

### Counterexample

Let $G \colon \mathbb{R}^2 \to \mathbb{R}^2$, $G(s,t) = (s, st)$, and $Z = \{(x,y) : y = 0\}$. Then $G^{-1}(Z) = \{st = 0\}$, the union of the two coordinate axes, which is not a submanifold of $\mathbb{R}^2$. At the origin $dG$ has matrix with rows $(1,0)$ and $(0,0)$, rank $1$, so the image of $dG$ is the $x$-axis, which already equals $TZ$; the sum is not all of $\mathbb{R}^2$ and transversality fails. The preimage of a submanifold need not be a submanifold when the map is not transverse.
