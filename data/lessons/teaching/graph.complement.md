# The Complement of a Graph

**Complement:** For a simple graph $G$ on $n$ vertices, the complement $\overline{G}$ has the same vertex set and exactly the edges that $G$ does not have. Its edge count is $\binom{n}{2} - |E(G)|$.

## Edges that are not there

The complement records absence rather than presence. A pair of vertices is adjacent in $\overline{G}$ exactly when it is non-adjacent in $G$. Taking the complement twice returns the original graph. The construction turns questions about independent sets into questions about cliques, because an independent set in $G$ is a clique in $\overline{G}$.

## Worked: the complement of P_4

1. The path $P_4$ has 4 vertices and 3 edges.
2. A graph on 4 vertices has $\binom{4}{2} = 6$ possible edges.
3. So $\overline{P_4}$ has $6 - 3 = 3$ edges: the two diagonals and the edge joining the endpoints.

In general the complement of $P_4$ is again a path, so $P_4$ is self-complementary.

## Self-complementary graphs

A graph is self-complementary when it is isomorphic to its complement, which forces it to have exactly half of the possible edges. $P_4$ is the smallest example. Self-complementary graphs exist only when $n \equiv 0$ or $1 \pmod 4$, because $\binom{n}{2}$ must be even. The complement is a cheap source of invariants: a graph and its complement share the same automorphism group.

## Theorem (the complement and self-complementarity)

The complement $\overline G$ has the same vertex set, with $uv$ an edge exactly when $uv$ is not an edge of $G$. Then $\deg_{\overline G}(v)=n-1-\deg_G(v)$ and $e(\overline G)=\binom n2-e(G)$; a self-complementary graph requires $n\equiv0$ or $1\pmod 4$.

## Proof

The other $n-1-\deg(v)$ vertices are exactly the non-neighbours, and each becomes a neighbour in the complement. Summing over vertices and using the handshake identity gives $e(\overline G)=\binom n2-e(G)$, since the total possible pairs are $\binom n2$. If $G\cong\overline G$ then $e(G)=e(\overline G)$, so $2e(G)=\binom n2=n(n-1)/2$, requiring $n(n-1)$ divisible by 4, which happens exactly for $n\equiv0,1\pmod4$.

## Worked example

**Step 1.** $C_5$ has $n=5$ and $e=5$; its complement also has 5 edges.

**Step 2.** $\binom52=10$, so $e(\overline{C_5})=10-5=5$.

**Step 3.** Indeed $\overline{C_5}\cong C_5$: the complement of a 5-cycle is another 5-cycle.

**Answer.** $C_5$ is self-complementary, consistent with $5\equiv1\pmod4$.

**Check.** Degrees in the complement are $4-2=2$ at every vertex, and a 2-regular graph on five vertices is a 5-cycle.

### Common mistake

expecting $C_4$ to be self-complementary: its complement is two disjoint edges, not a 4-cycle.
