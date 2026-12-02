# Vector fields on manifolds

A vector field chooses a tangent vector at every point. The Euler characteristic decides whether a closed manifold admits a field that never vanishes.

## The vanishing condition

A closed manifold admits a nowhere-zero vector field exactly when its Euler characteristic is zero. The torus admits one, while the sphere does not.

## Index sum

For a vector field with isolated zeros on a closed surface, the sum of the indices equals the Euler characteristic. A sphere has total index two.

## The sphere

Every vector field on the two-sphere has at least one zero. Counting with index, the minimum is two zeros of index one, or one zero of index two.

To check your understanding, read the Euler characteristic, sum the indices and count the minimum zeros.

Vector fields detect the Euler characteristic locally at their zeros.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Poincaré–Hopf).** Let $M$ be a closed smooth manifold and $V$ a vector field on $M$ with isolated zeros. Then $\sum_{p : V(p) = 0} \operatorname{ind}_p(V) = \chi(M)$.

## Proof

Triangulate $M$ and perturb $V$ so that its zeros lie in the interiors of top-dimensional simplices and each zero is nondegenerate. On the complement of small disjoint balls around the zeros, $V$ is nonvanishing, so it trivialises the tangent bundle there and the pair $(M \setminus \text{balls}, \partial)$ inherits a framing. The index of a zero equals the degree of the map $S^{n-1} \to S^{n-1}$, $x \mapsto V(x)/|V(x)|$, on the small sphere around it. The sum of these degrees is the degree of the boundary map, which computes the Euler class evaluated on the fundamental class, and that pairing is $\chi(M)$.

## Worked example

Take $M = T^2 = \mathbb{R}^2 / \mathbb{Z}^2$ and $V = \sin(2\pi x)\, \partial_x + \sin(2\pi y)\, \partial_y$.

**Step 1.** $V$ vanishes exactly where both $\sin(2\pi x)$ and $\sin(2\pi y)$ vanish, that is at the four points $(0,0)$, $(1/2,0)$, $(0,1/2)$, $(1/2,1/2)$.

**Step 2.** At each zero the linearisation is $\operatorname{diag}(2\pi \cos 2\pi x, 2\pi \cos 2\pi y)$, whose determinant signs are $+,-,-,+$, so two zeros have index $+1$ and two have index $-1$.

**Answer.** The index sum is $0$, matching $\chi(T^2) = 0$.

**Check.** The alternative statement is that a nonvanishing field exists on $T^2$, and $\partial_x$ is one; a field with no zeros sums over an empty set to $0$.

### Counterexample

On $S^2$ let $V$ be the field obtained by projecting the constant field $\partial_z$ onto the tangent planes. It vanishes at the north and south poles, and both zeros have index $+1$. The index sum is $2 = \chi(S^2) \ne 0$, so no nonvanishing field exists. Any attempt to comb the sphere flat leaves at least one zero, and the total index cannot be reduced below $2$.
