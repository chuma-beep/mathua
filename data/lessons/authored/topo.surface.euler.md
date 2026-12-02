# Surface Euler characteristic

Every closed surface has an Euler characteristic fixed by its classification. For orientable surfaces it is \(2 - 2g\), and for nonorientable surfaces it is \(2 - k\).

## Orientable surfaces

A closed orientable surface of genus \(g\) has \(\chi = 2 - 2g\). The sphere gives two, the torus zero and the double torus minus two.

## Nonorientable surfaces

A closed nonorientable surface with crosscap number \(k\) has \(\chi = 2 - k\). The projective plane gives one and the Klein bottle zero.

## Boundary

Each boundary circle lowers the Euler characteristic by one. A disc has \(\chi = 1\), an annulus zero and a pair of pants minus one.

To check your understanding, apply two minus twice the genus, apply two minus the crosscap number and subtract one per boundary circle.

The Euler characteristic is the single number that separates the surfaces.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For a finite cell decomposition of a compact surface, the alternating sum
\[
\chi = V - E + F
\]
depends only on the surface, not on the decomposition. For a closed orientable surface of genus $g$, $\chi = 2 - 2g$; for a closed nonorientable surface with crosscap number $k$, $\chi = 2 - k$.

## Proof

The alternating sum of cell counts equals the alternating sum of Betti numbers, $\chi = \beta_0 - \beta_1 + \beta_2$, by the Euler–Poincaré formula for a finite CW complex: the chain complex computing homology has ranks $C_0 = V$, $C_1 = E$, $C_2 = F$, and the alternating sum of the ranks of a chain complex equals the alternating sum of the ranks of its homology. Betti numbers are homeomorphism invariants, so $\chi$ is one.

For a triangulated closed surface, every edge lies in exactly two faces, so $3F = 2E$. Combining this with the classification gives the stated formulas; equivalently, cap boundary circles and apply the relation $2 - 2g - b$.

## Worked example

Take the 7-vertex triangulation of the torus.

**Step 1.** Count vertices: $V = 7$.

**Step 2.** Count edges: each vertex has degree 6, so $2E = 42$ and $E = 21$.

**Step 3.** Count faces: $3F = 2E = 42$, so $F = 14$.

**Answer.** $\chi = 7 - 21 + 14 = 0$, and $2 - 2g = 0$ gives $g = 1$, confirming the torus.

**Check.** The tetrahedron boundary has $V = 4$, $E = 6$, $F = 4$, giving $2$, the sphere.

### Counterexample

The individual counts are not invariants: the sphere can be triangulated with the tetrahedron ($4 - 6 + 4$) or with an octahedron ($6 - 12 + 8$), and both give $2$. The formula also fails for a decomposition containing a face that is not a disc: write the annulus as one vertex, one edge and one face, where the face is a cylinder; then $1 - 1 + 1 = 1$, but the annulus has $\chi = 0$. The Euler–Poincaré formula requires genuine cells.
