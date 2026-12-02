# Permutation characters

A permutation character records the fixed points of each group element. Its inner product with the trivial character counts orbits.

## Definition

The character of a permutation representation evaluated at an element is the number of points that element fixes.

## Orbits

The multiplicity of the trivial character equals the number of orbits of the action.

## Cycles

A \(k\)-cycle acting on \(n\) points fixes exactly \(n-k\) of them.

To check your understanding, evaluate on elements, take the inner product and count moved points.

Permutation characters connect actions to representation theory.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Permutation characters are characters of a representation)

If $G$ acts on a finite set $X$, the function $\chi(g) = |\{x \in X : gx = x\}|$ is the character of the permutation representation on the vector space with basis $X$, and $\langle \chi, 1\rangle$ equals the number of orbits.

## Proof

The representation sends $g$ to the permutation matrix of its action on the basis. The trace of a permutation matrix is the number of fixed basis vectors, so $\chi(g)$ is the fixed-point count. For the inner product, $\langle \chi, 1\rangle = \frac{1}{|G|}\sum_g\chi(g)$, which is Burnside's lemma's average and therefore counts the orbits.

## Worked example

Compute the permutation character of $S_4$ acting on the six edges of the complete graph $K_4$.

**Step 1.** Cycle types in $S_4$ and fixed edges: identity fixes $6$, a transposition fixes $2$ (the edge between swapped points plus the opposite edge), a double transposition fixes $2$, a 3-cycle fixes $0$, a 4-cycle fixes $0$.

**Step 2.** The character values are $6, 2, 2, 0, 0$ on classes of sizes $1, 6, 3, 8, 6$.

**Step 3.** The average is $(6 + 12 + 6)/24 = 1$.

**Answer.** The action is transitive, and the inner product with the trivial character is $1$.

**Check.** The graph $K_4$ is edge-transitive, so one orbit is the expected answer, and the computation confirms it.

### Counterexample

A permutation character need not be irreducible, and decomposing it requires the character inner product rather than the fixed-point count alone. For the action of $S_3$ on three points, $\chi = (3,1,0)$ on classes $(1),(2),(3)$, and $\langle\chi,\chi\rangle = (9 + 3 + 0)/6 = 2$, so $\chi$ splits as the trivial character plus a 2-dimensional irreducible. Reading $\chi$ as a single irreducible would be wrong, and the inner product is what detects the split.
