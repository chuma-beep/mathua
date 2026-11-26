# Cofibrations

A subspace inclusion \(i : A \hookrightarrow X\) is well behaved for homotopy theory when every homotopy defined on \(A\) extends to \(X\). That extension property is the definition of a cofibration, and it is the condition that lets a pair \((X, A)\) be treated as a single object without losing track of the boundary.

## The homotopy extension property

Write \(I = [0, 1]\) and let \(i : A \to X\) be a map, usually an inclusion.

**Definition.** The map \(i\) has the **homotopy extension property** (HEP) when, for every space \(Y\), every homotopy
\[
h : A \times I \to Y
\]
and every map \(f : X \to Y\) with \(f(i(a)) = h(a, 0)\) for all \(a\), there is a homotopy
\[
H : X \times I \to Y
\]
such that \(H(x, 0) = f(x)\) for all \(x \in X\) and \(H(i(a), t) = h(a, t)\) for all \(a\) and \(t\).

In a commutative square, the data are
\[
\begin{array}{ccc}
A \times \{0\} & \xrightarrow{\ h\vert_{A\times\{0\}}\ } & Y \\
\downarrow & & \\
A \times I & \xrightarrow{\ h\ } & Y
\end{array}
\]
together with the map \(f : X \to Y\) on the bigger space, and the HEP asks for the diagonal \(H : X \times I \to Y\) that fills the square
\[
\begin{array}{ccc}
X \times \{0\} & \xrightarrow{\ f\ } & Y \\
\downarrow & & \\
X \times I & \xrightarrow{\ H\ } & Y
\end{array}
\]
and restricts to \(h\) on \(A \times I\).

**Definition.** A **cofibration** is a map with the homotopy extension property. The term **Hurewicz cofibration** is used when the distinction from a Serre fibration has to be made explicit.

The definition is asymmetric: it says that maps out of \(X\) can be extended backwards along the homotopy, not that maps into \(X\) lift. The dual notion, lifting homotopies against a map, defines a fibration.

**Proposition.** For an inclusion \(i : A \to X\), the HEP is equivalent to the existence of a retraction
\[
r : X \times I \to X \times \{0\} \cup A \times I
\]
that is the identity on the subspace \(X \times \{0\} \cup A \times I\).

*Proof.* Suppose such a retraction \(r\) is given. Given \(h\) and \(f\), define a map on \(X \times \{0\} \cup A \times I\) by \(f\) on \(X \times \{0\}\) and \(h\) on \(A \times I\); the two agree on \(A \times \{0\}\). Then \(H = (f \cup h) \circ r\) is a homotopy on \(X \times I\) extending both, so the HEP holds.

Conversely, if the HEP holds, apply it with \(Y = X \times \{0\} \cup A \times I\), with \(h\) the inclusion of \(A \times I\) and \(f\) the inclusion of \(X \times \{0\}\). The extension \(H : X \times I \to Y\) is a retraction of \(X \times I\) onto \(Y\), because it is the identity on \(Y\) and its values lie in \(Y\). Hence the two formulations agree. \(\square\)

The retraction form is the one used in practice: it replaces a statement about all spaces \(Y\) by a single map between two spaces built from \(X\) and \(A\).

## The mapping cylinder

The mapping cylinder turns an arbitrary map into a cofibration followed by a homotopy equivalence.

**Definition.** The **mapping cylinder** of \(i : A \to X\) is the quotient
\[
M_i = \bigl( (A \times I) \sqcup X \bigr) / \sim,
\qquad (a, 0) \sim i(a).
\]
The copy \(A \times \{1\}\) sits at one end and \(X\) sits at the other, joined along the graph of \(i\).

There are canonical maps
\[
A \longrightarrow M_i, \qquad a \longmapsto [(a, 1)],
\]
and
\[
q : M_i \longrightarrow X, \qquad [(a, t)] \longmapsto i(a), \quad [x] \longmapsto x.
\]

**Theorem.** The inclusion \(i : A \to X\) is a cofibration if and only if \(X\) is a deformation retract of its mapping cylinder \(M_i\).

*Proof.* If \(i\) is a cofibration, apply the HEP to the homotopy
\[
h : A \times I \to M_i, \qquad h(a, t) = [(a, t)],
\]
with initial map \(f : X \to M_i\) the inclusion of the \(X\) end. The extension \(H : X \times I \to M_i\) satisfies \(H(x, 0) = [x]\), and at \(t = 1\) it produces a map \(r : M_i \to X \subset M_i\) that is the identity on \(X\). The same homotopy, read backwards, deforms \(M_i\) onto \(X\): the formula \(H(x, t)\) gives the track from \([x]\) to \(r([x])\), and on the cylinder part \([(a, t)]\) the track is already the segment of \(A \times I\). Hence \(X\) is a deformation retract of \(M_i\).

