# Tutte's Theorem

**Tutte's theorem:** A graph $G$ has a perfect matching exactly when, for every vertex set $S$, the graph $G - S$ has at most $|S|$ odd components. The condition is necessary and sufficient, and it applies to every graph, not only bipartite ones.

## The odd-component condition

Deleting $S$ leaves components. Each odd component must send at least one matched edge to $S$, since an odd number of vertices cannot be paired internally. With at most $|S|$ odd components and only $|S|$ vertices in $S$ to absorb them, the count balances exactly.

## Worked: an odd vertex count

1. Take a graph with an odd number of vertices and let $S$ be empty.
2. The whole graph is one component, and it is odd.
3. The condition requires at most 0 odd components, which fails.

So no graph with an odd number of vertices has a perfect matching, as expected.

## Generalizing Hall

For bipartite graphs, Tutte's condition reduces to Hall's marriage theorem. The extra power appears in non-bipartite graphs, where odd cycles can be matched internally and the condition is genuinely about odd components. A bridge in a graph with a perfect matching must itself be in the matching, which forces each side of the bridge to contain an odd number of vertices.

## Theorem (Tutte's theorem)

A graph has a perfect matching if and only if for every $S\subseteq V$ the number of odd components of $G-S$ is at most $|S|$; this condition is necessary and sufficient, unlike Hall$\\'$s condition which characterises bipartite perfect matchings only.

## Proof

Necessity: each odd component must export a matched edge to $S$, and distinct components export to distinct vertices of $S$, so there are at most $|S|$ odd components. Sufficiency is proved by induction on $n$, taking a maximal matching and showing that a deficient set would otherwise exist; the key structural lemma is that components of $G-S$ are factor-critical, and adding an edge between two of them preserves the condition.

## Worked example

**Step 1.** $K_{1,3}$ with centre $c$: $S=\{c\}$ leaves three odd components.
**Step 2.** Three exceeds $|S|=1$, so no perfect matching.
**Step 3.** $P_4$ with $S$ any single vertex leaves at most one odd component.

**Answer.** The star has no perfect matching and $P_4$ has one, both confirmed by the condition.

**Check.** For $P_4$ and $S=\{2\}$: components $\{1\}$ and $\{3,4\}$, one odd, at most 1, so the condition passes.

### Common mistake

checking only $S=\emptyset$; that case just says the total vertex count is even, which is far weaker.
