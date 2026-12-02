# Cohomology

Homology builds groups from chains, and cohomology assigns numbers to those chains. With field coefficients the two theories agree; with integer coefficients the universal coefficient theorem adds an \(\operatorname{Ext}\) term, so cohomology can detect torsion in a degree where a naive count of holes does not. It also carries a product, and it turns a geometric question into a linear one: solve \(\delta \varphi = 0\) modulo \(\delta \psi\).

## Cochains, cocycles and cohomology

Let \(C_\bullet\) be a chain complex with boundary maps \(\partial_k \colon C_k \to C_{k-1}\) and \(\partial_{k-1}\partial_k = 0\). Fix a coefficient group \(G\), for example \(\mathbb{Z}\) or \(\mathbb{Z}/2\). The **cochain group** is
\[
C^k = \operatorname{Hom}(C_k, G),
\]
and the **coboundary** \(\delta^{k} \colon C^k \to C^{k+1}\) is defined by precomposition with \(\partial_{k+1}\):
\[
(\delta\varphi)(c) = \varphi(\partial c) \qquad \text{for } c \in C_{k+1}.
\]
Because \(\partial^2 = 0\), also \(\delta^2 = 0\), so the groups form a cochain complex
\[
\cdots \to C^{k-1} \xrightarrow{\delta} C^k \xrightarrow{\delta} C^{k+1} \to \cdots
\]
A **cocycle** is an element of \(Z^k = \ker \delta^k\), a **coboundary** is an element of \(B^k = \operatorname{im} \delta^{k-1}\), and the **cohomology** is
\[
H^k(X; G) = Z^k / B^k.
\]
An element of \(H^k\) is therefore an equivalence class of functions on \(k\)-chains, not a hole. A hole is detected by evaluating a cocycle on a cycle.

**Example.** Take the simplicial circle with vertices \(0,1,2\) and edges \(e_{01}, e_{12}, e_{20}\), and no 2-simplices, with \(G = \mathbb{Z}\). A 0-cochain is a function \(f\) on vertices; its coboundary on an edge is \(\delta f(e_{ij}) = f(j) - f(i)\). The cocycle condition forces \(f(0)=f(1)=f(2)\), so \(H^0 \cong \mathbb{Z}\): one integer per connected component.

There are no 2-simplices, so every 1-cochain \(\alpha = (a_{01}, a_{12}, a_{20})\) is a cocycle and \(Z^1 \cong \mathbb{Z}^3\). The coboundaries are the triples
\[
(f(1)-f(0),\; f(2)-f(1),\; f(0)-f(2)),
\]
whose entries sum to zero, so \(B^1\) is a rank-2 subgroup of the form \((p, q, -p-q)\). Hence
\[
H^1(S^1; \mathbb{Z}) \cong \mathbb{Z}^3 / \mathbb{Z}^2 \cong \mathbb{Z}.
\]
The surviving integer is the winding number: the class of a 1-cochain is the number of times it counts a traversal of the circle. The cup product turns the direct sum \(H^*(X;G)\) into a graded ring, which is where the extra structure lives; the calculation below uses it on the torus.

De Rham cohomology is the same pattern with differential forms: \(d^2 = 0\), closed forms are cocycles, exact forms are coboundaries, and \(H^k_{dR}(M)\) is closed modulo exact.

## Poincare duality and torsion

**Theorem (Poincare duality).** Let \(M\) be a closed, orientable topological \(n\)-manifold, so \(M\) is compact and has empty boundary. For every coefficient group \(G\),
\[
H^k(M; G) \cong H_{n-k}(M; G).
\]
Every hypothesis carries weight. Drop **closed**: for the open interval \(M = (0,1)\) and \(G=\mathbb{Z}\), \(H^0 = \mathbb{Z}\) and \(H^1 = 0\), while \(H_1 = 0\), so \(H^0 \cong H_1\) fails. Drop **orientable**, and the integral statement fails on the real projective plane. For a compact manifold with boundary the correct statement is relative:
\[
H^k(M, \partial M; G) \cong H_{n-k}(M; G).
\]

**Proof sketch (cellular duality).** For a finite CW complex the cellular cochain complex is the dual of the cellular chain complex, so a cohomology class is a linear functional on chains. Cap product with the fundamental class \([M] \in H_n(M;G)\) produces a map \(H^k(M;G) \to H_{n-k}(M;G)\), and on a cell structure it pairs each \(k\)-cochain with the complementary \((n-k)\)-cells. Over a field the two complexes are exact duals and this pairing is perfect, which gives the isomorphism; over \(\mathbb{Z}\) the same argument runs after accounting for torsion with the universal coefficient theorem. The sketch is not a proof of the topological invariance: that needs the cap product to be natural and \([M]\) to be well defined, which is where closedness and orientability enter.

