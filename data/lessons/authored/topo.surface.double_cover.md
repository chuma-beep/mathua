# Orientation double covers

Every surface has an orientable double cover. The cover is connected exactly when the surface is nonorientable, and its Euler characteristic is twice the original.

## Euler characteristic

An \(n\)-sheeted covering multiplies the Euler characteristic by \(n\). The orientation double cover is two-sheeted, so \(\chi = 2\chi(M)\) in every case.

## Genus of the cover

The orientation double cover of the nonorientable surface with crosscap number \(k\) is orientable of genus \(k - 1\). The projective plane is covered by the sphere, and the Klein bottle by the torus.

## Disconnected case

When the surface is already orientable, the double cover splits into two copies. The cover is connected precisely for nonorientable surfaces.

To check your understanding, double the characteristic, subtract one from the crosscap number and count the components.

The double cover turns a crosscap into a handle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Every surface $M$ has an orientable double cover $p \colon \widehat{M} \to M$. The cover is connected exactly when $M$ is nonorientable, and
\[
\chi(\widehat{M}) = 2\,\chi(M).
\]

## Proof

Define $\widehat{M}$ as the set of pairs $(x, o)$ with $x \in M$ and $o$ an orientation of the tangent plane at $x$, topologised so that $p$ is a two-sheeted covering. Local triviality comes from a chart, which carries one chosen orientation to a consistent family nearby. A section of $p$ is a continuous choice of orientation, so $p$ has a section exactly when $M$ is orientable; a two-sheeted cover has a section exactly when it is trivial, that is, when $\widehat{M}$ has two components. Hence $\widehat{M}$ is connected precisely for nonorientable $M$.

For Euler characteristic, a $d$-sheeted covering multiplies the Euler characteristic by $d$: lift a cell decomposition, and each cell of $M$ lifts to exactly $d$ cells of the cover with the same dimension, so the alternating sum scales by $d$. With $d = 2$ the formula follows.

## Worked example

The double cover of $\mathbb{RP}^2$.

**Step 1.** Points of $\mathbb{RP}^2$ are antipodal pairs $\{v, -v\}$ on $S^2$.

**Step 2.** The map $S^2 \to \mathbb{RP}^2$ sending $v$ to $\{v,-v\}$ is two-to-one and a local homeomorphism.

**Step 3.** $\chi(\mathbb{RP}^2) = 1$, so the cover has $\chi = 2$, matching $\chi(S^2) = 2$.

**Answer.** The orientable double cover of the projective plane is the sphere, connected because $\mathbb{RP}^2$ is nonorientable.

**Check.** The deck transformation is the antipodal map, which is orientation reversing on $S^2$, exactly the behaviour that makes the quotient nonorientable.

### Counterexample

For an orientable surface the double cover is disconnected: $\widehat{M} \cong M \times \{\pm 1\}$ has two components each homeomorphic to $M$. The torus therefore has $\chi(\widehat{\mathbb{T}^2}) = 0 = 2 \cdot 0$, but the cover is not a connected 2-sheeted cover. Connectivity of the double cover is a test for nonorientability, not a universal property.
