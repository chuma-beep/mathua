# Higher homotopy groups

Higher homotopy groups studies higher homotopy groups record maps from spheres into a space. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Spheres

Spheres starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Vanishing range

Vanishing range carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Commutativity

Commutativity interprets the result and checks it against the definition. Compare with a second example and state what the answer means in higher homotopy groups.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** For $n \ge 2$, $\pi_n(X, x_0)$ is abelian, and the suspension homomorphism $\Sigma : \pi_n(X) \to \pi_{n+1}(\Sigma X)$ is a homomorphism. Moreover $\pi_n(X) \cong \pi_n(\widetilde X)$ for the universal cover $\widetilde X$ when $n \ge 2$.

## Proof

For commutativity, represent two classes by maps $f, g : (S^n, *) \to (X, x_0)$, equivalently by maps out of the cube $(I^n, \partial I^n)$. Define the sum by shrinking each cube into a sub-cube, $f$ into the front and $g$ into the back, and consider the homotopy that interchanges the two sub-cubes by a rotation of the coordinate direction. Since $n \ge 2$ there is a spare coordinate in which to perform the rotation, and the rotation is a homotopy of maps of cubes fixed on the boundary. This homotopy runs from $f + g$ to $g + f$, so the group is abelian; for $n = 1$ there is no spare coordinate and the interchange fails, which is exactly why $\pi_1$ need not be abelian.

For the covering statement, the covering $p : \widetilde X \to X$ has the homotopy lifting property for cubes of all dimensions, so $p_*$ is an isomorphism on $\pi_n$ for $n \ge 2$: surjectivity by lifting a map of $S^n$ using simple connectedness of $S^n$ for $n \ge 2$, and injectivity because a null-homotopy of the projection lifts to a null-homotopy of the map.

## Worked example

Compute $\pi_2(S^1 \vee S^1)$.

**Step 1.** $\pi_2$ of a graph is trivial: the universal cover is a tree, which is contractible, and $\pi_2$ of a contractible space vanishes.

**Step 2.** $S^1 \vee S^1$ has the infinite $4$-valent tree as universal cover.

**Step 3.** By the covering theorem, $\pi_2(S^1 \vee S^1) \cong \pi_2(\text{tree}) = 0$.

**Answer.** $\pi_2(S^1 \vee S^1) = 0$, while $\pi_1$ is free of rank two, so the space has homology only in dimensions $0$ and $1$.

**Check.** The universal coefficient sequence and $H_2 = 0$ for a graph agree with $\pi_2 = 0$ by Hurewicz in degree $2$.

### Counterexample

Abelian-ness fails at $n = 1$ and cannot be repaired by a clever choice of representatives. In $S^1 \vee S^1$, the loops $a$ and $b$ satisfy $ab \neq ba$, and this is detected by the fact that the only homotopies available are planar, so the two orderings cannot be swapped without tearing the base point away from the wedge.