Conversely, suppose \(r_t : M_i \to M_i\) is a deformation retraction onto \(X\), with \(r_0 = \mathrm{id}\) and \(r_1(M_i) \subset X\). Given \(h : A \times I \to Y\) and \(f : X \to Y\), define \(H(x, t) = f(r_1(r_t([x])))\). At \(t = 0\) this is \(f(x)\), and on \(A \times I\) the deformation follows the cylinder coordinate, so \(H(i(a), t) = h(a, t)\). Thus \(i\) has the HEP. \(\square\)

**Corollary.** Every map \(i : A \to X\) factors as
\[
A \longrightarrow M_i \xrightarrow{\ q\ } X,
\]
where the first map is a cofibration and \(q\) is a homotopy equivalence. This is the standard replacement of an arbitrary map by a cofibration.

The corollary explains why cofibrations are not a restrictive hypothesis: every map can be replaced by one, up to homotopy, and the replacement is canonical once the cylinder is chosen.

## Examples, pushouts and non-examples

**Example.** The pair \((D^n, S^{n-1})\) is the basic example. The retraction
\[
D^n \times I \longrightarrow D^n \times \{0\} \cup S^{n-1} \times I
\]
is radial projection from the point \((0, \ldots, 0, 2) \in \mathbb{R}^{n+1}\): every point of the cylinder is pushed along the ray from that point until it meets the boundary piece. The formula is continuous, fixes \(D^n \times \{0\}\) and fixes \(S^{n-1} \times I\), so the inclusion \(S^{n-1} \hookrightarrow D^n\) has the HEP.

**Example.** Every relative CW pair \((X, A)\) is a cofibration. A cell is attached along a map \(S^{n-1} \to A\), and the inclusion of the new subcomplex is a pushout of the cofibration \(S^{n-1} \hookrightarrow D^n\), so the property passes to the attachning map. Inducting over the cells gives the claim for the whole pair.

**Proposition.** Cofibrations are stable under pushout and under composition, and every homeomorphism is a cofibration.

*Proof.* For the pushout, suppose \(i : A \to X\) has the HEP and form the square
\[
\begin{array}{ccc}
A & \xrightarrow{\ i\ } & X \\
\downarrow & & \downarrow \\
B & \xrightarrow{\ j\ } & Y
\end{array}
\]
with \(Y = B \sqcup_A X\). A homotopy on \(B\) and a map on \(Y\) restrict to a homotopy on \(A\) and a map on \(X\); the HEP for \(i\) extends the latter to \(X \times I\), and the two extensions agree on \(A \times I\), so they glue to a map \(Y \times I \to Z\). Hence \(j\) has the HEP. Composition is immediate from the definition: an extension along the second inclusion followed by an extension along the first extends a homotopy twice. A homeomorphism is its own inverse and every homotopy extends by composing with the inverse. \(\square\)

**Counterexample.** The inclusion \(\{0\} \hookrightarrow \{0\} \cup \{1/n : n \ge 1\}\) is not a cofibration. Any neighbourhood of \(0\) in the subspace contains infinitely many of the points \(1/n\), and no neighbourhood of \(0\) retracts onto \(\{0\}\): a retraction would have to send each \(1/n\) to \(0\), and continuity at \(0\) would then force every sufficiently small neighbourhood into \(\{0\}\), which the infinitely many isolated points prevent. Equivalently, the homotopy that moves \(0\) to \(1\) and fixes every \(1/n\) cannot extend continuously to the whole space, because the points \(1/n\) accumulate at the moving point. The failure is exactly the failure of the retraction in the proposition above.

**Counterexample.** The inclusion \(\mathbb{Q} \hookrightarrow \mathbb{R}\) is not a cofibration. No neighbourhood of \(\mathbb{Q}\) in \(\mathbb{R}\) deformation retracts onto \(\mathbb{Q}\), since every interval contains irrational points and the retraction would have to collapse them onto a dense subset while fixing it pointwise.

The two counterexamples show what the HEP excludes: an inclusion whose subspace is not a deformation retract of any neighbourhood, or whose complement accumulates in a way that a homotopy cannot follow. CW pairs avoid both problems, which is why the homotopy theory of cell complexes can be built from cofibrations alone.

The next concept, fibrations, is the dual notion: instead of extending homotopies out of a subspace, a fibration lifts homotopies through a map.
