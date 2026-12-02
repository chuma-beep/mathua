# Continuous functions

Continuity is the promise that small changes in the input produce small changes in the output. In a metric space that promise is measured with \(\varepsilon\) and \(\delta\). The same promise can be stated without any distance at all, which is what lets continuity survive the move from metric spaces to topological spaces.

## Epsilon-Delta Definition

Let \((X,d_X)\) and \((Y,d_Y)\) be metric spaces. A map \(f : X \to Y\) is **continuous at** \(x_0 \in X\) when

\[
\forall \varepsilon > 0 \ \exists \delta > 0 : \ d_X(x, x_0) < \delta \implies d_Y(f(x), f(x_0)) < \varepsilon .
\]

In ball notation this says \(f(B_X(x_0, \delta)) \subseteq B_Y(f(x_0), \varepsilon)\): the image of a small enough ball around \(x_0\) stays inside the requested ball around \(f(x_0)\). The map is **continuous** when it is continuous at every point of \(X\).

**Example.** Let \(f(x) = 3x\) on \(\mathbb{R}\) with the usual metric, and fix \(x_0\). Given \(\varepsilon > 0\), take \(\delta = \varepsilon / 3\). If \(|x - x_0| < \delta\), then

\[
|f(x) - f(x_0)| = |3x - 3x_0| = 3|x - x_0| < 3\delta = \varepsilon .
\]

The same choice of \(\delta\) works at every \(x_0\), so \(f\) is continuous on all of \(\mathbb{R}\).

**Non-example.** Define \(f : \mathbb{R} \to \mathbb{R}\) by \(f(x) = 0\) for \(x < 0\) and \(f(x) = 1\) for \(x \ge 0\). At \(x_0 = 0\), take \(\varepsilon = 1/2\). For every \(\delta > 0\) the point \(x = -\delta/2\) satisfies \(|x - 0| < \delta\) but

\[
|f(x) - f(0)| = |0 - 1| = 1 \ge \varepsilon .
\]

No \(\delta\) can work, so the map is not continuous at \(0\). A single bad point is enough to fail continuity of the whole map.

## Open Set Definition

Now let \(X\) and \(Y\) be topological spaces, with no metric in sight. A map \(f : X \to Y\) is **continuous** when

\[
V \subseteq Y \text{ open} \implies f^{-1}(V) \subseteq X \text{ open}.
\]

The set \(f^{-1}(V) = \{x \in X : f(x) \in V\}\) is the **preimage** of \(V\). Continuity is a condition on preimages, not on images: open sets are pulled back, not pushed forward.

**Theorem.** For metric spaces, \(f\) is continuous at every point in the \(\varepsilon\)-\(\delta\) sense exactly when every open set has an open preimage.

*Proof.* Suppose first that \(f\) is continuous at every point. Let \(V \subseteq Y\) be open and take \(x \in f^{-1}(V)\). Since \(f(x) \in V\) and \(V\) is open, there is \(\varepsilon > 0\) with \(B_Y(f(x), \varepsilon) \subseteq V\). Continuity at \(x\) gives \(\delta > 0\) such that \(f(B_X(x, \delta)) \subseteq B_Y(f(x), \varepsilon)\). Therefore \(B_X(x, \delta) \subseteq f^{-1}(V)\), and \(x\) was arbitrary, so \(f^{-1}(V)\) is open.

Conversely, suppose every open set has an open preimage. Fix \(x_0 \in X\) and \(\varepsilon > 0\). The ball \(V = B_Y(f(x_0), \varepsilon)\) is open, so \(f^{-1}(V)\) is open and contains \(x_0\). Hence there is \(\delta > 0\) with \(B_X(x_0, \delta) \subseteq f^{-1}(V)\), which is exactly \(f(B_X(x_0, \delta)) \subseteq B_Y(f(x_0), \varepsilon)\). \(\square\)

**Examples.** The identity map is continuous because \(f^{-1}(V) = V\). A constant map is continuous because each preimage is either \(\emptyset\) or all of \(X\), both open. If \(A \subseteq X\) carries the subspace topology and \(f : X \to Y\) is continuous, then the restriction \(f|_A : A \to Y\) is continuous: for open \(V \subseteq Y\),

\[
(f|_A)^{-1}(V) = f^{-1}(V) \cap A,
\]

which is open in the subspace topology by definition.

