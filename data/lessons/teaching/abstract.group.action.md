# Group Actions

**Group action:** $G$ acts on $X$ when each $g$ permutes $X$ compatibly: $e$ fixes everything and $(gh)x = g(hx)$. The orbit of $x$ is everything reachable from $x$; the stabilizer is what fixes $x$.

## Worked: orbits partition {1, 2, 3} under S_3

Act by permuting positions:
1. From 1, some permutation sends $1 \to 2$ and another sends $1 \to 3$: the orbit of 1 is all of $\{1, 2, 3\}$.
2. One orbit covers everything, so the action is transitive, a single orbit.
3. The stabilizer of 3 is the permutations fixing 3: $\{e, (1\,2)\}$, of order 2.

So orbit-stabilizer checks out: $3 \cdot 2 = 6 = |S_3|$.

## Worked: |D_4| from orbit-stabilizer

$D_4$ acts on the 4 square vertices in one orbit:
1. One orbit of size 4: the action is transitive.
2. The stabilizer of a vertex has order 2 (identity plus reflection across its diagonal).
3. So $|D_4| = 4 \cdot 2 = 8$, the group order falls out of the action.

So orbit-stabilizer turns geometry (one orbit, small stabilizer) into the group order.

## Orbit sizes vary

Fixed points are orbits of size 1; other orbits are larger. Orbit sizes always divide $|G|$, but different orbits of one action need not match, only the partition property is guaranteed.

## Theorem (Orbit–stabiliser)

Let $G$ act on a set $X$, fix $x \in X$, and let $Gx$ be its orbit and $G_x$ its stabiliser. Then there is a bijection $G/G_x \to Gx$ given by $gG_x \mapsto gx$, so $|Gx| = [G : G_x]$.

## Proof

The map is well defined: if $gG_x = hG_x$ then $h^{-1}g \in G_x$, so $h^{-1}gx = x$ and $gx = hx$. It is surjective by the definition of the orbit, and injective because $gx = hx$ gives $h^{-1}gx = x$, that is $h^{-1}g \in G_x$. Hence the orbit is in bijection with the set of cosets.

## Worked example

Count the rotations of a cube using the action on vertices.

**Step 1.** The rotation group acts transitively on the $8$ vertices.

**Step 2.** The stabiliser of a vertex is the group of rotations about the long diagonal, of order $3$.

**Step 3.** Orbit–stabiliser gives $|G| = 8 \cdot 3 = 24$.

**Answer.** The rotation group of the cube has order $24$, isomorphic to $S_4$.

**Check.** The same count from the $6$ faces with stabiliser of order $4$ gives $24$, and from the $12$ edges with stabiliser $2$ gives $24$, all consistent.

### Counterexample

The orbit-stabiliser formula counts the orbit, not the fixed points, and Burnside's lemma is where the distinction bites. For the action of $C_3$ on $\{1,2,3\}$ by cyclic rotation, the number of orbits is $1$, but the sum of orbit sizes is $3$. Using $[G:G_x]$ to count orbits would give $3$, the size of the set, rather than $1$, the number of orbits; the correct count averages the fixed-point numbers instead.
