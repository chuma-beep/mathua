# Sequential compactness

A space is sequentially compact when every sequence has a convergent subsequence. In metric spaces this is equivalent to compactness.

## Subsequences

A subsequence chooses infinitely many terms of a sequence while keeping their order. A space is sequentially compact when every sequence has a subsequence that converges inside the space. A sequence that cycles through finitely many values has one subsequential limit per value.

## Metric spaces

For metric spaces, sequential compactness is equivalent to compactness. A closed bounded interval of real numbers is therefore sequentially compact. An open interval is not, because a sequence can approach a missing endpoint.

## Counterexamples

The open interval from zero to one is bounded but not closed, and the sequence one over n has no subsequence converging inside it. This shows why both closedness and boundedness matter in the Heine-Borel theorem.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

## Theorem

**Theorem.** For a metric space $X$, the following are equivalent: $X$ is compact, $X$ is sequentially compact, and $X$ is limit point compact. For general spaces only the implications compact $\Rightarrow$ limit point compact and sequentially compact $\Rightarrow$ countably compact hold.

## Proof

Metric case. Compact implies sequentially compact: if some sequence had no convergent subsequence, then each point has a neighbourhood meeting the sequence in finitely many terms, and the cover by those neighbourhoods plus the finite exceptional set would have no finite subcover, contradicting compactness.

Sequentially compact implies compact: first show sequential compactness gives a countable base at the level of covers via total boundedness. If $X$ were not totally bounded, some $\varepsilon > 0$ would admit no finite $\varepsilon$-net, and one could choose $x_n$ with $d(x_n, x_m) \geq \varepsilon$ for $m < n$; such a sequence has no Cauchy, hence no convergent, subsequence. Total boundedness plus completeness gives compactness, and sequential compactness forces completeness because a Cauchy sequence with a convergent subsequence converges.

General case. A compact space is limit point compact because an infinite set without a limit point is closed and discrete, and an infinite closed discrete subspace admits the open cover by singletons plus the complement, with no finite subcover. A sequentially compact space is countably compact by a diagonal argument on a countable open cover with no finite subcover.

## Worked example

$X = [0,1]$ with the usual metric.

**Step 1.** Total bounded: for $\varepsilon > 0$ pick $n$ with $1/n < \varepsilon$; the points $0, 1/n, \dots, 1$ form an $\varepsilon$-net.

**Step 2.** Complete: a Cauchy sequence in $[0,1]$ converges in $\mathbb{R}$ and its limit lies in the closed interval.

**Step 3.** Apply the theorem: total bounded and complete is compact, so every sequence has a convergent subsequence.

**Answer.** $[0,1]$ is compact and sequentially compact, so the two notions agree here, as the theorem predicts.

**Check.** A concrete sequence such as $x_n = \sin n$ has a convergent subsequence by Bolzano–Weierstrass applied after embedding in $[-1,1]$.

### Counterexample

The ordinal space $[0,\omega_1)$ with the order topology is sequentially compact: every sequence has a countable set of indices, whose supremum is a countable ordinal below $\omega_1$, so the sequence is bounded and has a convergent subsequence. It is not compact, because the cover by $[0,\alpha)$ for countable $\alpha$ has no finite subcover. Hence sequential compactness does not imply compactness outside metric spaces. The space $\{0,1\}^{[0,1]}$ is compact by Tychonoff but not sequentially compact, so compactness does not imply sequential compactness either.
