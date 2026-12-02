# Rotation systems

A rotation system records the cyclic order of edges around each vertex, and that order determines the faces of an embedding.

## Darts

Each edge has two darts, one in each direction. A graph with \(m\) edges has \(2m\) darts, and a rotation system orders the darts out of each vertex cyclically.

## Faces from the rotation

Following the rule that the next dart is the successor of the reverse dart traces the faces. For a connected planar embedding, Euler's formula gives \(f=m-n+2\) faces.

## Genus

The rotation system determines the embedding surface through \(n-m+f=2-2g\) for an orientable surface of genus \(g\). A planar rotation system has genus zero, and every other rotation system reveals a handle.

To check your understanding, double the edge count, follow the successor rule and count vertices, edges and faces.

A cyclic order at each vertex is enough to reconstruct the faces and the surface.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (rotation systems encode embeddings)

A rotation system assigns to each vertex a cyclic order of its incident edges. It determines a cellular embedding in an orientable surface, whose faces are the orbits of the permutation $\sigma\circ\alpha$ (rotation followed by edge reversal), and the genus follows from Euler: $n-m+f=2-2g$.

## Proof

Walking around a face means entering a vertex along an edge, then leaving along the next edge in the cyclic order, that is applying the rotation to the reverse of the arriving edge; iterating this permutation traverses exactly one face, and the orbits partition the directed edges into faces. The surface is determined by its Euler characteristic, and orientability comes from the cyclic orders being consistently oriented.

## Worked example

**Step 1.** For the tetrahedron with vertices $1,2,3,4$, give each vertex the cyclic order of its three neighbours inherited from the embedding.
**Step 2.** The permutation has four face orbits, each a triangle.
**Step 3.** Then $n-m+f=4-6+4=2$, so $g=0$.

**Answer.** Four triangular faces and genus 0, the tetrahedron.

**Check.** Reversing one cyclic order turns the surface non-orientable while keeping $n-m+f$ the same, which shows that the face count alone does not fix orientability.

### Common mistake

forgetting the edge reversal in the face permutation, which makes each orbit a single vertex rather than a face.