**Products.** Let \(X \times Y\) carry the product topology. A map \(f : Z \to X \times Y\), written \(f(z) = (f_1(z), f_2(z))\), is continuous exactly when both coordinate maps \(f_1 : Z \to X\) and \(f_2 : Z \to Y\) are continuous. If \(f\) is continuous, then \(f_1^{-1}(U) = f^{-1}(U \times Y)\) is open for open \(U \subseteq X\), and similarly for \(f_2\). Conversely, if both coordinates are continuous, then for a basis element \(U \times V\) of the product topology,

\[
f^{-1}(U \times V) = f_1^{-1}(U) \cap f_2^{-1}(V),
\]

a finite intersection of open sets and therefore open; every open set in the product is a union of such basis elements.

Nothing in the definition mentions distance, so continuity can be asked of maps between spaces where "close" has no numerical meaning. That is the point of the next section: the properties of continuous maps that matter most are the ones that survive the loss of the metric.

## Equivalent Conditions

Continuity is a **local** condition. It is enough to check it at each point, or on the sets of an open cover: if \(X = \bigcup_i U_i\) with each \(U_i\) open and each restriction \(f|_{U_i}\) continuous, then \(f\) is continuous, because for open \(V \subseteq Y\),

\[
f^{-1}(V) = \bigcup_i \bigl( f|_{U_i} \bigr)^{-1}(V)
\]

is a union of open sets.

**Compact images.** If \(K \subseteq X\) is compact and \(f : X \to Y\) is continuous, then \(f(K)\) is compact. Let \(\{V_i\}\) be an open cover of \(f(K)\). Then \(\{f^{-1}(V_i)\}\) is an open cover of \(K\), so finitely many \(f^{-1}(V_{i_1}), \dots, f^{-1}(V_{i_n})\) cover \(K\). Applying \(f\) gives \(V_{i_1}, \dots, V_{i_n}\) covering \(f(K)\).

**Connected images.** If \(C \subseteq X\) is connected and \(f : X \to Y\) is continuous, then \(f(C)\) is connected. If \(f(C) = A \cup B\) with \(A\) and \(B\) disjoint, nonempty and open in the subspace topology of \(f(C)\), then \(f^{-1}(A)\) and \(f^{-1}(B)\) are disjoint, nonempty and open in \(C\), separating \(C\). That contradicts connectedness.

**Closed images need a hypothesis.** A continuous image of a closed set need not be closed. The map \(f(x) = \arctan x\) is continuous on \(\mathbb{R}\), which is closed in itself, but its image is \((-\pi/2, \pi/2)\), not closed in \(\mathbb{R}\). The missing hypothesis is separation of the codomain: compact subsets of a Hausdorff space are closed, so a continuous image of a compact set into a Hausdorff space is closed. Without Hausdorff the claim fails, for instance with the two-point indiscrete codomain, where the only closed sets are \(\emptyset\) and the whole space.

**Extreme values.** If \(K\) is nonempty and compact and \(f : K \to \mathbb{R}\) is continuous, then \(f(K) \subseteq \mathbb{R}\) is compact, hence closed and bounded, so \(f\) attains a maximum and a minimum on \(K\). This is the extreme value theorem, and it is a compactness statement rather than a continuity statement.

The definitions above are equivalent in metric spaces but not in general: the \(\varepsilon\)-\(\delta\) form needs a metric on both sides, while the preimage form needs only a topology. The preimage form is the one that generalises, and the next concepts separate the two properties it preserves, compactness and connectedness.

### Counterexample

The pointwise limit of a sequence of continuous functions need not be continuous, so "continuous" is not closed under the limits one meets first. On \([0,1]\) define \(f_n(x) = x^n\). Each \(f_n\) is continuous. For \(0 \le x < 1\), \(x^n \to 0\); at \(x = 1\), \(x^n = 1\) for every \(n\). The pointwise limit is therefore
\[
f(x) = \begin{cases} 0 & 0 \le x < 1,\\ 1 & x = 1,\end{cases}
\]
which is not continuous at \(1\), because \(f^{-1}((1/2, 2)) = \{1\}\) is not open in \([0,1]\).

**Check.** The failure is exactly a failure of uniform convergence: \(\sup_x \lvert f_n(x) - f(x)\rvert = 1\) for every \(n\), so the limit is not uniform, and the theorem that a uniform limit of continuous functions is continuous is not contradicted.
