# Classification of surfaces

## Orientable Surfaces

A closed orientable surface is determined up to homeomorphism by its genus. The sphere has genus zero, the torus has genus one, and the connected sum of g tori has genus g. The Euler characteristic is 2 minus 2g.

The genus counts handles. Adding a handle lowers the Euler characteristic by two. The sphere has characteristic two, the torus zero, and the genus-two surface minus two. This arithmetic is the quickest way to identify a surface from a triangulation.

Orientability is automatic for these surfaces. Every closed orientable surface embeds in three-dimensional space, and the inside and outside can be distinguished globally. That is why the genus alone is a complete invariant.

## Nonorientable Surfaces

A closed nonorientable surface is determined by its nonorientable genus, the number of crosscaps. The projective plane has one crosscap, the Klein bottle has two, and the connected sum of k projective planes has k. The Euler characteristic is 2 minus k.

The Möbius band is the basic nonorientable surface with boundary. Gluing a disk to its boundary gives the projective plane. Gluing two Möbius bands along their boundaries gives the Klein bottle.

Nonorientable surfaces cannot be embedded in three-dimensional space without self-intersection. They can be immersed, and the standard pictures of the projective plane and the Klein bottle show the necessary crossings.

## The Classification Theorem

Every closed connected surface is homeomorphic either to a sphere with g handles or to a sphere with k crosscaps. The two families are disjoint because orientability is a homeomorphism invariant. This is the classification theorem for surfaces.

The theorem is proved by cutting the surface into polygons and simplifying the polygon word. The normal form of the word contains either commutators, which give handles, or squares, which give crosscaps.

The theorem is a model for classification results in higher dimensions. It is also a warning: in dimension four and above no such simple classification exists, because finitely presented groups can be realised as fundamental groups of closed four-manifolds.

## Theorem

**Theorem (classification of surfaces).** Every compact connected surface is homeomorphic to exactly one of: the sphere $S^2$; the connected sum of $g$ tori, $g \geq 1$; or the connected sum of $k$ projective planes, $k \geq 1$, with a finite number of open discs removed, or with non-empty boundary.

## Proof

Begin with a triangulation, which exists for every compact surface. Perform the following reductions, each preserving the homeomorphism type and each decreasing a well-founded complexity measure.

First, if two triangles share two edges, their union is a disc with boundary a $3$-cycle, and the triangulation can be simplified. Second, if a vertex link is a $3$-cycle, remove the star of that vertex. After these, every vertex link has length at least $4$ and every edge neighbourhood is a disc or a Möbius band.

Third, apply the handle and crosscap moves: a pair of disjoint triangles sharing no edge can be replaced by a handle, and a Möbius band whose boundary circle bounds a disc can be replaced by a crosscap. Each move reduces the number of triangles or the genus count by one. Iterating, the surface reduces either to the sphere with handles or to the sphere with crosscaps, plus possibly boundary components, and two surfaces with different $(g, \text{orientability})$ counts are distinguished by their Euler characteristic and orientability, which are invariant under homeomorphism. Detailed combinatorial bookkeeping is in the standard proofs of Radó and of Thomassen for the smooth case.

## Worked example

Classify the connected sum $T^2 \# \mathbb{RP}^2$.

**Step 1.** $\chi(T^2 \# \mathbb{RP}^2) = \chi(T^2) + \chi(\mathbb{RP}^2) - 2 = 0 + 1 - 2 = -1$.

**Step 2.** The sum is non-orientable, because $\mathbb{RP}^2$ is, so by the theorem it is a sphere with $k$ crosscaps where $2 - k = -1$, giving $k = 3$.

**Step 3.** Identify: the connected sum of a torus and a projective plane is homeomorphic to three crosscaps, the standard identity $T^2 \# \mathbb{RP}^2 \cong 3\mathbb{RP}^2$.

**Answer.** The surface is the non-orientable surface of Euler characteristic $-1$, namely $3\mathbb{RP}^2$.

**Check.** Both descriptions have the same $\chi$ and both are non-orientable, so uniqueness in the classification forces the identity.

### Counterexample

Compactness and connectedness are both needed for the clean list. The open Möbius band is a non-compact connected surface, and the long line is a connected $1$-manifold that is not a graph of the usual kind; neither fits the finite list, and the long line shows that even in dimension one the classification of connected manifolds needs second countability, not just paracompactness, to avoid order-theoretic monsters.
