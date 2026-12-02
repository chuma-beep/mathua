# Surface triangulations

A triangulation of a surface counts vertices, edges and faces. The Euler characteristic constrains the counts, and the edge-face incidence gives a second linear relation.

## Euler characteristic

For a triangulated surface, \(\chi = V - E + F\). The count is independent of the triangulation, which is what makes it an invariant.

## Counting edges

Every face has three edges and every edge borders two faces, so \(3F = 2E\). Combined with the Euler characteristic, a closed triangulated surface satisfies \(E = 3(V - \chi)\).

## Counting faces

The same relations give \(F = 2(V - \chi)\) for a closed triangulated surface. A triangulated torus with seven vertices has fourteen faces.

To check your understanding, add vertices and faces, use three faces per edge count and double the vertex surplus.

Triangulations turn the Euler characteristic into bookkeeping.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Radó).** Every second-countable surface admits a triangulation: there is a simplicial complex $K$ and a homeomorphism $|K| \to M$. For a closed triangulated surface, the counts satisfy
\[
3F = 2E, \qquad \chi = V - E + F.
\]

## Proof

Second countability gives a countable locally finite cover by closed discs contained in coordinate charts. Refine the cover and shrink the discs so that any intersection of three discs is either empty or a disc, using the local structure of the plane. Each disc is triangulated as a polygon; whenever two discs meet, identify the polygonal subdivisions along their common region by a homeomorphism that is piecewise linear on the triangulations, which is possible because both are discs and the intersection is a disc or an interval. The result is a locally finite simplicial complex; local finiteness plus second countability makes it a countable complex, and the identification gives a homeomorphism to $M$.

For a closed surface, each edge lies in exactly two triangles, so counting edge–face incidences gives $3F = 2E$.

## Worked example

Triangulate the torus with seven vertices.

**Step 1.** The Császár polyhedron has $V = 7$ vertices and every pair of vertices joined by an edge, so $E = \binom{7}{2} = 21$.

**Step 2.** Every edge is in two faces: $3F = 2 \cdot 21 = 42$, so $F = 14$.

**Step 3.** $\chi = 7 - 21 + 14 = 0$.

**Answer.** A 7-vertex triangulation of the torus exists, and it realises the minimal vertex count.

**Check.** The sphere needs four vertices (the tetrahedron), the projective plane six, and the torus seven; these minima are classical and each satisfies $\chi = V - E + F$.

### Counterexample

The long line is a 1-manifold that is not second countable, and it admits no simplicial structure with countably many simplices: every point would need to lie in a simplex, forcing a countable dense set and hence second countability. Radó's theorem genuinely requires second countability, so a "surface" built on the long line or on the Prüfer manifold is not triangulable.
