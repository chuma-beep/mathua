# Covering Spaces

A covering space unwraps a space the way a spiral staircase unwraps a circle:
locally it looks identical, globally it can be much simpler. The model example
is the exponential map \(p: \mathbb{R} \to S^1\) given by
\(p(t) = (\cos 2\pi t, \sin 2\pi t)\), which winds the line around the circle
once per unit interval.

## Evenly Covered Neighborhoods

A map \(p: E \to B\) is a **covering** if every \(x \in B\) has a neighborhood
\(U\) whose preimage \(p^{-1}(U)\) is a disjoint union of open sets, each mapped
homeomorphically onto \(U\) by \(p\). Each such sheet looks exactly like \(U\).

For \(p(t) = (\cos 2\pi t, \sin 2\pi t)\), any arc \(U \subset S^1\) shorter than
the full circle lifts to disjoint intervals
\(\dots, (a-1, b-1), (a, b), (a+1, b+1), \dots\), one per winding. The fiber
\(p^{-1}(x)\) over any point is
a copy of \(\mathbb{Z}\). A covering with \(n\)-point fibers is called
**\(n\)-sheeted**; the circle also has a connected 2-sheeted cover
\(z \mapsto z^2\).

## Path Lifting

Coverings are valued for one property: **paths and homotopies lift uniquely**.
Given a path \(\gamma\) in \(B\) and a starting lift \(\tilde{x}_0 \in E\), there
is exactly one lifted path \(\tilde{\gamma}\) in \(E\) with
\(p \circ \tilde{\gamma} = \gamma\). Homotopies of paths lift too, so the
endpoint of a lifted loop depends only on the loop's homotopy class.

Consequence: a loop in \(B\) lifts to a loop in \(E\) exactly when its class
lies in the subgroup \(p_*(\pi_1(E)) \subseteq \pi_1(B)\). For the exponential
covering, the loop winding \(n\) times lifts to the path from 0 to \(n\),
which closes up only for \(n = 0\). This is the standard proof that
\(\pi_1(S^1) \cong \mathbb{Z}\).

## Deck Transformations and Classification

A **deck transformation** is a homeomorphism \(d: E \to E\) with
\(p \circ d = p\): a symmetry permuting the sheets. For
\(p: \mathbb{R} \to S^1\) these are the integer translations
\(t \mapsto t + n\), so the deck group is \(\mathbb{Z}\), matching
\(\pi_1(S^1)\).

In general, connected coverings of a nice space \(B\) are classified by
subgroups of \(\pi_1(B)\) up to conjugacy: every subgroup occurs, and the
simply connected **universal cover** corresponds to the trivial subgroup. The
2-sphere \(S^2\) is simply connected, so every covering of \(S^2\) is a
homeomorphism. Real projective space \(\mathbb{RP}^n\) has universal cover
\(S^n\) with deck group \(\mathbb{Z}/2\).

## Theorem

**Theorem.** Let $p : E \to B$ be a covering map and let $B$ be connected. Then all fibres $p^{-1}(b)$ have the same cardinality.

## Proof

For $n \in \mathbb{N} \cup \{\infty\}$ let $B_n = \{b \in B : \lvert p^{-1}(b)\rvert = n\}$. These sets partition $B$; it suffices to show each $B_n$ is open and closed.

Fix $b \in B_n$. Since $p$ is a covering, there is an open neighbourhood $U$ of $b$ that is evenly covered: $p^{-1}(U) = \bigsqcup_\alpha V_\alpha$ with each $V_\alpha \to U$ a homeomorphism. For $u \in U$, the fibre $p^{-1}(u)$ meets each $V_\alpha$ in exactly one point, and meets no other sheet. Hence $\lvert p^{-1}(u) \rvert = \lvert\{\alpha\}\rvert = n$ and $U \subseteq B_n$. So $B_n$ is open, and its complement, the union of the other $B_m$, is open, so $B_n$ is closed as well.

Since $B$ is connected and $B_n$ is a non-empty clopen set for the $n$ of any point, only one $B_n$ is non-empty, so all fibres have cardinality $n$.

## Worked example

Take $p : \mathbb{R} \to S^1$, $p(t) = e^{2\pi i t}$.

**Step 1.** For $b = e^{2\pi i s}$, the fibre is $p^{-1}(b) = \{s + k : k \in \mathbb{Z}\}$, which is countably infinite.

**Step 2.** The circle is connected, so by the theorem every fibre has countably infinite cardinality.

**Step 3.** Check directly at $b = 1$: $p^{-1}(1) = \mathbb{Z}$, infinite.

**Answer.** Every fibre is countably infinite, and each point of $S^1$ has a small arc evenly covered by intervals of length $1$.

**Check.** The restriction of $p$ to $(s - 1/4, s + 1/4) + k$ maps homeomorphically onto the arc of points within angle $\pi/2$ of $b$, and these arcs over all $k$ are disjoint and cover $p^{-1}$ of that arc.

### Counterexample

A local homeomorphism need not be a covering, so the fibre argument does not apply. The restriction $q : (0,2) \to S^1$, $q(t) = e^{2\pi i t}$, is a local homeomorphism. The fibre over $1$ is $\{1\}$ inside $(0,2)$, of size one, while the fibre over $-1$ is $\{1/2, 3/2\}$, of size two. The domain $(0,2)$ is connected but $q$ is not a covering: points near $1$ on the circle have an arc whose preimage includes a piece near $0$ that is not in the domain.
