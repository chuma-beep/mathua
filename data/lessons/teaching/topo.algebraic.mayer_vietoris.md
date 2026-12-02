# The Mayer-Vietoris sequence

## The Exact Sequence

Mayer-Vietoris relates the homology of a union to the homology of its pieces and their intersection. For open sets A and B covering X, there is a long exact sequence involving the homology of A, B and their intersection.

The sequence is natural and works for any homology theory satisfying the Eilenberg-Steenrod axioms. It is the main computational tool for splitting a space into simpler pieces, and it is often faster than a direct cellular calculation.

The hypothesis that the interiors cover X is essential. For closed sets the sequence can fail unless the pair is excisive. In practice one chooses open covers or good pairs to satisfy the hypothesis.

## Connecting Homomorphisms

The connecting homomorphism lowers degree by one. It measures the failure of a cycle in the intersection to be a boundary in either piece. Its image and kernel are exactly the terms that correct the naive direct sum.

The map is defined by a diagram chase. A cycle in the intersection is a cycle in both A and B; if it is a boundary in X, the chain witnessing the boundary splits into two parts, and the difference is a cycle in the intersection of one degree lower.

Naturality of the connecting map is what makes Mayer-Vietoris compatible with maps of pairs. It also makes the sequence computable: one can chase explicit cycles through the diagram for small examples.

## Computing Homology

The torus can be decomposed into two overlapping cylinders whose intersection is two disjoint annuli. Mayer-Vietoris then reproduces the homology of the torus without triangulating it, and the same method handles surfaces of higher genus.

The sequence also computes the homology of suspensions and of wedges. For a wedge of two spaces with a common point, the reduced homology is the direct sum of the reduced homology of the pieces, and Mayer-Vietoris recovers that statement.

In cohomology the sequence runs in the opposite direction, and the connecting map raises degree. The two versions are equivalent under universal coefficients when the coefficient ring is a field, but they differ integrally in the presence of torsion.

## Theorem

**Theorem (Mayer-Vietoris).** Let \(X = A \cup B\) where \(A\) and \(B\) are open (or more generally have interiors covering \(X\)). Then there is a long exact sequence
\[
\cdots \to H_n(A \cap B) \to H_n(A) \oplus H_n(B) \to H_n(X) \to H_{n-1}(A \cap B) \to \cdots
\]
ending in \(H_0(A) \oplus H_0(B) \to H_0(X) \to 0\).

## Proof

Consider the short exact sequence of chain complexes
\[
0 \to C_\bullet(A \cap B) \to C_\bullet(A) \oplus C_\bullet(B) \to C_\bullet(A) + C_\bullet(B) \to 0,
\]
where the first map is \(c \mapsto (c, -c)\) and the second is \((a,b) \mapsto a + b\). Exactness is checked simplex by simplex: a chain of \(A\) plus a chain of \(B\) that cancel can be split into the two pieces, whose difference lies in \(A \cap B\). The small-simplices argument shows that the inclusion \(C_\bullet(A) + C_\bullet(B) \hookrightarrow C_\bullet(X)\) is a chain homotopy equivalence, because every singular simplex in \(X\) can be subdivided into simplices each lying wholly in \(A\) or wholly in \(B\) (Lebesgue number for the cover \(\{A,B\}\)). The long exact sequence of a short exact sequence of chain complexes (the zig-zag lemma) then yields the displayed sequence, with the connecting map produced by the snake construction.

## Worked example

Take \(X = S^1\), \(A = S^1 \setminus \{N\}\), \(B = S^1 \setminus \{S\}\), so \(A \cap B\) is the disjoint union of two open arcs, homotopy equivalent to two points. Write the tail of the sequence:
\[
0 \to H_1(S^1) \to H_0(A\cap B) \to H_0(A) \oplus H_0(B) \to H_0(S^1) \to 0.
\]
Numerically, with \(H_0(A \cap B) \cong \mathbb{Z}^2\), \(H_0(A) \oplus H_0(B) \cong \mathbb{Z}^2\), \(H_0(S^1) \cong \mathbb{Z}\), the middle map sends \((1,0) \mapsto (1,-1)\) and \((0,1) \mapsto (-1,1)\) in the basis where each arc contributes its two endpoints. Its matrix has rank \(1\), so its kernel is \(\mathbb{Z}\).

**Answer.** \(H_1(S^1) \cong \ker \cong \mathbb{Z}\), and \(H_0(S^1) \cong \mathbb{Z}\) with the cokernel of rank-one image contributing the expected single component.

**Check.** The rank-nullity count: \(2 = \dim\ker + \mathrm{rank}\), and \(\mathrm{rank} = 1\), giving \(\dim \ker = 1\); the Euler characteristic of the sequence then matches \(\chi(S^1) = 0\).

### Counterexample

The interiors hypothesis cannot be dropped. Let \(A\) be the closed upper semicircle of \(S^1\) including both endpoints and \(B\) the closed lower semicircle, so \(A \cup B = S^1\) and \(A \cap B = \{N, S\}\). The sequence would force \(H_1(S^1)\) to be the kernel of \(\mathbb{Z}^2 \to \mathbb{Z}^2\), which is again \(\mathbb{Z}\), and to also be the cokernel side computed from \(H_1(A) = H_1(B) = 0\); unwinding it, the sequence asserts \(H_1(S^1) \cong \ker(H_0(A\cap B) \to H_0(A)\oplus H_0(B))\), but with closed arcs the inclusion of the intersection into each arc is not the map the proof needs, and the exactness fails at the \(H_0\) step. The counterexample shows why the proof's subdivision argument requires an open cover: with a closed cover a simplex can cross the seam without lying in either piece.
