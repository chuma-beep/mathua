# Chain homotopies

A chain homotopy witnesses that two chain maps induce the same map on homology. It is the chain-level version of a homotopy.

## Definition

A homotopy \(s\) satisfies \(f-g=\partial s+s\partial\), so the two maps agree after passing to homology.

## Boundary

The boundary operator squares to zero, which is what makes homology well defined.

## Components

A homotopy on a complex of length n has one component per degree.

To check your understanding, write the relation, apply twice and index the degrees.

Chain homotopy is the correct notion of sameness for chain maps.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Homotopic maps induce the same map on homology)

Let $f, g : C_\bullet \to D_\bullet$ be chain maps. A chain homotopy $h : C_n \to D_{n+1}$ satisfies $f_n - g_n = \partial^D_{n+1}h_n + h_{n-1}\partial^C_n$. If such an $h$ exists, then $f$ and $g$ induce the same map $H_n(C) \to H_n(D)$.

## Proof

Take a cycle $z \in C_n$, so $\partial z = 0$. Then $f(z) - g(z) = \partial h(z) + h(\partial z) = \partial h(z)$, which is a boundary in $D_n$. Two cycles differing by a boundary represent the same homology class, so the induced maps agree on the class of $z$. Since classes are represented by cycles, the maps agree on all of $H_n$.

## Worked example

Show the identity and a projection are homotopic on a contractible complex.

**Step 1.** Let $C_1 = \langle e\rangle$ with $\partial e = v - u$ in degree $0$, and $C_0 = \langle u, v\rangle$.

**Step 2.** The projection sending $v$ to $u$ and the identity differ on $v - u$, a boundary.

**Step 3.** A homotopy $h_0 : C_0 \to C_1$ with $h(u) = 0$ and $h(v) = e$ gives $f - g = \partial h$ on $v$.

**Answer.** The maps are homotopic and induce the same map on homology, both being the identity on $H_0 \cong \mathbb{Z}$.

**Check.** $H_0$ has rank $1$ and both maps act as the identity there, and $H_1 = 0$, consistent with the homotopy.

### Counterexample

Chain homotopy is stronger than equal induced maps, so the converse fails. On a complex with $H_n = 0$ all maps induce zero on homology, but not every pair of chain maps is homotopic: the degree maps on a circle scaled by $2$ and by $3$ induce multiplication by $2$ and $3$ on $H_1$, which differ; two maps that both killed $H_1$ would still fail to be homotopic if their difference were not a boundary at the chain level. Equal homology action does not produce a homotopy.
