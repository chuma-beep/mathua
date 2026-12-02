# Equivalent Metrics

**Equivalent metrics:** two metrics on the same set that generate the same open sets, hence the same convergent sequences and continuous functions, though possibly different Cauchy sequences.

## Topological equivalence

Two metrics on the same set are topologically equivalent when they generate the same collection of open sets. Because the open sets determine the neighbourhoods, the convergent sequences, the continuous functions, the closure and the compactness, topologically equivalent metrics agree on all of these. On a finite-dimensional space many different formulas for the distance are topologically equivalent, which is why the choice between them is a matter of convenience. The notion of sameness here is topological, not metric.

## Bounded and unbounded metrics

Replacing a metric by a bounded version, such as the metric divided by one plus itself, gives a topologically equivalent metric whose distances are all below one. Boundedness is therefore not a topological property: it can be created or destroyed without changing the open sets. What changes is the notion of Cauchy sequence, since a sequence can be Cauchy for one metric and not for the other, so the bounded replacement may fail to be complete even when the original is. Completeness, unlike openness, is a metric property, not a topological one.

## Lipschitz and uniform equivalence

Stronger than topological equivalence is Lipschitz equivalence, in which each metric is bounded by a constant multiple of the other. Lipschitz equivalence preserves not only the open sets but also the Cauchy sequences and completeness, because it controls the two distances uniformly. Between it and topological equivalence sits uniform equivalence, where the identity is uniformly continuous in both directions. The sequence of progressively weaker notions measures how much structure each metric carries beyond the bare topology.

## Theorem (Equivalent metrics and the same topology)

Two metrics $d_1, d_2$ on $X$ induce the same open sets if and only if for every $x$ and every $r > 0$ there are $r_1, r_2 > 0$ with $B_{d_1}(x, r_1) \subseteq B_{d_2}(x, r)$ and $B_{d_2}(x, r_2) \subseteq B_{d_1}(x, r)$.

## Proof

Assume the ball condition and let $U$ be $d_1$-open. For $x \in U$ pick $r$ with $B_{d_1}(x,r) \subseteq U$; the condition gives $B_{d_2}(x, r_2) \subseteq B_{d_1}(x,r) \subseteq U$, so $U$ is $d_2$-open. By symmetry the converse holds. Conversely, if the topologies agree, the $d_2$-ball about $x$ of radius $r$ is $d_1$-open, so it contains some $d_1$-ball about $x$, and the other inclusion is symmetric.

## Worked example

Show $d(x,y) = |x - y|$ and $d'(x,y) = \min(|x-y|, 1)$ induce the same topology on $\mathbb{R}$.

**Step 1.** If $r \le 1$ then $B_{d'}(x,r) = B_d(x,r)$, since the cap never binds.

**Step 2.** For $r > 1$, $B_d(x, 1/2) \subseteq \mathbb{R} = B_{d'}(x,r)$, so the containment holds.

**Step 3.** In the other direction, $B_{d'}(x,r) \subseteq B_d(x,r)$ always, because the cap only shrinks balls.

**Answer.** The two metrics are topologically equivalent and have the same convergent sequences.

**Check.** Both agree that $1/n \to 0$, and both give the same open intervals as a base, despite $d'$ being bounded.

### Counterexample

Topological equivalence is weaker than uniform equivalence, and the discrete metric shows the gap. On $\mathbb{R}$, the usual metric and the discrete metric induce different topologies, so they are not equivalent: the set $\{0\}$ is open for the discrete metric and not for the usual one. Equivalence of metrics preserves only the open sets and the convergent sequences, not distances uniformly.