**Example (the projective plane).** The cellular chain complex of \(\mathbb{RP}^2\) is
\[
0 \to \mathbb{Z} \xrightarrow{\times 2} \mathbb{Z} \xrightarrow{0} \mathbb{Z} \to 0,
\]
so with \(\mathbb{Z}\) coefficients
\[
H_0 = \mathbb{Z}, \qquad H_1 = \mathbb{Z}/2, \qquad H_2 = 0.
\]
The universal coefficient theorem
\[
H^k(X; \mathbb{Z}) \cong \operatorname{Hom}(H_k(X;\mathbb{Z}), \mathbb{Z}) \oplus \operatorname{Ext}(H_{k-1}(X;\mathbb{Z}), \mathbb{Z})
\]
gives \(H^0 = \mathbb{Z}\), \(H^1 = 0\) and \(H^2 = \operatorname{Ext}(\mathbb{Z}/2, \mathbb{Z}) \cong \mathbb{Z}/2\). Poincare duality with \(\mathbb{Z}\) fails: \(H^2 \cong \mathbb{Z}/2\) but \(H_0 \cong \mathbb{Z}\). With coefficients in the field \(\mathbb{Z}/2\) the torsion disappears, all three groups become \(\mathbb{Z}/2\), and duality holds. This is the sense in which a hole count misses information: torsion is invisible over a field, and cohomology records it in a different degree from homology.

## Computing from a cell structure

For a CW complex \(X\), cellular cohomology uses only the cells. Let \(C_k^{cell}(X)\) be the free abelian group on the \(k\)-cells, with differential \(d_k\) recording the degree of each attaching map. Then \(C^k = \operatorname{Hom}(C_k, G)\) and
\[
H^k(X;G) = \ker(\delta^k) / \operatorname{im}(\delta^{k-1}), \qquad \delta^k = \operatorname{Hom}(d_{k+1}, G).
\]

**Example (spheres).** The sphere \(S^n\) has one 0-cell and one \(n\)-cell, and every differential is zero because there are no intermediate cells. Hence \(H^0(S^n;\mathbb{Z}) \cong \mathbb{Z}\), \(H^n(S^n;\mathbb{Z}) \cong \mathbb{Z}\) for \(n \ge 1\), and all other groups vanish. The two classes pair: the cocycle that evaluates to 1 on the fundamental \(n\)-cycle is the generator of \(H^n\).

**Example (projective plane from cells).** With cells \(e^0, e^1, e^2\), the attaching map of \(e^2\) to \(e^1\) has degree 2, so \(d_1 = 0\) and \(d_2 = \times 2\). Dualising gives \(\delta^0 = 0\) and \(\delta^1 = \times 2\):
\[
0 \to \mathbb{Z} \xrightarrow{0} \mathbb{Z} \xrightarrow{\times 2} \mathbb{Z} \to 0.
\]
Then \(H^0 = \mathbb{Z}\), \(H^1 = \ker(\times 2) = 0\) and \(H^2 = \mathbb{Z}/2\mathbb{Z}\), which is the computation the duality section predicted. The single 2-cell supplies the \(\mathbb{Z}/2\), and the degree-2 attachment is exactly what makes the group finite.

**Example (torus).** One vertex, two 1-cells \(a, b\), one 2-cell attached along the commutator \(aba^{-1}b^{-1}\). In the cellular chain complex the commutator becomes zero after abelianising, so all differentials vanish and
\[
H^0 \cong \mathbb{Z}, \qquad H^1 \cong \mathbb{Z}^2, \qquad H^2 \cong \mathbb{Z}.
\]
The cup product \(a \smile b\) generates \(H^2\), so the ring is \(\mathbb{Z}[a,b]/(a^2, b^2)\) in the graded sense: exterior on two degree-one generators. The cell complex alone gives the groups, and the product needs the cup construction on cochains.

### Counterexample

Cohomology is not a relabelling of homology: passing to duals destroys torsion, so \(H^1\) can vanish while \(H_1\) does not. Take \(X = \mathbb{RP}^2\), whose integral homology is
\[
H_0 \cong \mathbb{Z}, \qquad H_1 \cong \mathbb{Z}/2, \qquad H_2 \cong 0.
\]
The universal coefficient theorem gives
\[
H^1(\mathbb{RP}^2;\mathbb{Z}) \cong \operatorname{Hom}(H_1, \mathbb{Z}) \oplus \operatorname{Ext}(H_0, \mathbb{Z}) \cong \operatorname{Hom}(\mathbb{Z}/2,\mathbb{Z}) \oplus 0 = 0,
\]
since every homomorphism out of a finite group into \(\mathbb{Z}\) is zero.

**Check.** For a free group the two agree: on the torus \(H_1 \cong \mathbb{Z}^2\) and \(H^1 \cong \mathbb{Z}^2\). The discrepancy appears exactly where torsion does, and it is why the cup product and the Ext term are not optional decorations.
