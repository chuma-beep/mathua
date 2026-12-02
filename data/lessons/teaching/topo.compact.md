# Compactness

**Compact set:** A set $K$ is compact if every open cover of $K$ has a finite subcover. Compact sets behave like finite sets: continuous images stay compact, and in $\mathbb{R}^n$ compactness is just closed plus bounded.

## Definition of compact sets

Cover [0, 1] by the opens $U_n = (-1, 1 - 1/n)$ together with $V = (1/2, 2)$:

1. Every $x$ below 1 lies in some $U_n$ once $1 - 1/n$ passes $x$; points near 1 lie in $V$.
2. Take $N$ with $1 - 1/N$ above 1/2; then $U_N$ plus $V$ already cover all of [0, 1].
3. So this arbitrary cover has a 2-set finite subcover, as the definition demands.

So compactness means no cover can force infinitely many sets to do essential work: finitely many always suffice.

## Heine-Borel theorem

Test whether $(0, 1]$ is compact in $\mathbb{R}$:

1. Check boundedness: $(0, 1]$ sits inside $[-1, 2]$, so it is bounded.
2. Check closedness: 0 is a limit point (take $1/n$) but 0 is missing, so it is not closed.
3. Heine-Borel says compact needs both, so $(0, 1]$ is not compact.

So in $\mathbb{R}^n$ the abstract cover condition collapses to two concrete checks: closed and bounded, nothing more.

## Examples and non-examples

Sort four sets with the two-check test:

1. [0, 1]: closed and bounded, so compact.
2. $(0, 1)$: bounded but not closed, so not compact.
3. $\mathbb{R}$: closed but not bounded, so not compact.
4. [0, 1] union [2, 3]: a finite union of compact sets, closed and bounded, so compact.

So openness fails closedness, unboundedness fails boundedness, and finite unions of compact sets stay compact.

## Theorem

**Theorem.** Let \(f : X \to Y\) be continuous with \(X\) compact. Then \(f(X)\) is compact. In \(\mathbb{R}^n\), a subset is compact if and only if it is closed and bounded (Heine-Borel).

## Proof

Let \(\{V_\alpha\}\) be an open cover of \(f(X)\). Then \(\{f^{-1}(V_\alpha)\}\) is an open cover of \(X\), since each \(f^{-1}(V_\alpha)\) is open by continuity and every \(x\) lies in some \(f^{-1}(V_\alpha)\) because \(f(x) \in f(X)\). Compactness of \(X\) gives finitely many indices \(\alpha_1, \dots, \alpha_k\) with \(X = \bigcup_{i} f^{-1}(V_{\alpha_i})\). Applying \(f\) gives \(f(X) \subseteq \bigcup_i V_{\alpha_i}\), so the finite subcollection covers \(f(X)\). For Heine-Borel, boundedness follows because the cover by balls of radius \(n\) about the origin has a finite subcover, and closedness follows because a compact subset of a Hausdorff space is closed; the converse direction subdivides a closed box into \(2^n\) closed subboxes and uses the nested intersection property.

## Worked example

Show \((0,1)\) is not compact. Let \(U_n = (1/n, 1)\) for \(n \ge 2\). Each \(U_n\) is open in \(\mathbb{R}\), and they cover \((0,1)\): given \(x \in (0,1)\), choose \(n > 1/x\), so \(x > 1/n\). Suppose finitely many \(U_{n_1}, \dots, U_{n_k}\) covered \((0,1)\), and let \(N = \max_i n_i\). Then \(1/(2N) \in (0,1)\) but \(1/(2N) < 1/N \le 1/n_i\) for every \(i\), so \(1/(2N) \notin U_{n_i}\) for all \(i\).

**Answer.** No finite subcover exists, so \((0,1)\) is not compact, while \([0,1]\) is closed and bounded hence compact.

**Check.** The missing point is exactly \(0\): the cover creeps towards it and never reaches it, which is the standard way openness-to-the-boundary defeats compactness.

### Counterexample

Closed and bounded is not enough outside \(\mathbb{R}^n\), and even inside a metric space the ambient space matters. In the subspace \(\mathbb{Q} \subseteq \mathbb{R}\), the set \(K = [0,1] \cap \mathbb{Q}\) is closed in \(\mathbb{Q}\) (it is the intersection of a closed set with \(\mathbb{Q}\)) and bounded, yet it is not compact: pick a sequence \(q_n \in K\) with \(q_n \to \sqrt{2}/2\), which is irrational. Any subsequence also converges to \(\sqrt{2}/2\) in \(\mathbb{R}\), and a subsequence converging in \(\mathbb{Q}\) would have a rational limit, so no subsequence converges in \(K\). Heine-Borel is a theorem about \(\mathbb{R}^n\), not about closed bounded sets in general.
